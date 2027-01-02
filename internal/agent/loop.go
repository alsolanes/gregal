// Package agent implementa l'agent loop: el model demana eines (format
// OpenAI, verificat contra llama.cpp local) i el loop les executa fins a
// resposta final o límit de passos.
package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gregal/internal/llm"
)

// Stepper fa un pas del loop: historial → (contingut, tool_calls).
type Stepper func(ctx context.Context, hist []llm.Message) (string, []llm.ToolCall, error)

// ErrStepInterrupted discards an unfinished proposal. A new user instruction
// must be available at BeforeStep to retry without using the tool budget.
var ErrStepInterrupted = errors.New("model step interrupted by user guidance")

// ErrStepBudget tells a resumable loop to yield its history without another
// proposal or synthesis. A shared budget can run out even within a retry.
var ErrStepBudget = errors.New("model step budget exhausted")

// InterruptedToolResult marks an operation whose result was lost. Keep this
// stable for recovery of checkpoints written by earlier versions.
const InterruptedToolResult = "INTERRUPTED: the server restarted or the round ran out of time while this call was pending; it is not known whether it ran. Check the state before repeating it."

// Loop orquestra passos fins a resposta final (per tests i headless;
// el TUI fa servir les peces per separat per poder demanar confirmacions).
//
// Mai acaba buit per pressupost (vegeu pressupost.go): dos passos abans del
// límit avisa el model, i en arribar-hi fa una última crida sense eines
// demanant la millor resposta amb el que té. La resposta torna sense error
// i amb Parcial = true; Continua la reprèn amb pressupost nou.
type Loop struct {
	// ToolLookup means load_tool is the built-in catalog, not an external action.
	ToolLookup bool
	MaxSteps   int
	Step       Stepper
	// BeforeStep adds late user instructions at a safe boundary, before
	// trimming the provider's view. The next steps and checkpoints retain them.
	BeforeStep func(hist []llm.Message) []llm.Message
	// Superseded marks the current proposal as obsolete. Check before
	// each review and dispatch, never cancel an action in progress.
	// Parallel reads can consult it concurrently until BeforeStep.
	Superseded func() bool
	RunTool    func(ctx context.Context, name, argsJSON string) (string, []string, error)
	Decide     func(name, argsJSON string) (string, string)
	// Finalize genera la resposta final SENSE eines quan s'esgota el
	// pressupost (o el model falla a mig torn). Sense, es fa servir Step i
	// les crides que torni es descarten: cap eina no s'executa a la síntesi.
	Finalize func(ctx context.Context, hist []llm.Message) (string, error)
	// FinalPrompt és la consigna de la crida final ("" =
	// PromptFinalExploracio en la llengua Lang).
	FinalPrompt string
	Lang        string
	// Finestra és el pressupost de prompt en tokens (PromptBudget). Amb > 0,
	// abans de cada pas s'emmascaren les sortides d'eina velles quan
	// l'estimació s'hi acosta (com fa el motor), en lloc d'esperar que el
	// proveïdor rebutgi la petició. 0 = sense poda preventiva.
	Finestra int

	// Sortides de l'última Run/Continua.
	// Parcial diu que la resposta és la síntesi forçada (pressupost o
	// error), no una resposta que el model hagi donat per acabada.
	Parcial bool
	// Motiu és per què és parcial: "steps" o el text de l'error.
	Motiu string
	// Esgotat diu que s'ha acabat el pressupost amb feina a mitges i que
	// NO s'ha sintetitzat res (només amb SenseTancarPassos): el torn pot
	// continuar sol amb Continua, sense ensenyar cap resum a mig camí.
	Esgotat bool
	// SenseTancarPassos fa que esgotar el pressupost torni el control al
	// cridador (Esgotat=true) en comptes de tancar amb una síntesi. És el
	// que permet encadenar rondes fins a acabar la feina, com fan els
	// agents que no pregunten res (Claude Code, Codex): primer s'acaba,
	// després es resumeix.
	SenseTancarPassos bool
	// Lot, si hi és, rep l'historial just abans de decidir un lot de crides:
	// acaba amb el missatge de l'assistent que les demana i encara no té cap
	// resultat. És el punt segur on un torn es pot aparcar i reprendre
	// (Repren) sense haver executat res del lot.
	Lot func(hist []llm.Message)
	// Pausa es consulta després de decidir el lot i abans d'executar-ne cap
	// crida. Si torna un error, el bucle s'atura aquí: Hist és el punt segur
	// (amb les crides pendents) i l'error es torna tal qual.
	Pausa func() error
	// Checkpoint persists the pending calls before any permission is
	// consumed, and their results before another step. A write failure
	// stops the loop, including after user steering and parked approvals.
	Checkpoint func(hist []llm.Message) error
	// Hist és l'historial sencer, amb la resposta final (per continuar).
	Hist []llm.Message

	// GuiaAnunci activa la porta de l'anunci sense acció: quan el model diu
	// què farà («Now I will write the report:») i tanca el pas sense cap
	// crida, se li demana que ho faci, un sol cop per torn. Només per a
	// torns que poden fer feina (no el mode Pla ni els de només lectura).
	GuiaAnunci bool
	// EnGuia es crida quan el bucle torna a demanar el pas després d'un text
	// sense crides: qui pinta en directe ha de descartar el text ja emès.
	EnGuia func()

	// Les mateixes xarxes que el motor (motor.go), que aquest bucle no tenia:
	// anunciFet, edicions seguides que no s'apliquen, i el mateix lot de
	// crides amb les mateixes sortides pas rere pas.
	anunciFet, emptyReply bool
	staleBatches          int
	reads                 readHistory
	textRetries           int // calls written as text in a row
	edicionsFallides      int
	blockedSteps          int
	repeatedSteps         int
	encallat              bool

	// doom és el detector de crides repetides del torn. Viu a la Loop (i no a
	// corre) perquè Segueix, que reprèn dins el mateix torn, vegi com a
	// repetida una crida feta just abans del límit de la ronda.
	doom *DoomTracker

	// Tool batches with changed evidence versus repeated or blocked steps.
	ProgressSteps, StalledSteps int
}

