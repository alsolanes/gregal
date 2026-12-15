package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type chainTransport func(*http.Request) (*http.Response, error)

func (f chainTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDeepSeekThinkingWire(t *testing.T) {
	for _, tc := range []struct{ base, level, want string }{
		{"https://api.deepseek.com", "no", "disabled"},
		{"https://API.DEEPSEEK.COM/v1", "none", "disabled"},
		{"https://api.deepseek.com", "high", ""},
		{"https://proxy.invalid/api.deepseek.com", "no", ""},
		{"https://api.deepseek.com.invalid", "no", ""},
	} {
		c := New()
		c.hc = &http.Client{Transport: chainTransport(func(r *http.Request) (*http.Response, error) {
			var body struct {
				Thinking thinkingSwitch `json:"thinking"`
				Enable   *bool          `json:"enable_thinking"`
				Template map[string]any `json:"chat_template_kwargs"`
				Effort   string         `json:"reasoning_effort"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Thinking.Type != tc.want {
				t.Errorf("%v: got %+v", tc, body)
			}
			if tc.want != "" && (body.Enable != nil || body.Template != nil || body.Effort != "") {
				t.Errorf("redundant flags: %+v", body)
			}
			if tc.level == "high" && body.Effort != "high" {
				t.Error("explicit effort lost")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"ok"}}]}`)), Header: make(http.Header)}, nil
		})}
		if _, err := c.Chat(WithThink(t.Context(), tc.level), tc.base, "", "deepseek-flash", []Message{{Role: "user", Content: "hi"}}, 0, 80); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReasoningBoundToResponseAndTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Messages []map[string]any `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
			return
		}
		if len(in.Messages) == 1 {
			if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"reasoning_content":"private-%s","tool_calls":[{"id":"call_0","type":"function","function":{"name":"read","arguments":"{}"}}]}}]}`, in.Messages[0]["content"]); err != nil {
				t.Error(err)
			}
			return
		}
		if got := in.Messages[1]["reasoning_content"]; got != "private-first" {
			t.Errorf("reused ID crossed conversations: %v", got)
		}
		if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := New()
	call := func(task string) []ToolCall {
		_, calls, err := c.ChatWithTools(t.Context(), srv.URL, "key", "deepseek-flash", []Message{{Role: "user", Content: task}}, 0, 64, nil)
		if err != nil || len(calls) != 1 {
			t.Fatalf("%v %v", err, calls)
		}
		return calls
	}
	first := call("first")
	call("second")
	h := []Message{{Role: "user", Content: "first"}, {Role: "assistant", ToolCalls: first}, {Role: "tool", ToolCallID: first[0].ID, Content: "file"}}
	if _, _, err := c.ChatWithTools(t.Context(), srv.URL, "key", "deepseek-flash", h, 0, 64, nil); err != nil {
		t.Fatal(err)
	}
	for _, target := range []Target{{srv.URL, "other", "deepseek-flash"}, {srv.URL, "key", "different"}, {"https://fallback.invalid", "key", "deepseek-flash"}} {
		h[1].ReasoningContent = "private-first"
		got := reasoningFor(h, target.BaseURL, target.APIKey, target.Model)
		if got[1].ReasoningContent != "" || h[1].ReasoningContent != "private-first" {
			t.Error("wrong target or history mutated")
		}
	}
	raw, err := json.Marshal(h)
	if err != nil || strings.Contains(string(raw), "private-") {
		t.Fatal("private receipt persisted")
	}
	var restored []Message
	if err = json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if reasoningFor(restored, srv.URL, "key", "deepseek-flash")[1].ReasoningContent != "" {
		t.Error("reconstructed reasoning from a stale ID")
	}
}

func TestActiveReasoningSurvivesGuides(t *testing.T) {
	c := &ReasoningCapture{}
	ctx := WithReasoningCapture(context.Background(), c)
	h := []Message{{Role: "assistant", Content: "I'll do it"}, {Role: "user", Content: "continue"}, {Role: "assistant", ToolCalls: []ToolCall{rtCall("a")}}, {Role: "tool", ToolCallID: "a", Content: "ok"}}
	noteReasoning(ctx, "http://host", "k", "m", nil, "one")
	c.Attach(&h[0])
	noteReasoning(ctx, "http://host", "k", "m", h[2].ToolCalls, "two")
	c.Attach(&h[2])
	c.Reset()
	wire := reasoningFor(SanitizeHist(h), "http://host", "k", "m")
	if wire[0].ReasoningContent != "one" || wire[2].ReasoningContent != "two" {
		t.Fatal("lost a step")
	}
	alternate := reasoningFor(h, "http://host", "k", "other")
	if alternate[0].ReasoningContent != "" || alternate[2].ReasoningContent != "" {
		t.Fatal("crossed targets")
	}
}

func TestSanitizeMatchesCallsWithinBatch(t *testing.T) {
	a := Message{Role: "assistant", ToolCalls: []ToolCall{rtCall("call_0")}}
	result := Message{Role: "tool", ToolCallID: "call_0", Content: "ok"}
	for _, h := range [][]Message{{a, result, a}, {a, a, result}} {
		got := SanitizeHist(h)
		var calls, results int
		for i, m := range got {
			calls += len(m.ToolCalls)
			if m.Role == "tool" {
				results++
				if i == 0 || len(got[i-1].ToolCalls) == 0 {
					t.Fatal("orphan result")
				}
			}
		}
		if calls != 1 || results != 1 {
			t.Fatalf("calls=%d results=%d", calls, results)
		}
	}
}
