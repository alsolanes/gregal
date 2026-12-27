package web

import (
	"gregal/internal/llm"
	"testing"
)

func BenchmarkWindInflightHistory(b *testing.B) {
	key := conversationHistoryKey{kind: "wind"}
	end := windInflightBegin(key, llm.Message{Role: "user", Content: "next"}, turnKey{})
	defer end()
	hist := make([]llm.Message, 1000)
	for i := range hist {
		hist[i] = llm.Message{Role: "assistant", Content: "response"}
	}
	for b.Loop() {
		withWindInflight(key, hist)
	}
}
