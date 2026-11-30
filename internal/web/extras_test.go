package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// fakeChatProvider respon sempre el mateix text i desa cada petició.
func fakeChatProvider(t *testing.T, answer string) (*httptest.Server, func() []map[string]any) {
	var mu sync.Mutex
	var reqs []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		reqs = append(reqs, body)
		mu.Unlock()
		raw, _ := json.Marshal(answer)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":` + string(raw) + `}}]}`))
	}))
	return srv, func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		return append([]map[string]any(nil), reqs...)
	}
}

func useProvider(s *Server, url string) {
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: url + "/v1"}}
	for name, r := range s.cfg.Roles {
		r.Provider, r.ContextWindow = "p", 32768
		s.cfg.Roles[name] = r
	}
}

func toolNames(req map[string]any) []string {
	var out []string
	tools, _ := req["tools"].([]any)
	for _, t := range tools {
		if m, ok := t.(map[string]any); ok {
			if f, ok := m["function"].(map[string]any); ok {
				out = append(out, f["name"].(string))
			}
		}
	}
	return out
}

func systemOf(req map[string]any) string {
	msgs, _ := req["messages"].([]any)
	if len(msgs) == 0 {
		return ""
	}
	m, _ := msgs[0].(map[string]any)
	s, _ := m["content"].(string)
	return s
}

func TestTeamRunWithToolsGivesEachRoleItsTools(t *testing.T) {
	srv, reqs := fakeChatProvider(t, "result")
	defer srv.Close()
	s := goalTestServer(t)
	useProvider(s, srv.URL)
	s.cwd = t.TempDir()
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"report","tools":true}`)))
	if !strings.Contains(w.Body.String(), `"type":"done"`) {
		t.Fatalf("body=%s", w.Body.String())
	}
	byRole := map[string][]string{}
	for _, req := range reqs() {
		sys := systemOf(req)
		for _, role := range []string{"researcher", "reviewer", "builder"} {
			if strings.Contains(sys, "TEAM ROLE "+role) {
				byRole[role] = toolNames(req)
			}
		}
		if strings.Contains(sys, "You are the coordinator") && len(toolNames(req)) != 0 {
			t.Error("the coordinator stays tool-free")
		}
	}
	has := func(list []string, name string) bool {
		for _, n := range list {
			if n == name {
				return true
			}
		}
		return false
	}
	if !has(byRole["researcher"], "read") || has(byRole["researcher"], "write") || has(byRole["researcher"], "bash") {
		t.Fatalf("researcher tools=%v", byRole["researcher"])
	}
	if !has(byRole["reviewer"], "bash") || has(byRole["reviewer"], "write") {
		t.Fatalf("reviewer tools=%v", byRole["reviewer"])
	}
	if !has(byRole["builder"], "write") || has(byRole["builder"], "delegate") {
		t.Fatalf("builder tools=%v", byRole["builder"])
	}
}

func TestBtwAnswersWithoutTouchingHistory(t *testing.T) {
	srv, reqs := fakeChatProvider(t, "It is editing main.go")
	defer srv.Close()
	s := goalTestServer(t)
	useProvider(s, srv.URL)
	s.convo = []llm.Message{{Role: "user", Content: "old request"}, {Role: "assistant", Content: "old answer"}}
	s.setLiveTrace(append(append([]llm.Message(nil), s.convo...), llm.Message{Role: "user", Content: "LIVE TASK"}))
	defer s.clearLiveTrace()
	s.agentBusy = true
	w := postJSON(t, s.handleBtw, `{"question":"what is it doing?"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "editing main.go") || !strings.Contains(w.Body.String(), `"busy":true`) {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if len(s.convo) != 2 {
		t.Fatalf("btw must not touch the history: %d messages", len(s.convo))
	}
	got := reqs()
	if len(got) != 1 || len(toolNames(got[0])) != 0 {
		t.Fatalf("one tool-free call expected: %v", got)
	}
	raw, _ := json.Marshal(got[0]["messages"])
	if !strings.Contains(string(raw), "LIVE TASK") || !strings.Contains(string(raw), "what is it doing?") {
		t.Fatalf("live trace missing: %s", raw)
	}
	if w := postJSON(t, s.handleBtw, `{"question":"  "}`); w.Code != 400 {
		t.Fatalf("empty question status=%d", w.Code)
	}
}

