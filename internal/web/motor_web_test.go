package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// La web ara condueix el motor compartit. El motor resol les crides d'un
// pas en un ordre propi (les executables abans de les aprovacions), però
// la UI aparella targetes i resultats per ordre d'arribada: cada tool_call
// ha d'anar seguit del seu resultat (o de la seva aprovació) abans del
// següent. Un pas amb una lectura permesa i una escriptura que demana
// permís és el cas que ho trencaria.
func TestMotorWebAparellaCridesIAprovacions(t *testing.T) {
	var n atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req struct {
			Tools []json.RawMessage `json:"tools"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		if len(req.Tools) == 0 || n.Add(1) > 1 {
			w.Write([]byte(`{"choices":[{"message":{"content":"Fet i verificat."}}]}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"Miro i escric.","tool_calls":[` +
			`{"id":"r1","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.txt\"}"}},` +
			`{"id":"w1","type":"function","function":{"name":"write","arguments":"{\"path\":\"b.txt\",\"content\":\"hola\"}"}}]}}]}`))
	}))
	defer provider.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL + "/v1"}}
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	// «Demana abans de canviar» fa que write demani permís encara que sigui
	// dins del projecte: és l'escriptura que cal aprovar.
	s.policy.AskEdits = true
	s.cfg.Permissions.Access = config.AccessAsk
	if err := os.WriteFile(filepath.Join(s.cwd, "a.txt"), []byte("contingut"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Qui mira la pantalla aprova l'escriptura quan arriba.
	fet := make(chan struct{})
	go func() {
		defer close(fet)
		for i := 0; i < 400; i++ {
			s.mu.Lock()
			var ch chan bool
			for k, ar := range s.approvals {
				ch = ar.ch
				delete(s.approvals, k)
			}
			s.mu.Unlock()
			if ch != nil {
				ch <- true
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	rec := httptest.NewRecorder()
	s.handleAgent(rec, httptest.NewRequest(http.MethodPost, "/api/agent", strings.NewReader(`{"task":"llegeix a.txt i escriu b.txt","mode":"code"}`)))
	<-fet

	body := rec.Body.String()
	var ordre []string
	for _, m := range regexp.MustCompile(`event: (\w+)`).FindAllStringSubmatch(body, -1) {
		switch m[1] {
		case "thinking", "tool_call", "tool_result", "approve_request", "blocked", "assistant", "done":
			ordre = append(ordre, m[1])
		}
	}
	want := "thinking tool_call tool_result tool_call approve_request tool_result assistant done"
	if got := strings.Join(ordre, " "); got != want {
		t.Fatalf("ordre d'events = %q\nvolia        %q\n%s", got, want, body)
	}
	if b, err := os.ReadFile(filepath.Join(s.cwd, "b.txt")); err != nil || string(b) != "hola" {
		t.Fatalf("l'escriptura aprovada s'ha d'haver fet: %q %v", b, err)
	}
}

// Un torn tallat per max_tokens amb text no es llença ni es regenera: el
// fragment es conserva (i s'emet) i es demana una continuació amb el mateix
// pressupost. El que es veu és el que es desa.
func TestConduirTornConservaFragmentTallatIContinua(t *testing.T) {
	var budgets []int
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MaxTokens int `json:"max_tokens"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		budgets = append(budgets, req.MaxTokens)
		w.Header().Set("Content-Type", "text/event-stream")
		if len(budgets) == 1 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"incomplet\"},\"finish_reason\":null}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"length\"}]}\n\n")
		} else {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"complet\"},\"finish_reason\":null}]}\n\n")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 1024, ContextWindow: 32768}
	var tokens []string
	var errorsSeen []string
	reply, _, err := s.conduirTorn(context.Background(), "fes una resposta", agent.ModeCode, "chat", s.cfg.Providers["p"], role, 1, t.TempDir(), nil, func(kind string, data any) {
		if kind == "token" {
			tokens = append(tokens, data.(map[string]string)["text"])
		}
		if kind == "error" {
			errorsSeen = append(errorsSeen, data.(map[string]string)["message"])
		}
	})
	if err != nil {
		t.Fatalf("conduirTorn: %v", err)
	}
	if reply != "incompletcomplet" || strings.Join(tokens, "") != "incompletcomplet" {
		t.Fatalf("reply=%q emitted=%q, wanted the kept fragment plus its continuation", reply, strings.Join(tokens, ""))
	}
	if len(errorsSeen) != 0 {
		t.Fatalf("unexpected errors: %v", errorsSeen)
	}
	if len(budgets) != 2 || budgets[0] != 8192 || budgets[1] != 8192 {
		t.Fatalf("provider max_tokens=%v, wanted [8192 8192]", budgets)
	}
}

