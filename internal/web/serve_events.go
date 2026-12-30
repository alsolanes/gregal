package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/llm"
	"gregal/internal/runs"
	"gregal/internal/sandbox"
	"gregal/internal/tools"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// sse obre un stream SSE i retorna l'emissor (segur per a concurrència).
func sse(w http.ResponseWriter) func(ev string, v any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fl, _ := w.(http.Flusher)
	var mu sync.Mutex
	return func(ev string, v any) {
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev, b)
		if fl != nil {
			fl.Flush()
		}
	}
}

// sseWithHeartbeat manté la connexió oberta enviant un ping periòdic
// si el canal està en silenci (crucial durant la inferència de models locals i eines llargues).
func sseWithHeartbeat(w http.ResponseWriter, ctx context.Context, interval time.Duration) (func(ev string, v any), func()) {
	emit := sse(w)
	if interval <= 0 {
		interval = 15 * time.Second
	}
	hbCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				emit("ping", map[string]any{})
			}
		}
	}()
	return emit, cancel
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.recoverDrafts()
	conversation := r.URL.Query().Get("conversation") == "1"
	transcriptLimit := 50
	if conversation {
		transcriptLimit = 0
	}
	queued := s.queueHasActiveTurn()
	s.mu.Lock()
	p, role := s.roleRef()
	cwd := s.cwd
	roles := []string{}
	for _, n := range []string{"chat", "think", "code", "reviewer"} {
		if _, ok := s.cfg.Roles[n]; ok {
			roles = append(roles, n)
		}
	}
	out := map[string]any{
		"shared_chats": s.sharedMe() != "",
		"role":         roles, "current_role": s.role, "role_pinned": s.rolePinned, "mode": s.mode, "lang": s.cfg.Lang(),
		"model": role.Model, "provider": pName(p, role),
		"verify":     s.cfg.Verify.Mode,
		"agent_busy": queued || s.agentBusy || s.planRunning, "cwd": cwd, "project": projectName(cwd),
		"permissive":  s.permissive, // handleState ja té s.mu; no usar permissiveNow() aquí (deadlock)
		"auto_review": s.autoReview,
		// El que mostren els selectors (agent/access.go): ask|plan|act i,
		// per a Actua, ask|edits|full.
		"ui_mode": agent.UIMode(s.mode),
		"access":  agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()),
		// Permisos per eina del config (permissions.tools): la UI avisa quan
		// «Edicions automàtiques» no ho és perquè el config força edit: ask.
		"tool_perms": s.cfg.Permissions.Tools,
		"sandbox":    sandbox.Current(),
		// Estimació del context ocupat, per al mesurador de la UI (J4). El TUI
		// ho compta al client; la web no tenia res i pintava un percentatge
		// que no existia. context_window 0 = el rol no el declara.
		// El resum de compactació és el primer missatge de convo: ja hi
		// compta.
		"think":           s.thinkLevel(role),
		"think_options":   thinkOptionsFor(role.Model),
		"model_name":      modelDisplayName(role.Model),
		"think_effective": role.Think,
		"used_tokens":     max(llm.EstimateTokens(s.convo), int(s.lastPrompt.Load())),
		"context_window":  s.windowForState(role),
		// Transcript curt perquè canviar de pestanya no perdi l'historial
		// visible (abans switchTo buidava el fil i només deia "Sessió · id").
		"transcript":         transcriptView(s.convo, transcriptLimit),
		"transcript_version": fmt.Sprintf("%s:%d:%d", s.convoFile, s.currentRunID, len(s.convo)),
	}
	if conversation && !queued && !s.agentBusy && !s.planRunning && s.currentRunID > 0 {
		// The client can retrieve the final check results from this scoped
		// run independently, without putting tool output into model history.
		out["last_run_id"] = s.currentRunID
	}
	s.mu.Unlock()
	// Opening a conversation must not wait for Git processes or a busy disk.
	// Ordinary state refreshes still provide workspace metadata.
	if conversation {
		writeJSON(w, out)
		return
	}
	// Git pot haver d'esperar un procés o un disc ocupat. No mantenim el
	// mutex de la sessió mentre el consultem: l'agent ha de poder emetre
	// events i rebre cancel·lacions fins i tot durant aquesta lectura.
	branch := tools.GitBranch(cwd)
	out["branch"] = branch
	// Perquè la UI digui clarament on treballa: si és un repo git (una
	// branca buida pot ser HEAD separat) i si és un worktree aïllat de
	// gregal, amb el repo d'on surt.
	out["git"] = branch != "" || tools.InGitRepo(cwd)
	if wt := tools.WorktreeNameOf(cwd); wt != "" {
		out["worktree"] = wt
		out["worktree_repo"] = tools.WorktreeRepoOf(cwd)
	}
	writeJSON(w, out)
}

