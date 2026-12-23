package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// Even if the provider keeps proposing tools, the last call only summarizes.
func TestWindBudgetReservesSummaryWithoutAnotherRound(t *testing.T) {
	var calls atomic.Int32
	var prompted atomic.Bool
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "Continue the exploration") || strings.Contains(string(body), agent.PromptSegueixFeina) {
			prompted.Store(true)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if n := calls.Add(1); n <= 3 {
			_, _ = fmt.Fprintf(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"g%d","function":{"name":"glob","arguments":"{\"pattern\":\"*%d.go\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n", n, n)
		} else {
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Final reply\"},\"finish_reason\":\"stop\"}]}\n\n")
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	p := config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Providers["p"] = p
	ctx := s.interactiveWindCtx(context.Background())
	res, err := s.runReadOnlyLoopForRoleStream(ctx, "build it", 2, p, s.cfg.Roles["chat"], func(string, string) {})
	if err != nil || res.text == "" || !res.parcial {
		t.Fatalf("err=%v text=%q parcial=%v", err, res.text, res.parcial)
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("model calls=%d, want 3 (two steps and a summary)", got)
	}
	if prompted.Load() {
		t.Fatal("a final summary must not receive any continue prompt")
	}
}