// MotiuPassos és el Motiu d'una resposta parcial per pressupost exhaurit.
const MotiuPassos = "steps"

// MotiuEncallat és el Motiu d'una resposta parcial perquè el model repetia
// el mateix sense avançar (edicions que fallen, el mateix lot de crides).
const MotiuEncallat = "stuck repeating the same calls without progress"

// A Loop may be reused. Segueix intentionally retains the current turn's
// repetition guards, while independent runs start with a clean slate.
func (l *Loop) resetTurn() {
	l.ProgressSteps, l.StalledSteps = 0, 0
	l.resetProgress()
}

func (l *Loop) resetProgress() {
	l.doom = &DoomTracker{}
	l.encallat = false
	l.blockedSteps, l.repeatedSteps = 0, 0
	l.edicionsFallides, l.staleBatches = 0, 0
	l.reads = readHistory{}
	l.anunciFet, l.emptyReply, l.textRetries = false, false, 0
}

// A correction can legitimately request the same check that just stalled.
// Only new input resets these counters. An automatic next round does not.
func (l *Loop) beforeStep(hist []llm.Message) ([]llm.Message, error) {
	if l.BeforeStep == nil {
		return hist, nil
	}
	next := l.BeforeStep(hist)
	if len(next) > len(hist) {
		l.resetProgress()
		return next, l.saveStep(next)
	}
	return next, nil
}

func (l *Loop) saveStep(hist []llm.Message) error {
	if l.Checkpoint == nil {
		return nil
	}
	return l.Checkpoint(append([]llm.Message(nil), hist...))
}

type stepEvidenceKey struct{}

