package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// planSystem obliga exploració read-only i tanca amb pla numerat + verificació
// (mateix contracte que el /plan del TUI).
const planSystem = agent.PlanSystem

// windAutoContinues és quantes rondes extra fa un torn interactiu de vent o
// colla quan el pressupost de passos s'esgota amb feina a mitges. Amb 4, una
// petició de codi té fins a cinc rondes (5 × 12 = 60 passos) abans de tancar
// amb un resum parcial: «fes una web X» és fer-la, provar-la i ensenyar-la
// sencera en un sol torn, i amb 36 passos una app amb proves no hi cabia. Una
// pregunta curta continua acabant en 1-2 passos. Els tests el posen a 0 per
// tenir un sol torn.
var windAutoContinues = 4

// motiuPassatger diu si un error de torn pot anar bé amb un reintent
// immediat: xarxa/estona, no clau dolenta ni context massa llarg.
func motiuPassatger(m string) bool {
	m = strings.ToLower(m)
	for _, s := range []string{"timeout", "deadline exceeded", "temporar", "http 5", "http 429", "rate limit", "connection reset", "eof", "broken pipe", "overloaded"} {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}

// exploracio és el resultat d'un loop read-only: el text, si és parcial
// (pressupost o error a mig camí: vegeu agent.Loop) i l'historial per
// poder-lo continuar.
type exploracio struct {
	text    string
	parcial bool
	motiu   string
	// esgotat: un encàrrec (winds_encarrec.go) ha gastat totes les rondes
	// amb feina a mitges i sense sintetitzar: continua en segon pla.
	esgotat bool
	hist    []llm.Message
	// temps diu on ha anat el temps del torn (crides al model i eines).
	temps tempsTorn
}

// tempsTorn és el recompte final d'un loop: passos de model i temps de cada part.
type tempsTorn struct {
	passos int
	model  time.Duration
	eines  time.Duration
	// perEina reparteix el temps d'eines per nom (browser per acció):
	// «on se'n va el temps» sense guardar cap argument.
	perEina map[string]time.Duration
}

// loopTemps compta passos i temps d'un loop de lectura, per saber on s'espera.
type loopTemps struct {
	mu      sync.Mutex
	passos  int
	model   time.Duration
	eines   time.Duration
	perEina map[string]time.Duration
}

func (t *loopTemps) addModel(d time.Duration) { t.mu.Lock(); t.passos++; t.model += d; t.mu.Unlock() }
func (t *loopTemps) addEina(name string, d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.eines += d
	if t.perEina == nil {
		t.perEina = map[string]time.Duration{}
	}
	t.perEina[name] += d
}

// shotBudget compta les captures de pantalla d'un torn. Amb el navegador
// funcionant, un vent comprovava una web de cafeteria amb quinze captures
// (cada menú, cada secció, mòbil i escriptori): quinze passos i imatges que
// pesaven a cada pas. A partir de la quarta, el resultat li recorda que ja
// ha vist la pàgina; no se li prohibeix, perquè pot estar comprovant un arreglament.
//
// El mateix amb les crides al navegador de qualsevol mena: una web de
// cafeteria acabava amb deu crides de clicar pestanyes i omplir el formulari
// tres i quatre vegades (62 passos; un altre agent la feia en 14). A partir
// de la setena, el resultat li recorda que la pàgina ja està provada.
type shotBudget struct {
	mu    sync.Mutex
	n     int
	calls int
}

const (
	shotBudgetFree    = 3
	browserBudgetFree = 6
)

func (b *shotBudget) wrap(run func(context.Context, string, string) (string, []string, error)) func(context.Context, string, string) (string, []string, error) {
	return func(ctx context.Context, name, argsJSON string) (string, []string, error) {
		out, imgs, err := run(ctx, name, argsJSON)
		if err != nil || (name != "browser" && name != "screenshot") {
			return out, imgs, err
		}
		b.mu.Lock()
		b.n += len(imgs)
		if name == "browser" {
			b.calls++
		}
		n, calls := b.n, b.calls
		b.mu.Unlock()
		switch {
		case calls > browserBudgetFree:
			out += fmt.Sprintf("\n\n[Browser call %d of this turn. The page has been tested enough: use the browser again only to check one specific fix you just made, otherwise stop testing and give your answer.]", calls)
		case len(imgs) > 0 && n > shotBudgetFree:
			out += fmt.Sprintf("\n\n[Screenshot %d of this turn. You have already seen the page: take another only to check one specific fix, otherwise stop checking and give your answer.]", n)
		}
		return out, imgs, err
	}
}

// toolTimeKey és el nom amb què es compta el temps d'una crida: el de l'eina,
// i per al navegador també l'acció (un valor de la llista, mai text lliure).
func toolTimeKey(name, argsJSON string) string {
	if name != "browser" {
		return name
	}
	var a struct {
		Action string `json:"action"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	for _, ok := range tools.BrowserActions {
		if a.Action == ok {
			return name + "." + ok
		}
	}
	return name
}

// String resumeix el torn: «3 passos · model 21.4s · eines 9.8s».
func (t tempsTorn) String() string {
	out := fmt.Sprintf("%d passos · model %.1fs · eines %.1fs", t.passos, t.model.Seconds(), t.eines.Seconds())
	if top := t.topEines(4); top != "" {
		out += " (" + top + ")"
	}
	return out
}

// topEines diu les n eines que més temps s'han endut: «browser.screenshot 41.2s, bash 30.0s».
func (t tempsTorn) topEines(n int) string {
	type kv struct {
		k string
		d time.Duration
	}
	var all []kv
	for k, d := range t.perEina {
		all = append(all, kv{k, d})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].d > all[j].d || (all[i].d == all[j].d && all[i].k < all[j].k) })
	var parts []string
	for i, e := range all {
		if i == n || e.d < time.Second {
			break
		}
		parts = append(parts, fmt.Sprintf("%s %.1fs", e.k, e.d.Seconds()))
	}
	return strings.Join(parts, ", ")
}

// runReadOnlyLoop fa un loop d'exploració (decisions inspect: escriure queda
// registrat com a no disponible, mai demana res). Nucli compartit de jobs i
// /api/plan. Amb prev, continua aquella exploració amb pressupost nou.
func (s *Server) runReadOnlyLoop(ctx context.Context, brief string, maxSteps int, prev ...[]llm.Message) (exploracio, error) {
	s.mu.Lock()
	p, role := s.roleRef()
	s.mu.Unlock()
	return s.runReadOnlyLoopForRole(ctx, brief, maxSteps, p, role, prev...)
}

// runReadOnlyLoopForRole és el mateix loop amb target explícit: els vents
// (xat, rotllana i cor) hi passen el seu (windRoleRef: rol base + model
// per defecte propi), la feina hi passa el del rol.
func (s *Server) runReadOnlyLoopForRole(ctx context.Context, brief string, maxSteps int, p config.Provider, role config.Role, prev ...[]llm.Message) (exploracio, error) {
	return s.runReadOnlyLoopForRoleStream(ctx, brief, maxSteps, p, role, nil, prev...)
}

// runReadOnlyLoopForRoleStream és el mateix loop amb emissió en directe:
// emit rep ("token", fragment) del text que genera el model i ("phase",
// noms d'eines separats per coma) quan un pas acaba en crides. Els tokens
// d'un pas que acaba en eines són especulatius (poden ser JSON d'eina):
// el client els descarta quan arriba la fase. Amb emit == nil les crides
// són les clàssiques (comportament idèntic al d'abans).
func (s *Server) runReadOnlyLoopForRoleStream(ctx context.Context, brief string, maxSteps int, p config.Provider, role config.Role, emit func(kind, text string), prev ...[]llm.Message) (exploracio, error) {
	scope, interactive := ctx.Value(interactiveWindKey{}).(windTurnScope)
	// El rastre (winds_trace.go) és d'aquest bucle: els de dins no l'hereten.
	ctx, traceOn := takeWindTrace(ctx)
	// La feina que es desa amb la resposta (winds_work.go): també és d'aquest bucle.
	ctx, work := takeWindWork(ctx)
	// El mode Pla fa servir aquest mateix bucle, però no és un xat de vent:
	// només eines de lectura i els seus propis missatges.
	planTurn := isPlanTurn(ctx)
	specs, notRun := windSpecs(), windNotRun
	// Gregal (l'assistent principal, B14) té, a més, l'eina wind per consultar
	// els especialistes.
	if windIsMainCtx(ctx) {
		specs = append(agent.SpecsAll(), windSecretSpec())
	}
	if planTurn {
		specs, notRun = planSpecs(), planNotRun
	}
	specs = agent.GateSpecs(ctx, s.id, specs)
	// Eines diferides (winds_defer.go): les poc usades només amb nom i una línia.
	var toolLoader *windToolLoader
	if !planTurn && windDeferTools() {
		if active, def := deferWindSpecs(specs); def != nil {
			specs, toolLoader = active, newWindToolLoader(def)
			if llm.IsLocalBase(p.BaseURL) {
				toolLoader.Preload("image")
			}
			// Una feina de construir (encàrrec): les eines de construir hi
			// són des del primer pas, i la llista ja no canvia a mig torn.
			if windEncarrecOf(ctx) != nil {
				toolLoader.Preload(windPreloadBuild...)
			}
		}
	}
	// bash pot deixar en segon pla una ordre que no acaba (agent/bash_fg.go)
	// només si el model la pot llegir i aturar després.
	bashDetach := false
	for _, sp := range specs {
		if sp.Name == "bash_output" {
			bashDetach = true
		}
	}
	specsNow := func() []llm.ToolSpec {
		if toolLoader == nil {
			return specs
		}
		return toolLoader.With(specs)
	}
	if !interactive {
		scope = s.windLoopScope()
		scope.mode = agent.ModeInspect
	}
	ctx = s.withRemindServer(agent.WithTurnMode(ctx, scope.mode))
	ctx = llm.WithThink(ctx, role.Think)
	// Recuperar talls vol dir retenir tot el text fins al final: només per als
	// torns que ningú no mira en directe (cor, avisos, encàrrecs). En un xat
	// la persona ha de veure la resposta mentre s'escriu; des de 1.57 els
	// vents ho retenien tot i la resposta arribava d'un sol cop al final.
	if !agent.ReadOnlyMode(scope.mode) && emit == nil {
		ctx = llm.WithRecoverTruncation(ctx)
	}
	var requiresApproval bool // Decide is serial, before any tools run.
	var skipped []string
	stream := emit != nil
	if emit == nil {
		emit = func(_, _ string) {}
	}
	// Tools can run in parallel. Keep additive activity and legacy events safe
	// for callers other than the HTTP emitter as well.
	rawEmit := emit
	var emitMu sync.Mutex
	emit = func(kind, text string) {
		emitMu.Lock()
		defer emitMu.Unlock()
		rawEmit(kind, text)
	}
	var step atomic.Int32
	tracer := windTraceEmitter{on: traceOn && stream, step: func() int { return int(step.Load()) }, emit: emit}
	shots := &shotBudget{}
	activity := func(phase, tool string, winds ...string) {
		if !stream {
			return
		}
		b, _ := json.Marshal(windActivity{Phase: phase, Tool: tool, Step: int(step.Load()), Winds: winds})
		emit("activity", string(b))
	}
	var onNote func(string)
	if stream {
		onNote = func(tok string) { emit("token", tok) }
	}
	modelContext := func(ctx context.Context) context.Context {
		step.Add(1)
		// A request is being attempted, not proof of an active inference slot.
		activity("model", "")
		last := ""
		var lastDelta time.Time
		ctx = llm.WithRetryHook(ctx, func(_, _ int, _ time.Duration, _ error) {
			last = "retry"
			activity("retry", "")
		})
		return llm.WithStreamProgress(ctx, func(kind string, _ int) {
			phase := ""
			switch kind {
			case llm.ProgressTool:
				phase = "preparing_tool"
			case llm.ProgressReasoning:
				phase = "thinking"
			case llm.ProgressText:
				phase = "responding"
			}
			if phase != "" && (phase != last || phase != "responding" && time.Since(lastDelta) >= 10*time.Second) {
				lastDelta = time.Now()
				last = phase
				activity(phase, "")
			}
		})
	}
	// Es pot preguntar a la persona? Un torn interactiu amb flux (xat o grup) la
	// té al davant: les aprovacions i preguntes s'hi publiquen i el torn
	// s'atura fins que respon (winds_ask.go). Sense flux (cor, plans, crides
	// soltes) no hi ha ningú: es continua com sempre, sense fer l'acció.
	canAsk := interactive && stream
	// Torn aparcable (xat d'un vent, o la represa d'un d'aparcat): si una
	// decisió no arriba en directe, el bucle s'atura al punt segur.
	spot := windParkOf(ctx)
	if !canAsk {
		spot = nil
	}
	// Respostes a les preguntes del lot, decidides abans d'executar-lo.
	var answersMu sync.Mutex
	answers := map[string]string{}
	var handoffsMu sync.Mutex
	handoffs := map[string]windHandoffOutcome{}
	connWaits := map[string]connexioWaitOutcome{}
	// Sudo amb contrasenya segura (winds_sudo.go): la contrasenya viu només
	// en aquest torn i s'esborra en acabar.
	sudo := newWindSudoSession()
	defer sudo.close()
	var temps loopTemps
	loop := &agent.Loop{
		MaxSteps: maxSteps,
		Lang:     s.cfg.Lang(),
		// Un vent que pot fer feina i diu què farà sense fer-ho rep un toc
		// (agent.GuiaAnunciSenseFer); el mode Pla i els torns de només lectura, no.
		GuiaAnunci: interactive && !planTurn && !agent.ReadOnlyMode(scope.mode),
		EnGuia: func() {
			if emit != nil {
				emit("phase", "thinking")
			}
		},
		// Poda preventiva de sortides velles abans de desbordar la finestra.
		Finestra: agent.PromptBudget(agent.Window(s.cfg, role), role.MaxTokens),
		Step: func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			cctx, cancel := context.WithTimeout(ctx, 900*time.Second)
			defer cancel()
			defer func(t0 time.Time) { temps.addModel(time.Since(t0)) }(time.Now())
			if stream {
				cctx = modelContext(cctx)
			}
			// Steer: missatges escrits mentre el torn treballa. Es buiden
			// aquí —punt segur: cap eina del lot pendent— i entren com a
			// guia d'usuari al pas següent (winds_steer.go).
			if k, ok := windSteerKeyOf(ctx); ok {
				h = injectaSteer(k, h)
			}
			cctx = agent.QwenContext(cctx, p.BaseURL, role, h, false)
			h = agent.GroundQwen(p.BaseURL, role.Model, h)
			if !stream {
				content, calls, _, err := s.client.ChatWithToolsFO(cctx, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), h, role.Temperature, role.MaxTokens, specsNow(), nil)
				snapProjectesCalls(calls)
				if err == nil && len(calls) == 0 {
					content = agent.CheckQwenAnswer(cctx, s.client, s.cfg, p.BaseURL, role.Model, scope.workspace, h, content, onNote)
				}
				return content, calls, err
			}
			onReason, flushReason := tracer.thinking()
			content, calls, _, err := s.client.ChatStreamWithToolsFO(cctx, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), h, role.Temperature, role.MaxTokens, specsNow(), func(tok string) { emit("token", tok) }, onReason, nil)
			flushReason()
			snapProjectesCalls(calls)
			if err == nil && len(calls) > 0 {
				names := make([]string, 0, len(calls))
				for _, c := range calls {
					names = append(names, c.Function.Name)
				}
				emit("phase", strings.Join(names, ","))
			}
			if err == nil && len(calls) == 0 {
				content = agent.CheckQwenAnswer(cctx, s.client, s.cfg, p.BaseURL, role.Model, scope.workspace, h, content, onNote)
			}
			return content, calls, err
		},
		// La resposta final va sense eines: cap crida no es pot executar.
		Finalize: func(ctx context.Context, h []llm.Message) (string, error) {
			cctx, cancel := context.WithTimeout(ctx, agent.TimeoutDecisio)
			defer cancel()
			defer func(t0 time.Time) { temps.addModel(time.Since(t0)) }(time.Now())
			if stream {
				cctx = modelContext(cctx)
			}
			cctx = agent.QwenContext(cctx, p.BaseURL, role, h, true)
			h = agent.GroundQwen(p.BaseURL, role.Model, h)
			if !stream {
				out, _, err := s.client.ChatFO(cctx, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), h, role.Temperature, role.MaxTokens, nil)
				if err == nil {
					out = agent.CheckQwenAnswer(cctx, s.client, s.cfg, p.BaseURL, role.Model, scope.workspace, h, out, onNote)
				}
				return out, err
			}
			onReason, flushReason := tracer.thinking()
			out, _, _, err := s.client.ChatStreamWithToolsFO(cctx, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), h, role.Temperature, role.MaxTokens, nil, func(tok string) { emit("token", tok) }, onReason, nil)
			flushReason()
			if err == nil {
				out = agent.CheckQwenAnswer(cctx, s.client, s.cfg, p.BaseURL, role.Model, scope.workspace, h, out, onNote)
			}
			return out, err
		},
		RunTool: tracer.wrapRunTool(work.wrap(shots.wrap(func(ctx context.Context, name, argsJSON string) (string, []string, error) {
			// Only known native tool NAMES are public. Never expose arguments,
			// results or arbitrary model-supplied/MCP names as a summary.
			if name == "bash" && bashDetach {
				ctx = agent.WithBashDetach(ctx)
			}
			if name == loadToolName && toolLoader != nil {
				return toolLoader.Load(argsJSON), nil, nil
			}
			tool := "tool"
			if tools.EsNativa(name) && len(name) <= 64 {
				tool = name
			}
			// A qui pregunta l'eina wind només ho sap runWindTool, un cop resolts
			// els vents (winds_consult.go); si no n'arriba a resoldre cap, el pas
			// surt igualment, sense vents.
			var announced sync.Once
			if name == "wind" && windIsMainCtx(ctx) {
				ctx = withWindAsking(ctx, func(ids []string) { announced.Do(func() { activity("tool", tool, ids...) }) })
			} else {
				announced.Do(func() { activity("tool", tool) })
			}
			if planTurn {
				planProgressOf(ctx).add(tool, planTarget(name, argsJSON))
			}
			defer activity("tool_done", tool) // returned, not necessarily succeeded
			defer announced.Do(func() { activity("tool", tool) })
			// Una pregunta del vent, amb opcions que la persona toca (o text lliure).
			if name == "question" && canAsk {
				if _, _, err := tools.ParseQuestion(argsJSON); err != nil {
					return "", nil, err
				}
				answersMu.Lock()
				ans := answers[argsJSON]
				answersMu.Unlock()
				return ans, nil, nil
			}
			if name == "secret" {
				answersMu.Lock()
				ans := answers[argsJSON]
				answersMu.Unlock()
				return ans, nil, nil
			}
			// Handoff durable (B3): ja decidit a Decide; aquí es comprova la
			// sessió sense llegir cap camp, en comptes d'esperar al navegador.
			if name == "browser" {
				handoffsMu.Lock()
				res, ok := handoffs[argsJSON]
				delete(handoffs, argsJSON)
				handoffsMu.Unlock()
				if ok {
					return s.windHandoffText(ctx, res), nil, nil
				}
			}
			// Espera d'una connexió (B5): ja decidida a Decide; aquí es
			// comprova de debò si el compte ha quedat connectat.
			if name == "connector" {
				handoffsMu.Lock()
				res, ok := connWaits[argsJSON]
				delete(connWaits, argsJSON)
				handoffsMu.Unlock()
				if ok {
					return s.connexioWaitText(ctx, res), nil, nil
				}
			}
			defer func(t0 time.Time) { temps.addEina(toolTimeKey(name, argsJSON), time.Since(t0)) }(time.Now())
			// Gregal consulta un especialista: el torn del vent corre a part.
			if name == "wind" && windIsMainCtx(ctx) {
				out, err := gregalWindTool(s, ctx, argsJSON)
				return out, nil, err
			}
			// Apps, publicar: les fa el servidor web, no el paquet agent.
			if name == "app" || name == "publish" || name == "tunnel" || name == "calendar" || name == "mail" || name == "notes" || name == "connector" {
				out, err := s.runBuildTool(ctx, scope.workspace, name, argsJSON)
				if err == nil {
					s.noteWindOutput(ctx, name, argsJSON, out)
				}
				return out, nil, err
			}
			dirs := append([]string{}, agent.SkillsDirsOf(ctx)...)
			dirs = append(dirs, s.userSkillsDirs()...)
			if d := windDocsOf(ctx); d != "" && name == "doc" {
				out, imgs, err := s.windDocExec(ctx, d, argsJSON, emit)
				if err == nil {
					s.noteWindOutput(ctx, name, argsJSON, out)
				}
				return out, imgs, err
			}
			cwd := scope.workspace
			// Un vent crea els documents a la seva carpeta (winds_docs.go).
			if d := windDocsOf(ctx); d != "" && windDocTool(name) {
				cwd = d
			}
			// Una ordre de sudo aprovada en aquest torn: la contrasenya per
			// l'entrada estàndard, mai per l'entorn ni pels arguments.
			if out, ok, err := windSudoRun(ctx, sudo, cwd, argsJSON); ok {
				return out, nil, err
			}
			// {{secret:id}} a una ordre: el valor hi arriba com a variable
			// d'entorn i es tapa a la sortida (winds_secret.go).
			sctx, sargs, secretVals, serr := s.withSecrets(ctx, name, argsJSON)
			if serr != nil {
				return "", nil, serr
			}
			out, imgs, err := windToolExec(agent.WithSkillsDirs(sctx, dirs...), s.id, cwd, name, sargs)
			if len(secretVals) > 0 {
				out = maskSecrets(out, secretVals)
				if err != nil {
					err = errors.New(maskSecrets(err.Error(), secretVals))
				}
			}
			if err == nil && windDocTool(name) {
				s.noteWindOutput(ctx, name, argsJSON, out)
			}
			return out, imgs, err
		}))),
		Decide: func(name, argsJSON string) (string, string) {
			// load_tool només mostra una definició: no demana res a ningú.
			if name == loadToolName && toolLoader != nil {
				return "allow", "load_tool"
			}
			// Eina diferida cridada sense carregar: es torna la definició.
			if toolLoader != nil {
				if msg, ok := toolLoader.Needs(name); ok {
					return "deny", msg
				}
			}
			// Ja aparcat: la resta del lot no es pregunta ni s'executa.
			if spot.parkedRec() != nil {
				return "deny", "NOT RUN YET: waiting for the user's decision."
			}
			// Les regles de la persona (winds_rules.go): «Mai» atura l'acció,
			// «Pregunta'm» la porta a una targeta que cita la regla.
			rv := s.windRulesReview(ctx, name, argsJSON)
			if rv.Kind == "never" {
				return "deny", s.tr("no es fa: la teva regla diu «"+rv.Rule+"»", "not done: your rule says «"+rv.Rule+"»")
			}
			// Sudo: sempre amb l'aprovació de la persona i la contrasenya al
			// formulari segur; mai pel camí normal (el classificador el denega).
			if d, why, ok := s.windSudoDecide(ctx, emit, sudo, scope, canAsk, name, argsJSON); ok {
				return d, why
			}
			if rv.Kind == "ask" {
				if d, why := scope.policy.Decide(scope.mode, name, argsJSON); d == "deny" {
					return d, why
				}
				why := s.tr("Ho pregunto per la teva regla: «"+rv.Rule+"».", "Asking because of your rule: «"+rv.Rule+"».")
				what := strings.TrimSpace(name + " " + windAskArgsHint(argsJSON))
				if name == "browser" {
					what = agent.BrowserAskReason(s.id, argsJSON, "", s.tr("ca", "en") == "en")
				}
				if canAsk {
					if ok, msg := s.windApproveCall(ctx, emit, name, argsJSON, "rule", what, why); ok {
						return "allow", "approved by the user"
					} else {
						return "deny", msg
					}
				}
				requiresApproval = true
				skipped = append(skipped, why)
				return "deny", notRun + " (" + why + ")"
			}
			// La pregunta es fa aquí, abans d'executar res del lot: si s'ha
			// d'aparcar, el punt segur no té cap eina a mig fer.
			// Treballant sol (autonomousWindCtx) no es pregunta: el vent tria
			// i diu al final què ha suposat, com el mode autònom de Codi.
			if name == "question" && windAutonomous(ctx) {
				return "deny", "autonomous mode: do not ask the user; make a reasonable choice, keep going and list your assumptions in the final answer"
			}
			if name == "question" && canAsk {
				if q, opts, err := tools.ParseQuestion(argsJSON); err == nil {
					ans, parked := s.windQuestionCall(ctx, emit, q, opts, argsJSON)
					if !parked {
						answersMu.Lock()
						answers[argsJSON] = ans
						answersMu.Unlock()
					}
				}
				return "allow", "question"
			}
			// Una contrasenya o una clau: formulari segur (winds_secret.go).
			if name == "secret" {
				if !canAsk {
					return "deny", "NOT RUN: secrets can only be asked for in a live conversation with the person."
				}
				res, parked := s.windSecretCall(ctx, emit, argsJSON)
				if !parked {
					answersMu.Lock()
					answers[argsJSON] = res
					answersMu.Unlock()
				}
				return "allow", "secret"
			}
			// Iniciar sessió, contrasenyes, codis: un handoff durable (B3) en
			// un torn aparcable. La resta de torns fan el «passa-m'ho» en
			// directe de sempre.
			if name == "browser" && canAsk && spot != nil && isBrowserHandoff(argsJSON) && s.handoffReachable() {
				res, parked := s.windHandoffCall(ctx, emit, argsJSON)
				if !parked {
					handoffsMu.Lock()
					handoffs[argsJSON] = res
					handoffsMu.Unlock()
				}
				return "allow", "handoff"
			}
			// Un compte que cal connectar (B5): espera durable
			// (waiting_connection) en un torn aparcable.
			if name == "connector" && canAsk && spot != nil && isConnectorRequest(argsJSON) {
				res, parked := s.windConnexioWait(ctx, emit, argsJSON)
				if !parked {
					handoffsMu.Lock()
					connWaits[argsJSON] = res
					handoffsMu.Unlock()
				}
				return "allow", "connection"
			}
			// Els vents poden programar avisos (remind, eina validada); la
			// resta usa la política compartida i el mode del torn.
			if agent.ReadOnlyMode(scope.mode) && (name == "bash" || name == "bash_background") {
				return windReadOnlyShell(scope.policy, argsJSON, s.tr)
			}
			if name == "remind" {
				if agent.ReadOnlyMode(scope.mode) {
					return "deny", s.tr("mode de només lectura: no es poden programar avisos", "read-only mode: cannot schedule reminders")
				}
				if decision, reason := scope.policy.Decide(scope.mode, name, argsJSON); decision == "deny" {
					return decision, reason
				}
				return "allow", "eina del vent"
			}
			// Gregal pot consultar els especialistes (cada un fa servir els seus permisos).
			if name == "wind" && windIsMainCtx(ctx) {
				return "allow", "Gregal consulta un especialista"
			}
			// El calaix del vent: només escriu a les dades del mateix vent (cap fitxer
			// de la persona), així que també el poden fer servir les vigilàncies.
			if name == "calaix" || name == "image" {
				return "allow", "eina del vent"
			}
			// remind_list només llegeix: cap problema ni en mode lectura.
			if name == "remind_list" {
				if decision, reason := scope.policy.Decide(scope.mode, name, argsJSON); decision == "deny" {
					return decision, reason
				}
				return "allow", "eina del vent"
			}
			// remind_edit toca els recordatoris existents de l'usuari:
			// mateix tractament que remind (res en mode lectura).
			if name == "remind_edit" || name == "routine_teach" || name == "routine" || name == "watch" {
				if agent.ReadOnlyMode(scope.mode) {
					return "deny", s.tr("mode de només lectura: no es poden editar els avisos", "read-only mode: cannot edit reminders")
				}
				if decision, reason := scope.policy.Decide(scope.mode, name, argsJSON); decision == "deny" {
					return decision, reason
				}
				return "allow", "eina del vent"
			}
			// Els documents vius del vent són a la seva carpeta, com els altres
			// documents del vent, i passen sols fins i tot en mode de lectura:
			// la persona els veu en directe i queden versionats per bloc.
			if windDocsOf(ctx) != "" && name == "doc" {
				return "allow", "document viu del vent"
			}
			pol := scope.policy
			// Keep the existing documents scope, but interactive turns must
			// also respect the selected mode/access and explicit policy rules.
			if d := windDocsOf(ctx); d != "" && windDocTool(name) {
				if decision, reason := windDocDecide(d, name, argsJSON); decision != "allow" || !interactive {
					return decision, reason
				}
				cp := *pol
				cp.ProjectDir = d
				pol = &cp
			}
			// La mateixa regla d'Actua que Codi (agent.Policy.Decide): amb
			// «edicions» la feina dins del projecte passa sola; amb «Demana
			// abans de canviar», pregunta. Tot «deny» continua denegat.
			decision, reason := pol.Decide(scope.mode, name, argsJSON)
			// La carpeta de projectes dels vents (~/gregal/projectes) també és
			// seu: un joc o una web que hi construeixen es decideix com si fos
			// el projecte obert. Només rutes absolutes (una relativa es resol
			// contra el projecte obert).
			if decision == "ask" && interactive {
				if pp := windProjectesPolicy(pol, name, argsJSON); pp != pol {
					pol = pp
					decision, reason = pol.Decide(scope.mode, name, argsJSON)
				}
			}
			// La carpeta de proves del vent (windScratchDir) també és seva: una
			// còpia per comparar o un script de repro s'hi fa sense preguntar.
			// Abans «cd …/gregal-scratch && python -» deixava el torn en una
			// targeta, ja amb la feina feta.
			if decision == "ask" && interactive && !agent.ReadOnlyMode(scope.mode) {
				if sp := windScratchPolicy(pol, name, argsJSON); sp != pol {
					if d, r := sp.Decide(scope.mode, name, argsJSON); d == "allow" {
						pol, decision, reason = sp, d, r
					}
				}
			}
			// Provar la seva pròpia web: clicar o escriure en una pàgina local
			// (127.0.0.1, la previsualització o l'app que ha fet) no demana
			// permís. Abans cada clic de prova esperava i acabava caducant.
			if decision == "ask" && interactive && name == "browser" && localBrowserAction(tools.BrowserPageURL(s.id), argsJSON) {
				decision, reason = "allow", "pàgina local del vent"
			}
			// «Pot fer-ho sol»: una petició de permís normal passa sense preguntar.
			// Les portes dures de sota (esborrar fora, instal·lar, publicar per
			// primer cop) continuen preguntant; sense torn interactiu, també.
			if decision == "ask" && rv.Kind == "alone" && !windRuleHardGate(name, argsJSON, scope.workspace) {
				decision, reason = "allow", s.tr("la teva regla: «"+rv.Rule+"»", "your rule: «"+rv.Rule+"»")
			}
			// Accés complet (el mateix interruptor que Codi): un vent fa la
			// feina sense preguntar cada pas, també en una carpeta que la
			// persona ha anomenat. Les portes dures continuen preguntant.
			if decision == "ask" && windFullAccess(s.windAccessFull(), rv.Kind, name, argsJSON, scope.workspace) {
				decision, reason = "allow", s.tr("accés complet", "full access")
			}
			// Porta dura: instal·lar programari, baixar paquets, esborrar fora del
			// projecte o tocar serveis del sistema NO es fa sense el sí de la
			// persona, encara que el classificador ho deixi passar (amb poders de
			// servidor, per exemple). El torn s'atura fins que respon.
			kind, what, command := "other", "", ""
			// També quan la política ja deia «pregunta»: sense el classificador, la
			// targeta deia «Et demana permís» i ensenyava l'ordre tallada a 100
			// caràcters, sovint just abans del `rm` que la feia perillosa.
			if (decision == "allow" || decision == "ask") && interactive && (name == "bash" || name == "bash_background") {
				var a struct {
					Command string `json:"command"`
				}
				if json.Unmarshal([]byte(argsJSON), &a) == nil {
					if r, risky := windRisky(a.Command, scope.workspace, projectesDir(), serviceHome()); risky {
						if decision == "allow" {
							decision, reason = "ask", agent.MotiuRisc(r)
						}
						kind, what, command = r.Kind, r.What, a.Command
					}
				}
			}
			// Fer pública per primer cop una web amb nom és una decisió de la
			// persona (B11), també en mode autònom; les actualitzacions, no.
			publicFirst := false
			if (decision == "allow" || decision == "ask") && name == "publish" {
				if need, where := s.webNeedsPublicDecision(argsJSON); need {
					publicFirst = true
					decision, reason, kind = "ask", publishPublicReason, "publish_public"
					what = strings.TrimSpace("publish public " + where)
				}
			}
			// Obrir un túnel posa un servei a internet: és decisió de la
			// persona, també amb poders de servidor (abans passava sol). Tancar-lo
			// o consultar-lo, no.
			if name == "tunnel" && decision != "deny" {
				switch tunnelAction(argsJSON) {
				case "start":
					decision, reason, kind = "ask", "tunnel: puts a service on the internet", "public"
					what = strings.TrimSpace("tunnel " + windAskArgsHint(argsJSON))
				case "stop", "list", "status", "logs":
					decision, reason = "allow", "tunnel: closing or checking"
				}
			}
			// «Sempre en aquest projecte»: ja ho vas permetre per a aquesta
			// carpeta (també des de Codi). Mai per a les portes dures.
			if decision == "ask" && interactive && !publicFirst && name != "tunnel" &&
				!windRuleHardGate(name, argsJSON, scope.workspace) &&
				s.permisRecordat(scope.workspace, agent.Sig(name, argsJSON)) {
				return "allow", "remembered for this project"
			}
			// Una baixada del mateix servidor que la persona ja ha aprovat fa
			// poc passa sense tornar a preguntar (windGrantTTL).
			grantKey := windGrantKey(s.remindOwner(), kind, command)
			if decision == "ask" && windGranted(grantKey, time.Now()) {
				return "allow", "approved by the user a moment ago"
			}
			// Dins d'un encàrrec, instal·lar o baixar es demana una vegada:
			// la persona ho ha aprovat per a tota la tasca (winds_encarrec.go).
			taskEnc := windEncarrecOf(ctx)
			if decision == "ask" && taskEnc.granted(kind, command) {
				return "allow", "approved by the user for this task"
			}
			if decision == "ask" {
				// Navegador: la targeta diu en paraules què farà i on («Clic a
				// «Accepta les galetes» (botó) a exemple.com»), no la ref
				// interna de l'element (e142), que no diu res a la persona.
				if what == "" && name == "browser" {
					what = agent.BrowserAskReason(s.id, argsJSON, "", s.tr("ca", "en") == "en")
					if strings.HasPrefix(reason, agent.BrowserAskPrefix) {
						reason = s.tr("Actua sobre una pàgina web en nom teu.", "Acts on a web page on your behalf.")
					}
				}
				if what == "" {
					what = strings.TrimSpace(name + " " + windAskArgsHint(argsJSON))
				}
				if canAsk {
					if ok, msg := s.windApproveCall(ctx, emit, name, argsJSON, kind, what, reason); ok {
						if publicFirst {
							grantWebPublic(s.remindOwner(), s.webArgName(argsJSON))
						}
						taskEnc.grant(kind)
						windGrant(grantKey, time.Now())
						return "allow", "approved by the user"
					} else {
						return "deny", msg
					}
				}
				requiresApproval = true
				skipped = append(skipped, reason)
				return "deny", notRun + " (" + reason + ")"
			}
			return decision, reason
		},
	}
	// El que la persona ha canviat als documents vius, com als torns de Codi.
	if nota, marca := s.windNotaDocs(ctx, scope.workspace); nota != "" {
		loop.Step = ambNotaDocs(loop.Step, nota, marca)
	}
	if spot != nil {
		loop.Lot = spot.setHist
		loop.Pausa = func() error {
			if spot.parkedRec() != nil {
				return errWindParked
			}
			return nil
		}
	}
	// Encàrrec durable: cada pas queda desat a disc (abans i després del lot)
	// i l'última ronda tampoc no tanca amb un resum: la feina continua en
	// segon pla des d'on era (winds_encarrec.go).
	enc := windEncarrecOf(ctx)
	if enc != nil && !planTurn {
		prevLot := loop.Lot
		loop.Lot = func(h []llm.Message) {
			if prevLot != nil {
				prevLot(h)
			}
			enc.checkpoint(h)
		}
		loop.DespresLot = enc.checkpoint
		// Hores de feina: amb finestres d'1M no es podaria mai i cada crida
		// enviaria centenars de milers de tokens. L'encàrrec poda les sortides
		// velles per sota d'un sostre fix; l'estat viu al seu registre.
		if loop.Finestra > encarrecMaxWindow {
			loop.Finestra = encarrecMaxWindow
		}
	} else {
		enc = nil
	}
	resuming := windResumeOf(ctx) != nil && len(prev) > 0 && len(prev[0]) > 0
	var out string
	var err error
	// Torn interactiu (xat del vent, colla): no hi ha cap UI d'aprovació i
	// la persona ha demanat una feina. Si el pressupost de passos s'esgota
	// a mig treball, no es tanca amb un resum: es reprèn sol amb pressupost
	// nou, com fan els agents que no pregunten (Claude Code, Codex). Només
	// l'última ronda sintetitza, perquè mai no quedi un torn sense resposta.
	rounds := windAutoContinues
	if !interactive {
		rounds = 0
	}
	first := true
	retried := false
	for round := 0; ; round++ {
		// Cada ronda té el seu temps (winds_clock.go): una feina llarga amb un
		// model lent no es talla per haver fet bé les rondes anteriors.
		windClockNewRound(ctx)
		last := round >= rounds
		loop.SenseTancarPassos = interactive && (!last || enc != nil)
		switch {
		case first && resuming:
			out, _, err = loop.Repren(ctx, prev[0])
		case first && len(prev) > 0 && len(prev[0]) > 0:
			out, _, err = loop.Continua(ctx, prev[0])
		case first && len(windPromptOf(ctx)) > 0:
			out, _, err = loop.RunMessages(ctx, windPromptOf(ctx))
		case first:
			out, _, err = loop.Run(ctx, brief)
		default:
			// Auto-continuació: no hi ha cap resposta parcial ni s'està
			// explorant, així que no es diu res al model (Loop.Segueix).
			out, _, err = loop.Segueix(ctx)
		}
		first = false
		if errors.Is(err, errWindParked) {
			break
		}
		if err != nil {
			// Caiguda passatgera del proveïdor abans de fer res: un reintent.
			if !retried && !errors.Is(ctx.Err(), context.Canceled) && ctx.Err() == nil && motiuPassatger(err.Error()) {
				retried = true
				// Si encara no havia fet res, es torna a fer la mateixa
				// crida: dir-li «continua on ho havies deixat» a un model
				// petit que no ha començat el confon.
				if !windLoopDidWork(loop.Hist) {
					first = true
				}
				continue
			}
			break
		}
		// Un torn que no semblava una feina («afegeix-hi una secció») però que
		// ha omplert totes les rondes menys l'última: abans l'última el tancava
		// amb un resum a mitges. Ara es fa encàrrec i continua en segon pla des
		// d'aquí, com si ho hagués estat des del principi.
		if loop.Esgotat && !last && round+1 >= rounds && enc == nil && !planTurn && ctx.Err() == nil {
			if escalate := windEscalateOf(ctx); escalate != nil && windLoopDidWork(loop.Hist) {
				if enc = escalate(loop.Hist); enc != nil {
					enc.checkpoint(loop.Hist)
					break
				}
			}
		}
		if !loop.Esgotat || last || ctx.Err() != nil {
			break
		}
	}
	// Do not depend on a model to relay a skipped action honestly: one short
	// line with what was not run (not a wall of text that reads as a crash).
	if requiresApproval {
		if note := windSkippedNote(s.cfg != nil && s.cfg.Lang() == "en", skipped); note != "" {
			out = strings.TrimSpace(out) + "\n\n" + note
		}
	}
	res := exploracio{text: strings.TrimSpace(out), parcial: loop.Parcial, motiu: loop.Motiu, hist: loop.Hist, esgotat: enc != nil && loop.Esgotat}
	temps.mu.Lock()
	res.temps = tempsTorn{passos: temps.passos, model: temps.model, eines: temps.eines, perEina: temps.perEina}
	temps.mu.Unlock()
	return res, err
}

// windToolExec executa una eina d'un torn de vent. Els tests el substitueixen
// per comptar quantes vegades s'aplica un efecte.
var windToolExec = agent.ExecCtx

// planBrief munta la consigna d'exploració amb memòria del projecte.
func (s *Server) planBrief(task string) string {
	return agent.PlanBrief(s.cwd, task, s.cfg.Lang())
}

// handlePlan explora en read-only i torna el pla (sense actuar).
func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		Task string `json:"task"`
		// Continue reprèn l'última exploració parcial amb pressupost nou i
		// la conversa intacta (el botó «Continua explorant»).
		Continue bool `json:"continue"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (strings.TrimSpace(req.Task) == "" && !req.Continue) {
		http.Error(w, "tasca buida", 400)
		return
	}
	s.mu.Lock()
	if s.agentBusy || s.jobRunning || s.planRunning {
		s.mu.Unlock()
		http.Error(w, "agent ocupat: torna-ho a provar", 409)
		return
	}
	prevHist, prevTask := s.planHist, s.planTask
	if req.Continue && len(prevHist) == 0 {
		s.mu.Unlock()
		http.Error(w, "no hi ha cap exploració per continuar", 409)
		return
	}
	s.planRunning = true
	prog := &planProgress{start: time.Now()}
	s.planProg = prog
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.planRunning = false
		s.mu.Unlock()
	}()
	defer func() {
		if rec := recover(); rec != nil {
			http.Error(w, fmt.Sprintf("exploració interrompuda: %v", rec), 500)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	task := strings.TrimSpace(req.Task)
	var res exploracio
	var err error
	// El pla és una feina de lectura llarga: el pressupost de sortida del
	// rol (sovint 1.024 tokens) tallava el pla a mitges, com passava al torn
	// de codi abans que el motor l'ampliés.
	s.mu.Lock()
	p, role := s.roleRef()
	s.mu.Unlock()
	role.MaxTokens = maxTokensPerTorn(agent.ModePlan, role, agent.Window(s.cfg, role))
	ctx = withPlanProgress(withPlanTurn(ctx), prog)
	if req.Continue {
		task = prevTask
		res, err = s.runReadOnlyLoopForRole(ctx, "", agent.PassosPla(s.cfg.Agent.MaxSteps), p, role, prevHist)
	} else {
		// Regles al system i la tasca com a missatge d'usuari (abans, un sol bloc).
		msgs := []llm.Message{{Role: "system", Content: agent.PlanSystemPrompt(s.cwd, s.cfg.Lang())}, {Role: "user", Content: task}}
		res, err = s.runReadOnlyLoopForRole(withWindPrompt(ctx, msgs), s.planBrief(task), agent.PassosPla(s.cfg.Agent.MaxSteps), p, role)
	}
	s.mu.Lock()
	s.planHist, s.planTask = res.hist, task
	s.mu.Unlock()
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	plan := res.text
	if plan == "" {
		http.Error(w, "exploració buida", 502)
		return
	}
	// La tasca torna amb el pla: «Executa el pla» l'envia a l'agent junt amb
	// el pla (abans només el pla, i l'agent no sabia què es volia aconseguir).
	out := map[string]any{"plan": plan, "task": task}
	if res.parcial {
		// Parcial: el pressupost (o el model) s'ha acabat abans que el pla.
		// La UI ho marca i ofereix continuar.
		out["partial"] = true
		out["partial_reason"] = res.motiu
		out["max_steps"] = agent.PassosPla(s.cfg.Agent.MaxSteps)
	}
	// Crític del pla (plan.critic, per defecte on): problemes, no un pla nou.
	if c := s.planCritic(ctx, task, plan); c != nil {
		out["critic"] = c
	}
	writeJSON(w, out)
}

type planTurnKey struct{}

func withPlanTurn(ctx context.Context) context.Context {
	return context.WithValue(ctx, planTurnKey{}, true)
}

func isPlanTurn(ctx context.Context) bool { v, _ := ctx.Value(planTurnKey{}).(bool); return v }

// planNotRun és el que rep el model quan prova una eina que no és de lectura
// durant el Pla (abans rebia el missatge dels vents, que parla de carpetes de
// projecte i de l'eina app).
const planNotRun = "NOT AVAILABLE IN PLAN MODE: exploring is read-only. Do not retry; use read, grep, glob or symbols, and put the change in the plan as a step instead."

// planSpecs: només les eines de lectura (el Pla no pot escriure ni executar).
func planSpecs() []llm.ToolSpec {
	var out []llm.ToolSpec
	for _, t := range agent.SpecsAll() {
		if agent.IsReadOnlyTool(t.Name) {
			out = append(out, t)
		}
	}
	return out
}

// windRisky és tools.Risky per als vents: esborrar dins de la seva carpeta de
// projectes (~/gregal/projectes) també és feina pròpia, encara que el projecte
// obert sigui un altre. Sense això, «cd ~/gregal/projectes/web && rm x» demanava
// permís (des que Risky segueix els cd). Instal·lar, baixar o tocar serveis
// continuen demanant-lo sempre, i esborrar la carpeta sencera també.
func windRisky(cmd, workspace, projectes, home string) (tools.Risk, bool) {
	r, risky := tools.Risky(cmd, workspace, home)
	if risky && r.Kind == "delete" && projectes != "" {
		if _, again := tools.Risky(cmd, projectes, home); !again {
			return tools.Risk{}, false
		}
	}
	// La carpeta de proves del vent (windScratchDir): el que hi deixa (una
	// còpia per comparar, un script per reproduir un error) ho pot esborrar
	// sense preguntar. Abans el torn acabava en una targeta per esborrar
	// /tmp/baseline, ja amb la feina feta, i la resposta es perdia.
	if risky && r.Kind == "delete" {
		if _, again := tools.Risky(cmd, windScratchDir(), home); !again {
			return tools.Risk{}, false
		}
	}
	return r, risky
}

// windScratchDir és on un vent posa el que és d'usar i llençar quan treballa
// en un projecte que ja existeix: fora del projecte, i esborrable sense permís.
func windScratchDir() string { return filepath.Join(os.TempDir(), "gregal-scratch") }

// tunnelAction: l'acció d'una crida a l'eina tunnel.
func tunnelAction(argsJSON string) string {
	var a struct {
		Action string `json:"action"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	return strings.ToLower(strings.TrimSpace(a.Action))
}

// windProjectesPolicy: si l'eina escriu dins la carpeta de projectes dels vents
// (ruta absoluta), una còpia de la política amb aquella carpeta com a projecte;
// si no, la mateixa. Tot «deny» i les eines destructives continuen igual.
func windProjectesPolicy(pol *agent.Policy, name, argsJSON string) *agent.Policy {
	pd := projectesDir()
	if pol == nil || pd == "" {
		return pol
	}
	tp := agent.ToolPath(name, argsJSON)
	// publish i app porten la carpeta a «dir», no a «path»: sense això, una
	// web feta a ~/gregal/projectes demanava permís per publicar-la des del
	// mòbil (on ningú no el pot donar a temps).
	if tp == "" && (name == "publish" || name == "app") {
		var a struct {
			Dir string `json:"dir"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &a)
		tp = strings.TrimSpace(a.Dir)
	}
	// Una ordre que treballa a la carpeta de projectes («cd …/projectes/web &&
	// npm install») hi té el projecte: la resta de controls (ordres perilloses,
	// escriure fora) es fan contra aquesta carpeta.
	if tp == "" && (name == "bash" || name == "bash_background") {
		var a struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &a)
		if ordreAProjectes(a.Command, pd) {
			cp := *pol
			cp.ProjectDir = pd
			return windProjectesAccess(&cp, pd)
		}
	}
	if tp == "" || !filepath.IsAbs(tp) || !agent.InsideProject(pd, tp) {
		return pol
	}
	cp := *pol
	cp.ProjectDir = pd
	return windProjectesAccess(&cp, pd)
}

// windScratchPolicy: la mateixa política amb la carpeta de proves del vent com
// a projecte, si l'eina hi treballa (una ruta absoluta a dins o una ordre que
// hi fa cd). Si no, torna pol.
func windScratchPolicy(pol *agent.Policy, name, argsJSON string) *agent.Policy {
	sd := windScratchDir()
	if pol == nil {
		return pol
	}
	in := false
	if name == "bash" || name == "bash_background" {
		var a struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal([]byte(argsJSON), &a)
		in = ordreAProjectes(a.Command, sd)
	} else if tp := agent.ToolPath(name, argsJSON); tp != "" && filepath.IsAbs(tp) {
		in = agent.InsideProject(sd, tp)
	}
	if !in {
		return pol
	}
	_ = os.MkdirAll(sd, 0o755)
	cp := *pol
	cp.ProjectDir = sd
	cp.AskEdits = false
	return &cp
}

// ordreAProjectes diu si una ordre de shell treballa a la carpeta de projectes,
// l'escrigui com l'escrigui el model: C:\Users\…, C:/Users/…, /c/Users/… (Git
// Bash), ~/gregal/projectes o $HOME/gregal/projectes. Abans només hi comptava
// la primera forma, i `cd ~/gregal/projectes/joc && echo x > notes.txt`
// demanava permís. Només tria contra quina carpeta es jutja l'ordre: escriure
// fora d'aquella carpeta continua preguntant.
func ordreAProjectes(cmd, pd string) bool {
	norm := func(p string) string { return strings.ToLower(filepath.ToSlash(p)) }
	base := strings.TrimRight(norm(pd), "/")
	if base == "" {
		return false
	}
	formes := []string{base}
	if len(base) > 2 && base[1] == ':' {
		formes = append(formes, "/"+base[:1]+base[2:])
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rel, err := filepath.Rel(home, pd); err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel) {
			r := norm(rel)
			formes = append(formes, "~/"+r, "$home/"+r, "${home}/"+r)
		}
	}
	c := norm(cmd)
	for _, f := range formes {
		for i := strings.Index(c, f); i >= 0; {
			fi := i + len(f)
			if fi == len(c) || strings.ContainsRune(`/"' ;&|)`+"\t\n", rune(c[fi])) {
				return true
			}
			j := strings.Index(c[fi:], f)
			if j < 0 {
				break
			}
			i = fi + j
		}
	}
	return false
}

