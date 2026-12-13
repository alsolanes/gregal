package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Si la primera crida falla de manera passatgera abans de fer res, el
// reintent és la mateixa crida: no «continua on ho havies deixat» (un model
// petit que encara no ha començat es confon).
func TestWindTransientFirstFailureRetriesTheSameRequest(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		var b strings.Builder
		for _, m := range req.Messages {
			b.WriteString(m.Role + ": " + fmt.Sprint(m.Content) + "\n")
		}
		mu.Lock()
		bodies = append(bodies, b.String())
		n := len(bodies)
		mu.Unlock()
		// Totes les provatures del client fallen: l'error arriba al bucle.
		if n <= llm.RetryAttempts {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hola!\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer model.Close()
	waitBackground()
	oldBase, oldMax, oldJit := llm.RetryBase, llm.RetryMax, llm.RetryJitter
	llm.RetryBase, llm.RetryMax, llm.RetryJitter = time.Millisecond, time.Millisecond, 0
	defer func() { waitBackground(); llm.RetryBase, llm.RetryMax, llm.RetryJitter = oldBase, oldMax, oldJit }()
	s := decisionServer(t, model)
	raw := windChat(t, s, "digues hola")
	if !strings.Contains(raw, "Hola!") {
		t.Fatalf("el reintent havia de respondre:\n%s", raw)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) <= llm.RetryAttempts {
		t.Fatalf("calia un reintent, crides=%d", len(bodies))
	}
	for _, b := range bodies[llm.RetryAttempts:] {
		if strings.Contains(b, agent.PromptSegueixFeina) {
			t.Fatalf("el reintent no ha de dir «continua»:\n%s", b)
		}
	}
}
