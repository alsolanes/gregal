package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// El bucle compartit (vents, encàrrecs) manté les captures d'una mateixa
// feina a la vista, per comparar-les; quan pesen massa en surten les velles
// (abans creixia 100-800 KB per captura i cada pas tornava a pujar-les totes).
func TestLoopKeepsScreenshotsInViewWithinABudget(t *testing.T) {
	for _, c := range []struct {
		name string
		size int
		want []int
	}{{"captures normals", 4, []int{0, 1, 2, 3}}, {"captures enormes", seenImageBytes, []int{0, 1, 1, 1}}} {
		t.Run(c.name, func(t *testing.T) { loopImages(t, c.size, c.want) })
	}
}

func loopImages(t *testing.T, size int, want []int) {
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
		return "captura", []string{"data:image/jpeg;base64," + strings.Repeat("A", size)}, nil
	}
	if _, _, err := l.RunMessages(context.Background(), []llm.Message{{Role: "user", Content: "fes una web"}}); err != nil {
		t.Fatal(err)
	}
	for i, h := range *seen {
		imgs := 0
		for _, m := range h {
			imgs += len(m.Images)
		}
		if imgs != want[i] {
			t.Fatalf("pas %d: %d imatges a l'historial, volia %d", i+1, imgs, want[i])
		}
	}
}