// handleHealth és una resposta petita i estable per descobrir el servei.
// Els clients la poden consultar abans de carregar l'estat de conversa i
// detectar un procés diferent encara que el port s'hagi reutilitzat.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "només GET", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	id := s.instanceID
	s.mu.Unlock()
	// products: els productes de fora registrats en aquest binari (["jocs"]
	// a Gregal Jocs). L'app Gregal Jocs no s'enganxa a un servidor sense.
	prods := []string{}
	for _, p := range products() {
		prods = append(prods, p.ID)
	}
	writeJSON(w, map[string]any{
		"status":      "ok",
		"protocol":    APIProtocol,
		"version":     BuildVersion,
		"instance_id": id,
		"products":    prods,
		// net: com arribar-hi des de fora i des de casa (l'app en tria una).
		"net": selfNet(),
		"capabilities": map[string]bool{
			"sessions":           true,
			"runs":               true,
			"events":             s.hub == nil || s.hub.eventError() == nil,
			"durable_events":     s.hub != nil && s.hub.eventError() == nil,
			"event_stream":       s.hub != nil && s.hub.eventError() == nil,
			"interactive_events": s.hub != nil && s.hub.eventError() == nil,
			"inline_completion":  true,
			"jobs":               s.jobs != nil,
			"mcp":                s.mcp != nil,
		},
	})
}

func pName(p config.Provider, r config.Role) string { return r.Provider }

// handleActive exposa la sessió que ocupa l'únic worker web. És només de
// lectura: reprendre-la mentre executa canviaria la conversa compartida.
func (s *Server) handleActive(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		writeJSON(w, map[string]any{"active": nil})
		return
	}
	out := *s.active
	out.Events = append([]liveEvent(nil), s.active.Events...)
	pending := make([]string, 0, len(s.approvals)+len(s.questions))
	for key := range s.approvals {
		pending = append(pending, key)
	}
	for key := range s.questions {
		pending = append(pending, key)
	}
	writeJSON(w, map[string]any{"active": out, "pending_interactions": pending})
}

// handleEvents retorna events persistents amb un cursor monotònic. El client
// pot fer polling amb after i continuar des d'on ho havia deixat després d'un
// reinici o una desconnexió de xarxa.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	after := uint64(0)
	if raw := strings.TrimSpace(r.URL.Query().Get("after")); raw != "" {
		if n, err := strconv.ParseUint(raw, 10, 64); err == nil {
			after = n
		} else {
			http.Error(w, "cursor invàlid", http.StatusBadRequest)
			return
		}
	}
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		} else {
			http.Error(w, "límit invàlid", http.StatusBadRequest)
			return
		}
	}
	if limit < 1 || limit > 500 {
		http.Error(w, "límit fora de rang", http.StatusBadRequest)
		return
	}
	if s.hub == nil || s.hub.eventError() != nil {
		http.Error(w, "registre d'events no disponible", http.StatusServiceUnavailable)
		return
	}
	scope := strings.TrimSpace(r.URL.Query().Get("session"))
	if scope == "" {
		// L'id curt (el que coneix el client), no la clau interna: la d'un
		// compte porta el hash del nom davant (72 caràcters) i no passava
		// sessIDRe, i keyFor l'hauria prefixat dos cops.
		scope = s.wireID()
	}
	if scope != "" && !sessIDRe.MatchString(scope) {
		http.Error(w, "sessió invàlida", http.StatusBadRequest)
		return
	}
	// Els usuaris tenen una clau interna prefijada (`nom-id`), però el fil
	// HTTP només coneix l'id curt que envia al client.
	if s.hub != nil {
		scope = s.hub.keyFor(s.user, scope)
	}
	if userWideScope(r) {
		scope = ""
	}
	var got []events.Event
	var err error
	if raw := r.URL.Query().Get("run_id"); raw != "" {
		runID, parseErr := strconv.Atoi(raw)
		if parseErr != nil || runID <= 0 {
			http.Error(w, "torn invàlid", http.StatusBadRequest)
			return
		}
		got, err = s.hub.eventStore.AfterRun(after, limit, runID, s.usuari(), scope)
	} else {
		got, err = s.hub.eventStore.AfterScope(after, limit, s.usuari(), scope)
	}
	if err != nil {
		http.Error(w, "no es poden llegir els events", http.StatusInternalServerError)
		return
	}
	next := after
	if len(got) > 0 {
		next = got[len(got)-1].ID
	}
	// El cursor avança amb tot el llegit, encara que el filtre de tipus
	// n'amagui una part: el client no torna a demanar el mateix tros.
	got = filterEventKinds(got, eventKinds(r))
	writeJSON(w, map[string]any{"events": got, "cursor": after, "next": next})
}

