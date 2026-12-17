package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/goal"
	"gregal/internal/llm"
	"gregal/internal/runs"
	"gregal/internal/tools"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func (s *Server) handleAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Task   string   `json:"task"`
		Images []string `json:"images"`
		// Mode, opcional, pot restringir el torn (chat/inspect) o activar el
		// contracte autònom. Office continua enviant inspect explícitament.
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Task) == "" {
		http.Error(w, "tasca buida", 400)
		return
	}
	if len(req.Images) > 3 {
		http.Error(w, "màxim 3 imatges per torn", 400)
		return
	}
	s.mu.Lock()
	gated := s.gated
	s.mu.Unlock()
	if gated {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		_, _ = w.Write([]byte(`{"gated":true,"error":"torn bloquejat: el revisor ha dit CAL REVISAR. Aprova'l o comença de nou (/nova)."}`))
		return
	}
	imgs := make([]string, 0, len(req.Images))
	for i, u := range req.Images {
		n, err := tools.NormalizeDataURL(u, fmt.Sprintf("imatge %d", i+1))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		imgs = append(imgs, n)
	}
	// Cortesia pura ("hola") es respon sense worker ni model: no ocupa el
	// torn, no fa 409 i no crema passos. L'add-in també hi passa.
	if reply, ok := s.smallTalk(req.Task); ok && len(imgs) == 0 {
		task := strings.TrimSpace(req.Task)
		s.mu.Lock()
		s.convo = append(s.convo, llm.Message{Role: "user", Content: task})
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
		tools.Active.MarkConvoFor(s.id, len(s.convo))
		s.mu.Unlock()
		emit := sse(w)
		emit("assistant", map[string]string{"text": reply})
		emit("done", map[string]string{"reply": reply})
		s.autosave()
		return
	}
	// El torn passa per la cua compartida del servei: si la sessió ja
	// treballa, la petició espera el seu torn amb l'SSE en pausa (el
	// heartbeat manté la connexió viva) en comptes de rebre un 409. Tancar
	// el navegador mentre s'encua cancel·la només l'espera del missatge,
	// mai el torn que un altre client està seguint.
	rawEmit, stopHeartbeat := sseWithHeartbeat(w, r.Context(), 15*time.Second)
	defer stopHeartbeat()
	emit := func(event string, value any) {
		s.recordActive(event, value)
		rawEmit(event, value)
	}
	started := make(chan struct{})
	exec := s.turnExecutor(turnOpts{
		task: strings.TrimSpace(req.Task), imgs: imgs, mode: req.Mode,
		emit: emit, rawEmit: rawEmit,
		onStart: func() { close(started) },
	})
	run, _, err := s.Hub().Queue().Submit(exec, runs.Run{
		Session: s.id, Workspace: runs.WorkspaceKey(s.cwd),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	done := s.Hub().Queue().Done(run.ID)
	s.appendRunEvent(run, "run_queued", "torn encuat")
	s.watchRun(run)
	select {
	case <-started:
	case <-r.Context().Done():
		s.Hub().Queue().Cancel(run.ID)
		return
	}
	<-done
}

// turnOpts és el torn que la cua ha d'executar: les dades de la petició i
// per on han de sortir els events.
type turnOpts struct {
	task string
	imgs []string
	mode string
	// workspace és el directori on corre el torn (eines, mapa, verificació).
	// Buit = el de la sessió en engegar el torn.
	workspace string
	// emit grava a la sessió (i al registre durable via recordActive).
	emit func(string, any)
	// rawEmit és la sortida SSE nua per als events de negociació (compacta)
	// que no han de quedar a l'activitat.
	rawEmit func(string, any)
	onStart func()
}

// turnExecutor embolcalla el bucle d'agent perquè el worker de la cua l'executi:
// marca la sessió com a ocupada, registra el torn perquè la cancel·lació el
// trobi, i tradueix pànic i cancel·lació a l'estat de la cua.
func (s *Server) turnExecutor(o turnOpts) func(ctx context.Context, run runs.Run) error {
	return func(ctx context.Context, run runs.Run) error {
		if o.onStart != nil {
			o.onStart()
		}
		if err := s.persistRunInput(run.ID, o.task, o.imgs); err != nil {
			return fmt.Errorf("could not save the task before starting it: %w", err)
		}
		// La tasca va al payload: el #retro hi llegeix de què anava el torn
		// (la conversa carregada pot ser una altra).
		payload, _ := json.Marshal(map[string]string{"task": agent.SenseMapa(o.task)})
		_ = s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "run_started", Text: "torn iniciat", Payload: payload})
		// Cortesia pura ("hola"): resposta local, sense model ni eines. A la
		// via SSE antiga es resol abans d'encuar; aquí el torn ja és a la cua
		// i simplement no gasta passos ni crides.
		if reply, ok := s.smallTalk(o.task); ok && len(o.imgs) == 0 {
			s.mu.Lock()
			s.convo = append(s.convo, llm.Message{Role: "user", Content: o.task})
			s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
			tools.Active.MarkConvoFor(s.id, len(s.convo))
			s.mu.Unlock()
			s.autosave()
			_ = s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "text", Text: reply})
			_ = s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "done", Text: reply})
			return nil
		}
		// El workspace es resol en engegar el torn, no en encuar-lo: la
		// sessió pot haver canviat de projecte mentre esperava a la cua.
		// Buit = el de la sessió (el cas de la web i del handler antic).
		s.mu.Lock()
		ws := o.workspace
		if ws == "" {
			ws = s.cwd
		}
		s.mu.Unlock()
		// Vista /api/active i busy de sessió: mateix contracte que abans de
		// la cua, però ara el fixa el worker i no el handler HTTP.
		// Bústia dels missatges escrits mentre treballa (steer.go): oberta
		// tot el torn, també durant el scout, abans del bucle principal.
		endSteer := s.steerBegin()
		s.mu.Lock()
		s.agentBusy = true
		s.todo = nil
		s.active = &activeAgent{
			ID: int(run.ID), Task: o.task, StartedAt: time.Now(),
			Role: s.role, Mode: s.mode, Project: filepath.Base(ws),
		}
		s.tokenBuf = ""
		s.tokenAt = time.Now()
		s.mu.Unlock()
		s.setActiveRun(run.ID)
		var execErr error
		func() {
			defer func() {
				// Un pànic al torn (eina, provider, JSON) no tomba el servidor
				// ni deixa el worker encallat: s'emet error i queda failed.
				if rec := recover(); rec != nil {
					o.emit("error", map[string]string{"message": fmt.Sprintf(s.tr("torn interromput: %v", "turn interrupted: %v"), rec)})
					o.emit("done", map[string]string{"reply": "El torn s'ha interromput per un error intern. Pots tornar-ho a provar."})
					execErr = fmt.Errorf("torn interromput: %v", rec)
				}
			}()
			// La resposta ja ha sortit per emit dins el bucle: aquí només
			// interessa l'error, que marca l'execució com a fallida.
			_, execErr = s.runTurn(ctx, o.task, o.imgs, o.mode, ws, o.emit, o.rawEmit)
		}()
		// Els que no han arribat a entrar (el torn ha acabat o fallat abans)
		// tornen al client perquè els enviï com a missatge nou.
		if left := endSteer(); len(left) > 0 && o.emit != nil {
			o.emit("steer_unread", map[string]any{"texts": left})
		}
		s.mu.Lock()
		if s.active != nil && s.active.ID == int(run.ID) {
			s.flushTokensLocked()
			s.active = nil
		}
		s.agentBusy = false
		s.mu.Unlock()
		s.setActiveRun(0)
		// La cancel·lació mana sobre qualsevol error del bucle: el client que
		// ha premut Atura no ha de veure «fallit».
		if ctx.Err() != nil {
			return runs.ErrCancelled
		}
		return execErr
	}
}

