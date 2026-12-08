package llm

import (
	"encoding/json"
	"testing"
)

// Un missatge amb imatges es desa com a parts i s'ha de poder tornar a llegir
// (un encàrrec que havia mirat una captura no es podia carregar del disc).
func TestMessageWithImagesRoundTrips(t *testing.T) {
	in := []Message{
		{Role: "user", Content: "mira", Images: []string{"data:image/png;base64,AAAA"}, ID: "m-1", Ts: 7},
		{Role: "tool", ToolCallID: "c1", Images: []string{"data:image/png;base64,BBBB"}},
		{Role: "assistant", Content: "fet", Kind: "result", SpeakerID: "x"},
		{Role: "assistant", ToolCalls: []ToolCall{func() ToolCall {
			c := ToolCall{ID: "c1", Type: "function"}
			c.Function.Name = "read_image"
			c.Function.Arguments = "{}"
			return c
		}()}},
	}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out []Message
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("no es torna a llegir: %v\n%s", err, raw)
	}
	if out[0].Content != "mira" || len(out[0].Images) != 1 || out[0].Images[0] != in[0].Images[0] || out[0].ID != "m-1" || out[0].Ts != 7 {
		t.Fatalf("missatge amb imatge = %+v", out[0])
	}
	if out[1].Content != "" || len(out[1].Images) != 1 || out[1].ToolCallID != "c1" {
		t.Fatalf("resultat d'eina amb imatge = %+v", out[1])
	}
	if out[2].Content != "fet" || out[2].Kind != "result" || out[2].SpeakerID != "x" || out[2].Images != nil {
		t.Fatalf("missatge de text = %+v", out[2])
	}
	if len(out[3].ToolCalls) != 1 || out[3].ToolCalls[0].Function.Name != "read_image" {
		t.Fatalf("crida d'eina = %+v", out[3])
	}
	var m Message
	if err := json.Unmarshal([]byte(`{"role":"assistant","content":null}`), &m); err != nil || m.Content != "" {
		t.Fatalf("content null: %v %+v", err, m)
	}
}