// WithStepEvidence preserves the original observations while a provider
// reviews a draft. A synthetic review message is never proof of work.
func WithStepEvidence(ctx context.Context, h []llm.Message) context.Context {
	return context.WithValue(ctx, stepEvidenceKey{}, StepEvidence(ctx, h))
}

// StepEvidence is for local checks only. The provider receives the bounded
// request while checkpoints and verification keep the actual tool outputs.
func StepEvidence(ctx context.Context, fallback []llm.Message) []llm.Message {
	if h, ok := ctx.Value(stepEvidenceKey{}).([]llm.Message); ok {
		return h
	}
	return fallback
}

func (l *Loop) requestHistory(ctx context.Context, hist []llm.Message, cuts int) (context.Context, []llm.Message) {
	view := l.podaPreventiva(hist)
	if cuts > 0 {
		view = contextRetallat(view, cuts)
	}
	// A nested loop must not inherit the caller's evidence.
	if ctx.Value(stepEvidenceKey{}) != nil || len(hist) > 0 && (len(view) != len(hist) || &hist[0] != &view[0]) {
		ctx = context.WithValue(ctx, stepEvidenceKey{}, hist)
	}
	return ctx, view
}

// Run executa el loop sencer. Només s'executen les eines autoritzades.
func (l *Loop) Run(ctx context.Context, task string) (string, []llm.Message, error) {
	l.resetTurn()
	return l.corre(ctx, []llm.Message{{Role: "user", Content: task}})
}

// RunMessages comença amb una conversa ja estructurada (system + torns
// reals + missatge nou), com fan els xats: el model distingeix qui és,
// què s'ha dit i què li demanen ara, en lloc d'un sol bloc d'usuari.
func (l *Loop) RunMessages(ctx context.Context, msgs []llm.Message) (string, []llm.Message, error) {
	l.resetTurn()
	return l.corre(ctx, append([]llm.Message(nil), msgs...))
}

// Continua reprèn una exploració anterior (l.Hist, o hist si se'n dona)
// amb pressupost nou i la conversa intacta.
func (l *Loop) Continua(ctx context.Context, hist []llm.Message) (string, []llm.Message, error) {
	if hist == nil {
		hist = l.Hist
	}
	h := append(append([]llm.Message(nil), hist...), llm.Message{Role: "user", Content: PromptContinuaExploracio})
	l.resetTurn()
	return l.corre(ctx, h)
}

// Segueix reprèn l.Hist amb pressupost nou SENSE dir res al model: és
// l'auto-continuació d'una ronda esgotada (Esgotat) dins el mateix torn.
// Continua hi afegiria «continua l'exploració i dona la resposta en el format
// demanat», que és fals aquí: no hi ha cap resposta parcial i el model sol
// estar construint, no explorant. Després d'un lot l'historial acaba amb els
// resultats d'eina, que és on toca la resposta següent de l'assistent; només
// si no és així (cas defensiu) s'hi posa una consigna neutra.
func (l *Loop) Segueix(ctx context.Context) (string, []llm.Message, error) {
	h := append([]llm.Message(nil), l.Hist...)
	if n := len(h); n == 0 || h[n-1].Role != "tool" {
		h = append(h, llm.Message{Role: "user", Content: PromptSegueixFeina})
	}
	return l.corre(ctx, h)
}

// Repren continua un torn aparcat al punt segur: hist acaba amb el missatge
// de l'assistent que demana unes crides que encara no s'han executat. Les
// decideix de nou (el permís es revalida ara, no quan es va aparcar), les
// executa i segueix el bucle amb pressupost nou. Si l'últim missatge no té
// crides pendents, és com RunMessages.
func (l *Loop) Repren(ctx context.Context, hist []llm.Message) (string, []llm.Message, error) {
	l.resetTurn()
	hist = append([]llm.Message(nil), hist...)
	if n := len(hist); n > 0 && hist[n-1].Role == "assistant" && len(hist[n-1].ToolCalls) > 0 {
		l.Parcial, l.Motiu, l.Esgotat, l.Hist = false, "", false, nil
		var err error
		hist, err = l.lot(ctx, hist, hist[n-1].ToolCalls, l.doom)
		if err != nil {
			l.Hist = hist
			return "", hist, err
		}
	}
	return l.corre(ctx, hist)
}

