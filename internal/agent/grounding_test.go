package agent

import (
	"context"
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
	got := GroundQwen(groundingBase, groundingModel, h)
	if got[0].Content == "s" || len(got[1].Content) > 100 || got[1].ToolCallID != "old" || got[2].Content != msg.Content || h[0].Content != "s" || h[1].Content != msg.Content {
		t.Fatal("request mutated or not compacted")
	}
	if GroundQwen("https://example.org", groundingModel, h)[0].Content != "s" || GroundQwen(groundingBase, "deepseek", h)[0].Content != "s" {
		t.Fatal("wrong model")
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
