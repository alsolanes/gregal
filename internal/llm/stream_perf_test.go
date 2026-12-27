package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Replay a single large tool call. Neither a provider nor tool execution is involved.
func BenchmarkStreamToolArguments(b *testing.B) {
	const fragment = "0123456789abcdef0123456789abcdef"
	args := `{"text":"` + strings.Repeat(fragment, 1024) + `"}`
	var body strings.Builder
	for i := 0; i < len(args); i += 32 {
		head := ""
		if i == 0 {
			head = `"name":"write",`
		}
		fmt.Fprintf(&body, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{%s\"arguments\":%q}}]}}]}\n\n", head, args[i:min(len(args), i+32)])
	}
	body.WriteString("data: [DONE]\n\n")
	stream := body.String()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(stream))
	}))
	defer server.Close()
	client := New()
	for b.Loop() {
		_, calls, err := client.chatStreamWithToolsInner(context.Background(), server.URL, "", "test", []Message{{Role: "user", Content: "benchmark"}}, 0, 16000, []ToolSpec{{Name: "write"}}, nil, nil)
		if err != nil || len(calls) != 1 || calls[0].Function.Arguments != args {
			b.Fatalf("calls=%d err=%v", len(calls), err)
		}
	}
}