// podaPreventiva emmascara sortides d'eina velles quan l'historial s'acosta
// a la finestra (NeedsCompact), abans d'enviar el pas. La tasca, el system i
// les sortides més recents no es toquen (PruneToolOutputsUntil).
func (l *Loop) podaPreventiva(hist []llm.Message) []llm.Message {
	if l.Finestra <= 0 {
		return hist
	}
	fits := func(h []llm.Message) bool { return !NeedsCompact(llm.EstimateTokens(h), l.Finestra) }
	if fits(hist) {
		return hist
	}
	podat, _ := PruneToolOutputsUntil(hist, fits)
	return podat
}

func (l *Loop) corre(ctx context.Context, hist []llm.Message) (string, []llm.Message, error) {
	max := l.MaxSteps
	if max <= 0 {
		max = 10
	}
	l.Parcial, l.Motiu, l.Esgotat, l.Hist = false, "", false, nil
	if l.doom == nil {
		l.doom = &DoomTracker{}
	}
	retallades, warnedStep := 0, -1
	var reint reintentsPas
	for i := 0; i < max; i++ {
		if errors.Is(ctx.Err(), context.Canceled) {
			l.Hist = hist
			return "", hist, ctx.Err()
		}
		if l.SenseTancarPassos && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			l.Esgotat, l.Hist = true, hist
			return "", hist, nil
		}
		var saveErr error
		if hist, saveErr = l.beforeStep(hist); saveErr != nil {
			l.Hist = hist
			return "", hist, saveErr
		}
		// Amb SenseTancarPassos el pressupost d'aquesta ronda no és el final:
		// el cridador continua sol. L'avís «Wrap up» feia que el model tanqués
		// al pas 11 de 12 amb «m'he quedat sense passos, vols que continuï?» i
		// l'auto-continuació no arribava mai a disparar-se.
		if !l.SenseTancarPassos && warnedStep != i {
			warnedStep = i
			hist = AmbAvisPassos(hist, i+1, max)
		}
		// Les captures velles surten de l'historial: en una web amb el
		// navegador el prompt arribava a 4 MB, amb passos de més d'un minut
		// (images_seen.go).
		hist = DropSeenToolImages(hist)
		stepCtx, request := l.requestHistory(ctx, hist, retallades)
		capture := &llm.ReasoningCapture{}
		content, calls, err := l.Step(llm.WithReasoningCapture(stepCtx, capture), request)
		if errors.Is(ctx.Err(), context.Canceled) {
			l.Hist = hist
			return "", hist, ctx.Err()
		}
		if l.SenseTancarPassos && (errors.Is(err, ErrStepBudget) || err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
			l.Esgotat, l.Hist = true, hist
			return "", hist, nil
		}
		if errors.Is(err, ErrStepInterrupted) && l.BeforeStep != nil && ctx.Err() == nil {
			// A correction can race a completed response. Never act on its
			// superseded tool calls, even if the provider ignored cancel.
			next, saveErr := l.beforeStep(hist)
			if saveErr != nil {
				l.Hist = next
				return "", next, saveErr
			}
			if len(next) > len(hist) {
				hist = next
				reint = reintentsPas{}
				i--
				continue
			}
		}
		if err == nil {
			reint = reintentsPas{}
		}
		if err != nil {
			// La conversa no hi cap: s'escurça i es reintenta el mateix pas
			// (no és un error passatger: la mateixa petició fallaria igual).
			if retallades < maxRetallades && ctx.Err() == nil && EsErrorContext(err.Error()) {
				retallades++
				i--
				continue
			}
			// Fallada passatgera (stream tallat, crida tallada, caiguda del
			// proveïdor): es reintenta el mateix pas (loop_errors.go).
			if h, ok := l.reintentaPas(ctx, hist, content, err, i, &reint); ok {
				hist = h
				i--
				continue
			}
			// Cancel·lat per l'usuari, o sense res fet encara: no hi ha
			// feina a salvar i l'error és la resposta honesta.
			if errors.Is(ctx.Err(), context.Canceled) || i == 0 {
				l.Hist = hist
				return "", hist, err
			}
			return l.tanca(ctx, hist, retallades, err.Error())
		}
		msg := llm.Message{Role: "assistant", Content: content, ToolCalls: calls}
		if len(calls) == 0 {
			guide, stop := l.checkAnswer(content)
			if guide != "" || stop {
				if l.EnGuia != nil {
					l.EnGuia()
				}
				if stop {
					return l.tanca(ctx, hist, retallades, MotiuEncallat)
				}
				// Empty assistant messages are invalid with some providers.
				if strings.TrimSpace(content) != "" {
					capture.Attach(&msg)
					hist = append(hist, msg)
				}
				hist = append(hist, llm.Message{Role: "user", Content: guide})
				continue
			}
			l.Hist = append(hist, msg)
			return content, l.Hist, nil
		}
		capture.Attach(&msg)
		hist = append(hist, msg)
		l.textRetries = 0
		var perr error
		if hist, perr = l.lot(ctx, hist, calls, l.doom); perr != nil {
			l.Hist = hist
			return "", hist, perr
		}
		if l.encallat {
			l.encallat = false
			return l.tanca(ctx, hist, retallades, MotiuEncallat)
		}
	}
	if l.SenseTancarPassos {
		// Pressupost gastat amb feina a mitges: es torna el control sense
		// síntesi perquè el cridador pugui continuar (auto-continuació).
		l.Esgotat, l.Hist = true, hist
		return "", hist, nil
	}
	return l.tanca(ctx, hist, retallades, MotiuPassos)
}

