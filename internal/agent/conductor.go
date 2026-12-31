package agent

// La feina que el motor demana i que és igual a tots els clients.
//
// El motor (Torn) decideix; qui el condueix fa la feina. Les parts amb
// pantalla són de cada client (pintar el text, demanar permís, fer una
// pregunta), però cridar el model, fer lloc al context i passar el
// checkpoint autònom són el mateix a tot arreu, i tenir-ho escrit quatre
// vegades va fer que cada còpia envellís diferent: el bot de Telegram
// cridava el model sense streaming i amb un sostre de durada en comptes del
// límit d'inactivitat, i ni ell ni el headless posaven temps a la
// compactació (un resum penjat aturava el torn fins que algú el matava).
//
// Conductor són aquestes crides, amb els mateixos límits per a tothom.
//
// Cada ordre té dues formes. PasModel, FesLloc, Decisio i CheckpointAutonom
// només fan la feina i no toquen el Torn: són per al TUI, que les corre fora
// del bucle d'esdeveniments i alimenta el motor quan torna el missatge.
// Compacta, Amplia, Sintesi i Checkpoint fan la feina i alimenten el motor,
// per als conductors síncrons (headless, web, Telegram).

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// TimeoutCompactacio és el temps d'una compactació sencera (fins a set
// crides de resum). Si venç, MakeRoom passa al retall segur: el torn
// continua amb menys historial en comptes de quedar-se esperant.
const TimeoutCompactacio = 10 * time.Minute

// EsperesCaiguda són les esperes abans de tornar a demanar un pas quan el
// proveïdor ha caigut a mig torn (xarxa, 429, 5xx) i el client ja ha gastat
// els seus reintents, que duren menys d'un minut. Un servidor local que
// canvia de model o es reinicia triga més que això, i una tirada de dues
// hores no s'ha de perdre per tres minuts sense servei. Variable perquè els
// tests l'escurcin.
var EsperesCaiguda = []time.Duration{30 * time.Second, 90 * time.Second, 3 * time.Minute}

// Conductor fa les crides de model d'un torn.
type Conductor struct {
	Client *llm.Client
	Cfg    *config.Config
	Torn   *Torn
	// Rol torna el proveïdor i el rol actius: es consulta a cada crida
	// perquè el client els pot canviar a mig torn.
	Rol func() (config.Provider, config.Role)
	// Dir és el workspace del torn (comprovacions i diff del checkpoint).
	Dir string
	// OnFallback s'avisa quan respon el model de recanvi. Opcional.
	OnFallback func(model string)
	// OnEspera s'avisa abans de cada espera d'EsperesCaiguda. Opcional.
	OnEspera func(espera time.Duration, err error)
}

// PasModel fa el pas que demana OrdrePasModel: en streaming (encara que
// ningú pinti res, cada delta és el senyal de vida del límit d'inactivitat)
// i dins de Torn.ModelContext. Torna també el raonament, que RepPasCapturat
// ha de rebre perquè els models que l'exigeixen de tornada no rebutgin
// l'historial. onText i onReason poden ser nil.
//
// Si el proveïdor cau quan el torn ja ha fet feina, espera i hi torna
// (EsperesCaiguda) abans de donar l'error al motor. Sense feina feta no
// s'espera: un error al primer pas sol ser de configuració i s'ha de dir de
// seguida.
func (c *Conductor) PasModel(ctx context.Context, p Pas, specs []llm.ToolSpec, onText, onReason func(string)) (content string, reasoning *llm.ReasoningCapture, calls []llm.ToolCall, err error) {
	for intent := 0; ; intent++ {
		content, reasoning, calls, err = c.pasModel(ctx, p, specs, onText, onReason)
		if err == nil || intent >= len(EsperesCaiguda) || c.Torn.Execucions() == 0 || ctx.Err() != nil || !caigudaProveidor(err) {
			return content, reasoning, calls, err
		}
		espera := EsperesCaiguda[intent]
		if c.OnEspera != nil {
			c.OnEspera(espera, err)
		}
		select {
		case <-ctx.Done():
			return content, reasoning, calls, err
		case <-time.After(espera):
		}
	}
}

// caigudaProveidor diu si l'error és el proveïdor que no hi és (xarxa, 429,
// 5xx), que és l'únic que esperar pot arreglar. llm.IsRetryable no serveix:
// també hi entra una resposta buida o qualsevol error que no sigui HTTP, i
// esperar-hi cinc minuts no canvia res.
func caigudaProveidor(err error) bool {
	if !llm.IsRetryable(err) {
		return false
	}
	if msg := err.Error(); strings.Contains(msg, "HTTP 429") || strings.Contains(msg, "HTTP 5") {
		return true
	}
	var xarxa net.Error
	var perm *llm.PermanentTransportError
	return errors.As(err, &xarxa) || errors.As(err, &perm)
}

