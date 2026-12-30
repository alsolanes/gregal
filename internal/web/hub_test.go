package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/llm"
	"gregal/internal/session"
)

func hubTestServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		Providers: map[string]config.Provider{"p": {BaseURL: "http://x", APIKey: "k"}},
		Roles: map[string]config.Role{
			"chat": {Provider: "p", Model: "m"}, "code": {Provider: "p", Model: "m"},
			"reviewer": {Provider: "p", Model: "m"},
		},
		Mode: "code",
	}
	s := New(cfg, filepath.Join(dir, "config.yaml"))
	return s
}

func TestRespostaDurableNoEsTrunca(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	s.Hub()
	s.mu.Lock()
	s.active = &activeAgent{ID: 8}
	s.mu.Unlock()
	full := strings.Repeat("Resposta llarga. ", 100) + "Fi."
	s.recordActive("assistant", map[string]string{"text": full})
	s.recordActive("done", map[string]string{"reply": full})
	w := httptest.NewRecorder()
	s.handleEvents(w, httptest.NewRequest(http.MethodGet, "/api/v2/events?after=0&limit=10", nil))
	var got struct {
		Events []struct {
			Text string `json:"text"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 || got.Events[0].Text != full || got.Events[1].Text != full {
		t.Fatalf("resposta truncada: %d events", len(got.Events))
	}
}

func TestEventsInteractiusConservenPayloadSegur(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	h := s.Hub()
	s.mu.Lock()
	s.active = &activeAgent{ID: 11}
	s.mu.Unlock()
	s.recordActive("approve_request", map[string]any{
		"key": "7", "call_id": "call-1", "name": "shell", "args": "ls",
		"auto_approve_allowed": false, "secret": "no-desar",
	})
	s.recordActive("question_request", map[string]any{
		"key": "q2", "call_id": "call-2", "query": "Què faig?",
		"options": []map[string]string{{"label": "sí", "description": "continua"}},
		"secret":  "no-desar",
	})
	got, err := h.eventStore.AfterScope(0, 10, "", s.id)
	if err != nil || len(got) != 2 {
		t.Fatalf("events interactius: %+v %v", got, err)
	}
	for _, e := range got {
		if len(e.Payload) == 0 {
			t.Fatalf("manca payload a %s: %+v", e.Kind, e)
		}
		var payload map[string]any
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			t.Fatalf("payload %s: %v", e.Kind, err)
		}
		if _, found := payload["secret"]; found {
			t.Fatalf("s'ha persistit un camp no autoritzat: %s", e.Payload)
		}
		if e.Kind == "approve_request" {
			for _, key := range []string{"key", "call_id", "name", "args", "auto_approve_allowed"} {
				if _, ok := payload[key]; !ok {
					t.Fatalf("approve sense %s: %s", key, e.Payload)
				}
			}
			if payload["auto_approve_allowed"] != false {
				t.Fatalf("l'autorització d'autoaprovació s'ha de conservar exacta: %s", e.Payload)
			}
		} else if e.Kind == "question_request" {
			for _, key := range []string{"key", "call_id", "query", "options"} {
				if _, ok := payload[key]; !ok {
					t.Fatalf("question sense %s: %s", key, e.Payload)
				}
			}
		}
	}
}

// Un agent ocupat a una sessió no bloqueja l'altra: això és el 409 que G1
// venia a treure.
func TestAgentBusyNoBloquejaAltresSessions(t *testing.T) {
	h := hubTestServer(t).Hub()
	a := h.Session("a")
	a.mu.Lock()
	a.agentBusy = true
	a.mu.Unlock()
	b := h.Session("b")
	b.mu.Lock()
	busy := b.agentBusy
	b.mu.Unlock()
	if busy {
		t.Fatal("b no hauria d'estar ocupada")
	}
}

// Obrir, llistar i tancar sessions per l'API.
func TestObrirLlistarTancarSessions(t *testing.T) {
	h := hubTestServer(t).Hub()
	w := httptest.NewRecorder()
	h.handleOpenSession(w, httptest.NewRequest("POST", "/api/sessions/open", strings.NewReader(`{"id":"feina","title":"Feina"}`)))
	if w.Code != 200 {
		t.Fatalf("open: %d %s", w.Code, w.Body.String())
	}
	var open map[string]any
	json.Unmarshal(w.Body.Bytes(), &open)
	if open["id"] != "feina" || open["title"] != "Feina" {
		t.Fatalf("open: %v", open)
	}

	w2 := httptest.NewRecorder()
	h.handleLiveSessions(w2, httptest.NewRequest("GET", "/api/sessions/live", nil))
	var live struct {
		Sessions []map[string]any `json:"sessions"`
		Current  string           `json:"current"`
	}
	json.Unmarshal(w2.Body.Bytes(), &live)
	if len(live.Sessions) != 2 || live.Current != DefaultSession {
		t.Fatalf("live: %+v", live)
	}

	w3 := httptest.NewRecorder()
	h.handleCloseSession(w3, httptest.NewRequest("POST", "/api/sessions/close", strings.NewReader(`{"id":"feina"}`)))
	if w3.Code != 200 {
		t.Fatalf("close: %d", w3.Code)
	}
	if len(h.list()) != 1 {
		t.Fatalf("hauria de quedar només la default: %v", h.list())
	}
	// La default no es tanca mai.
	w4 := httptest.NewRecorder()
	h.handleCloseSession(w4, httptest.NewRequest("POST", "/api/sessions/close", strings.NewReader(`{"id":"default"}`)))
	if w4.Code != 400 {
		t.Fatalf("la default no s'ha de poder tancar: %d", w4.Code)
	}
}

func TestModelDefaultsAreInheritedPerUserAndConversationOverridesResume(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	user := &User{Name: "alice"}
	h := s.Hub()
	first := h.SessionFor(user, "first")
	first.modelOverride["chat"] = "p/model-first"
	if err := session.SaveModelDefault(user.Name, "chat", "p/model-first"); err != nil {
		t.Fatal(err)
	}
	if _, err := session.SaveSession(first.sessDir(), session.Session{
		Name: "saved", Role: "chat",
		ModelOverrides: map[string]string{"chat": "p/model-first"},
		Convo:          []llm.Message{{Role: "user", Content: "keep this model"}},
	}); err != nil {
		t.Fatal(err)
	}

	second := h.SessionFor(user, "second")
	if got := second.modelOverride["chat"]; got != "p/model-first" {
		t.Fatalf("new conversation did not inherit user default: %q", got)
	}
	if err := session.SaveModelDefault(user.Name, "chat", "p/model-latest"); err != nil {
		t.Fatal(err)
	}
	third := h.SessionFor(user, "third")
	if got := third.modelOverride["chat"]; got != "p/model-latest" {
		t.Fatalf("later conversation did not inherit latest model: %q", got)
	}
	if got := second.modelOverride["chat"]; got != "p/model-first" {
		t.Fatalf("existing conversation changed with the default: %q", got)
	}
	restarted := New(s.cfg, s.cfgPath)
	if got := restarted.Hub().SessionFor(user, "after-restart").modelOverride["chat"]; got != "p/model-latest" {
		t.Fatalf("model default did not survive backend restart: %q", got)
	}

	rec := httptest.NewRecorder()
	first.handleResume(rec, httptest.NewRequest(http.MethodPost, "/api/resume", strings.NewReader(`{"name":"saved"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("resume: %d %s", rec.Code, rec.Body.String())
	}
	if got := first.modelOverride["chat"]; got != "p/model-first" {
		t.Fatalf("resume did not restore conversation's model: %q", got)
	}
}

// El model dels vents és de l'usuari, no de la conversa: reprendre una
// conversa desada sense model dels vents (o amb un d'antic) no el canvia, i
// sobreviu a un reinici del servidor.
func TestModelDelsVentsSobreviuAReprendreIReiniciar(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	user := &User{Name: "alice"}
	sess := s.Hub().SessionFor(user, "codi")
	if err := session.SaveModelDefault(user.Name, windsModelScope, "p/vent-nou"); err != nil {
		t.Fatal(err)
	}
	sess.modelOverride[windsModelScope] = "p/vent-nou"
	for _, c := range []session.Session{
		{Name: "sense-vents", Role: "chat", ModelOverrides: map[string]string{"chat": "p/model-conversa"}, Convo: []llm.Message{{Role: "user", Content: "a"}}},
		{Name: "vent-antic", Role: "chat", ModelOverrides: map[string]string{"chat": "p/model-conversa", windsModelScope: "p/vent-antic"}, Convo: []llm.Message{{Role: "user", Content: "b"}}},
	} {
		if _, err := session.SaveSession(sess.sessDir(), c); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		sess.handleResume(rec, httptest.NewRequest(http.MethodPost, "/api/resume", strings.NewReader(`{"name":"`+c.Name+`"}`)))
		if rec.Code != http.StatusOK {
			t.Fatalf("resume %s: %d %s", c.Name, rec.Code, rec.Body.String())
		}
		if got := sess.modelOverride[windsModelScope]; got != "p/vent-nou" {
			t.Fatalf("%s: el model dels vents ha canviat en reprendre: %q", c.Name, got)
		}
		if got := sess.modelOverride["chat"]; got != "p/model-conversa" {
			t.Fatalf("%s: el model de la conversa no s'ha restaurat: %q", c.Name, got)
		}
	}
	restarted := New(s.cfg, s.cfgPath)
	if got := restarted.Hub().SessionFor(user, "despres").modelOverride[windsModelScope]; got != "p/vent-nou" {
		t.Fatalf("el model dels vents no ha sobreviscut al reinici: %q", got)
	}
}

func TestResumeNoCanviaConversaSiWorkspaceNoExisteix(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	if _, err := session.SaveSession(s.sessDir(), session.Session{
		Name: "trencada", Role: "code", Workspace: filepath.Join(t.TempDir(), "ja-no-hi-es"),
		Convo: []llm.Message{{Role: "user", Content: "antiga"}},
	}); err != nil {
		t.Fatal(err)
	}
	s.convo = []llm.Message{{Role: "user", Content: "actual"}}
	rec := httptest.NewRecorder()
	s.handleResume(rec, httptest.NewRequest("POST", "/api/resume", strings.NewReader(`{"name":"trencada"}`)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("resume hauria de refusar workspace absent: %d %s", rec.Code, rec.Body.String())
	}
	if len(s.convo) != 1 || s.convo[0].Content != "actual" {
		t.Fatalf("la conversa activa ha canviat després d'un resume refusat: %+v", s.convo)
	}
}

// Cancel·lar sense res en marxa no és un error; amb torn actiu, el talla.
func TestCancelTorn(t *testing.T) {
	s := hubTestServer(t)
	w := httptest.NewRecorder()
	s.handleCancel(w, httptest.NewRequest("POST", "/api/agent/cancel", nil))
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	if out["cancelled"] != false {
		t.Fatalf("sense torn: %v", out)
	}
	ctx, end := s.runContext()
	defer end()
	w2 := httptest.NewRecorder()
	s.handleCancel(w2, httptest.NewRequest("POST", "/api/agent/cancel", nil))
	json.Unmarshal(w2.Body.Bytes(), &out)
	if out["cancelled"] != true {
		t.Fatalf("amb torn: %v", out)
	}
	if ctx.Err() == nil {
		t.Fatal("el context del torn s'havia de cancel·lar")
	}
}

// inWorkspace només accepta el que penja del directori de la sessió.
func TestInWorkspace(t *testing.T) {
	setHomeTest(t, t.TempDir())
	s := hubTestServer(t)
	dir := t.TempDir()
	if err := s.setWorkspace(dir); err != nil {
		t.Fatal(err)
	}
	if !s.inWorkspace(filepath.Join(dir, "sub", "x.go")) {
		t.Fatal("un fitxer de dins hauria de comptar")
	}
	if s.inWorkspace(filepath.Join(filepath.Dir(dir), "fora.go")) {
		t.Fatal("un fitxer de fora no hauria de comptar")
	}
}

func TestWorkspaceChangeControlsToolDirectory(t *testing.T) {
	setHomeTest(t, t.TempDir())
	s := hubTestServer(t)
	previous, selected := t.TempDir(), t.TempDir()
	if err := s.setWorkspace(previous); err != nil {
		t.Fatal(err)
	}
	if err := s.setWorkspace(selected); err != nil {
		t.Fatal(err)
	}
	var call llm.ToolCall
	call.Function.Name = "write"
	call.Function.Arguments = `{"path":"selected-folder.txt","content":"fixture"}`
	out, _ := s.execToolCtx(context.Background(), call, s.cwd)
	if strings.HasPrefix(out, "ERROR:") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(selected, "selected-folder.txt")); err != nil {
		t.Fatal("tool did not write in selected folder:", err)
	}
	if _, err := os.Stat(filepath.Join(previous, "selected-folder.txt")); !os.IsNotExist(err) {
		t.Fatal("tool wrote in previous folder")
	}
	s.agentBusy = true
	if err := s.setWorkspace(previous); err == nil || s.cwd != selected {
		t.Fatal("workspace changed while a run was active")
	}
}

func TestConversationStateReturnsAllAvailableHistoryWithoutGit(t *testing.T) {
	s := hubTestServer(t)
	s.cwd = t.TempDir()
	for i := 0; i < 80; i++ {
		s.convo = append(s.convo, llm.Message{Role: "user", Content: fmt.Sprintf("message %d", i)})
	}
	rec := httptest.NewRecorder()
	s.handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state?conversation=1", nil))
	var got struct {
		Transcript []struct {
			Content string `json:"content"`
		} `json:"transcript"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Transcript) != 80 || got.Transcript[0].Content != "message 0" {
		t.Fatalf("history truncated: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"branch"`) {
		t.Fatal("conversation request should not run Git queries")
	}
}

func TestConversationLastRunOnlyWhenIdle(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	s.cwd = t.TempDir()
	check := func(query string, want int64) {
		t.Helper()
		rec := httptest.NewRecorder()
		s.handleState(rec, httptest.NewRequest(http.MethodGet, "/api/state"+query, nil))
		var state struct {
			LastRun *int64 `json:"last_run_id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
			t.Fatal(err)
		}
		if want == 0 && state.LastRun != nil || want != 0 && (state.LastRun == nil || *state.LastRun != want) {
			t.Fatalf("expected last_run_id %d (0 means absent), got %s", want, rec.Body.String())
		}
	}
	const convo = "?conversation=1"
	check(convo, 0)
	s.currentRunID = 42
	check("", 0)
	check(convo, 42)
	s.agentBusy = true
	check(convo, 0)
	s.agentBusy, s.planRunning = false, true
	check(convo, 0)
}

func TestEventsRunFilterKeepsSessionAndUserIsolation(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	h := s.Hub()
	for _, ev := range []events.Event{
		{SessionID: "default", RunID: 1, Kind: "run_started", Text: "old run"},
		{SessionID: "other", RunID: 2, Kind: "token", Text: "other session"},
		{SessionID: "default", User: "another-user", RunID: 2, Kind: "token", Text: "private"},
		{SessionID: "default", RunID: 2, Kind: "token", Text: "current run"},
	} {
		if _, err := h.eventStore.Append(ev); err != nil {
			t.Fatal(err)
		}
	}
	rec := httptest.NewRecorder()
	s.handleEvents(rec, httptest.NewRequest(http.MethodGet, "/api/v2/events?run_id=2", nil))
	var got struct {
		Events []events.Event `json:"events"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || len(got.Events) != 1 || got.Events[0].Text != "current run" {
		t.Fatalf("wrong scope: %s", rec.Body.String())
	}
	for _, id := range []string{"0", "-1", "invalid"} {
		rec = httptest.NewRecorder()
		s.handleEvents(rec, httptest.NewRequest(http.MethodGet, "/api/v2/events?run_id="+id, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid run %s: %d", id, rec.Code)
		}
	}
}

// Una sessió que espera una resposta (aprovació o pregunta) ho diu a la
// llista viva: la barra lateral ho ha de poder mostrar encara que la
// pestanya no hagi rebut l'event (recàrrega, una altra finestra).
func TestLlistaVivaDiuQuanUnaSessioEspera(t *testing.T) {
	h := hubTestServer(t).Hub()
	s := h.Session("espera")
	waiting := func() any {
		for _, it := range h.list() {
			if it["id"] == "espera" {
				return it["waiting"]
			}
		}
		t.Fatal("la sessió no surt a la llista")
		return nil
	}
	if waiting() != false {
		t.Fatal("sense res pendent no espera")
	}
	s.mu.Lock()
	s.questions["q1"] = questionReq{ch: make(chan string, 1)}
	s.mu.Unlock()
	if waiting() != true {
		t.Fatal("amb una pregunta pendent ha de dir que espera")
	}
	s.mu.Lock()
	delete(s.questions, "q1")
	s.approvals["1"] = approvalReq{ch: make(chan bool, 1)}
	s.mu.Unlock()
	if waiting() != true {
		t.Fatal("amb una aprovació pendent ha de dir que espera")
	}
}

// The header shows the saved title, the same one the conversation list shows.
func TestResumedSessionKeepsSavedTitle(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	user := &User{Name: "alice"}
	sess := s.Hub().SessionFor(user, "one")
	if _, err := session.SaveSession(sess.sessDir(), session.Session{Name: "saved", Title: "El títol bo", Convo: []llm.Message{{Role: "user", Content: "una pregunta llarga"}}}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	sess.handleResume(rec, httptest.NewRequest(http.MethodPost, "/api/resume", strings.NewReader(`{"name":"saved"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("resume: %d %s", rec.Code, rec.Body.String())
	}
	for _, it := range s.Hub().listFor(user) {
		if it["conversation"] == "saved" {
			if it["title"] != "El títol bo" {
				t.Fatalf("title = %q", it["title"])
			}
			return
		}
	}
	t.Fatal("resumed session not listed")
}
