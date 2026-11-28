package web

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

// Els missatges antics (sense id desat) en reben un de derivat que no canvia
// entre lectures; dos missatges diferents no comparteixen id.
func TestMessageIDDerivedIsStable(t *testing.T) {
	a := llm.Message{Role: "assistant", Content: "hola", Ts: 1700000000}
	b := llm.Message{Role: "assistant", Content: "adéu", Ts: 1700000000}
	if messageID(a) != messageID(a) || !strings.HasPrefix(messageID(a), "h-") {
		t.Fatalf("id derivat inestable: %q", messageID(a))
	}
	if messageID(a) == messageID(b) {
		t.Fatal("dos missatges diferents amb el mateix id")
	}
	if got := messageID(llm.Message{ID: "m-x", Content: "hola"}); got != "m-x" {
		t.Fatalf("no respecta l'id desat: %q", got)
	}
	if newMessageID() == newMessageID() {
		t.Fatal("ids nous repetits")
	}
	rows := petHistoryJSON([]llm.Message{a, {Role: "user", Content: "ei", ID: "m-1"}})
	if rows[0]["id"] != messageID(a) || rows[1]["id"] != "m-1" {
		t.Fatalf("l'historial no porta els ids: %+v", rows)
	}
}
