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

func TestVisualHistoryBoundsSeenImagesAndPreservesComparisons(t *testing.T) {
	h := []llm.Message{{Role: "user", Images: []string{"reference"}}}
	for _, view := range []string{"a", "b", "c", "d", "e"} {
		h = append(h, llm.Message{Role: "assistant"}, llm.Message{Role: "tool", Images: []string{view}})
	}
	h = append(h, llm.Message{Role: "assistant"}, llm.Message{Role: "tool", Images: []string{"desktop", "phone"}})
	out := dropSeenToolImages(h, 4)
	if len(out[0].Images) != 1 || len(out[6].Images) != 0 || out[8].Images[0] != "d" || out[10].Images[0] != "e" || len(out[12].Images) != 2 {
		t.Fatal("lost the user's reference, recent views or unseen pair")
	}
	if len(h[6].Images) != 1 || len(DropSeenToolImages(h)[6].Images) != 1 {
		t.Fatal("mutated history or affected other clients")
	}
	torn := NouTorn(OpcionsTorn{Hist: h, LocalVisual: true})
	if send := torn.histAmbSys(); len(send[6].Images) != 0 || len(send[12].Images) != 2 {
		t.Fatal("local visual option ignored")
	}
}

func TestVisualStepEffortOnlyAfterMechanicalSuccess(t *testing.T) {
	local := "http://127.0.0.1:8000/v1"
	c := Conductor{Torn: &Torn{o: OpcionsTorn{LocalVisual: true}}}
	mechanical := Pas{Ordre: OrdrePasModel, Mecanic: true}
	ctx := t.Context()
	if llm.AutoThinking(c.stepThinking(ctx, local, "", mechanical)) {
		t.Fatal("automatic local effort not reduced")
	}
	chosen := llm.WithThink(ctx, "high")
	if c.stepThinking(chosen, local, "", mechanical) != chosen ||
		c.stepThinking(ctx, local, "", Pas{Ordre: OrdrePasModel}) != ctx ||
		c.stepThinking(ctx, "https://api.example.org", "", mechanical) != ctx {
		t.Fatal("changed explicit effort, model decision or remote step")
	}
	c.Torn.o.LocalVisual = false
	if c.stepThinking(ctx, local, "", mechanical) != ctx {
		t.Fatal("effort changed outside local visual work")
	}
}

func TestVisualLocalEffortPreservesLongPrefix(t *testing.T) {
	c := Conductor{Torn: &Torn{o: OpcionsTorn{Mode: ModeCode, LocalCode: true}}}
	const local = "http://127.0.0.1:8080/v1"
	ctx := t.Context()
	p := Pas{Ordre: OrdrePasModel, promptSize: 13000, Mecanic: true}
	if llm.AutoThinking(c.stepThinking(ctx, local, "", p)) {
		t.Error("unnecessary mechanical effort")
	}
	for _, chosen := range []string{"yes", "high", "no"} {
		explicit := llm.WithThink(ctx, chosen)
		if c.stepThinking(explicit, local, "", p) != explicit {
			t.Error("explicit effort changed")
		}
	}
	p.promptSize = 39000
	if c.stepThinking(ctx, local, "", p) != ctx {
		t.Error("large prefix invalidated")
	}
	p.promptSize = 13000
	p.Mecanic = false
	if c.stepThinking(ctx, local, "", p) != ctx {
		t.Error("non-mechanical step affected")
	}
}

func TestVisualLocalAutoRolePreservesLongPrefix(t *testing.T) {
	c := Conductor{Torn: &Torn{o: OpcionsTorn{LocalCode: true}}}
	local := "http://127.0.0.1:8080/v1"
	p := Pas{Ordre: OrdrePasModel, promptSize: 50000, Mecanic: true}
	ctx := llm.WithThink(t.Context(), "auto")
	for _, role := range []string{"", "auto"} {
		if c.stepThinking(ctx, local, role, p) != ctx {
			t.Error("long local turn changed template", role)
		}
	}
	if llm.AutoThinking(c.stepThinking(ctx, local, "no", p)) || llm.AutoThinking(c.stepThinking(ctx, local, "yes", p)) {
		t.Error("lost explicit role choice")
	}
	if llm.AutoThinking(c.stepThinking(ctx, "https://api.example.org", "auto", p)) {
		t.Error("remote mechanical decision changed")
	}
	p.promptSize = 11000
	if llm.AutoThinking(c.stepThinking(ctx, local, "auto", p)) {
		t.Error("short mechanical decision changed")
	}
	chosen := llm.WithThink(ctx, "high")
	if c.stepThinking(chosen, local, "auto", p) != chosen {
		t.Error("auto role changed explicit context")
	}
}