// runTurn és el bucle model→eines del torn. Viu al worker de la cua: emet
// per emit (activitat de sessió, i SSE si el client és del web) i amb
// rawEmit per als events que no han de quedar gravats. Torna l'última
// resposta i l'error que marca l'execució com a fallida a la cua (error del
// proveïdor a mig torn, cancel·lació).
//
//nolint:gocyclo // pre-existing complexity, tracked as tech debt
func (s *Server) runTurn(runCtx context.Context, task string, imgs []string, reqMode, workspace string, emit, rawEmit func(string, any)) (reply string, runErr error) {
	generation := s.beginWorkshop(task, "", 0)
	runCtx = context.WithValue(runCtx, workshopRunKey{}, generation)
	turnStarted := logTurnStarted(s.id, reqMode, task)
	defer func() {
		if recovered := recover(); recovered != nil {
			s.finishWorkshop(generation, fmt.Errorf("turn interrupted: %v", recovered))
			panic(recovered)
		}
		err := runErr
		if runCtx.Err() != nil {
			err = runCtx.Err()
		}
		s.finishWorkshop(generation, err)
		log.Printf("turn %s session=%s after %s", turnOutcome(err), s.id, time.Since(turnStarted).Round(time.Second))
	}()
	s.mu.Lock()
	roleName := s.role
	pinned := s.rolePinned
	mode := s.mode
	// El workspace del torn mana sobre el de la sessió: és el directori
	// que el client delegat ha demanat (validat al submit) o el de la
	// sessió. La política es copia amb el ProjectDir del torn perquè les
	// escriptures dins del projecte passin igual que en un torn local.
	ws := workspace
	if ws == "" {
		ws = s.cwd
	}
	defer s.obreProjecteTorn(ws)()
	var pol *agent.Policy
	if s.policy != nil {
		cp := *s.policy
		cp.ProjectDir = ws
		// El permís d'Actua és del config (/api/access): una altra pestanya
		// el pot haver canviat.
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		pol = &cp
	}
	s.mu.Unlock()
	if reqMode == agent.ModeChat || reqMode == agent.ModeInspect || reqMode == agent.ModeAutonomous || reqMode == agent.ModeDebug || reqMode == agent.ModePlan {
		mode = reqMode
	}
	roleWhy := ""
	if !pinned {
		if routed, why := s.cfg.Route(task, len(imgs) > 0, roleName); routed != roleName {
			roleName, roleWhy = routed, why
		}
	}
	if roleWhy != "" {
		emit("route", map[string]string{"message": roleWhy, "role": roleName})
	}
	if selection, unavailable := s.refreshModelAvailability(roleName); unavailable {
		fallback := s.cfg.Roles[roleName]
		emit("status", map[string]string{"message": fmt.Sprintf(s.tr("Model %s no està disponible; faré servir %s/%s.", "Model %s is unavailable; using %s/%s instead."), selection, fallback.Provider, fallback.Model)})
	}
	s.mu.Lock()
	pComp, roleComp := s.roleRefFor(roleName)
	s.mu.Unlock()
	if mode == agent.ModeAutonomous && !roleComp.LongRunsAllowed() {
		msg := fmt.Sprintf(s.tr("el model %s/%s no està habilitat per a tirades llargues; activa «long_run» al perfil del rol",
			"model %s/%s is not enabled for long runs; enable “long_run” in the role profile"), roleComp.Provider, roleComp.Model)
		emit("error", map[string]string{"message": msg})
		return "", errors.New(msg)
	}
	s.compactaSiCal(runCtx, pComp, roleComp, rawEmit)
	// Mapa del projecte (fitxers, git, fitxers que la tasca anomena): el
	// model no ha de gastar les primeres voltes a orientar-se. Fora del
	// mutex: executa git, i la UI consulta la sessió cada cinc segons.
	// Historial on només s'afegeix: els mapes dels torns anteriors no es
	// toquen (reescriure'ls invalidava la caché de prefix del model) i el
	// nou només diu què ha canviat des de l'últim (agent.MapaProjecte).
	// Foto git d'inici de torn (després de compactar: la llargada de la
	// conversa ha de ser la que quedarà). Vegeu agent/gitcheckpoint.go.
	s.mu.Lock()
	convoAbans := len(s.convo)
	cwdMapa, convoMapa := ws, append([]llm.Message(nil), s.convo...)
	s.mu.Unlock()
	// La foto git, el mapa i el sondeig de la finestra del model no depenen
	// l'un de l'altre i abans anaven en fila abans del primer pas (foto
	// ~0,4 s + mapa 0,1-0,6 s + sondeig fins a 5 s). La foto treballa amb
	// un índex temporal i no toca el de l'usuari que llegeix el git status
	// del mapa. Finestra del model: cache de deu minuts i, per als remots,
	// d'un dia al disc (agent/window_disk.go).
	var prep sync.WaitGroup
	prep.Add(2)
	// Verificació automàtica: només si el torn fa feina de debò (com al
	// TUI). Abans el revisor corria després de cada torn, també dels que
	// només responien una pregunta: una crida de model de més i el torn no
	// s'acabava fins que tornava. S'apunta el journal i el diff d'abans.
	verifica := s.autoVerify()
	journalAbans, diffAbans := tools.Active.Seq(), ""
	go func() {
		defer prep.Done()
		if verifica {
			diffAbans = tools.GitDiff(ws)
		}
		if err := agent.CheckpointTorn(s.id, ws, mode, convoAbans); err != nil {
			log.Printf("checkpoint git session=%s: %v", s.id, err)
		}
	}()
	go func() {
		defer prep.Done()
		dctx, dcancel := context.WithTimeout(runCtx, 5*time.Second)
		agent.DetectRoleWindows(dctx, s.cfg, roleComp)
		dcancel()
	}()
	// En mode xat el mapa no s'envia: abans es calculava igualment.
	mapa := ""
	if mode != agent.ModeChat {
		mapa = agent.MapaProjecte(cwdMapa, task, convoMapa)
	}
	novetats := s.sysPromptNovetats(mode, ws)
	prep.Wait()
	s.mu.Lock()
	p, role := s.roleRefFor(roleName)
	maxSteps := s.cfg.Agent.MaxSteps
	content := s.expandMentions(task, ws)
	if mapa != "" {
		content += "\n\n" + mapa
	}
	content = agent.AmbNovetats(content, novetats)
	content += plotNoteFor(mode, task)
	s.convo = append(s.convo, llm.Message{Role: "user", Content: content, Images: imgs})
	// La tasca apareix a Converses de seguida, fins i tot si dura hores o
	// l'usuari canvia de pestanya abans de la resposta final.
	s.autosaveLocked()
	s.mu.Unlock()

	// El bucle viu al motor compartit (agent.Torn), com al TUI, Telegram
	// i el headless: conduirTorn (motor_web.go) només en fa l'E/S.
	tl := startTurnLog("agent", mode, role)
	lastReply, hist, err := s.conduirTorn(tl.withUsage(runCtx), task, mode, roleName, p, role, maxSteps, ws, pol, tl.emitter(emit))
	tl.finish(err, err != nil && runCtx.Err() != nil, false, nil)
	if err != nil {
		// Sense rastre, la petició aturada quedava oberta a la conversa i
		// el torn següent la continuava (vist el 2026-10-14: «quant fa
		// 3+3?» responia «sis» i seguia explicant els fitxers del torn
		// aturat). Una nota de l'assistent la tanca.
		note := turnFailedNote
		if runCtx.Err() != nil {
			note = turnStoppedNote
		}
		s.mu.Lock()
		if n := len(s.convo); n > 0 && s.convo[n-1].Role == "user" {
			s.convo = append(s.convo, llm.Message{Role: "assistant", Content: note})
		}
		s.mu.Unlock()
		s.autosave()
		return "", err
	}
	s.mu.Lock()
	if strings.TrimSpace(lastReply) != "" {
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: lastReply})
	}
	s.mu.Unlock()
	if mode == agent.ModeGoal {
		s.emitGoal(emit, goal.TurnReply(hist, lastReply))
	}
	// Primer es desa: el nom de la conversa viatja al «done» i a l'avís, i
	// tocar l'avís al mòbil obre aquesta conversa (abans, el xat de Gregal).
	s.autosave()
	conversa := s.conversaDesada()
	emit("done", map[string]string{"reply": lastReply, "conversation": conversa})
	// El torn s'ha acabat: si el mòbil és fora de l'app, ha de saber-ho. Va
	// per les novetats (push + sondeig + dedupe de l'app), no per un camí nou.
	s.recordTornAcabat(lastReply, conversa)
	verdict := ""
	if verifica && feinaDeVeritat(journalAbans, tools.Active.Seq(), diffAbans, tools.GitDiff(ws)) {
		// A la sala, la verificació és feina del revisor.
		rev, ho := s.beginLane(generation, 0, laneInfo{Role: roleReviewer, Kind: "verify"}, "")
		if ho != nil {
			emit("handoff", handoffPayload(*ho))
		}
		if rev.Seq > 0 {
			emit("lane", lanePayload(rev))
		}
		verdict = s.emitVerify(emit, ws)
		revResult := "ok"
		if !strings.HasPrefix(verdict, "APROVAT") {
			revResult = "fail"
		}
		if done, ok := s.endLane(generation, rev.Seq, revResult); ok {
			emit("lane", lanePayload(done))
		}
	}
	s.mu.Lock()
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	s.mu.Unlock()
	s.trackTurnCost(emit, hist, roleName, role)
	s.trackVerdict(emit, verdict, roleName)
	return lastReply, nil
}

