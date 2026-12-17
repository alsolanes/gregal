package llm

import (
	"strings"
	"testing"
)

// Una eina sense sortida ha d'arribar al provider amb el camp content: sense,
// alguns el rebutgen amb un 400 i la conversa queda encallada. A la sessió
// desada el missatge es conserva tal com era.
func TestEmptyToolResultKeepsContentOnTheWire(t *testing.T) {
	m := Message{Role: "tool", ToolCallID: "call_1"}
	b, err := marshalMessage(m, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"content":"(no output)"`) {
		t.Fatalf("el missatge de l'eina va sense content: %s", b)
	}
	if b, _ = marshalMessage(m, false); strings.Contains(string(b), "no output") {
		t.Fatalf("la sessió desada no ha de canviar: %s", b)
	}
	b, _ = marshalMessage(Message{Role: "tool", ToolCallID: "call_1", Content: "fet"}, true)
	if !strings.Contains(string(b), `"content":"fet"`) {
		t.Fatalf("un resultat amb text s'ha tocat: %s", b)
	}
	// La crida d'eines de l'assistent pot anar sense text: no s'hi afegeix res.
	b, _ = marshalMessage(Message{Role: "assistant", ToolCalls: []ToolCall{{ID: "call_1"}}}, true)
	if strings.Contains(string(b), "no output") {
		t.Fatalf("l'assistent no és una eina: %s", b)
	}
}