func TestConduirTornRecoversInterruptedStepWithoutReplayingTools(t *testing.T) {
	var attempts atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []llm.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		attempt := attempts.Add(1)
		if attempt == 1 {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"id":"read1","type":"function","function":{"name":"glob","arguments":"{\"pattern\":\"*.go\"}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		results := 0
		for _, msg := range req.Messages {
			if msg.Role == "tool" && msg.ToolCallID == "read1" {
				results++
			}
		}
		if results != 1 {
			t.Errorf("previous tool result missing or duplicated: %d", results)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if attempt == 2 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"discard\"}}]}\n\n")
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"recovered\"},\"finish_reason\":\"stop\"}]}\n\n")
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	var text strings.Builder
	toolResults := 0
	reply, _, err := s.conduirTorn(context.Background(), "inspect", agent.ModeCode, "code", s.cfg.Providers["p"], role, 3, t.TempDir(), nil, func(kind string, data any) {
		if kind == "token" {
			text.WriteString(data.(map[string]string)["text"])
		}
		// El text surt en viu: l'intent descartat s'ha vist, i steer_restart
		// és l'avís perquè la pantalla el retiri.
		if kind == "steer_restart" {
			text.Reset()
		}
		if kind == "tool_result" {
			toolResults++
		}
	})
	if err != nil || reply != "recovered" || text.String() != "recovered" || toolResults != 1 || attempts.Load() != 3 {
		t.Fatalf("reply=%q text=%q toolResults=%d attempts=%d err=%v", reply, text.String(), toolResults, attempts.Load(), err)
	}
}

func reviewProvider(t *testing.T, reviews *atomic.Int32) *httptest.Server {
	var count atomic.Int32
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []llm.Message
			Tools    []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) == 0 {
			http.Error(w, "invalid", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		content := "corrected"
		switch {
		case strings.Contains(req.Messages[0].Content, technicalPlan):
			content = "plan-marker"
		case strings.Contains(req.Messages[0].Content, independentReview):
			reviews.Add(1)
			if len(req.Messages) != 2 || strings.Contains(req.Messages[1].Content, "draft-marker") {
				t.Error("draft leaked")
			}
			content = "{\"evidence\":\"missing entry\",\"fix\":\"check-marker\"}"
		case len(req.Tools) == 0:
			content = "ok"
		default:
			switch count.Add(1) {
			case 1:
				_, _ = fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"id":"w1","type":"function","function":{"name":"write","arguments":"{\"path\":\"simple.txt\",\"content\":\"first\"}"}}]},"finish_reason":"tool_calls"}]}`)
				return
			case 2:
				content = "draft-marker"
			default:
				if !strings.Contains(fmt.Sprint(req.Messages), "check-marker") {
					t.Error("missing correction")
				}
			}
		}
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q},"finish_reason":"stop"}]}`, content)
	}))
}

func TestCodeReviewBeforeDelivery(t *testing.T) {
	var reviews atomic.Int32
	provider := reviewProvider(t, &reviews)
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	s.cwd = t.TempDir()
	s.policy.ProjectDir = s.cwd
	s.policy.AskEdits = false
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	var stream strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	reply, _, err := s.conduirTorn(ctx, "Build an app "+strings.Repeat("with keyboard shortcuts ", 6), agent.ModeCode, "code", s.cfg.Providers["p"], role, 8, s.cwd, s.policy, func(kind string, data any) {
		if kind == "token" {
			stream.WriteString(data.(map[string]string)["text"])
		}
	})
	if err != nil || reviews.Load() != 1 || reply != "corrected" || strings.Contains(stream.String(), "draft-marker") {
		t.Fatalf("reply=%q reviews=%d stream=%q err=%v", reply, reviews.Load(), stream.String(), err)
	}
}