func (l *Loop) superseded() bool {
	return l.Superseded != nil && l.Superseded()
}

// lot decideix i executa les crides d'un pas. Si Pausa demana aturar-se
// després de decidir, torna l'historial sense cap resultat (punt segur).
func (l *Loop) lot(ctx context.Context, hist []llm.Message, calls []llm.ToolCall, doom *DoomTracker) ([]llm.Message, error) {
	if err := l.saveStep(hist); err != nil {
		return hist, err
	}
	if l.Lot != nil {
		l.Lot(append([]llm.Message(nil), hist...))
	}
	// Primer es decideix (permís i repetició, en ordre); després les
	// lectures s'executen en paral·lel i la resta en seqüència.
	type resultat struct {
		out  string
		imgs []string
	}
	fixos := make([]string, len(calls))
	permitted, repeated := 0, 0
	for i, c := range calls {
		if ctx.Err() != nil || l.superseded() {
			break
		}
		// Match the main engine. Never solicit a permission for a call
		// that is already beyond this step's execution budget.
		if permitted >= MaxCridesPerPas {
			fixos[i] = deferredToolCall()
			continue
		}
		if !validToolArgs(c.Function.Arguments) {
			fixos[i] = GuiaArgumentsTrencats(c.Function.Name)
			continue
		}
		// El doom es comprova abans del permís: repetir una crida
		// denegada també és encallar-se.
		if doom.Note(DoomSig(c.Function.Name, c.Function.Arguments)) {
			// Don't ask anyone to approve a call we already know won't run.
			repeated++
			fixos[i] = DoomGuide
			continue
		}
		dec, reason := "", ""
		if l.Decide != nil {
			dec, reason = l.Decide(c.Function.Name, c.Function.Arguments)
		}
		if l.superseded() {
			break
		}
		if dec == "allow" {
			permitted++
			continue
		}
		if dec != "deny" || reason == "" {
			reason = "No explicit permission to run this action. Do not retry it without authorization."
		}
		fixos[i] = "TOOL BLOCKED: " + reason
		if strings.HasPrefix(reason, motiuEinaDesconeguda) {
			fixos[i] = GuiaEinaDesconeguda(c.Function.Name)
		}
	}
	// Punt segur: tot decidit, res executat. Un torn aparcat en espera
	// d'una decisió s'atura aquí i Repren el continuarà amb el mateix lot.
	if ctx.Err() == nil && l.Pausa != nil {
		if err := l.Pausa(); err != nil {
			return hist, err
		}
	}
	res := RunReadBatch(calls, func(i int) bool { return fixos[i] != "" }, func(r resultat, _ llm.ToolCall) resultat { return r }, func(_ int, c llm.ToolCall) (res resultat) {
		// Un pànic dins una eina (també en paral·lel) es torna com a error d'eina:
		// no tomba el procés ni el torn.
		defer func() {
			if p := recover(); p != nil {
				res = resultat{out: fmt.Sprintf("ERROR: l'eina %s ha fallat de manera inesperada: %v", c.Function.Name, p)}
			}
		}()
		// Una eina anterior pot haver rebut l'aturada. Mantén un resultat
		// per id perquè l'historial continuï sent vàlid en reprendre'l.
		if err := ctx.Err(); err != nil {
			return resultat{out: "NOT EXECUTED: " + err.Error()}
		}
		if l.superseded() {
			return resultat{out: "NOT EXECUTED: the user's new instruction superseded this call."}
		}
		r, ri, rerr := l.RunTool(ctx, c.Function.Name, c.Function.Arguments)
		if rerr != nil {
			if l.SenseTancarPassos && ctx.Err() != nil && !IsReadOnlyTool(c.Function.Name) {
				return resultat{out: InterruptedToolResult}
			}
			// A browser batch can fail after several real interactions. Keep
			// its marked page state so the model need not repeat them.
			if c.Function.Name == "browser" && strings.HasPrefix(r, capExtern+"\n") {
				return resultat{out: "ERROR: " + rerr.Error() + "\n" + r, imgs: ri}
			}
			return resultat{out: "ERROR: " + rerr.Error()}
		}
		// A successful silent test has a result. Do not infer this from an
		// empty transcript, where a missing or interrupted tool looks identical.
		if c.Function.Name == "bash" && ctx.Err() == nil && strings.TrimSpace(r) == "" && esComprovacioCrida(c) {
			r = "(sense sortida)"
		}
		return resultat{out: r, imgs: ri}
	})
	for i, c := range calls {
		out, outImgs := res[i].out, res[i].imgs
		if fixos[i] != "" {
			out, outImgs = fixos[i], nil
		}
		hist = append(hist, llm.Message{
			Role: "tool", Content: out, Images: outImgs,
			ToolCallID: c.ID, Name: c.Function.Name,
		})
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		// Earlier calls in a cancelled batch may already have completed.
		return hist, errors.Join(ctx.Err(), l.saveStep(hist))
	}
	if l.superseded() {
		// Preserve completed evidence and one result for every proposed
		// call. The user's interruption is not a repeated failure.
		return hist, l.saveStep(hist)
	}
	// A provider can keep issuing one blocked call per step. No tool
	// executes, so the multi-call and failed-edit guards never see it.
	// Let it try another approach, but don't spend every remaining round.
	if permitted > 0 {
		l.blockedSteps, l.repeatedSteps = 0, 0
	} else if len(calls) > 0 {
		l.blockedSteps++
		if repeated == len(calls) {
			l.repeatedSteps++
		} else {
			l.repeatedSteps = 0
		}
		l.encallat = l.blockedSteps >= maxBlocStalls || l.repeatedSteps >= 2
	}
	hist = l.vigila(hist, calls, doom)
	return hist, l.saveStep(hist)
}