// localBrowserAction: l'acció del navegador només toca pàgines locals (la que
// hi ha oberta i, si n'hi ha, la que obrirà), i no és un traspàs a la persona.
// Sense cap pàgina oberta encara (el primer «batch» que obre la web que el
// vent acaba de fer), n'hi ha prou que totes les adreces del lot siguin
// locals o relatives: abans aquest primer lot sempre preguntava.
func localBrowserAction(page, argsJSON string) bool {
	var a map[string]any
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return false
	}
	if chrome, _ := a["chrome"].(bool); chrome {
		return false
	}
	switch act, _ := a["action"].(string); act {
	case "handoff", "ask_user", "":
		return false
	}
	page = strings.TrimSpace(page)
	noPage := page == "" || page == "about:blank"
	if !noPage && !loopbackURL(page) {
		return false
	}
	local := func(u string) bool {
		u = strings.TrimSpace(u)
		return loopbackURL(u) || (strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//"))
	}
	targets := 0
	for _, k := range []string{"url", "href"} {
		if u, _ := a[k].(string); strings.TrimSpace(u) != "" {
			if !local(u) {
				return false
			}
			targets++
		}
	}
	if steps, ok := a["steps"].([]any); ok {
		for _, st := range steps {
			m, _ := st.(map[string]any)
			switch act, _ := m["action"].(string); act {
			case "handoff", "ask_user":
				return false
			}
			if u, _ := m["url"].(string); strings.TrimSpace(u) != "" {
				if !local(u) {
					return false
				}
				targets++
			}
		}
	}
	// Sense pàgina oberta, el lot ha de dir on va.
	return !noPage || targets > 0
}

func loopbackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

// windLoopDidWork diu si l'historial del bucle ja té alguna resposta de
// l'assistent (text o crides): llavors un reintent ha de continuar, no
// tornar a començar.
func windLoopDidWork(h []llm.Message) bool {
	for _, m := range h {
		if m.Role == "assistant" {
			return true
		}
	}
	return false
}
