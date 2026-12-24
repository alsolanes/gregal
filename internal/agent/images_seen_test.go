package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestDropSeenToolImagesKeepsOnlyUnseenWhenTheyAreHuge(t *testing.T) {
	img := "data:image/png;base64," + strings.Repeat("A", 1<<20)
	h := []llm.Message{
		{Role: "user", Content: "mira", Images: []string{img}},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "a"}}},
		{Role: "tool", ToolCallID: "a", Content: "pàgines", Images: []string{img, img}},
		{Role: "assistant", Content: "hi veig un error a la pàgina 5", ToolCalls: []llm.ToolCall{{ID: "b"}}},
		{Role: "tool", ToolCallID: "b", Content: "nova captura", Images: []string{img}},
	}
	out := DropSeenToolImages(h)
	if len(out[2].Images) != 0 || !strings.Contains(out[2].Content, "2 imatge(s)") {
		t.Fatalf("seen tool images kept: %+v", out[2])
	}
	if len(out[4].Images) != 1 {
		t.Fatal("the newest tool image, not yet seen, must stay")
	}
	if len(out[0].Images) != 1 {
		t.Fatal("images the user attached must stay")
	}
	if len(h[2].Images) != 2 || strings.Contains(h[2].Content, "imatge") {
		t.Fatal("the original history must not change")
	}
	plain := []llm.Message{{Role: "user", Content: "hola"}}
	if &DropSeenToolImages(plain)[0] != &plain[0] {
		t.Fatal("no copy when nothing changes")
	}
}

// The model has to be able to compare the screenshots of one page, and a new
// one must not rewrite what was already sent (prefix cache) at every step.
func TestDropSeenToolImagesKeepsRecentScreenshotsAndAStablePrefix(t *testing.T) {
	shot := "data:image/jpeg;base64," + strings.Repeat("A", 100<<10)
	var h, prev []llm.Message
	changes := 0
	for step := 1; step <= 40; step++ {
		h = append(h, llm.Message{Role: "assistant"}, llm.Message{Role: "tool", Content: "screenshot", Images: []string{shot}})
		out := DropSeenToolImages(h)
		n, rewritten := 0, false
		for i, m := range out {
			n += len(m.Images)
			if i < len(prev) && len(m.Images) != len(prev[i].Images) {
				if len(m.Images) != 0 {
					t.Fatalf("step %d: an image came back at %d", step, i)
				}
				rewritten = true
			}
		}
		if n < min(step, 5) || n > 12 {
			t.Fatalf("step %d: %d screenshots in view", step, n)
		}
		if rewritten {
			changes++
		}
		prev = out
	}
	if changes == 0 || changes > 8 {
		t.Fatalf("the prefix changed in %d of 40 steps", changes)
	}
}