// trackTurnCost suma el cost del torn al pressupost de sessió i avisa una
// sola vegada en superar budget.session_usd. Sense preu al config no hi ha
// res a sumar (mai s'inventa).
func (s *Server) trackTurnCost(emit func(string, any), hist []llm.Message, roleName string, role config.Role) {
	up, down, usd, ok := agent.HistCost(hist, role.Provider, role.Model)
	s.recordUsage(role, up, down, usd, ok)
	if !ok {
		return
	}
	limit := s.cfg.Budget.SessionUSD
	s.mu.Lock()
	s.sessCost += usd
	s.sessCostKnown = true
	total, warned := s.sessCost, s.budgetWarned
	if limit > 0 && total >= limit {
		s.budgetWarned = true
	}
	s.mu.Unlock()
	if limit > 0 && total >= limit && !warned {
		emit("budget", map[string]string{
			"total": agent.FmtCost(total), "limit": agent.FmtCost(limit),
			"message": s.tr("Pressupost de sessió superat ("+agent.FmtCost(total)+" ≥ "+agent.FmtCost(limit)+"). La feina continua: és un avís, no un bloqueig.",
				"Session budget exceeded ("+agent.FmtCost(total)+" ≥ "+agent.FmtCost(limit)+"). Work continues: this is a warning, not a block."),
		})
	}
}

