package agent

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// primeraLiniaNoBuida és la primera línia amb text (per a la traça).
func primeraLiniaNoBuida(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// TraceCall és una crida d'eina del run, per diagnosticar-lo després.
type TraceCall struct {
	Step    int    `json:"step"`
	Tool    string `json:"tool"`
	Args    string `json:"args"`
	Failed  bool   `json:"failed,omitempty"`
	Summary string `json:"summary,omitempty"`
	// Round és la ronda de --verify (1, 2…); 0 sense --verify.
	Round int `json:"round,omitempty"`
	// Ms és el que ha trigat l'execució (0 si no s'ha executat).
	Ms int64 `json:"ms,omitempty"`
	// id aparella la crida amb el seu resultat (tool_call id). Per nom
	// d'eina, una crida denegada es quedava el resultat de la següent.
	id string
}

// RunResult és el resum d'una execució no interactiva.
type RunResult struct {
	Answer string   `json:"answer"`
	Steps  int      `json:"steps"`
	Tools  []string `json:"tools_used"`
	// Convo és la conversa sencera en acabar (sense el system), per desar
	// la sessió i continuar-la. No va al JSON: hi va el nom de la sessió.
	Convo []llm.Message `json:"-"`
	// Trace és cada crida amb els seus arguments i com ha anat, retallat.
	// Només amb els noms (tools_used) una tirada de 18 passos al banc A/B
	// no deia res de per què havia trigat quatre vegades més que opencode.
	Trace []TraceCall `json:"trace,omitempty"`
	// Tokens de pujada i baixada de tot el run i cost si el model té preu al
	// config. TokensSource diu d'on surten: "api" = suma de l'usage que ha
	// declarat el proveïdor a cada crida (inclou que cada pas torna a enviar
	// tot el prompt); "mixed" = algunes crides no l'han declarat i la suma és
	// un mínim; "estimate" = cap crida l'ha declarat i és l'heurístic sobre
	// l'historial final (pot quedar-se curt en un o dos ordres de magnitud).
	UpTokens     int      `json:"up_tokens"`
	DownTokens   int      `json:"down_tokens"`
	TokensSource string   `json:"tokens_source"`
	CachedTokens int      `json:"cached_tokens,omitempty"`
	LLMCalls     int      `json:"llm_calls,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	// Mètriques del banc (P1 de docs/research/harness-techniques.md):
	// sense elles cap canvi al prompt, a l'edició o a la compactació es
	// pot validar. EditCalls/EditFailed: edit i patch executats i quants
	// han tornat error. ToolCallInvalid: crides que el model ha fet
	// malament (eina inexistent, arguments que no són JSON, crida escrita
	// al text). DoomHits: cops que ha saltat el detector de repeticions.
	// Compactions: cops que MakeRoom ha tocat l'historial.
	EditCalls       int `json:"edit_calls,omitempty"`
	EditFailed      int `json:"edit_failed,omitempty"`
	ToolCallInvalid int `json:"tool_call_invalid,omitempty"`
	// ToolCallRecovered: crides que el model ha escrit al text (o en DSML)
	// i que llm.RecoverCalls ha convertit en crides de debò.
	ToolCallRecovered int `json:"tool_call_recovered,omitempty"`
	DoomHits          int `json:"doom_hits,omitempty"`
	Compactions       int `json:"compactions,omitempty"`
	// FallbackModel diu quin model ha respost si el primari ha caigut
	// (buit = primari). Transparència: la resposta no és del model triat.
	FallbackModel string `json:"fallback_model,omitempty"`
	// RoutedFrom/To/Why: el router ha canviat el rol (buit = sense canvi).
	RoutedFrom string `json:"routed_from,omitempty"`
	RoutedTo   string `json:"routed_to,omitempty"`
	RouteWhy   string `json:"route_why,omitempty"`
	// Verified diu si una comanda de verificació externa (--verify) ha
	// passat. Fals = sense verificar o verificació fallida; VerifSortida
	// en porta la sortida retallada.
	// És un punter perquè surti sempre (true o false) quan hi ha --verify
	// i mai sense: un CI ha de poder distingir «fallada» de «no demanada».
	Verified     *bool  `json:"verified,omitempty"`
	VerifSortida string `json:"verif_sortida,omitempty"`
	// VerifyRounds és quantes rondes de --verify s'han fet.
	VerifyRounds int `json:"verify_rounds,omitempty"`
	// Exhausted: el torn s'ha tancat perquè s'ha arribat al límit de passos
	// (o el motor ha forçat la síntesi: encallat, ratxa vermella, topall).
	// La resposta és un resum del que s'ha fet, no necessàriament feina
	// acabada (com l'event steps_exhausted de la web).
	Exhausted bool `json:"exhausted"`
	// Interrupted és l'error que ha tallat el torn quan ja hi havia feina
	// feta: Answer és la síntesi parcial del que s'ha fet, no un buit.
	Interrupted string `json:"interrupted,omitempty"`
	// Explorer: la pregunta ha començat amb l'explorador (explore.go).
	// Els seus tokens ja són a UpTokens/DownTokens/LLMCalls; Timings.Explore
	// n'és el temps. ExplorerReport és l'informe que ha rebut el
	// coordinador (per comprovar-ne les cites); ExplorerError, per què no
	// n'ha tornat cap.
	Explorer       bool   `json:"explorer,omitempty"`
	ExplorerReport string `json:"explorer_report,omitempty"`
	ExplorerError  string `json:"explorer_error,omitempty"`
	// Timings desglossa el temps de paret del run per fases (vegeu
	// docs/research/speed.md): sense això no se sabia si un torn lent
	// era el model, les eines o el que el motor fa entre passos.
	Timings RunTimings `json:"timings"`
}

// RunTimings és el temps de paret d'un run per fases, en mil·lisegons.
// Total ≈ Setup + Model + Tools + Engine + Compact + Extend + Synth +
// Checkpoint (la resta és el bucle mateix, gairebé res).
type RunTimings struct {
	Total int64 `json:"total_ms"`
	// Setup: sondeig de la finestra del model, mapa del projecte i, en una
	// pregunta, l'explorador, abans del primer pas. Probe, Map i Explore
	// en són les parts.
	Setup int64 `json:"setup_ms"`
	Probe int64 `json:"probe_ms"`
	Map   int64 `json:"map_ms"`
	// Explore: l'explorador d'una pregunta (inspect), abans del primer pas.
	Explore int64 `json:"explore_ms,omitempty"`
	// Model: les crides dels passos (prefill + generació + xarxa).
	// ModelMax és la més lenta.
	Model      int64 `json:"model_ms"`
	ModelCalls int   `json:"model_calls"`
	ModelMax   int64 `json:"model_max_ms"`
	// Tools: execució de les eines (lots en paral·lel compten una vegada).
	Tools int64 `json:"tools_ms"`
	// Engine: el motor decidint el pas següent, inclosos els ganxos que hi
	// corren a dins (revisor, crític del pla, aposta lateral).
	Engine     int64 `json:"engine_ms"`
	Compact    int64 `json:"compact_ms,omitempty"`
	Extend     int64 `json:"extend_ms,omitempty"`
	Synth      int64 `json:"synth_ms,omitempty"`
	Checkpoint int64 `json:"checkpoint_ms,omitempty"`
	// RetryWait és l'espera dels reintents del client (ja inclosa a la
	// fase que el va patir).
	RetryWait int64 `json:"retry_wait_ms,omitempty"`
}

// ms és el temps des de t0 en mil·lisegons.
func ms(t0 time.Time) int64 { return time.Since(t0).Milliseconds() }

// RunOpts són les opcions d'una execució no interactiva.
type RunOpts struct {
	Task     string
	Mode     string
	MaxSteps int
	// HardStepLimit fa de MaxSteps un topall dur: en arribar-hi no es
	// demana cap ampliació, es fa la síntesi. El CLI l'activa quan l'usuari
	// passa --max-steps; amb el límit del config es conserven les
	// ampliacions de sempre.
	HardStepLimit bool
	Persistent    bool // restricted project work, with explicit confirmation and fresh observations
	verifyOnly    bool
	pinnedCheck   string // mirror the permitted command in the worker's shell schema
	AutoApprove   bool
	// Dir és el workspace de les eines, del mapa i de la política (les
	// escriptures dins del projecte passen soles en mode code). Buit = el
	// directori del procés.
	Dir     string
	OnStep  func(step int, tools []string)
	onRetry func(attempt, total int, wait time.Duration)
	// Steer, si no és nil, es crida a cada volta del bucle abans del pas
	// següent: els missatges que torni entren a l'historial com una guia
	// d'interjecció de l'usuari (Torn.Interjeccio). És com el client escriu
	// mentre un torn d'equip treballa (winds_steer.go al servidor web).
	Steer func() []string
	// Role fixa el rol del config (sense router). Buit = code/chat pel mode.
	Role string
	// Tools limita les eines natives que veu i pot fer servir el model
	// (nil = totes les no interactives). Les altres queden denegades.
	Tools []string
	// System s'afegeix al system prompt (instruccions del rol d'equip o
	// del subagent definit per l'usuari).
	System string
	// Approve decideix les accions que demanen permís (nil = denegades,
	// com sempre sense terminal). La web hi penja el seu approve_request.
	Approve func(ctx context.Context, call llm.ToolCall, reason string) bool
	// DenyReason, si hi és, diu per què Approve ha dit que no. Una colla no
	// pregunta a la persona (decideix un revisor automàtic o el repartiment
	// de fitxers), i el membre llegia «TOOL DENIED by the user»: ho explicava
	// com una negativa de la persona i el motiu de debò no sortia enlloc.
	DenyReason func(call llm.ToolCall) string
	// ToolExecutor overrides the normal dispatcher for a single run. It is
	// used by crew workspaces to put the actual execution behind a per-run
	// boundary; approvals alone do not constrain execution.
	ToolExecutor func(ctx context.Context, name, argsJSON string) (string, []string, error)
	// AutoReview activa el revisor automàtic (mode auto-review) encara que
	// el config no digui permissions.mode: auto-review.
	AutoReview bool
	// OnEvent rep els events del motor (crides, resultats, avisos).
	OnEvent func(Event)
	// Prior és la conversa d'una tirada anterior (sense el system) que
	// aquesta continua: `gregal -c -p` i `--resume`. Buida = conversa nova.
	Prior []llm.Message
}

// approvalNote substitueix headlessNote quan hi ha qui aprova: ningú
// respon preguntes, però les accions amb permís arriben a l'usuari.
const approvalNote = "\n\nNobody can answer questions during this run, but actions that need permission are sent to the user for approval. If one is denied, do not retry it: report it. Do only what the task asks and work only inside the working directory."

// restrictPolicy treu les eines natives que no són a la llista. Un seient
// amb una llista tancada d'eines (una colla amb sandbox, un subagent) no
// pot oferir-les: el model no les veu i el loop no les executa. El que NO
// fa és marcar-les «deny» al mapa: bashPermissionOverride comparteix la
// decisió entre bash i bash_background, i el «deny» injectat d'una eina
// que el seient simplement no ofereix enverinava també l'altra (un seient
// amb bash però sense bash_background quedava sense shell de veritat).
func restrictPolicy(pol *Policy, allowed []string) *Policy {
	if len(allowed) == 0 {
		return pol
	}
	cp := *pol
	cp.Rules = make(config.PermRules, len(pol.Rules))
	for k, v := range pol.Rules {
		cp.Rules[k] = v
	}
	cp.Tools = make(map[string]string, len(pol.Tools))
	for k, v := range pol.Tools {
		cp.Tools[k] = v
	}
	keep := map[string]bool{}
	for _, t := range allowed {
		keep[t] = true
	}
	for _, n := range tools.Noms() {
		if !keep[n] {
			delete(cp.Tools, n)
			delete(cp.Rules, n)
		}
	}
	return &cp
}

// headlessNote diu al model que no hi ha ningú per respondre: sense això
// cridava question i, amb la resposta «continua amb el teu criteri», feia
// canvis que ningú no havia demanat.
const headlessNote = "\n\nNon-interactive run: nobody can answer questions or approve actions during this run. Do only what the task asks. If a decision you cannot deduce from the project would change the scope of the work, stop and state the open question in your final answer instead of making changes that were not requested. Work only inside the working directory."

// NoUIQuestionReply és el resultat de l'eina question quan no hi ha UI
// (el mateix text que fan servir Telegram i el bucle de subagents).
const NoUIQuestionReply = PreguntaSenseUI

// einesInteractives no tenen sentit sense ningú davant: question no la
// respon ningú, i preview i office_open obren finestres que ningú no mira.
// browser sí que hi és, però només per a pàgines locals (NavegadorLocal):
// sense poder clicar ni teclejar, l'agent donava per provat un joc que es
// clavava al primer cop.
var einesInteractives = map[string]bool{"question": true, "preview": true, "dashboard_save": true, "office_open": true,
	// Les executa el servidor web (apps, webs publicades, vents): sense ell no hi són.
	"app": true, "publish": true, "wind": true, "tunnel": true, "calendar": true, "mail": true, "notes": true, "connector": true}

// SpecsNoInteractiu és SpecsAll sense les eines que necessiten una persona.
func SpecsNoInteractiu() []llm.ToolSpec {
	all := SpecsAll()
	out := make([]llm.ToolSpec, 0, len(all))
	for _, s := range all {
		if !einesInteractives[s.Name] {
			out = append(out, s)
		}
	}
	return out
}

// ErrorAmbSortida és el resultat d'una eina que ha fallat. Si l'eina havia
// produït sortida que l'error no inclou (el timeout de bash torna el que la
// comanda havia escrit abans del tall), també hi va: sovint ja diu prou.
func ErrorAmbSortida(err error, out string) string {
	msg := "ERROR: " + err.Error()
	o := strings.TrimSpace(out)
	if o == "" || strings.Contains(err.Error(), o) {
		return msg
	}
	return msg + "\n--- output before the error ---\n" + out
}

// RunNonInteractive executa una tasca sense TUI: loop model→eines fins a
// resposta final o límit. Ask es denega sense UI, tret que ho permeti el
// config; autoApprove no salta aprovacions en mode autònom.
func RunNonInteractive(ctx context.Context, client *llm.Client, cfg *config.Config, task, mode string, maxSteps int, autoApprove bool) (RunResult, error) {
	return RunNonInteractiveIn(ctx, client, cfg, task, mode, maxSteps, autoApprove, "")
}

// RunNonInteractiveIn és la variant que fixa el workspace de totes les
// eines. Els executors que treballen sobre una conversa represa han de passar
// aquesta carpeta per no dependre del directori del procés.
func RunNonInteractiveIn(ctx context.Context, client *llm.Client, cfg *config.Config, task, mode string, maxSteps int, autoApprove bool, dir string) (RunResult, error) {
	return RunNonInteractiveExIn(ctx, client, cfg, task, mode, maxSteps, autoApprove, dir, nil)
}

// RunNonInteractiveEx és el mateix amb heartbeat: onStep rep cada pas amb
// els noms de les eines demanades (buit si el model respon directe).
// Serveix el CLI (stderr) i qualsevol executor sense streaming.
func RunNonInteractiveEx(ctx context.Context, client *llm.Client, cfg *config.Config, task, mode string, maxSteps int, autoApprove bool, onStep func(step int, tools []string)) (RunResult, error) {
	return RunNonInteractiveExIn(ctx, client, cfg, task, mode, maxSteps, autoApprove, "", onStep)
}

// RunNonInteractiveExIn és RunNonInteractiveEx amb workspace explícit.
func RunNonInteractiveExIn(ctx context.Context, client *llm.Client, cfg *config.Config, task, mode string, maxSteps int, autoApprove bool, dir string, onStep func(step int, tools []string)) (RunResult, error) {
	return RunNonInteractiveOpts(ctx, client, cfg, RunOpts{
		Task: task, Mode: mode, MaxSteps: maxSteps, AutoApprove: autoApprove, Dir: dir, OnStep: onStep,
	})
}

// RunNonInteractiveOpts és l'execució no interactiva amb totes les opcions.
func RunNonInteractiveOpts(ctx context.Context, client *llm.Client, cfg *config.Config, o RunOpts) (RunResult, error) {
	if o.ToolExecutor != nil {
		ctx = WithCrewIsolation(ctx)
	}
	task, mode, maxSteps, autoApprove, dir, onStep := o.Task, o.Mode, o.MaxSteps, o.AutoApprove, o.Dir, o.OnStep
	if strings.TrimSpace(dir) == "" {
		// Sense workspace explícit, el del procés: la política l'ha de
		// conèixer, o cap escriptura dins del projecte no passava sola.
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		}
	}
	res := RunResult{Tools: []string{}}
	if !ValidMode(mode) {
		mode = "code"
	}
	if maxSteps < 1 || maxSteps > 200 {
		return res, fmt.Errorf("max_steps %d fora de rang (1-200)", maxSteps)
	}
	roleName := "code"
	if mode == "chat" {
		roleName = "chat"
	}
	if o.Role != "" {
		roleName = o.Role
	} else if routed, why := cfg.Route(task, false, roleName); routed != roleName {
		res.RoutedFrom, res.RoutedTo, res.RouteWhy = roleName, routed, why
		roleName = routed
	}
	r, ok := cfg.Roles[roleName]
	if !ok {
		return res, fmt.Errorf("el config no té rol %s", roleName)
	}
	pp, ok := cfg.Providers[r.Provider]
	if !ok {
		return res, fmt.Errorf("provider desconegut: %s", r.Provider)
	}
	// think: no al rol = el model no raona. El valor viatja al context i tots
	// els mètodes de xat el respecten; les crides de subagents hereden.
	ctx = llm.WithThink(ctx, r.Think)
	ctx = WithTurnMode(ctx, mode)
	// Comptador del consum real: totes les crides que surten d'aquest
	// context (passos, compactació, ampliació, síntesi, revisió) hi sumen.
	meter := &llm.UsageMeter{}
	ctx = llm.WithUsage(ctx, meter)
	tRun := time.Now()
	tm := &res.Timings
	pol := PolicyFromConfig(cfg, dir)
	pol = restrictPolicy(pol, o.Tools)
	if o.Persistent {
		pol.confirmChanges = true
		autoApprove = false
	}
	var hist []llm.Message
	var observedUp, observedDown int
	chargeLimit := 0.0
	if o.Persistent {
		chargeLimit = cfg.AutonomousConfig().MaxCostUSD
	}
	// Count repeated prompt prefixes on every step when the server omits
	// usage. Never add estimates to calls already accounted for by the API.
	costReached := func() bool {
		if chargeLimit <= 0 {
			return false
		}
		u, _, _ := meter.Total()
		up, down := u.PromptTokens+observedUp, u.CompletionTokens+observedDown
		cost := persistentPrice(r, pp, up, u.PromptTokensDetails.CachedTokens, down)
		return cost == nil || *cost >= chargeLimit
	}

	// finish tanca el resultat: tokens + cost si hi ha preu. Mana l'usage
	// del proveïdor; l'estimació només queda per quan no n'ha declarat cap.
	finish := func() {
		tm.Total = ms(tRun)
		res.Convo = senseSystem(hist)
		u, calls, withUsage := meter.Total()
		res.LLMCalls = calls
		if withUsage > 0 {
			res.UpTokens, res.DownTokens = u.PromptTokens, u.CompletionTokens
			res.CachedTokens = u.PromptTokensDetails.CachedTokens
			res.TokensSource = "api"
			if withUsage < calls {
				res.TokensSource = "mixed"
			}
		} else {
			res.TokensSource = "estimate"
			for _, m := range hist {
				n := llm.EstimateTokens([]llm.Message{{Role: m.Role, Content: m.Content, ToolCalls: m.ToolCalls}})
				if m.Role == "assistant" {
					res.DownTokens += n
				} else {
					res.UpTokens += n
				}
			}
		}
		if o.Persistent {
			if withUsage > 0 {
				res.UpTokens += observedUp
				res.DownTokens += observedDown
			} else {
				res.UpTokens = max(res.UpTokens, observedUp)
				res.DownTokens = max(res.DownTokens, observedDown)
			}
		}
		if usd, ok := CostUSD(r.Provider, r.Model, res.UpTokens, res.CachedTokens, res.DownTokens); ok {
			res.CostUSD = &usd
		}
	}

	var sys string
	if o.Persistent {
		sys = persistentProjectSystem(cfg, mode, o.pinnedCheck, o.System, o.verifyOnly)
	} else {
		sys = cfg.SystemPrompt()
		note := headlessNote
		if o.Approve != nil {
			note = approvalNote
		}
		sys = AmbContext(AmbOwnership(PromptForModel(sys+note, mode, cfg.CompactCode()), cfg, mode), o.System)
	}
	hist = append(append([]llm.Message{{Role: "system", Content: sys}}, o.Prior...), llm.Message{Role: "user", Content: task})
	// Cortesia pura ("hola"): resposta directa, zero passos, zero cost.
	if reply, ok := SmallTalkFor(task, cfg.Lang(), false, !cfg.SalutacioLocal()); ok {
		hist = append(hist, llm.Message{Role: "assistant", Content: reply})
		res.Answer = reply
		res.Steps = 0
		finish()
		return res, nil
	}
	// Reintents del client visibles com a pas «reintent: …».
	ctx = llm.WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) {
		tm.RetryWait += wait.Milliseconds()
		if o.onRetry != nil {
			o.onRetry(attempt, total, wait)
		} else if onStep != nil {
			onStep(0, []string{"reintent: " + llm.RetryNote(attempt, total, wait, err)})
		}
	})
	// Finestra del model: la que declara el proveïdor si el rol no en fixa.
	t0 := time.Now()
	dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
	DetectRoleWindows(dctx, cfg, r)
	dcancel()
	tm.Probe = ms(t0)
	t0 = time.Now()
	tascaMapa := task
	if !o.Persistent {
		tascaMapa = TascaAmbMapa(mode, dir, task, o.Prior)
	}
	tm.Map = ms(t0)
	histInici := []llm.Message{{Role: "user", Content: tascaMapa}}
	respondreAl := 0
	// L'explorador (explore.go): en una pregunta sobre un projecte gran, un
	// fill de només lectura busca la resposta abans del primer pas i el
	// coordinador respon a partir del seu informe. Si falla, el torn
	// continua com sempre.
	if !o.Persistent && ExploreWanted(cfg, mode, task, dir) {
		t0 = time.Now()
		if onStep != nil {
			onStep(0, []string{ExploreAgentName})
		}
		sr := RunScouts(ctx, ScoutOptions{Cfg: cfg, Task: task, Workspace: dir, Mode: mode,
			Mapa: strings.TrimSpace(strings.TrimPrefix(tascaMapa, task))})
		tm.Explore = ms(t0)
		res.Explorer, res.ExplorerReport = true, sr.Brief
		if sr.Err != nil && sr.Brief == "" {
			res.ExplorerError = sr.Err.Error()
		}
		histInici = InjectBriefFor(histInici, sr.Brief, mode)
		if sr.Brief != "" {
			respondreAl = ExploreRespondreAl
		}
	}

	specs := GateSpecs(ctx, "", FilterSpecs(SpecsNoInteractiu(), mode, cfg.CompactCode(), OfficeAlHist([]llm.Message{{Role: "user", Content: task}})))
	if len(o.Tools) > 0 {
		keep := map[string]bool{}
		for _, t := range o.Tools {
			keep[t] = true
		}
		specs = filterSpecs(specs, func(name string) bool { return keep[name] })
	}
	if o.ToolExecutor != nil {
		specs = filterSpecs(specs, func(name string) bool { return name != "browser" })
	}
	navegador := "run-" + rand.Text()
	defer tools.CloseBrowserFor(navegador)
	if o.Persistent {
		specs = pinnedCheckSpecs(specs, o.pinnedCheck)
	}

	// El bucle: el motor decideix, aquí només es fa la feina. Abans això
	// era una màquina d'estats sencera duplicada de la del TUI.
	torn := NouTorn(OpcionsTorn{
		Cfg: cfg, Pol: pol, Mode: mode, Tasca: task, MaxSteps: maxSteps, Usage: meter,
		Hist:      append(append([]llm.Message{}, o.Prior...), histInici...),
		SysPrompt: func() string { return sys },
		Finestra: func() (int, int) {
			win := Window(cfg, r)
			return win, PromptBudget(win, r.MaxTokens)
		},
		Rol:              func() (string, string) { return r.Provider, r.Model },
		AutoAprova:       func() bool { return autoApprove },
		Revisor:          revisorRun(client, cfg, o.AutoReview),
		SenseAmpliacions: o.HardStepLimit,
		SenseCaptura:     !admetCaptura(specs),
		NavegadorLocal:   navegador,
		RespondreAl:      respondreAl,
		Ctx:              ctx,
		Workspace:        dir,
		Aposta:           ApostaLateral(client, cfg, dir),
		Decisio:          DecisioHook(client, cfg, dir),
	})

	// marca tanca l'entrada del trace d'una crida que no s'ha executat
	// (denegada, pregunta sense UI).
	marca := func(id, resum string) {
		for i := range res.Trace {
			if tc := &res.Trace[i]; tc.id == id && tc.Summary == "" {
				tc.Failed, tc.Summary = true, retallaText(resum, 140)
				return
			}
		}
	}
	// durades: temps de cada crida executada, per id (RunCalls en pot
	// córrer unes quantes alhora).
	var durades sync.Map
	// finish llegeix l'historial del motor.
	hist = torn.Hist
	avisa := func(pas int, evs []Event) {
		for _, e := range evs {
			if o.OnEvent != nil {
				o.OnEvent(e)
			}
			switch e.Tipus {
			case EvCrida:
				res.Tools = append(res.Tools, e.Eina)
				res.Trace = append(res.Trace, TraceCall{Step: pas, Tool: e.Eina, Args: retallaText(e.EinaArgs, 200), id: e.ID})
			case EvResultat:
				// La guia del DoomTracker no és un resultat.
				if e.ID == "" && e.Text == DoomGuide {
					res.DoomHits++
					continue
				}
				if e.Clau == "app.repetida" {
					res.DoomHits++
				}
				if e.Executada && (e.Eina == "edit" || e.Eina == "patch") {
					res.EditCalls++
					if e.Fallada || strings.HasPrefix(e.Text, "ERROR:") {
						res.EditFailed++
					}
				}
				// El resultat va a la crida amb el mateix id; sense id (motors
				// antics), a la primera de la mateixa eina que encara no en té.
				for i := range res.Trace {
					tc := &res.Trace[i]
					if e.ID != "" && tc.id != e.ID {
						continue
					}
					if tc.Tool == e.Eina && tc.Summary == "" && !tc.Failed {
						tc.Failed = e.Fallada || strings.HasPrefix(e.Text, "ERROR:")
						tc.Summary = retallaText(primeraLiniaNoBuida(e.Missatge()), 140)
						if d, ok := durades.Load(tc.id); ok {
							tc.Ms = d.(int64)
						}
						if tc.Summary == "" {
							tc.Summary = "(sense sortida)"
						}
						break
					}
				}
			case EvError:
				if onStep != nil {
					onStep(pas, []string{e.Text})
				}
			}
		}
	}

	cond := &Conductor{Client: client, Cfg: cfg, Torn: torn, Dir: dir,
		Rol:        func() (config.Provider, config.Role) { return pp, r },
		OnFallback: func(model string) { res.FallbackModel = model },
		OnEspera: func(espera time.Duration, err error) {
			tm.RetryWait += espera.Milliseconds()
			if onStep != nil {
				onStep(0, []string{fmt.Sprintf("reintent: proveïdor caigut, hi torno d'aquí a %s (%s)", espera, retallaText(err.Error(), 80))})
			}
		}}
	tm.Setup = ms(tRun)
	for {
		if err := ctx.Err(); err != nil {
			hist = torn.Hist
			finish()
			return res, err
		}
		// Steer: missatges de l'usuari escrits mentre el torn treballa.
		// Al punt segur (cap eina del lot pendent) entren com a guia.
		if o.Steer != nil {
			for _, m := range o.Steer() {
				torn.Interjeccio(m)
			}
		}
		t0 := time.Now()
		p := torn.Seguent()
		tm.Engine += ms(t0)
		t0 = time.Now()
		hist = torn.Hist
		res.Steps = torn.Passos()
		if len(p.Events) > 0 {
			avisa(p.Passos, p.Events)
			if onStep != nil {
				for _, e := range p.Events {
					if e.Revisio != nil {
						onStep(p.Passos, []string{ReviewNote(*e.Revisio)})
					}
				}
			}
		}
		if o.Persistent && costReached() && p.Ordre != OrdreAcaba && p.Ordre != OrdreRes {
			finish()
			return res, errPersistentCost
		}
		switch p.Ordre {
		case OrdrePasModel:
			var raonament *llm.ReasoningCapture
			var prevReported int
			if o.Persistent {
				_, _, prevReported = meter.Total()
			}
			content, calls, _, err := perfilCrida(ctx, p.Passos, p.Hist, func() (c string, cs []llm.ToolCall, e error) {
				c, raonament, cs, e = cond.PasModel(ctx, p, specs, nil, nil)
				return c, cs, e
			})
			if o.Persistent {
				_, _, reported := meter.Total()
				if reported == prevReported {
					observedUp += llm.EstimateTokens(p.Hist)
					observedDown += llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: content, ToolCalls: calls}})
				}
			}
			d := ms(t0)
			tm.Model += d
			tm.ModelCalls++
			if d > tm.ModelMax {
				tm.ModelMax = d
			}
			if err == nil {
				res.ToolCallInvalid += CridesInvalides(content, calls, specs)
				res.ToolCallRecovered += CridesRecuperades(calls)
			}
			if onStep != nil {
				noms := make([]string, 0, len(calls))
				for _, c := range calls {
					noms = append(noms, c.Function.Name)
				}
				onStep(p.Passos, noms)
			}
			avisa(p.Passos, torn.RepPasCapturat(content, raonament, calls, err))

		case OrdreCompacta:
			room, _ := cond.Compacta(ctx, p, sys)
			tm.Compact += ms(t0)
			if room.Changed() {
				res.Compactions++
			}
			if onStep != nil && room.Changed() {
				onStep(p.Passos, []string{"compactacio: " + room.Note()})
			}

		case OrdreExecuta:
			outs := RunExecutions(p.Calls, func(_ int, c llm.ToolCall) Execucio {
				tc := time.Now()
				defer func() { durades.Store(c.ID, ms(tc)) }()
				var toolOut string
				var exit *int
				var imgs []string
				var err error
				callCtx := p.ToolContext(ctx, c)
				if c.Function.Name == "bash" {
					callCtx = tools.WithCommandExit(callCtx, func(code int) { exit = &code })
				}
				if o.ToolExecutor != nil {
					toolOut, imgs, err = o.ToolExecutor(callCtx, c.Function.Name, c.Function.Arguments)
				} else {
					sessio := ""
					if c.Function.Name == "browser" {
						sessio = navegador
					}
					toolOut, imgs, err = ExecCtx(callCtx, sessio, dir, c.Function.Name, c.Function.Arguments)
				}
				if err != nil {
					toolOut = ErrorAmbSortida(err, toolOut)
				}
				return Execucio{Call: c, Sortida: toolOut, Imatges: imgs, CommandExit: exit}
			})
			tm.Tools += ms(t0)
			// Torn mort mentre corrien les eines: resultats falsos
			// ("ERROR: context canceled") que embrutarien historial i trace.
			// La capçalera del bucle avorta net a la iteració següent.
			if ctx.Err() == nil {
				avisa(p.Passos, torn.RepExecucions(outs))
			}

		case OrdreAprova:
			if o.Approve != nil {
				if o.Approve(ctx, p.Call, p.Text) {
					avisa(p.Passos, torn.RepAprovacio(true))
				} else {
					motiu := "TOOL DENIED by the user."
					if o.DenyReason != nil {
						if why := o.DenyReason(p.Call); why != "" {
							motiu = "TOOL DENIED: " + why + " Do not retry the same action; find another way or report it."
							if o.Persistent {
								motiu = "TOOL BLOCKED: " + why + " Use the project reading tools for inspection."
							}
						}
					}
					marca(p.Call.ID, motiu)
					avisa(p.Passos, torn.RepAprovacio(false, motiu))
				}
				continue
			}
			// Sense terminal no hi ha ningú a qui preguntar: es denega i
			// es diu per què, que és el que el model ha de saber.
			motiu := "TOOL DENIED: this non-interactive run needs --auto-approve for this action."
			if mode == ModeAutonomous {
				motiu = "TOOL DENIED: autonomous mode needs interactive approval for this action."
			}
			// Una confirmació que només pot donar la persona (una credencial
			// seva, una acció del navegador que no es desfà): --auto-approve
			// no hi arriba, i dir-li que el posi seria enganyar el model.
			if torn.Forcada(p.Call.ID) {
				motiu = "TOOL DENIED: " + MotiuNingu + "."
				if why := torn.Motiu(p.Call.ID); why != "" {
					motiu = "TOOL DENIED: " + why + ". Nobody can confirm it in a non-interactive run."
				}
			}
			marca(p.Call.ID, motiu)
			torn.RepAprovacio(false, motiu)
			if onStep != nil {
				onStep(p.Passos, []string{"denegada: " + p.Call.Function.Name})
			}

		case OrdrePregunta:
			marca(p.Call.ID, NoUIQuestionReply)
			torn.RepPregunta(NoUIQuestionReply)

		case OrdreAmplia:
			cond.Amplia(ctx, p)
			tm.Extend += ms(t0)
			if onStep != nil {
				onStep(p.Passos, []string{"ampliacio"})
			}

		case OrdreSintesi:
			cond.Sintesi(ctx, p, nil)
			tm.Synth += ms(t0)

		case OrdreCheckpoint:
			cond.Checkpoint(ctx)
			tm.Checkpoint += ms(t0)
			if onStep != nil {
				onStep(p.Passos, []string{fmt.Sprintf("autonom: checkpoint %d", torn.CheckpointNum())})
			}

		case OrdreError:
			hist = torn.Hist
			res.Exhausted = torn.Esgotat()
			finish()
			return res, fmt.Errorf("%s", p.Text)

		default: // OrdreAcaba, OrdreRes
			hist = torn.Hist
			res.Answer = torn.Resposta()
			res.Exhausted = torn.Esgotat()
			res.Interrupted = torn.Interromput()
			finish()
			return res, nil
		}
	}
}

// CridesInvalides compta les crides d'un pas que el model ha fet malament:
// eines que no són a les specs enviades, arguments que no són JSON, i
// (sense cap crida estructurada) crides escrites al text. És el
// well-formed rate d'Aider, en negatiu.
func CridesInvalides(content string, calls []llm.ToolCall, specs []llm.ToolSpec) int {
	if len(calls) == 0 {
		if _, hiEra := SenseEinaText(content); hiEra {
			return 1
		}
		return 0
	}
	conegudes := make(map[string]bool, len(specs))
	for _, s := range specs {
		conegudes[s.Name] = true
	}
	n := 0
	for _, c := range calls {
		args := strings.TrimSpace(c.Function.Arguments)
		if !conegudes[c.Function.Name] || (args != "" && !json.Valid([]byte(args))) {
			n++
		}
	}
	return n
}

// CridesRecuperades compta les crides que venien escrites al text (ids
// «txt-N» o «dsml-N» de llm.RecoverCalls).
func CridesRecuperades(calls []llm.ToolCall) int {
	n := 0
	for _, c := range calls {
		if strings.HasPrefix(c.ID, "txt-") || strings.HasPrefix(c.ID, "dsml-") {
			n++
		}
	}
	return n
}

// perfilCrida embolcalla una crida LLM del loop: amb GREGAL_PERFIL=1 pinta a
// stderr el cost del pas (tokens estimats del prompt, mida de la resposta i
// temps). Eina de bench, sense efecte en ús normal.
func perfilCrida(ctx context.Context, step int, hist []llm.Message, crida func() (string, []llm.ToolCall, error)) (string, []llm.ToolCall, bool, error) {
	if os.Getenv("GREGAL_PERFIL") == "" {
		c, cs, e := crida()
		return c, cs, false, e
	}
	t0 := time.Now()
	c, cs, e := crida()
	fmt.Fprintf(os.Stderr, "[perfil] pas %d: prompt~%dtok resposta~%dc+%deines %.1fs\n",
		step, llm.EstimateTokens(hist), len(c), len(cs), time.Since(t0).Seconds())
	return c, cs, false, e
}

// revisorRun és el revisor del headless: actiu amb permissions.mode:
// auto-review o amb RunOpts.AutoReview.
func revisorRun(client *llm.Client, cfg *config.Config, forçat bool) ReviewFunc {
	if cfg == nil || !(forçat || cfg.Permissions.AutoReview()) {
		return nil
	}
	return NewReviewer(client, cfg, nil)
}

// senseSystem treu el system del principi: la sessió desa la conversa, i
// el system es torna a compondre a cada tirada (mode, entorn, data).
func senseSystem(hist []llm.Message) []llm.Message {
	if len(hist) > 0 && hist[0].Role == "system" {
		hist = hist[1:]
	}
	return append([]llm.Message(nil), hist...)
}
