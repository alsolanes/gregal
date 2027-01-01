package web

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

const legacyAgentMaxTokens = 1024
const agentOutputBudget = 8192

// maxTokensPerTorn evita que una configuració antiga amb el rol chat a
// 1024 tokens talli les respostes d'un torn d'agent. Només promociona el
// valor heretat exacte; qualsevol altre límit configurat explícitament es
// conserva. El màxim és un quart de la finestra per deixar espai al prompt.
func maxTokensPerTorn(mode string, role config.Role, window int) int {
	if mode == agent.ModeChat || role.MaxTokens != legacyAgentMaxTokens {
		return role.MaxTokens
	}
	ceiling := window / 4
	if ceiling <= role.MaxTokens {
		return role.MaxTokens
	}
	if ceiling < agentOutputBudget {
		return ceiling
	}
	return agentOutputBudget
}

// scoutEnParallel diu si l'investigador d'inici de torn ha de córrer ALHORA
// que el coordinador en lloc d'abans.
//
// Mesurat amb el model local (una sola ranura a llama.cpp): en paral·lel la
// mateixa pregunta va passar de 58 s a 2m18s — el scout i el coordinador es
// disputen el motlle i es trepitgen el prefix cache, i el coordinador, sense
// el brief a la primera volta, explora el doble. Amb un proveïdor que pot
// servir crides concurrents (núvol) sí que estalvia el temps del brief.
//
// cfg és la config DEL TORN (amb el rol code triat), no la global: si
// l'usuari tria un model propi i el rol code del config és al núvol, el que
// compta és on corren els fills d'aquest torn.
func (s *Server) scoutEnParallel(cfg *config.Config, mode string) bool {
	if mode == agent.ModeInspect {
		return false
	}
	if !cfg.ScoutParallelOn() {
		return false
	}
	return agent.ParallelSubagents(cfg) > 1
}