// trackVerdict compta CAL REVISAR seguits i escala al rol fort quan toca.
// APROVAT trenca la ratxa; errors del revisor no compten.
func (s *Server) trackVerdict(emit func(string, any), verdict, roleName string) {
	if verdict == "" || verdict == "error" {
		return
	}
	s.mu.Lock()
	if strings.HasPrefix(verdict, "APROVAT") {
		s.streak = 0
		s.mu.Unlock()
		return
	}
	s.streak++
	if s.cfg.Verify.Mode == "strict" {
		s.gated = true
	}
	target, ok := s.cfg.EscalateTarget(s.streak, s.rolePinned, roleName)
	if ok {
		s.role = target
		s.streak = 0
	}
	s.mu.Unlock()
	if s.cfg.Verify.Mode == "strict" && strings.HasPrefix(verdict, "CAL REVISAR") {
		emit("gated", map[string]string{
			"message": s.tr("Revisor insatisfet: el pròxim torn d'agent queda bloquejat fins que l'aprovis.",
				"Reviewer not satisfied: the next agent turn is blocked until you approve it.")})
	}
	if ok {
		emit("escalate", map[string]string{"from": roleName, "to": target,
			"message": s.tr("Revisor insatisfet repetidament: el pròxim torn usa el rol "+target+".",
				"Reviewer repeatedly not satisfied: the next turn uses the "+target+" role.")})
	}
}

