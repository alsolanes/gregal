package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestProjectBatch(t *testing.T) {
	names := []string{"read", "read", "local_art", "screenshot", "read", "read", "browser", "bash"}
	calls := make([]llm.ToolCall, len(names))
	for i, n := range names {
		calls[i].ID = fmt.Sprint(i)
		calls[i].Function.Name = n
		calls[i].Function.Arguments = "{}"
	}
	for _, tc := range []struct {
		live   bool
		stop   int
		visits string
	}{
		{true, -1, "r0r2s0s1s2r3s3r4r6s4s5s6r7s7"},
		{false, -1, "r0r2r3r4r6r7s0s1s2s3s4s5s6s7"},
		{true, 3, "r0r2s0s1s2r3"},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		var b strings.Builder
		run := func(i int, c llm.ToolCall) agent.Execucio {
			fmt.Fprintf(&b, "r%d", i)
			if i == tc.stop {
				cancel()
			}
			return agent.Execucio{Call: c}
		}
		out := runProjectBatch(ctx, calls, tc.live, run, func(i int, o *agent.Execucio) {
			if o.Call.ID != fmt.Sprint(i) {
				t.Fatal(i, o.Call.ID)
			}
			fmt.Fprintf(&b, "s%d", i)
			o.Sortida = "observed"
		})
		cancel()
		if b.String() != tc.visits || tc.stop >= 0 && out != nil || tc.stop < 0 && len(out) != len(calls) {
			t.Error(b.String(), tc.visits, len(out))
		}
		for _, o := range out {
			if o.Sortida != "observed" {
				t.Error("model missing observation")
			}
		}
	}
}

func twoRenderServer(t *testing.T, requests, previews, turns *atomic.Int32) *httptest.Server {
	t.Helper()
	raw := []string{strings.Split(testVisual(t, 35), ",")[1], strings.Split(testVisual(t, 191), ",")[1]}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/images/generations" {
			idx := requests.Add(1) - 1
			if previews.Load() != idx {
				t.Error("render started with a pending preview", idx)
			}
			if idx >= 2 {
				http.Error(w, "extra request", 400)
				return
			}
			_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, raw[idx])
			return
		}
		var req struct{ Tools []json.RawMessage }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		if len(req.Tools) > 0 && turns.Add(1) == 1 {
			_, _ = fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[
				{"id":"sky1","type":"function","function":{"name":"local_art","arguments":"{\"path\":\"a.png\",\"shape\":\"portrait\",\"prompt\":\"stars\"}"}},
				{"id":"sky2","type":"function","function":{"name":"local_art","arguments":"{\"path\":\"b.png\",\"shape\":\"portrait\",\"prompt\":\"moon\"}"}}
			]},"finish_reason":"tool_calls"}]}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
	}))
}

// A slow second render must not hold back the first image. Go through
// the same HTTP providers, policy and turn event path as the desktop.
func TestVisualTurnStreamsFirstAssetBeforeSecondRender(t *testing.T) {
	var requests, previews, turns atomic.Int32
	server := twoRenderServer(t, &requests, &previews, &turns)
	defer server.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	s.policy.AskEdits = false
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: server.URL}}
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	role := config.Role{Provider: "local", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	reply, _, err := s.conduirTorn(ctx, "Fes dues il·lustracions", agent.ModeCode, "code", s.cfg.Providers["local"], role, 5, s.cwd, s.policy, func(kind string, data any) {
		if kind == "approve_request" {
			t.Error("unexpected permission")
			cancel()
		}
		if kind == "tool_result" {
			ev := data.(map[string]string)
			if ev["visual_kind"] == "art" && strings.HasPrefix(ev["visual"], "data:image/jpeg;base64,") {
				if ev["id"] != fmt.Sprintf("sky%d", previews.Add(1)) {
					t.Error("wrong order", ev["id"])
				}
			}
		}
	})
	if err != nil || reply != "done" || turns.Load() != 2 || previews.Load() != 2 || requests.Load() != 2 {
		t.Fatalf("reply=%q err=%v steps=%d previews=%d requests=%d", reply, err, turns.Load(), previews.Load(), requests.Load())
	}
}