// vigila mira el lot que s'acaba d'executar (els seus resultats són els
// últims len(calls) missatges) i, si el model s'està encallant, hi afegeix
// la guia com a missatge d'usuari, després de tots els resultats. Tres
// guies ignorades deixen l.encallat a cert i corre tanca amb una síntesi.
func (l *Loop) vigila(hist []llm.Message, calls []llm.ToolCall, doom *DoomTracker) []llm.Message {
	res := hist[len(hist)-len(calls):]
	var guies []string
	for i, c := range calls {
		switch c.Function.Name {
		case "write", "edit", "patch":
			if strings.HasPrefix(res[i].Content, "ERROR:") {
				l.edicionsFallides++
				if l.edicionsFallides%3 == 0 {
					guies = append(guies, GuiaEdicioFallida)
					l.encallat = l.encallat || l.edicionsFallides >= 9
				}
			} else if !strings.HasPrefix(res[i].Content, "TOOL BLOCKED") {
				l.edicionsFallides = 0
			}
		}
	}
	guide, stuck := doom.sequence.messages(calls, hist)
	if l.staleBatch(calls, res) {
		l.staleBatches++
		if l.staleBatches == 3 && len(guies) == 0 && guide == "" {
			guies = append(guies, guideFailedBatches)
		}
		l.encallat = l.encallat || l.staleBatches >= 9
	} else {
		l.staleBatches = 0
	}
	if l.blockedSteps > 0 || l.staleBatches > 0 || doom.sequence.repeating {
		l.StalledSteps++
	} else {
		l.ProgressSteps++
	}
	if guide != "" {
		guies = append(guies, guide)
	}
	l.encallat = l.encallat || stuck
	for _, g := range guies {
		hist = append(hist, llm.Message{Role: "user", Content: g})
	}
	return hist
}