func TestMemorySuggestionWritesByItselfAndCanUndo(t *testing.T) {
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	old := memorySuggester
	memorySuggester = func(context.Context, *llm.Client, *config.Config, config.Provider, config.Role, []llm.Message, []string) ([]agent.MemoryNote, error) {
		return []agent.MemoryNote{{Type: "ordre", Text: "Run go vet before tests"}, {Type: "convencio", Text: "Keep i18n keys identical"}}, nil
	}
	defer func() { memorySuggester = old }()
	hist := []llm.Message{{Role: "tool", Name: "write", Content: "ok"}}
	s.queueMemorySuggestion("code", s.cwd, 4, false, hist)
	var got memSuggestion
	for i := 0; i < 200; i++ {
		w := httptest.NewRecorder()
		s.handleMemorySuggest(w, httptest.NewRequest("GET", "/", nil))
		json.Unmarshal(w.Body.Bytes(), &got)
		if got.State == "saved" {
			break
		}
		<-timeAfter()
	}
	if got.State != "saved" || len(got.Notes) != 2 || got.Notes[0] != "Run go vet before tests" {
		t.Fatalf("suggestion=%+v", got)
	}
	// El model decideix i les notes ja són al fitxer sense cap POST.
	if notes := config.Notes(s.cwd, ""); len(notes) != 2 {
		t.Fatalf("notes must be written by the model's decision: %q", notes)
	}
	// «Desfés» esborra exactament les notes d'aquesta decisió.
	if w := postJSON(t, s.handleMemorySuggest, `{"action":"undo"}`); w.Code != 200 {
		t.Fatalf("undo: %d %s", w.Code, w.Body.String())
	}
	if notes := config.Notes(s.cwd, ""); len(notes) != 0 {
		t.Fatalf("undo left notes=%q", notes)
	}
	// Un torn sense edicions no escriu res ni deixa estat.
	memSuggestions.Delete(s)
	s.queueMemorySuggestion("code", s.cwd, 4, false, nil)
	if _, ok := memSuggestions.Load(s); ok {
		t.Fatal("no applied edit, no suggestion")
	}
}

func timeAfter() <-chan time.Time { return time.After(10 * time.Millisecond) }

// El cas real: el model del rol chat ja no el serveix el proveïdor («Model
// is unavailable») i la sessió treballa amb un altre. El recap ha d'anar
// amb el model de la sessió i sortir bé; abans fallava cada cop.
func TestRecapUsesSessionModelNotDeadChat(t *testing.T) {
	var models []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		models = append(models, req.Model)
		if req.Model == "dead" {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"type":"server_error","message":"Upstream request failed: Model is unavailable."}}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"- did things"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	useProvider(s, srv.URL)
	chat := s.cfg.Roles["chat"]
	chat.Model = "dead"
	s.cfg.Roles["chat"] = chat
	code := s.cfg.Roles["code"]
	code.Model = "alive"
	s.cfg.Roles["code"] = code
	s.role = "code"
	s.convo = []llm.Message{{Role: "user", Content: "a"}, {Role: "assistant", Content: "b"}}
	w := postJSON(t, s.handleRecap, `{}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "did things") {
		t.Fatalf("recap: %d %s (models %v)", w.Code, w.Body.String(), models)
	}
	if len(models) == 0 || models[0] != "alive" {
		t.Fatalf("the recap must use the session's model first: %v", models)
	}

	// Si el de la sessió falla, el motiu arriba a la pantalla.
	code.Model = "dead"
	s.cfg.Roles["code"] = code
	w = postJSON(t, s.handleRecap, `{}`)
	if w.Code != 502 || !strings.Contains(w.Body.String(), "Model is unavailable") {
		t.Fatalf("failure should say why: %d %s", w.Code, w.Body.String())
	}
}
