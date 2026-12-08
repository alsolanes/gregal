package agent

import (
	"context"
	"fmt"
	"testing"

	"gregal/internal/llm"
)

// Una captura arriba al model al pas següent i després ja no s'hi torna a
// enviar: el bucle compartit (vents, encàrrecs) creixia 100-800 KB per
// captura i cada pas tornava a pujar-les totes.
func TestLoopSendsEachScreenshotOnlyOnce(t *testing.T) {
	shot := func(id string) llm.ToolCall {
		c := llm.ToolCall{ID: id}
		c.Function.Name, c.Function.Arguments = "browser", `{"action":"screenshot","width":`+fmt.Sprint(300+int(id[0]))+`}`
		return c
	}
	l, _, seen := robustLoop(6, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
		if n <= 3 {
			return "", []llm.ToolCall{shot(string(rune('a' + n)))}, nil
		}
		return "fet", nil, nil
	})
	l.RunTool = func(context.Context, string, string) (string, []string, error) {
		return "captura", []string{"data:image/jpeg;base64,AAAA"}, nil
	}
	if _, _, err := l.RunMessages(context.Background(), []llm.Message{{Role: "user", Content: "fes una web"}}); err != nil {
		t.Fatal(err)
	}
	for i, h := range *seen {
		imgs := 0
		for _, m := range h {
			imgs += len(m.Images)
		}
		want := 1
		if i == 0 {
			want = 0
		}
		if imgs != want {
			t.Fatalf("pas %d: %d imatges a l'historial, volia %d", i+1, imgs, want)
		}
	}
}
