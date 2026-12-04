package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

// Una captura dins d'un resultat d'eina va com a missatge d'usuari després
// del lot: opencode Go respon 422 si el content d'un "tool" no és un string.
func TestImatgesDeResultatsDEinaVanEnUnMissatgeDUsuari(t *testing.T) {
	req := chatRequest{Model: "m", Messages: []Message{
		{Role: "system", Content: "sys"},
		{Role: "user", Content: "fes-ho"},
		{Role: "assistant", ToolCalls: []ToolCall{cridaEina("a", "screenshot"), cridaEina("b", "bash")}},
		{Role: "tool", ToolCallID: "a", Content: "captura adjunta", Images: []string{"data:image/png;base64,AAA"}},
		{Role: "tool", ToolCallID: "b", Content: "ok"},
		{Role: "assistant", Content: "fet"},
	}}
	raw, err := marshalChatRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Messages []struct {
			Role       string `json:"role"`
			Content    any    `json:"content"`
			ToolCallID string `json:"tool_call_id"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &w); err != nil {
		t.Fatal(err)
	}
	var rols []string
	for _, m := range w.Messages {
		rols = append(rols, m.Role)
		if m.Role == "tool" {
			if _, ok := m.Content.(string); !ok {
				t.Fatalf("el content d'un tool ha de ser string: %s", raw)
			}
		}
	}
	if got := strings.Join(rols, ","); got != "system,user,assistant,tool,tool,user,assistant" {
		t.Fatalf("ordre dels missatges: %s", got)
	}
	parts, ok := w.Messages[5].Content.([]any)
	if !ok || len(parts) != 2 || parts[1].(map[string]any)["type"] != "image_url" {
		t.Fatalf("la imatge ha d'anar al missatge d'usuari de després del lot: %s", raw)
	}
	if !strings.Contains(w.Messages[3].Content.(string), "next user message") {
		t.Fatalf("el resultat ha de dir on és la imatge: %v", w.Messages[3].Content)
	}
	// La conversa desada no canvia: la imatge continua al resultat.
	if len(req.Messages[3].Images) != 1 {
		t.Fatal("no s'ha de modificar l'historial original")
	}
}

func cridaEina(id, nom string) ToolCall {
	c := ToolCall{ID: id, Type: "function"}
	c.Function.Name, c.Function.Arguments = nom, "{}"
	return c
}

func TestSenseImatgesDEinaElCableNoCanvia(t *testing.T) {
	msgs := []Message{{Role: "user", Content: "hola", Images: []string{"x"}}, {Role: "tool", ToolCallID: "a", Content: "ok"}}
	if got := imatgesEinaComUsuari(msgs); &got[0] != &msgs[0] {
		t.Fatal("sense imatges als tools no s'ha de copiar res")
	}
}