const (
	// El registre és append-only i no té un canal de notificació propi: el
	// stream consulta periòdicament el cursor. És prou curt per a una UI en
	// viu sense mantenir un goroutine per cada append.
	durableEventsPollInterval      = 100 * time.Millisecond
	durableEventsHeartbeatInterval = 15 * time.Second
)

// handleEventsStream és la variant SSE durable d'handleEvents. Primer
// reprodueix tots els events posteriors al cursor i després espera els nous;
// si la connexió cau, el client pot reconnectar amb l'últim id SSE o amb
// ?after= i no perd ni duplica cap event del registre.
//
// El middleware requireUser embolcalla el mux sencer, de manera que aquesta
// ruta té exactament la mateixa autenticació que /api/v2/events.
func (s *Server) handleEventsStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "només GET", http.StatusMethodNotAllowed)
		return
	}

	after, err := eventCursor(r)
	if err != nil {
		http.Error(w, "cursor invàlid", http.StatusBadRequest)
		return
	}
	limit, err := eventLimit(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.hub == nil || s.hub.eventError() != nil {
		http.Error(w, "registre d'events no disponible", http.StatusServiceUnavailable)
		return
	}
	scope, err := eventScope(s, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	kinds := eventKinds(r)

	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE no disponible", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Connection", "keep-alive")
	// Evita que proxies que entenen aquesta capçalera bufferitzin el stream.
	w.Header().Set("X-Accel-Buffering", "no")
	// Indica al client quan pot provar la reconnexió automàtica si el procés
	// tanca la connexió. El cursor real sempre és l'id de cada event.
	if _, err := fmt.Fprint(w, "retry: 1000\n\n"); err != nil {
		return
	}
	fl.Flush()

	poll := time.NewTicker(durableEventsPollInterval)
	defer poll.Stop()
	heartbeat := time.NewTicker(durableEventsHeartbeatInterval)
	defer heartbeat.Stop()

	for {
		got, err := s.hub.eventStore.AfterScope(after, limit, s.usuari(), scope)
		if err != nil {
			// Un error de lectura posterior a les capçaleres no es pot convertir
			// en un status HTTP; un event SSE explícit permet al client tancar i
			// reprendre o mostrar el problema.
			_ = writeEventSSE(w, fl, events.Event{Kind: "error", Text: "no es poden llegir els events"})
			return
		}
		for _, e := range got {
			if kinds == nil || kinds[e.Kind] {
				if err := writeEventSSE(w, fl, e); err != nil {
					return
				}
			}
			after = e.ID
		}
		if len(got) > 0 {
			continue
		}

		select {
		case <-r.Context().Done():
			return
		case <-poll.C:
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

// eventCursor accepta ?after= com a opció explícita i Last-Event-ID com a
// fallback estàndard d'SSE. Un ?after= buit conserva el comportament de
// començar des de zero; només un valor no buit invàlid és un error.
func eventCursor(r *http.Request) (uint64, error) {
	raw, present := r.URL.Query()["after"]
	value := ""
	if present && len(raw) > 0 {
		value = strings.TrimSpace(raw[0])
	} else {
		value = strings.TrimSpace(r.Header.Get("Last-Event-ID"))
	}
	if value == "" {
		return 0, nil
	}
	return strconv.ParseUint(value, 10, 64)
}

func eventLimit(r *http.Request) (int, error) {
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return 0, errors.New("límit invàlid")
		}
		limit = n
	}
	if limit < 1 || limit > 500 {
		return 0, errors.New("límit fora de rang")
	}
	return limit, nil
}

func eventScope(s *Server, r *http.Request) (string, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("session"))
	if scope == "" {
		// L'id curt (el que coneix el client), no la clau interna: la d'un
		// compte porta el hash del nom davant (72 caràcters) i no passava
		// sessIDRe, i keyFor l'hauria prefixat dos cops.
		scope = s.wireID()
	}
	if scope != "" && !sessIDRe.MatchString(scope) {
		return "", errors.New("sessió invàlida")
	}
	if s.hub != nil {
		scope = s.hub.keyFor(s.user, scope)
	}
	if userWideScope(r) {
		return "", nil
	}
	return scope, nil
}

// userWideScope: ?scope=user llegeix tots els events del compte, no només
// els d'una sessió. És el que fa servir l'app per a les novetats (B7), que
// no pertanyen a cap pestanya. El filtre per usuari continua igual.
func userWideScope(r *http.Request) bool {
	return strings.TrimSpace(r.URL.Query().Get("scope")) == "user"
}

