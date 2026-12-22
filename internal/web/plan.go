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
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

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
	for _, s := range []string{"timeout", "deadline exceeded", "temporar", "http 5", "http 429", "rate limit", "connection reset", "eof", "broken pipe", "overloaded", "upstream request failed"} {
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

func (t *loopTemps) addModel(d time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.passos++
	t.model += d
}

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

	events := &windLoopEvents{send: emit}

	tracer := events.trace(traceOn)
	shots := &shotBudget{}
	// Es pot preguntar a la persona? Un torn interactiu amb flux (xat o grup) la
	// té al davant: les aprovacions i preguntes s'hi publiquen i el torn
	// s'atura fins que respon (winds_ask.go). Sense flux (cor, plans, crides
	// soltes) no hi ha ningú: es continua com sempre, sense fer l'acció.
	canAsk := interactive && events.send != nil
	// Torn aparcable (xat d'un vent, o la represa d'un d'aparcat): si una
	// decisió no arriba en directe, el bucle s'atura al punt segur.
	spot := windParkOf(ctx)
	if !canAsk {
		spot = nil
	}
	// Sudo amb contrasenya segura (winds_sudo.go): la contrasenya viu només
	// en aquest torn i s'esborra en acabar.
	sudo := newWindSudoSession()
	defer sudo.close()
	var temps loopTemps
	model := windLoopModel{
		server: s, provider: p, role: role, workspace: scope.workspace,
		specs: specsNow, events: events, trace: tracer, times: &temps,
	}
	if lookup, _ := ctx.Value(windLookupKey{}).(bool); lookup && interactive && !planTurn {
		for _, spec := range specsNow() {
			if spec.Name == "web_search" {
				model.fact = true
			}
		}
	}
	runner := windLoopTools{
		server: s, workspace: scope.workspace, events: events, times: &temps,
		loader: toolLoader, sudo: sudo, canAsk: canAsk, plan: planTurn, bashDetach: bashDetach,
	}
	defer runner.sites.close()
	if interactive && !planTurn && !agent.ReadOnlyMode(scope.mode) {
		model.siteEdit = siteEditForTask(windEncarrecOf(ctx), scope.workspace)
		model.work = windEncarrecOf(ctx) != nil && model.siteEdit == nil
		runner.siteEdit = model.siteEdit
		if len(prev) != 0 {
			// A parked approval can resume before the first new model call.
			model.siteEdit.observe(prev[0])
		}
	}
	permissions := windLoopPermissions{runner: &runner, scope: scope, interactive: interactive, spot: spot, notRun: notRun}
	loop := &agent.Loop{
		MaxSteps: maxSteps,
		Lang:     s.cfg.Lang(),
		// Un vent que pot fer feina i diu què farà sense fer-ho rep un toc
		// (agent.GuiaAnunciSenseFer); el mode Pla i els torns de només lectura, no.
		GuiaAnunci: interactive && !planTurn && !agent.ReadOnlyMode(scope.mode),
		EnGuia:     func() { events.emit("phase", "thinking") },
		// Poda preventiva de sortides velles abans de desbordar la finestra.
		Finestra: agent.PromptBudget(agent.Window(s.cfg, role), role.MaxTokens),
		Step:     model.step,
		Finalize: model.finalize,
		RunTool:  tracer.wrapRunTool(work.wrap(shots.wrap(runner.run))),
		Decide: func(name, args string) (string, string) {
			return permissions.decide(ctx, name, args)
		},
	}
	// El que la persona ha canviat als documents vius, com als torns de Codi.
	if nota, marca := s.windNotaDocs(ctx, scope.workspace); nota != "" {
		loop.Step = ambNotaDocs(loop.Step, nota, marca)
	}
	if spot != nil {
		loop.Lot = spot.setHist
		loop.Pausa = func() error { return s.beforeWindBatch(ctx, spot) }
	}
	// Encàrrec durable: cada pas queda desat a disc (abans i després del lot)
	// i l'última ronda tampoc no tanca amb un resum: la feina continua en
	// segon pla des d'on era (winds_encarrec.go).
	enc := windEncarrecOf(ctx)
	if enc != nil && !planTurn {
		// El registre suma els passos en acabar el tram. Comprova també el
		// saldo abans de cada petició, incloses les verificacions i reintents.
		enc.mu.Lock()
		remaining := encarrecMaxSteps - enc.r.Steps
		enc.mu.Unlock()
		model.outOfSteps = func() bool {
			temps.mu.Lock()
			defer temps.mu.Unlock()
			return temps.passos >= remaining
		}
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
	if key, ok := windSteerKeyOf(ctx); ok && interactive && !planTurn {
		model.steer = windSteerBoxFor(key)
		runner.steer = model.steer
		loop.BeforeStep = func(h []llm.Message) []llm.Message {
			next := injectaSteer(key, h)
			if len(next) > len(h) && enc != nil {
				enc.checkpoint(next)
			}
			return next
		}
	}
	resuming := windResumeOf(ctx) != nil && len(prev) > 0 && len(prev[0]) > 0
	var out string
	var err error
	// Torn interactiu (xat del vent, colla). Si el pressupost de passos s'esgota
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
		if !loop.Esgotat || last || ctx.Err() != nil || (model.outOfSteps != nil && model.outOfSteps()) {
			break
		}
	}
	// Do not depend on a model to relay a skipped action honestly: one short
	// line with what was not run (not a wall of text that reads as a crash).
	if len(permissions.skipped) > 0 {
		if note := windSkippedNote(s.cfg != nil && s.cfg.Lang() == "en", permissions.skipped); note != "" {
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
