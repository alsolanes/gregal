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

// Un torn de vent que esgota la ronda de passos segueix sol, sense dir res al
// model: abans rebia la consigna d'«explorar i respondre en el format demanat»
// cada cop, encara que estigués construint i no hi hagués cap resposta parcial.
func TestWindAutoContinueSendsNoExplorationPrompt(t *testing.T) {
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
	if err != nil || res.text != "Final reply" || res.parcial {
		t.Fatalf("err=%v text=%q parcial=%v", err, res.text, res.parcial)
	}
	if got := calls.Load(); got != 4 {
		t.Fatalf("model calls=%d, want 4 (two rounds of two steps)", got)
	}
	if prompted.Load() {
		t.Fatal("an auto-continued round must not receive any continue prompt")
	}
}
