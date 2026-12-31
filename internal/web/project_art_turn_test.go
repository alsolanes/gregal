package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func localArtTurnServer(t *testing.T, generated, turns *atomic.Int32, offerArt, expectArt bool) *httptest.Server {
	t.Helper()
	raw := strings.Split(testVisual(t, 128), ",")[1]
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/images/generations" {
			generated.Add(1)
			_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, raw)
			return
		}
		var req struct {
			Tools    []struct{ Function struct{ Name string } }
			Messages []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "invalid", http.StatusBadRequest)
			return
		}
		if answerSceneTest(t, w, req.Messages, len(req.Tools)) {
			return
		}
		if len(req.Tools) > 0 {
			names := map[string]int{}
			for _, tool := range req.Tools {
				names[tool.Function.Name]++
			}
			if names["image"] > 0 || (names["local_art"] == 1) != offerArt || names["local_art"] > 1 || names["screenshot"] != 1 {
				t.Error("wrong menu", names)
			}
			serialized, _ := json.Marshal(req.Messages)
			if bytes.Contains(serialized, []byte("Local art available")) != offerArt {
				t.Error("missing visual workflow")
			}
			switch turns.Add(1) {
			case 1:
				_, _ = fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"id":"art1","type":"function","function":{"name":"local_art","arguments":"{\"path\":\"art/sky.png\",\"shape\":\"portrait\",\"prompt\":\"stars\"}"}}]},"finish_reason":"tool_calls"}]}`)
				return
			case 2:
				checkModelArtwork(t, serialized, expectArt)
			}
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
	}))
}

func TestVisualTurnEndToEnd(t *testing.T) {
	for _, test := range []struct{ name, task, body string }{
		{"direct", "Fes una il·lustració", ""},
		{"game", "Crea un joc de rol", ""},
		{"attached", "Llegeix TASK.md i fes la feina que hi descriu, en aquest directori.", "Aquest projecte té un web petit. Afegeix un catàleg amb una il·lustració."},
	} {
		t.Run(test.name, func(t *testing.T) { checkVisualTurn(t, test.task, test.body) })
	}
}

func checkVisualTurn(t *testing.T, task, body string) {
	t.Helper()
	// Even a short request should have a local option, scoped to this
	// project, with an image visible both to the model and in the UI.
	var generated, turns atomic.Int32
	server := localArtTurnServer(t, &generated, &turns, true, true)
	defer server.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	hints := attachVisualTestBrief(t, s, task, body)
	s.policy.AskEdits = false
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: server.URL}}
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	role := config.Role{Provider: "local", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	var previews int
	ctx, cancel := context.WithTimeout(t.Context(), 65*time.Second)
	defer cancel()
	ctx = hints.bind(ctx, s.cwd, task, agent.ModeCode)
	reply, hist, err := s.conduirTorn(ctx, task, agent.ModeCode, "code", s.cfg.Providers["local"], role, 5, s.cwd, s.policy, func(kind string, data any) {
		if kind == "approve_request" {
			t.Error("unexpected permission")
			cancel()
		}
		if kind == "tool_result" {
			ev := data.(map[string]string)
			if ev["visual_kind"] == "art" && strings.HasPrefix(ev["visual"], "data:image/jpeg;base64,") {
				if ev["visual_second"] != "" || strings.Contains(ev["output"], "Approximate landmarks") {
					t.Error("exposed model-only scene data")
				}
				previews++
			}
		}
	})
	if err != nil || reply != "done" || turns.Load() != 2 || generated.Load() != 1 || previews != 1 {
		t.Fatalf("err=%v reply=%q turns=%d generated=%d previews=%d", err, reply, turns.Load(), generated.Load(), previews)
	}
	if _, err := os.Stat(filepath.Join(s.cwd, "art", "sky.png")); err != nil {
		t.Fatal(err)
	}
	for _, msg := range hist {
		if strings.Contains(msg.Content, "Local art available") {
			t.Fatal("request-only prompt leaked into history")
		}
	}
}

func TestVisualTurnRespectsDeniedApprovalBeforeGeneration(t *testing.T) {
	for _, rule := range []string{"ask-edits", "image", "local_art"} {
		t.Run(rule, func(t *testing.T) {
			checkArtworkRejection(t, rule)
		})
	}
}

func checkArtworkRejection(t *testing.T, rule string) {
	t.Helper()
	var generated, turns atomic.Int32
	server := localArtTurnServer(t, &generated, &turns, true, false)
	defer server.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	s.policy.AskEdits = rule == "ask-edits"
	if s.policy.AskEdits {
		s.cfg.Permissions.Access = config.AccessAsk
	} else {
		s.policy.Tools = map[string]string{rule: "ask"}
	}
	const task = "Fes una il·lustració"
	s.convo = []llm.Message{{Role: "user", Content: task}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: server.URL}}
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	role := config.Role{Provider: "local", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	approvals, blocked := 0, 0
	_, _, err := s.conduirTorn(ctx, task, agent.ModeCode, "code", s.cfg.Providers["local"], role, 5, s.cwd, s.policy, func(kind string, data any) {
		switch kind {
		case "approve_request":
			approvals++
			rejectArtwork(t, s, rule, generated.Load(), data, cancel)
		case "blocked":
			blocked++
		case "tool_result":
			if data.(map[string]string)["visual"] != "" {
				t.Error("preview created after denial")
			}
		}
	})
	if err != nil || approvals != 1 || blocked != 1 || generated.Load() != 0 {
		t.Fatalf("err=%v approvals=%d blocked=%d generated=%d", err, approvals, blocked, generated.Load())
	}
	if _, err := os.Stat(filepath.Join(s.cwd, "art", "sky.png")); !os.IsNotExist(err) {
		t.Fatal("generated file after denial")
	}
}

func rejectArtwork(t *testing.T, s *Server, rule string, requests int32, data any, cancel context.CancelFunc) {
	t.Helper()
	req := data.(map[string]any)
	if req["name"] != "local_art" || requests != 0 || (rule != "ask-edits" && req["auto_approve_allowed"] != false) {
		t.Error("generation executed or bypassable before user permission")
	}
	rec := httptest.NewRecorder()
	s.handleApprove(rec, httptest.NewRequest(http.MethodPost, "/api/approve", strings.NewReader(fmt.Sprintf(`{"key":%q,"approve":false}`, req["key"]))))
	if rec.Code != 200 {
		t.Error(rec.Code)
		cancel()
	}

}

func TestVisualTurnUserDisablesArtEvenIfModelStillCallsIt(t *testing.T) {
	var generated, turns atomic.Int32
	server := localArtTurnServer(t, &generated, &turns, false, false)
	defer server.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	s.policy.AskEdits = false
	const task = "Crea una web sense generar imatges"
	s.convo = []llm.Message{{Role: "user", Content: task}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: server.URL}}
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	role := config.Role{Provider: "local", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	_, _, err := s.conduirTorn(ctx, task, agent.ModeCode, "code", s.cfg.Providers["local"], role, 5, s.cwd, s.policy, func(kind string, data any) {
		if kind == "approve_request" || kind == "tool_result" && data.(map[string]string)["visual"] != "" {
			t.Error("an excluded generation was offered")
			cancel()
		}
	})
	if err != nil || turns.Load() < 2 || generated.Load() != 0 {
		t.Fatalf("err=%v turns=%d generated=%d", err, turns.Load(), generated.Load())
	}
	if _, err := os.Stat(filepath.Join(s.cwd, "art", "sky.png")); !os.IsNotExist(err) {
		t.Fatal("generated despite opt-out")
	}
}

func attachVisualTestBrief(t *testing.T, s *Server, task, body string) briefHints {
	t.Helper()
	var hints briefHints
	content := task
	if body != "" {
		if err := os.WriteFile(filepath.Join(s.cwd, "TASK.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		var mapa string
		mapa, hints = mapForTurn(s.cwd, task, agent.ModeCode, nil, s.policy)
		if !hints.visual || !strings.Contains(mapa, body) {
			t.Fatal("skipped brief")
		}
		content += "\n\n" + mapa
	}
	s.convo = []llm.Message{{Role: "user", Content: content}}
	return hints
}

func checkModelArtwork(t *testing.T, serialized []byte, expectArt bool) {
	t.Helper()
	if expectArt && bytes.Contains(serialized, []byte("For an illustrated spatial game")) != bytes.Contains(serialized, []byte("Approximate landmarks")) {
		t.Error("missing or unexpected scene points")
	}
	if expectArt && (!bytes.Contains(serialized, []byte("Local artwork saved")) || !bytes.Contains(serialized, []byte("data:image/jpeg;base64,"))) {
		t.Error("no local preview sent to the model")
	}
}

func answerSceneTest(t *testing.T, w http.ResponseWriter, messages []json.RawMessage, tools int) bool {
	t.Helper()
	if len(messages) == 2 && bytes.Contains(messages[0], []byte("Locate usable landmarks")) {
		if tools > 0 || !bytes.Contains(messages[1], []byte("data:image/jpeg;base64,")) {
			t.Error("wrong scene measurement")
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"seat\":[420,535],\"floor\":[492,845],\"door\":[714,612]}"},"finish_reason":"stop"}]}`)
		return true
	}
	return false
}