// handleVerifyApprove obre la porta tancada per strict (C2b).
// approve=true: continua; false: també desbloqueja (l'usuari assumeix la
// revisió manualment). En tots dos casos queda registrat a l'activitat via
// l'event corresponent del frontend.
func (s *Server) handleVerifyApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Approve bool `json:"approve"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	was := s.gated
	s.gated = false
	s.mu.Unlock()
	if !was {
		writeJSON(w, map[string]string{"unlocked": "false", "note": s.tr("no hi havia cap bloqueig", "there was no block")})
		return
	}
	if req.Approve {
		writeJSON(w, map[string]string{"unlocked": "true", "note": s.tr("revisió aprovada: pots continuar", "review approved: you can continue")})
	} else {
		writeJSON(w, map[string]string{"unlocked": "true", "note": s.tr("bloqueig aixecat sense aprovar: revisa-ho tu", "block lifted without approval: review it yourself")})
	}
}

// truncConvoWeb retalla l'historial a n (E2b; -1 = sense info).
func truncConvoWeb(convo []llm.Message, n int) []llm.Message {
	if n < 0 || n > len(convo) {
		return convo
	}
	return convo[:n]
}

// webRememberScope és l'àmbit dels "sempre en aquesta sessió" del servidor
// (un sol worker: la sessió activa).
