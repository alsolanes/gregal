package web

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

// Les converses llargues es tallen pels més antics i cada missatge té sostre.
func TestWindChatTurnsBudget(t *testing.T) {
	var prev []llm.Message
	for i := 0; i < 60; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		prev = append(prev, llm.Message{Role: role, Content: strings.Repeat("x", 5000)})
	}
	prev = append(prev, llm.Message{Role: "user", Content: "l'últim"})
	got := windChatTurns(prev)
	total := 0
	for _, m := range got {
		total += len(m.Content)
		if len([]rune(m.Content)) > windTurnMaxChars+4 {
			t.Fatalf("missatge massa llarg: %d", len(m.Content))
		}
	}
	if total > windTurnsMaxChars+windTurnMaxChars || got[len(got)-1].Content != "l'últim" || got[0].Role != "user" {
		t.Fatalf("total=%d n=%d", total, len(got))
	}
}