func (c *Conductor) pasModel(ctx context.Context, p Pas, specs []llm.ToolSpec, onText, onReason func(string)) (content string, reasoning *llm.ReasoningCapture, calls []llm.ToolCall, err error) {
	pp, r := c.Rol()
	stepCtx, cancel := c.Torn.ModelContext(ctx)
	defer cancel()
	raonament := &llm.ReasoningCapture{}
	stepCtx = c.stepThinking(stepCtx, pp.BaseURL, r.Think, p)
	pctx := llm.WithReasoningCapture(stepCtx, raonament)
	pctx = QwenContext(pctx, pp.BaseURL, r, p.Hist, false)
	pctx = WithReasoningRoom(pctx, c.Cfg, pp, r, p.Hist)
	messages := PrepareModelMessages(pp.BaseURL, r.Model, p.Hist)
	content, calls, _, err = c.Client.ChatStreamWithToolsFO(pctx, c.Cfg.PrimTarget(pp, r), c.Cfg.FallbackTarget(r), messages,
		r.Temperature, stepOutputLimit(c.Cfg, r, p.promptSize), specs, onText, onReason, c.OnFallback)
	if err == nil && len(calls) == 0 {
		content = CheckModelAnswer(pctx, c.Client, c.Cfg, pp.BaseURL, r.Model, c.Dir, StepEvidence(pctx, p.Hist), content, onText)
	}
	return content, raonament, calls, ModelError(stepCtx, err)
}

// A change of thinking template can invalidate tens of thousands of cached
// tokens on a local server. On long coding turns use the same default as
// on decision steps. Resolve the role here once so "auto" cannot undo it.
func (c *Conductor) stepThinking(ctx context.Context, base, role string, p Pas) context.Context {
	if role != "" && role != "auto" {
		return llm.WithThink(ctx, role)
	}
	if (c.Torn.o.LocalVisual || c.Torn.o.LocalCode) && p.Ordre == OrdrePasModel && llm.LocalProfileApplies(base) {
		if p.promptSize >= 24<<10 {
			return ctx
		}
		role = "auto"
	}
	return llm.WithAutoThink(ctx, ThinkPerPas(role, p))
}

// Compacta fa lloc a l'historial (OrdreCompacta) i n'alimenta el motor.
// sys és el system prompt, que no és dins de Torn.Hist.
func (c *Conductor) Compacta(ctx context.Context, p Pas, sys string) (RoomResult, []Event) {
	room := c.FesLloc(ctx, p, sys, c.Torn.Hist)
	return room, c.Torn.RepCompactacio(room)
}

// FesLloc és la compactació sola: hist és l'historial del torn (sense el
// system) i p.Budget, el pressupost de prompt.
func (c *Conductor) FesLloc(ctx context.Context, p Pas, sys string, hist []llm.Message) RoomResult {
	pp, r := c.Rol()
	cctx, cancel := context.WithTimeout(WithRole(ctx, r), TimeoutCompactacio)
	defer cancel()
	target, fallback := c.Cfg.PrimTarget(pp, r), c.Cfg.FallbackTarget(r)
	// A bare summary reserves its own response limit. Use a larger explicit
	// window only when it accounts for the exact budget used by this turn.
	window := p.Budget
	if r.ContextWindow > 0 && PromptBudget(r.ContextWindow, r.MaxTokens) == p.Budget {
		window = r.ContextWindow
	}
	cctx = localSummaryContext(cctx, target, fallback, window)
	return MakeRoom(cctx, c.Client, target, fallback, sys, hist, p.Budget)
}

// Amplia pregunta al model si vol més passos (OrdreAmplia).
func (c *Conductor) Amplia(ctx context.Context, p Pas) []Event {
	resp, err := c.Decisio(ctx, p, nil)
	return c.Torn.RepAmpliacio(resp, err)
}

// Sintesi demana la resposta final sense eines (OrdreSintesi). Amb onText,
// el text arriba en directe.
func (c *Conductor) Sintesi(ctx context.Context, p Pas, onText func(string)) []Event {
	final, err := c.Decisio(ctx, p, onText)
	return c.Torn.RepSintesi(final, err)
}

// Decisio és la crida sense eines d'OrdreAmplia i OrdreSintesi, amb el
// temps de TimeoutDecisio. Amb onText va en streaming.
func (c *Conductor) Decisio(ctx context.Context, p Pas, onText func(string)) (string, error) {
	pp, r := c.Rol()
	dctx, cancel := context.WithTimeout(llm.WithThink(ctx, ThinkPerPas(r.Think, p)), TimeoutDecisio)
	defer cancel()
	prim, fb := c.Cfg.PrimTarget(pp, r), c.Cfg.FallbackTarget(r)
	messages := p.Hist
	if p.Ordre == OrdreSintesi {
		dctx = QwenContext(dctx, pp.BaseURL, r, p.Hist, true)
		messages = PrepareModelMessages(pp.BaseURL, r.Model, p.Hist)
	}
	var out string
	var err error
	if onText != nil {
		out, _, _, err = c.Client.ChatStreamWithToolsFO(dctx, prim, fb, messages, r.Temperature, r.MaxTokens, nil, onText, nil, c.OnFallback)
	} else {
		out, _, err = c.Client.ChatFO(dctx, prim, fb, messages, r.Temperature, r.MaxTokens, c.OnFallback)
	}
	if err == nil && p.Ordre == OrdreSintesi {
		out = CheckModelAnswer(dctx, c.Client, c.Cfg, pp.BaseURL, r.Model, c.Dir, p.Hist, out, onText)
	}
	return out, err
}

// Checkpoint passa el checkpoint autònom (OrdreCheckpoint) i n'alimenta el
// motor.
func (c *Conductor) Checkpoint(ctx context.Context) []Event {
	return c.Torn.RepCheckpoint(RenderCheckpoint(CheckpointAutonom(ctx, c.Cfg, c.Dir)))
}

// CheckpointAutonom corre les comprovacions del config
// (agent.autonomous.verify). Sense comprovacions no hi ha checkpoint.
func CheckpointAutonom(ctx context.Context, cfg *config.Config, dir string) []AutonomousCheck {
	cctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	return RunAutonomousChecks(cctx, dir, cfg.AutonomousConfig().Verify)
}