// conduirTorn fa córrer el torn d'agent de la web sobre el motor compartit
// (agent.Torn), com el TUI, Telegram i el headless.
//
// Fins al 2026-09-28 la web tenia un bucle propi a runTurn, de 400 línies,
// que duplicava el del motor. Aquell dia es va veure el cost: les
// proteccions contra els bucles llargs (topall interactiu d'ampliacions,
// ratxa de comprovacions vermelles, síntesi honesta) van arribar al motor
// però no a la web, i la web i el desktop podien cremar fins a 25 trossos
// de passos amb la suite vermella. Ara la política del bucle viu en un sol
// lloc; aquí només hi ha l'E/S de la web: text en directe, aprovacions i
// preguntes que esperen la UI, checkpoints autònoms i els events SSE que
// el frontend espera (index.html onRunEvent, app/runs.js durableToAgent).
//
// Torna la resposta final i l'historial del torn amb el system (per al
// cost).
func (s *Server) conduirTorn(runCtx context.Context, task, mode, roleName string, p config.Provider, role config.Role, maxSteps int, workspace string, pol *agent.Policy, emit func(string, any)) (string, []llm.Message, error) {
	s.mu.Lock()
	sys := s.sysPromptAmb(mode, workspace)
	convo := append([]llm.Message(nil), s.convo...)
	s.mu.Unlock()
	// Amb un model triat, el revisor, el crític i els subagents també el fan servir.
	cfg := s.cfgFor(role)
	window := agent.Window(cfg, role)
	generation, _ := runCtx.Value(workshopRunKey{}).(uint64)
	originalMaxTokens := role.MaxTokens
	role.MaxTokens = maxTokensPerTorn(mode, role, window)
	if role.MaxTokens != originalMaxTokens {
		emit("status", map[string]string{"message": fmt.Sprintf(s.tr("Pressupost de sortida de l'agent ampliat a %d tokens (el límit antic de 1024 era insuficient).",
			"Agent output budget raised to %d tokens (the old 1024 limit was too low)."), role.MaxTokens)})
	}
	if mode != agent.ModeChat {
		// El text surt mentre el model l'escriu. Retenir-lo fins al final de
		// la crida (per poder refer un flux tallat) feia que la resposta
		// arribés de cop; ara l'intent es refà igual i s'avisa perquè la
		// pantalla retiri el que ja havia ensenyat.
		runCtx = llm.WithStreamRestart(runCtx, func() { emit("steer_restart", map[string]string{}) })
	}

	// think: no del rol (fins ara la web l'ignorava) i comptador de tokens
	// reals: el topall de cost autònom en depèn.
	runCtx = llm.WithThink(runCtx, role.Think)
	runCtx = agent.WithTurnMode(runCtx, mode)
	// Compactar oblida només les lectures d'aquesta sessió, no les de totes.
	runCtx = agent.WithSeguimentSessio(runCtx, s.id)
	uso := llm.UsageFrom(runCtx)
	if uso == nil {
		uso = &llm.UsageMeter{}
		runCtx = llm.WithUsage(runCtx, uso)
	}
	// Les comparacions surten amb les fotos i els logos posats, un sol cop:
	// el que es veu (assistant) i el que es desa (la resposta) és el mateix.
	cardsIn, cardsOut := "", ""
	cards := func(t string) string {
		if t != cardsIn {
			cardsIn, cardsOut = t, s.codeCompareImages(t)
		}
		return cardsOut
	}
	// Bind children to this session's model/config, not the last Server
	// that installed the process-global delegate runner.
	s.mu.Lock()
	delegateCfg := *cfg
	delegateCfg.Roles = maps.Clone(cfg.Roles)
	delegateCfg.Providers = maps.Clone(s.cfg.Providers)
	delegateCfg.Roles["code"] = role
	runCtx = agent.WithDelegateRunner(runCtx, &delegateCfg, s.client)
	if s.activity != nil && generation == s.workshopSeq {
		s.activity.Model = role.Model
	}
	s.mu.Unlock()
	var delegateEmitMu sync.Mutex
	runCtx = agent.WithDelegateHook(runCtx, func(event agent.DelegateEvent) {
		delegateEmitMu.Lock()
		defer delegateEmitMu.Unlock()
		s.noteDelegate(generation, event)
		emit("delegate", event)
	})

	// Subagents en mode code fora d'un worktree: cada canvi passa pel
	// mateix approve_request que el pare (recordat i permissiu inclosos).
	runCtx = agent.WithDelegateApprover(runCtx, func(ctx context.Context, call llm.ToolCall, reason string) bool {
		sig := agent.Sig(call.Function.Name, call.Function.Arguments)
		if s.permissiveNow() || s.recordat(workspace, call.Function.Name, call.Function.Arguments) {
			return true
		}
		// «Edicions automàtiques» ja cobreix el que escriu dins del workspace.
		if s.edicioAutoAprovada(call.Function.Name, call.Function.Arguments, workspace, reason) {
			return true
		}
		if s.autoReviewNow() && mode != agent.ModeAutonomous {
			d := agent.Review(ctx, s.client, cfg, agent.ReviewRequest{Task: task, Mode: mode, Dir: workspace, Call: call, Reason: reason})
			delegateEmitMu.Lock()
			emit("review", map[string]string{"id": call.ID, "name": call.Function.Name, "decision": d.Decision, "reason": d.Reason})
			delegateEmitMu.Unlock()
			switch d.Decision {
			case agent.ReviewAllow:
				return true
			case agent.ReviewDeny:
				return false
			}
		}
		ok, _ := s.waitApproval(ctx, func(ev string, v any) {
			delegateEmitMu.Lock()
			defer delegateEmitMu.Unlock()
			emit(ev, v)
		}, call.ID, call.Function.Name, call.Function.Arguments, sig, mode != agent.ModeAutonomous)
		return ok
	})

	runCtx = agent.WithHookScope(runCtx, s.id, workspace)
	// Investigador d'inici de torn (agent/scout.go): un fill real de només
	// lectura investiga abans del primer pas i el seu resum entra a la
	// tasca. Si falla, el torn continua igual.
	respondreAl := 0
	var scoutResults chan string
	var scoutBrief string
	android, _ := runCtx.Value(androidClientKey{}).(bool)
	if hint := agent.FocusHint(mode, task, android); hint != "" && len(convo) > 0 && convo[len(convo)-1].Role == "user" {
		convo[len(convo)-1].Content += "\n\n[" + hint + "]"
	}
	scout := agent.ScoutWantedIn(&delegateCfg, mode, task, workspace)
	if scout {
		if !s.scoutEnParallel(&delegateCfg, mode) {
			// Mode inspect (el resum ÉS la resposta), scout_parallel: off, o
			// proveïdor d'una sola ranura: el torn l'espera, com sempre.
			var ambResum bool
			convo, ambResum = s.runScout(runCtx, &delegateCfg, generation, mode, task, workspace, convo, maxSteps, uso, role.Provider, emit)
			if ambResum && mode == agent.ModeInspect {
				respondreAl = agent.ExploreRespondreAl
			}
		} else {
			// Feina de codi: el coordinador arrenca ja i el brief entra al
			// torn quan l'investigador acaba. Abans,
			// el torn s'esperava 45-57 s (71-87% del total) a tenir-lo.
			scoutCtx, tallaScout := context.WithCancel(runCtx)
			defer tallaScout() // en acabar el torn, el scout es talla
			log.Printf("scout: engegat en paral·lel amb el coordinador")
			scoutResults = make(chan string, 1)
			go s.scoutAlDarrere(scoutCtx, scoutResults, &delegateCfg, &delegateEmitMu, generation, mode, task, workspace, maxSteps, uso, role.Provider, emit)
		}
	} else {
		log.Printf("scout: saltat (%s)", agent.ScoutReason(&delegateCfg, mode, task, workspace))
	}
	var lookup *windToolLoader
	// Use local inference optimizations for a self-hosted model behind
	// HTTPS too. This does not confer any network or image permissions.
	localModel := (p.Local == nil || *p.Local) && llm.LocalProfileApplies(p.BaseURL)
	lazy := mode == agent.ModeCode && localModel && !s.cfg.CompactFor(role) && !strings.EqualFold(strings.TrimSpace(role.Prompt), "full")
	if lazy {
		if pol == nil {
			pol = agent.DefaultPolicy()
		}
		cp := *pol
		cp.ToolLookup = true
		pol = &cp
	}
	follow := followFor(runCtx)
	quality := reviewForTurn(runCtx, task, mode, workspace, convo)
	delivery := scopedDelivery(runCtx, task, mode, workspace)
	visuals := visualProgress{workspace: workspace, localModel: localModel}
	defer func() {
		if runCtx.Err() == nil {
			visuals.flushLatest(emit)
		}
	}()
	// Keep one budget across steering, even if the user disables and
	// later re-enables generation. A hidden tool must also be unavailable
	// to calls emitted from an older menu.
	var providerArt, art *projectArt
	refreshArt := func() {
		art = nil
		if quality == nil {
			return
		}
		if quality.visual && !quality.noArt && !disabledCodeTool(pol, "local_art") {
			if providerArt == nil {
				providerArt = s.projectArt(workspace)
			}
			art = providerArt
			if art != nil {
				art.poses.Store(quality.gameScene())
			}
		}
		quality.localArt = art != nil
	}
	refreshArt()
	reader := func(ctx context.Context, h []llm.Message) (string, error) {
		wait := 90 * time.Second
		if follow != nil && localModel {
			wait = 3 * time.Minute
		}
		if until, ok := ctx.Deadline(); ok {
			wait = min(wait, time.Until(until)-30*time.Second)
		}
		tokens := 1600
		if h[0].Content == scenePointRule || h[0].Content == poseRule {
			wait = min(wait, 25*time.Second)
			tokens = 384
		}
		check, cancel := context.WithTimeout(ctx, wait)
		defer cancel()
		msg := s.tr("Reviso el resultat amb l’encàrrec original…", "Checking the result against the original request…")
		if h[0].Content == scenePointRule {
			msg = s.tr("Situo els objectes de l’escena…", "Locating objects in the scene…")
		} else if h[0].Content == poseRule {
			msg = s.tr("Reviso la postura durant l’acció…", "Checking the character’s pose during the action…")
		} else if strings.HasPrefix(h[0].Content, artReview) {
			msg = s.tr("Reviso la composició i la llegibilitat de la primera vista…", "Checking composition and readability of the first view…")
		} else if strings.HasPrefix(h[0].Content, technicalPlan) {
			msg = s.tr("Preparo el pla tècnic i les proves…", "Planning the implementation and tests…")
		}
		emit("status", map[string]string{"message": msg})
		target := cfg.PrimTarget(p, role)
		text, err := s.client.Chat(llm.WithThink(check, "no"), target.BaseURL, target.APIKey, target.Model, h, 0, tokens)
		if err != nil && check.Err() != nil {
			return "", check.Err()
		}
		return text, err
	}
	torn := agent.NouTorn(agent.OpcionsTorn{
		Cfg: cfg, Pol: pol, Mode: mode, Tasca: task, MaxSteps: maxSteps, Usage: uso,
		Ctx: runCtx, Sessio: s.id, Workspace: workspace, RespondreAl: respondreAl,

		Hist:             convo,
		LocalCode:        lazy,
		LocalVisual:      quality != nil && quality.visual && localModel,
		GameContinuation: quality != nil && quality.gameFollowup,
		SysPrompt:        func() string { return sys },
		Finestra: func() (int, int) {
			return agent.Window(s.cfg, role), agent.Budget(s.cfg, role)
		},
		Rol: func() (string, string) { return role.Provider, role.Model },
		Recordat: func(name, args string) bool {
			return s.recordat(workspace, name, args)
		},
		AutoAprova: s.permissiveNow,
		// Mode auto-review: el revisor decideix abans de molestar ningú.
		Revisor: agent.NewReviewer(s.client, cfg, s.autoReviewNow),
		// La primera publicació pública d'una web pregunta sempre, com als vents.
		PortaDura: s.codiPortaDura,
		// Apostes laterals (agent.bets: side).
		Aposta:  agent.ApostaLateral(s.client, cfg, workspace),
		Decisio: agent.DecisioHook(s.client, cfg, workspace),
		// La checklist és de la sessió (execTool intercepta todowrite), no
		// la global del procés: amb dues pestanyes es trepitjaven.
		Todos: func() []tools.TodoItem {
			s.mu.Lock()
			defer s.mu.Unlock()
			return append([]tools.TodoItem(nil), s.todo...)
		},
		// La finestra real que diu el proveïdor queda al rol de la sessió,
		// com feia el bucle antic.
		AprenFinestra: func(w int) {
			role.ContextWindow = w
			s.mu.Lock()
			unlockCfg := bloquejaConfig(s.cfg)
			if rc, ok := s.cfg.Roles[roleName]; ok {
				rc.ContextWindow = w
				s.cfg.Roles = ambClau(s.cfg.Roles, roleName, rc)
			}
			unlockCfg()
			s.mu.Unlock()
		},
	})
	histAmbSys := func() []llm.Message {
		return append([]llm.Message{{Role: "system", Content: sys}}, torn.Hist...)
	}
	onFallback := func(model string) {
		s.mu.Lock()
		if s.activity != nil && generation == s.workshopSeq {
			s.activity.Model = model
		}
		s.mu.Unlock()
		emit("fallback", map[string]string{"model": model})
	}

	// La UI aparella cada targeta d'eina amb el seu resultat per l'ordre
	// d'arribada (tool_call empeny, tool_result/blocked treu). El motor
	// anuncia totes les crides d'un pas de cop i en resol algunes més
	// tard (aprovacions), així que aquí cada tool_call s'emet just abans
	// del seu resultat o de la seva aprovació, amb l'id per no repetir-lo.
	type crida struct{ nom, args string }
	anunciades := map[string]crida{}
	emeses := map[string]bool{}
	emetCrida := func(id, nom, args string) {
		if emeses[id] {
			return
		}
		emeses[id] = true
		emit("tool_call", map[string]string{"id": id, "name": nom, "args": args})
	}
	pinta := func(evs []agent.Event) {
		for _, e := range evs {
			// Aposta resolta: xip a la fila de l'eina (index.html, ev bet).
			if e.Aposta != nil {
				emit("bet", betPayload(e.ID, *e.Aposta))
				continue
			}
			// Decisió del revisor automàtic: la targeta de l'eina surt abans
			// i la decisió hi queda com una fila compacta (event review).
			if e.Revisio != nil {
				if c, ok := anunciades[e.ID]; ok {
					emetCrida(e.ID, c.nom, c.args)
				}
				emit("review", map[string]string{"id": e.ID, "name": e.Eina, "decision": e.Revisio.Decision, "reason": e.Revisio.Reason})
				if e.Revisio.Decision == agent.ReviewDeny {
					emit("blocked", map[string]string{"id": e.ID, "reason": agent.ReviewNote(*e.Revisio)})
				}
				continue
			}
			switch e.Tipus {
			case agent.EvCrida:
				anunciades[e.ID] = crida{e.Eina, e.EinaArgs}
			case agent.EvResultat:
				// Només els que el motor resol sense executar (bloquejada,
				// repetida, ajornada, pregunta malformada): els de les
				// execucions ja els emet aquest conductor amb la sortida.
				c, ok := anunciades[e.ID]
				if e.ID == "" || !ok || e.Executada {
					continue
				}
				emetCrida(e.ID, c.nom, c.args)
				switch {
				case e.Clau == "app.repetida":
					emit("tool_result", map[string]string{"id": e.ID, "name": c.nom, "output": agent.DoomGuide})
				case strings.HasPrefix(e.Text, "bloquejada: "):
					emit("blocked", map[string]string{"id": e.ID, "reason": strings.TrimPrefix(e.Text, "bloquejada: ")})
				default:
					emit("tool_result", map[string]string{"id": e.ID, "name": c.nom, "output": e.Text})
				}
			case agent.EvResposta:
				emit("assistant", map[string]string{"text": cards(e.Text)})
			case agent.EvNota, agent.EvAvis:
				text := strings.TrimSpace(e.MissatgeEn(s.tr("ca", "en")))
				switch {
				case e.Clau == "est.cancellat":
					// La UI ja ha pintat el Denegat a la targeta.
				case e.Clau == "compact.fet" && len(e.Args) >= 2:
					emit("compact", map[string]any{"abans": e.Args[0], "despres": e.Args[1]})
					emit("status", map[string]string{"message": text})
				case e.Text == agent.AvisEinaText:
					emit("tool_text", map[string]string{"message": agent.AvisEinaText})
				case e.Clau == "app.ratxaVermella":
					emit("status", map[string]string{"message": "Comprovació vermella repetida: " + text})
				case text != "":
					emit("status", map[string]string{"message": text})
				}
			}
			// EvError: el torn mort surt per OrdreError; una síntesi
			// fallida acaba sense resposta i té el seu text a sota.
			// EvDiff: la web no el pinta.
		}
	}

	// Senyal de vida del torn (event `progress`): fase, estat i comptadors
	// de la crida al model en curs.
	progres := nouProgresTorn(emit)
	// Les crides al model, la compactació i el checkpoint són les de tots
	// els conductors (agent/conductor.go); aquí hi ha el que és de la web.
	cond := &agent.Conductor{Client: s.client, Cfg: cfg, Torn: torn, Dir: workspace,
		Rol:        func() (config.Provider, config.Role) { return p, role },
		OnFallback: onFallback,
		OnEspera: func(espera time.Duration, err error) {
			msg := s.tr("Proveïdor caigut: hi torno d'aquí a ", "Provider down: retrying in ") + espera.String()
			emit("status", map[string]string{"message": msg})
			progres.esperaModel()
		}}

	briefRequest := task
	avisatEsgotat := false
	emitPartial := func() {
		emit("steps_exhausted", map[string]any{"max": torn.Limit(), "steps": torn.Passos(), "tools": torn.Execucions(), "reason": torn.StopReason()})
	}
	// La traça viva és la que llegeix /btw mentre el torn corre.
	defer s.clearLiveTrace()
	// Els missatges escrits mentre el torn treballa (steer.go) arriben per
	// la bústia que obre el torn sencer (turnExecutor): aquí es lliuren.
	for {
		s.setLiveTrace(torn.Hist)
		if runCtx.Err() != nil {
			torn.Cancella()
			emit("error", map[string]string{"message": s.tr("torn aturat per l'usuari", "Turn stopped by the user")})
			return "", histAmbSys(), runCtx.Err()
		}
		for _, m := range s.drainSteer() {
			if torn.Interjeccio(m) {
				scoutResults, scoutBrief = nil, "" // the brief predates this correction
				if quality == nil {
					quality = newCodeReview(m, mode, follow != nil)
				} else {
					quality.steer(m)
				}
				briefRequest = m
				delivery = scopedDelivery(runCtx, m, mode, workspace)
				if follow != nil {
					follow.attempts = nil
				}
				if quality != nil && quality.visual {
					torn.EnableVisualWork(localModel, gameVisualIntent.MatchString(agent.VisualTaskText(m)))
				}
				refreshArt()
				emit("steer", map[string]string{"text": m})
			}
		}
		pas := torn.Seguent()
		pinta(pas.Events)
		state, tool := "thinking", ""
		switch pas.Ordre {
		case agent.OrdreExecuta:
			state = "tools"
			names := make([]string, 0, len(pas.Calls))
			for _, call := range pas.Calls {
				names = append(names, call.Function.Name)
			}
			tool = strings.Join(names, ", ")
		case agent.OrdreAprova, agent.OrdrePregunta:
			state, tool = "waiting", pas.Call.Function.Name
		case agent.OrdreCompacta:
			state = "compacting"
		case agent.OrdreCheckpoint, agent.OrdreSintesi:
			state = "reviewing"
		}
		s.updateWorkshop(generation, state, pas.Passos, pas.Limit, tool, "")
		s.noteUsage(generation, uso, role.Provider)
		switch pas.Ordre {
		case agent.OrdrePasModel:
			ctx := llm.WithRetryHook(runCtx, func(attempt, total int, wait time.Duration, err error) {
				s.updateWorkshop(generation, "thinking", pas.Passos, pas.Limit, "", llm.RetryNote(attempt, total, wait, err))
				emit("status", map[string]string{"message": llm.RetryNote(attempt, total, wait, err)})
				progres.esperaModel()
			})
			// Cada delta (raonament inclòs, i també en mode recuperació, on
			// el text no surt fins al final) alimenta l'event progress.
			progres.iniciModel()
			ctx = llm.WithQueueNote(ctx, func(msg string) {
				s.updateWorkshop(generation, "thinking", pas.Passos, pas.Limit, "", msg)
				emit("status", map[string]string{"message": msg})
			})
			ctx = llm.WithStreamProgress(ctx, progres.delta)
			ctx = llm.WithReasoningText(ctx, progres.raonament)
			ctx = llm.WithToolText(ctx, progres.eina)
			// Velocitat de la crida (pp/tg) per a l'indicador de la UI.
			velocitat := newSpeedProbe(uso)
			ctx = llm.WithStreamProgress(ctx, velocitat.delta)
			// Un missatge amb «interromp» talla aquesta crida (i només
			// aquesta): el pas es refà amb el missatge ja a l'historial.
			ctx, tallaPas := context.WithCancel(ctx)
			fiCrida := s.steerModelCall(tallaPas)
			specs := agent.GateSpecs(ctx, s.id, agent.SpecsForHist(mode, s.cfg.CompactFor(role), pas.Hist))
			if lazy {
				core, deferred := localCodeSpecs(specs, quality != nil && quality.visual, delivery.active(quality), pol)
				if lookup == nil {
					lookup = newWindToolLoader(deferred)
				} else {
					lookup.refreshCode(deferred)
				}
				specs = lookup.With(core)
			}
			if quality != nil && quality.visual {
				specs = codeMenuByPolicy(pol, visualTools(specs, art))
			}
			if quality.prepare(ctx, reader) {
				emit("status", map[string]string{"message": s.tr("No he rebut el pla del model. Continuo amb la pauta visual de Gregal.", "The model plan was unavailable. Continuing with Gregal’s visual guidelines.")})
			}
			selfCheck, secondReader := delivery.readers(follow, quality)
			secondReader.checkpoint(ctx, pas.Passos, pas.Limit, torn.FinalChunk(), reader)
			// Do not label internal research as a user message. It must not
			// replace the objective, reset the plan or survive the turn.
			select {
			case scoutBrief = <-scoutResults:
				scoutResults = nil
			default:
			}
			pas.Hist = agent.InjectBriefFor(pas.Hist, scoutBrief, mode)
			pas.Hist = follow.prompt(pas.Hist)
			delivery.prepare(&pas, quality, localModel)
			menu := localToolMenu(p.BaseURL, specs)
			streamText := func(tok string) { emit("token", map[string]string{"text": tok}) }
			draftStream := streamText
			hold := selfCheck.pending() || secondReader.pending()
			if hold {
				draftStream = func(string) {}
			}
			content, raonament, calls, err := cond.PasModel(ctx, pas, menu, draftStream, nil)
			if review, ok := selfCheck.check(pas.Hist, content, calls, err); ok && ctx.Err() == nil {
				history := pas.Hist
				pas.Hist = review
				content, raonament, calls, err = cond.PasModel(agent.WithStepEvidence(ctx, history), pas, menu, draftStream, nil)
				if follow.repeated(torn.Hist, calls) {
					content, calls, err = "", nil, errFollowReplay
				}
			}
			var correction string
			if err == nil && (pas.Passos < pas.Limit || !torn.FinalChunk()) {
				correction = secondReader.critique(ctx, content, calls, reader)
			}
			if hold && correction == "" && content != "" && err == nil && ctx.Err() == nil {
				streamText(content)
			}
			interromput := fiCrida()
			tallaPas()
			if interromput && runCtx.Err() == nil {
				progres.fiModel()
				emit("steer_restart", map[string]string{})
				continue
			}
			progres.fiModel()
			if correction != "" && runCtx.Err() == nil {
				torn.RequestRevision(correction)
				continue
			}
			if ev := velocitat.result(time.Now(), llm.EstimateTokens(pas.Hist)); ev != nil && err == nil {
				ev["model"] = s.cfg.PrimTarget(p, role).Model
				emit("speed", ev)
				if p, ok := ev["prompt"].(int); ok && p > 0 {
					s.lastPrompt.Store(int64(p))
				}
			}
			// El text que acompanya crides d'eina és treball, no la resposta:
			// la UI el plega i hi tanca la bombolla del pas.
			if err == nil && len(calls) > 0 && strings.TrimSpace(content) != "" {
				emit("thinking", map[string]string{"text": content})
			}
			if err == nil {
				follow.remember(calls)
			}
			pinta(torn.RepPasCapturat(content, raonament, calls, err))

		case agent.OrdreCompacta:
			progres.faseNova(faseCompacta, nil)
			room, evs := cond.Compacta(runCtx, pas, sys)
			if room.Changed() {
				emit("compact", map[string]int{"abans": room.Before, "despres": room.After})
			}
			pinta(evs)

		case agent.OrdreExecuta:
			noms := make([]string, 0, len(pas.Calls))
			for _, c := range pas.Calls {
				emetCrida(c.ID, c.Function.Name, c.Function.Arguments)
				noms = append(noms, c.Function.Name)
			}
			progres.faseNova(faseEines, noms)
			laneInfo := classifyCalls(pas.Calls)
			lane, ho := s.beginLane(generation, pas.Passos, laneInfo, "")
			if ho != nil {
				emit("handoff", handoffPayload(*ho))
			}
			if lane.Seq > 0 {
				emit("lane", lanePayload(lane))
			}
			// Each call owns one slot, including in a parallel batch.
			exitCodes := make([]string, len(pas.Calls))
			visuals.batchStart = time.Now()
			var requestedShot *shotPlan
			if quality != nil && quality.visual {
				requestedShot = visuals.requestedShot(pas.Calls, pol, mode)
			}
			// Streaming a result can narrow the scope based on a brief.
			// A new tool must wait until a model step has seen that menu.
			batchArt := art
			live := quality != nil && quality.visual
			outs := runProjectBatch(runCtx, pas.Calls, live, func(i int, c llm.ToolCall) agent.Execucio {
				if runCtx.Err() != nil {
					return agent.Execucio{Call: c}
				}
				if lookup != nil && c.Function.Name == loadToolName {
					return agent.Execucio{Call: c, Sortida: lookup.Load(c.Function.Arguments)}
				}
				toolCtx := pas.ToolContext(runCtx, c)
				if c.Function.Name == "bash" {
					toolCtx = tools.WithCommandExit(toolCtx, func(code int) { exitCodes[i] = fmt.Sprint(code) })
				}
				if c.Function.Name == "image" && quality != nil && quality.visual {
					return agent.Execucio{Call: c, Sortida: "TOOL BLOCKED: use only local_art when available for project graphics."}
				}
				if c.Function.Name == "local_art" {
					if batchArt != art {
						return agent.Execucio{Call: c, Sortida: "TOOL BLOCKED: project art availability changed. Check the current menu."}
					}
					out, imgs := batchArt.generate(toolCtx, c.Function.Arguments)
					return agent.Execucio{Call: c, Sortida: out, Imatges: imgs}
				}
				out, imgs := s.execToolCtx(toolCtx, c, workspace)
				return agent.Execucio{Call: c, Sortida: out, Imatges: imgs}
			}, func(i int, o *agent.Execucio) {
				ev := map[string]string{"id": o.Call.ID, "name": o.Call.Function.Name, "output": agent.SenseMarcaExterna(o.Sortida)}
				if exitCodes[i] != "" {
					ev["exit_code"] = exitCodes[i]
				}
				if q, changed := reviewFromBrief(quality, briefRequest, mode, workspace, *o); changed {
					quality = q
					if quality.visual {
						torn.EnableVisualWork(localModel, quality.gameFollowup)
						refreshArt()
					}
				}
				projectView := o.Call.Function.Name != "browser" || quality == nil || tools.ProjectBrowserView(pas.ToolContext(runCtx, o.Call))
				if quality != nil && quality.visual && projectView {
					visuals.add(ev, o)
					visuals.attachShot(requestedShot, ev, o)
				} else if img := toolResultImage(o.Call.Function.Name, o.Imatges); img != "" {
					ev["image"] = img
				}
				kind := ev["visual_kind"]
				if o.DeviceCapture {
					kind = "android"
				}
				if projectView {
					quality.observeResult(*o, kind, ev["exit_code"])
				} else {
					visuals.adbPath, visuals.adbFile = "", nil
				}
				emit("tool_result", ev)
				if o.Call.Function.Name == "doc" {
					s.emitDocChanged(emit, s.sessionCwd(), "", o.Call.Function.Arguments, o.Sortida)
				}
			})
			// No report or history from an interrupted batch. Any already
			// published previews belonged to completed tools.
			if runCtx.Err() != nil {
				continue
			}
			if done, ok := s.endLane(generation, lane.Seq, laneResult(laneInfo, outs)); ok {
				emit("lane", lanePayload(done))
			}
			if localModel && pas.Limit-pas.Passos >= 3 {
				for i := range outs {
					quality.locateScene(runCtx, &outs[i], reader)
					quality.checkPose(runCtx, &outs[i], reader)
				}
			}
			delivery.record(quality, outs, exitCodes)
			pinta(torn.RepExecucions(outs))

		case agent.OrdreAprova:
			c := pas.Call
			emetCrida(c.ID, c.Function.Name, c.Function.Arguments)
			forced := torn.Forcada(c.ID)
			extra := s.approvalExtra(c, torn.Motiu(c.ID), forced)
			// «Edicions automàtiques»: escriure un fitxer del workspace no
			// passa per la finestra d'aprovació; la resta, igual que abans.
			// Una confirmació forçada (una credencial) la dona la persona.
			if !forced && s.edicioAutoAprovada(c.Function.Name, c.Function.Arguments, workspace, torn.Motiu(c.ID)) {
				pinta(torn.RepAprovacio(true))
				continue
			}
			ok, caducada := s.waitApproval(runCtx, emit, c.ID, c.Function.Name, c.Function.Arguments, agent.Sig(c.Function.Name, c.Function.Arguments), mode != agent.ModeAutonomous && !forced, extra)
			if runCtx.Err() != nil {
				continue
			}
			switch {
			case ok:
				if _, public := s.codiPortaDura(c.Function.Name, c.Function.Arguments); public {
					grantWebPublic(s.remindOwner(), s.webArgName(c.Function.Arguments))
				}
				pinta(torn.RepAprovacio(true))
			case caducada:
				emit("blocked", map[string]string{"id": c.ID, "reason": s.tr("sense resposta a temps (denegat)", "no answer in time (denied)")})
				pinta(torn.RepAprovacio(false, "TOOL DENIED because the approval timed out (no answer in time). The user did NOT press Deny: propose the action again if it is still needed."))
			default:
				emit("blocked", map[string]string{"id": c.ID, "reason": s.tr("denegat per l'usuari", "denied by the user")})
				pinta(torn.RepAprovacio(false, "TOOL DENIED by the user."))
			}

		case agent.OrdrePregunta:
			c := pas.Call
			emetCrida(c.ID, c.Function.Name, c.Function.Arguments)
			q, opts, _ := tools.ParseQuestion(c.Function.Arguments)
			ans, caducada := s.waitQuestion(runCtx, emit, c.ID, q, opts)
			if runCtx.Err() != nil {
				continue
			}
			if caducada || strings.TrimSpace(ans) == "" {
				emit("tool_result", map[string]string{"id": c.ID, "name": c.Function.Name, "output": "sense resposta"})
				pinta(torn.RepPregunta("L'usuari no ha respost (temps esgotat). Continua amb el teu millor criteri sense tornar a preguntar el mateix."))
				continue
			}
			if strings.HasPrefix(ans, "text:") {
				ans = "Resposta lliure de l'usuari: " + strings.TrimSpace(strings.TrimPrefix(ans, "text:"))
			} else {
				ans = "L'usuari ha triat: " + strings.TrimSpace(ans)
			}
			emit("tool_result", map[string]string{"id": c.ID, "name": c.Function.Name, "output": ans})
			pinta(torn.RepPregunta(ans))

		case agent.OrdreAmplia:
			// Decidir si val la pena continuar és una revisió del progrés.
			progres.faseNova(faseRevisio, nil)
			evs := cond.Amplia(runCtx, pas)
			// FINAL amb el resum ja escrit: el resum és la resposta (no hi
			// haurà OrdreSintesi). L'avís va abans, com a la síntesi.
			if torn.Acabat() && torn.Esgotat() && !avisatEsgotat {
				avisatEsgotat = true
				emitPartial()
			}
			pinta(evs)

		case agent.OrdreSintesi:
			// Dir-ho abans de la síntesi: el que ve és un resum del que s'ha
			// arribat a fer, no la feina acabada.
			if torn.Esgotat() && !avisatEsgotat {
				avisatEsgotat = true
				emitPartial()
			}
			progres.faseNova(faseRevisio, nil)
			pas.Hist = quality.summary(runCtx, pas.Hist, reader)
			pinta(cond.Sintesi(runCtx, pas, func(tok string) { emit("token", map[string]string{"text": tok}) }))

		case agent.OrdreCheckpoint:
			progres.faseNova(faseRevisio, nil)
			rev, ho := s.beginLane(generation, pas.Passos, laneInfo{Role: roleReviewer, Kind: "review"}, "")
			if ho != nil {
				emit("handoff", handoffPayload(*ho))
			}
			if rev.Seq > 0 {
				emit("lane", lanePayload(rev))
			}
			nota := s.checkpointAutonom(runCtx, torn, emit, workspace)
			if done, ok := s.endLane(generation, rev.Seq, "ok"); ok {
				emit("lane", lanePayload(done))
			}
			// La línia d'estat del checkpoint ja l'ha emesa checkpointAutonom
			// (traduïda i amb el resultat): la del motor la repetiria.
			torn.RepCheckpoint(nota)

		case agent.OrdreError:
			// El mateix text a l'esdeveniment i a l'error del torn: la web
			// els compara per no repetir-lo (runs.js).
			msg := s.keylessHint(p, role.Provider, pas.Text)
			emit("error", map[string]string{"message": msg})
			return "", histAmbSys(), errors.New(msg)

		default: // OrdreAcaba (o OrdreRes, que un conductor síncron no espera)
			reply := cards(strings.TrimSpace(torn.Resposta()))
			if reply == "" {
				// La síntesi ha fallat o ha sortit buida: mai un torn en
				// blanc, que l'app no tindria res a ensenyar.
				reply = s.tr("He acabat els passos disponibles, però el model no ha pogut generar la síntesi final. Pots obrir Activitat per veure què s'ha executat.",
					"I used up the available steps, but the model could not write the final summary. Open Activity to see what was run.")
				emit("assistant", map[string]string{"text": reply})
			}
			// Proposta de notes duradores en segon pla: mai no retarda el
			// done ni s'escriu sola (vegeu memory_extras.go).
			s.queueMemorySuggestion(mode, workspace, torn.Execucions(), torn.Esgotat() || torn.Fallit(), histAmbSys())
			// Mode company: proposta de fets personals (estil Dot) també
			// en segon pla; només torns de xat amb substància.
			s.queueCompanionSuggestion(mode, histAmbSys())
			return reply, histAmbSys(), nil
		}
	}
}