// tanca fa la crida final sense eines i torna la resposta parcial. Si la
// crida falla o surt buida, el resum mecànic (ResumDeFeina): mai un error
// per haver treballat.
func (l *Loop) tanca(ctx context.Context, hist []llm.Message, cuts int, motiu string) (string, []llm.Message, error) {
	if errors.Is(ctx.Err(), context.Canceled) {
		l.Hist = hist
		return "", hist, ctx.Err()
	}
	// If the deadline fired while backing off, a detached summary would
	// discard the continuation and cost an extra request. A stalled turn
	// stays stalled, even if its final opportunity to report has elapsed.
	if l.SenseTancarPassos && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		l.Hist = hist
		if motiu == MotiuEncallat {
			l.Parcial, l.Motiu = true, motiu
			return ResumDeFeina(hist, motiu, l.Lang), hist, nil
		}
		l.Esgotat = true
		return "", hist, nil
	}
	l.Parcial, l.Motiu = true, motiu
	prompt := l.FinalPrompt
	if prompt == "" {
		prompt = PromptFinalExploracio(l.Lang)
	}
	fh := append(append([]llm.Message(nil), hist...), llm.Message{Role: "user", Content: synthesisEvidence(hist) + prompt})
	// Si el que ha vençut és el temps del torn, la síntesi té el seu.
	fctx := ctx
	if ctx.Err() != nil {
		var cancel context.CancelFunc
		fctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), TimeoutDecisio)
		defer cancel()
	}
	fctx, fh = l.requestHistory(fctx, fh, cuts)
	var final string
	var ferr error
	if l.Finalize != nil {
		final, ferr = l.Finalize(fctx, fh)
	} else {
		// Les crides que torni el pas es descarten: no s'executen.
		final, _, ferr = l.Step(fctx, fh)
	}
	final = NetejaFinal(final)
	if ferr != nil || final == "" || (l.GuiaAnunci && SemblaAnunci(final)) {
		m := motiu
		if ferr != nil {
			m += "; " + ferr.Error()
		}
		final = ResumDeFeina(hist, m, l.Lang)
	}
	hist = append(hist, llm.Message{Role: "assistant", Content: final})
	l.Hist = hist
	return final, hist, nil
}
