package web

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestWindUnfinishedTurnDoesNotBecomePartOfTheNextInstruction(t *testing.T) {
	for _, kind := range []string{windPendingKind, turnErrorKind} {
		prev := []llm.Message{
			{Role: "user", Content: "first instruction"},
			{Role: "assistant", Content: "internal notification text", Kind: kind},
		}
		got := windTurnMessages("system", prev, "revised instruction")
		if len(got) != 4 || got[2].Role != "assistant" || got[2].Content == "" ||
			strings.Contains(got[2].Content, "internal notification") || got[3].Role != "user" ||
			!strings.Contains(got[3].Content, "revised instruction") || strings.Contains(got[3].Content, "first instruction") {
			t.Fatalf("%s: wrong turn boundary: %+v", kind, got)
		}
	}
}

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
	got := windChatTurns(prev, 0)
	total := 0
	for _, m := range got {
		total += len(m.Content)
		if len([]rune(m.Content)) > windTurnMaxChars+4 {
			t.Fatalf("missatge massa llarg: %d", len(m.Content))
		}
	}
	if total > windTurnsMinChars+windTurnMaxChars || got[len(got)-1].Content != "l'últim" || got[0].Role != "user" {
		t.Fatalf("total=%d n=%d", total, len(got))
	}
}

// Amb un model de finestra gran, el vent recorda tot el xat desat.
func TestWindChatTurnsKeepsALongChatWhenTheModelHasRoom(t *testing.T) {
	prev := []llm.Message{{Role: "user", Content: "la contrasenya del joc és Nespra"}}
	for i := range 80 {
		role := "assistant"
		if i%2 == 1 {
			role = "user"
		}
		prev = append(prev, llm.Message{Role: role, Content: strings.Repeat("x", 500)})
	}
	if got := windChatTurns(prev, 131072); !strings.Contains(got[0].Content, "Nespra") {
		t.Fatalf("the start of the chat was dropped: %d turns", len(got))
	}
	if got := windChatTurns(prev, 4000); strings.Contains(got[0].Content, "Nespra") {
		t.Fatal("a small window must still trim")
	}
}
