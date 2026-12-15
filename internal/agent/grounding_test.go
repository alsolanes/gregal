package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

const groundingBase = "http://127.0.0.1:8731/v1"
const groundingModel = "halogen-qwen3.8-flash-next"

func TestQwenGrounding(t *testing.T) {
	msg := llm.Message{Role: "tool", Content: strings.Repeat("x", 3000), ToolCallID: "old"}
	h := []llm.Message{{Role: "system", Content: "s"}, msg, msg}
	h[2].ToolCallID = "new"
	before := GroundQwen(groundingBase, groundingModel, h[:2])
	got := GroundQwen(groundingBase, groundingModel, h)
	if got[0].Content == "s" || h[0].Content != "s" || h[2].Content != msg.Content {
		t.Fatal("grounding must only change the outgoing request")
	}
	if got[1].Content != msg.Content || got[1].Content != before[1].Content {
		t.Fatal("compaction changed the cached prefix")
	}
	if got[1].ToolCallID != "old" || got[2].ToolCallID != "new" || len(got[2].Content) > 100 {
		t.Fatal("expected a short reference preserving both tool IDs")
	}
	next := append(h, llm.Message{Role: "user", Content: "again"}, msg)
	if GroundQwen(groundingBase, groundingModel, next)[4].Content != msg.Content {
		t.Fatal("a new turn must keep its own evidence")
	}
	if GroundQwen("https://example.org", groundingModel, h)[0].Content != "s" || GroundQwen(groundingBase, "deepseek", h)[0].Content != "s" {
		t.Fatal("wrong model")
	}
}

func TestAdaptiveQwenRequest(t *testing.T) {
	requests := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Effort string `json:"reasoning_effort"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		requests <- req.Effort
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	}))
	defer srv.Close()
	client := llm.New()
	for _, tc := range []struct{ model, setting, override, text, want string }{
		{groundingModel, "auto", "", "Hola!\n\n[time now: Monday, 2 January 2006, 15:04 MST · reply in Catalan]", "none"},
		{groundingModel, "", "", "Cerca el temps de demà", "low"},
		{groundingModel, "auto", "", "Escriu una funció Python", "medium"},
		{groundingModel, "auto", "", "Escriu una funció", "medium"},
		{groundingModel, "auto", "", "Per què falla el test?", "high"},
		{groundingModel, "auto", "", "Revisa l'arquitectura", "xhigh"},
		{groundingModel, "auto", "no", "Depura aquest bug", "none"},
		{groundingModel, "high", "", "Hola", "high"},
		{"deepseek", "auto", "", "Hola", ""},
	} {
		r := config.Role{Think: tc.setting, Model: tc.model}
		h := []llm.Message{{Role: "user", Content: tc.text}}
		ctx := llm.WithThink(llm.WithThink(context.Background(), tc.setting), tc.override)
		ctx = QwenContext(ctx, srv.URL, r, h, false)
		if _, _, err := client.ChatWithTools(ctx, srv.URL, "", tc.model, h, 0, 4096, nil); err != nil {
			t.Fatal(err)
		}
		if got := <-requests; got != tc.want {
			t.Errorf("%s: got %q want %q", tc.text, got, tc.want)
		}
	}
}

func TestQwenEffortAfterTool(t *testing.T) {
	h := []llm.Message{
		{Role: "user", Content: "Consulta l'estat"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva("1", "web_search", "{}")}},
		{Role: "tool", ToolCallID: "1", Content: "architecture debug"},
	}
	if qwenEffort(h) != "low" {
		t.Fatal("tool content changed the task")
	}
	h[2].Content = "ERROR: timeout"
	if qwenEffort(h) != "high" {
		t.Fatal("missed failed tool")
	}
}

func TestQwenEffortResets(t *testing.T) {
	if got := qwenEffort(nil); got != "medium" {
		t.Fatalf("empty history: %q", got)
	}
	h := []llm.Message{
		{Role: "user", Content: "Consulta l'estat"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva("1", "web_search", "{}")}},
		{Role: "tool", ToolCallID: "1", Content: "ERROR: timeout"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva("2", "web_search", "{}")}},
		{Role: "tool", ToolCallID: "2", Content: "ok"},
	}
	if got := qwenEffort(h); got != "low" {
		t.Fatalf("successful retry retained failure: %q", got)
	}
	h = append(h, llm.Message{Role: "user", Content: "gràcies"})
	if got := qwenEffort(h); got != "no" {
		t.Fatalf("latest request ignored: %q", got)
	}
}

func TestQwenChecks(t *testing.T) {
	cfg := &config.Config{}
	check := func(h []llm.Message, answer string, warn bool) {
		t.Helper()
		var streamed string
		got := CheckQwenAnswer(context.Background(), nil, cfg, groundingBase, groundingModel, t.TempDir(), h, answer, func(delta string) { streamed += delta })
		if (got != answer) != warn || got != answer+streamed {
			t.Fatal(got)
		}
	}
	check(nil, "All tests passed.", true)
	check(nil, "Not all tests passed.", false)
	check(nil, "He creat `missing.txt`", true)
	h := []llm.Message{{Role: "tool", Name: "web_search", Content: "https://site.test/a"}}
	check(h, "[source](https://site.test/a)", false)
	check(h, "[source](https://site.test/ab)", true)
}

func TestQwenReviewOptIn(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"CONFLICT"}}]}`)
	}))
	defer srv.Close()
	cfg := &config.Config{Roles: map[string]config.Role{"reviewer": {Provider: "demo", Model: "review"}}, Providers: map[string]config.Provider{"demo": {BaseURL: srv.URL}}}
	check := func(answer string) string {
		return CheckQwenAnswer(context.Background(), llm.New(), cfg, groundingBase, groundingModel, "", nil, answer, nil)
	}
	t.Setenv("GREGAL_GROUNDING_REVIEWER", "")
	check("All tests passed.")
	t.Setenv("GREGAL_GROUNDING_REVIEWER", "demo/review")
	check("hello")
	if n.Load() != 0 {
		t.Fatal("unexpected review")
	}
	if !strings.Contains(check("All tests passed."), "reviewer") || n.Load() != 1 {
		t.Fatal("missing review")
	}
}