// eventKinds llegeix ?kinds=a,b. Nil vol dir tots.
func eventKinds(r *http.Request) map[string]bool {
	raw := strings.TrimSpace(r.URL.Query().Get("kinds"))
	if raw == "" {
		return nil
	}
	out := map[string]bool{}
	for _, k := range strings.Split(raw, ",") {
		if k = strings.TrimSpace(k); k != "" {
			out[k] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func filterEventKinds(in []events.Event, kinds map[string]bool) []events.Event {
	if kinds == nil {
		return in
	}
	out := make([]events.Event, 0, len(in))
	for _, e := range in {
		if kinds[e.Kind] {
			out = append(out, e)
		}
	}
	return out
}

func writeEventSSE(w http.ResponseWriter, fl http.Flusher, e events.Event) error {
	kind := strings.TrimSpace(e.Kind)
	if kind == "" {
		kind = "message"
	}
	// Els kinds actuals són constants del backend; no permetem igualment que
	// una dada futura injecti capçalera SSE amb un salt de línia.
	kind = strings.NewReplacer("\r", "", "\n", "").Replace(kind)
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", e.ID, kind, b); err != nil {
		return err
	}
	fl.Flush()
	return nil
}

// appendRunEvent deixa al registre durable el cicle de vida del torn
// (encuat, iniciat, fi): qualsevol client amb el cursor el llegeix, i si el
// procés moren els events ja escrits no es perden.
func (s *Server) appendRunEvent(run runs.Run, kind, text string) {
	_ = s.Hub().appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: kind, Text: text,
	})
}

// CloseOrphanRuns tanca al registre els torns que un procés anterior va
// deixar a mitges (el van matar abans d'acabar). La cua és en memòria i no
// els reprendrà mai: sense un run_failed, el client que els seguia (el
// mòbil, la web en reconnectar) esperava el final per sempre. Només l'ha de
// cridar qui té el lock del servei, perquè no hi ha cap altre procés viu
// que pugui estar executant-los.
func (s *Server) CloseOrphanRuns() int {
	h := s.Hub()
	if h.eventStore == nil {
		return 0
	}
	orphans := h.eventStore.Unfinished()
	for _, e := range orphans {
		_ = h.appendEvent(events.Event{
			SessionID: e.SessionID, User: e.User, RunID: e.RunID, Kind: "run_failed",
			Text: "torn fallit: interrupted, the server restarted before it finished",
		})
	}
	return len(orphans)
}

// watchRun tanca el cicle de vida al registre: quan la cua acaba el torn hi
// deixa el resultat. Un torn que mai no arriba a executar-se (cancel·lat en
// cua) també queda tancat: el watcher no depèn de l'executor.
func (s *Server) watchRun(run runs.Run) {
	q := s.Hub().Queue()
	go func() {
		// Done sempre es tanca: la cua tanca el canal a la fi de cada
		// execució, i un ID desconegut retorna un canal ja tancat.
		<-q.Done(run.ID)
		fin, ok := q.Get(run.ID)
		if !ok {
			return
		}
		kind, text := "run_completed", "torn completat"
		switch fin.State {
		case runs.WaitingUser:
			// Aparcat esperant una decisió: no ha acabat. Qui el reprengui
			// tornarà a cridar watchRun.
			s.appendRunEvent(fin, events.RunWaitingUser, "esperant una decisió")
			return
		case runs.WaitingComputer:
			// Aparcat esperant que l'ordinador arrenqui (B6): qui el reprengui
			// tornarà a cridar watchRun.
			s.appendRunEvent(fin, events.RunWaitingComputer, "esperant l'ordinador")
			return
		case runs.Failed:
			kind, text = "run_failed", "torn fallit: "+fin.Err
		case runs.Cancelled:
			kind, text = "run_cancelled", "torn cancel·lat"
		}
		s.appendRunEvent(fin, kind, text)
		if kind == "run_failed" || kind == "run_cancelled" {
			s.recoverLiveSessionRun(run.ID)
		}
	}()
}

// runOwned comprova que el torn demanat pertany a aquesta sessió. La clau
// de sessió ja incorpora l'usuari: ningú no pot veure ni cancel·lar els
// torns d'un altre.
func (s *Server) runOwned(id int64) (runs.Run, bool) {
	run, ok := s.Hub().Queue().Get(id)
	if !ok {
		// Un torn aparcat d'abans d'un reinici: la cua no el coneix, però
		// la decisió que espera sí.
		return s.parkedDecisionRun(id)
	}
	if run.Session != s.id {
		return runs.Run{}, false
	}
	return run, true
}