// checkpointAutonom corre les comprovacions d'un checkpoint del mode
// autònom (com el headless), n'emet el resultat i torna la nota per al model.
func (s *Server) checkpointAutonom(runCtx context.Context, torn *agent.Torn, emit func(string, any), workspace string) string {
	num := torn.CheckpointNum() + 1
	checks := agent.CheckpointAutonom(runCtx, s.chosenCfg(), workspace)
	// checks sempre és una llista: els clients la recorren. review queda buit;
	// els clients encara llegeixen el dels torns antics.
	if checks == nil {
		checks = []agent.AutonomousCheck{}
	}
	emit("autonomous_checkpoint", map[string]any{"number": num, "checks": checks, "review": ""})
	emit("status", map[string]string{"message": s.resumCheckpoint(num, checks)})
	return agent.RenderCheckpoint(checks)
}

// resumCheckpoint és la línia d'estat d'un checkpoint autònom, en l'idioma
// de la sessió.
func (s *Server) resumCheckpoint(num int, checks []agent.AutonomousCheck) string {
	var fallen []string
	for _, c := range checks {
		if c.Code != 0 {
			fallen = append(fallen, c.Command)
		}
	}
	msg := fmt.Sprintf(s.tr("Checkpoint autònom %d: %d/%d comprovacions superades", "Autonomous checkpoint %d: %d/%d checks passed"), num, len(checks)-len(fallen), len(checks))
	if len(fallen) > 0 {
		msg += fmt.Sprintf(s.tr(" (fallen: %s)", " (failing: %s)"), strings.Join(fallen, ", "))
	}
	return msg
}

func retallaRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// autoEdicioEditaFitxer llista les eines que canvien un fitxer.
func autoEdicioEditaFitxer(name string) bool {
	switch name {
	case "write", "edit", "patch", "local_art", "office_edit", "office_create", "pdf_edit", "pdf_create":
		return true
	}
	return false
}

// edicioAutoAprovada diu si una petició d'aprovació és la feina que
// «Edicions automàtiques» ja promet: escriure un fitxer dins del workspace del
// torn sense preguntar cada canvi. El que surt del workspace continua
// preguntant, un «deny» ni tan sols arriba aquí, i una regla de ruta del
// config que demani permís es respecta: és una restricció volguda, no la
// plantilla `write/edit: ask` que porten tots els configs.
func (s *Server) edicioAutoAprovada(name, args, workspace, reason string) bool {
	if !autoEdicioEditaFitxer(name) || strings.HasPrefix(reason, "permissions rule ") {
		return false
	}
	s.mu.Lock()
	askEdits := s.cfg.Permissions.AskEdits()
	s.mu.Unlock()
	if askEdits {
		return false // «Demana abans de canviar»
	}
	path := agent.ToolPath(name, args)
	return path != "" && agent.InsideProject(workspace, path)
}

// maxToolResultImage topa la imatge que viatja a la targeta de l'eina (data
// URL): una captura del navegador en JPEG en fa uns centenars de kB.
const maxToolResultImage = 1500 << 10

// toolResultImage és la imatge que la targeta de l'eina pot ensenyar: la
// captura de browser screenshot. Les altres eines (read_image) ja mostren
// una imatge que l'usuari té.
func toolResultImage(name string, imgs []string) string {
	if name != "browser" || len(imgs) == 0 {
		return ""
	}
	img := imgs[0]
	if len(img) > maxToolResultImage || !strings.HasPrefix(img, "data:image/") {
		return ""
	}
	return img
}

type androidClientKey struct{}
