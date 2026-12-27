package llm

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRequestMessageEncodingParity(t *testing.T) {
	call := ToolCall{}
	call.Function.Arguments = "{bad"
	msgs := []Message{
		{Role: "user", Content: "<>&\nà龍", ID: "local", SpeakerID: "private", Ts: 123},
		{Role: "assistant", ReasoningContent: "reason", ToolCalls: []ToolCall{call}},
		{Role: "tool", ToolCallID: "id", Content: "result"},
	}
	for _, input := range [][]Message{nil, msgs, append(msgs, Message{Role: "user", Images: []string{"data:image/png;base64,AA=="}})} {
		encode := func(trace bool) []byte {
			fields, err := requestMessages(input, trace)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			return raw
		}
		if !bytes.Equal(encode(false), encode(true)) {
			t.Fatal("wire encoding changed")
		}
	}
	if msgs[1].ToolCalls[0].Function.Arguments != "{bad" {
		t.Fatal("mutated history")
	}
}

func BenchmarkEncodeHistory(b *testing.B) {
	req := chatRequest{Model: "bench", Stream: true}
	for range 40 {
		req.Messages = append(req.Messages, Message{Role: "user", Content: "read <file> & explain"},
			Message{Role: "assistant", Content: strings.Repeat("text ", 60)},
			Message{Role: "user", Content: strings.Repeat("line of context\n", 512)})
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := encodeChatRequest(req, false); err != nil {
			b.Fatal(err)
		}
	}
}
