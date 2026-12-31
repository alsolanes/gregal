package web

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// The request, plan and standing workflow must stay byte-identical between
// the model calls of a turn so the cached prompt prefix survives, while the
// mid-turn guidance (critique, final note, stop cue) still reaches the
// model on the newest observation.
func TestPromptPrefixStableAcrossSteps(t *testing.T) {
	const task = "Crea una web d'observatori amb reserva"
	c := newCodeReview(task, agent.ModeCode, true)
	c.prepare(context.Background(), func(_ context.Context, h []llm.Message) (string, error) {
		return "direcció: cúpula visible", nil
	})
	history := func() []llm.Message {
		return []llm.Message{
			{Role: "user", Content: task},
			{Role: "assistant", Content: ""},
			{Role: "tool", Content: "wrote index.html"},
		}
	}
	first := c.prompt(history())
	stable := first[0].Content
	if !strings.Contains(stable, "cúpula visible") {
		t.Fatal("plan missing")
	}
	// Mid-turn: a critique and the final note arrive, plus more history.
	c.artNote = "la cúpula queda tapada pel formulari"
	c.finalNote = "Final stretch. Use remaining steps for focused fixes."
	later := append(history(), llm.Message{Role: "tool", Content: "screenshot ok"})
	second := c.prompt(later)
	if second[0].Content != stable {
		t.Fatal("request prefix changed mid-turn")
	}
	if !strings.Contains(second[3].Content, "la cúpula queda tapada") {
		t.Fatal("critique missing from the newest observation")
	}
	if !strings.Contains(second[3].Content, "Final stretch") {
		t.Fatal("final note missing from the newest observation")
	}
	if strings.Contains(second[0].Content, "la cúpula queda tapada") {
		t.Fatal("volatile guidance moved into the stable prefix")
	}
	// Without a trailing tool message the guidance falls back to the brief
	// instead of being dropped.
	c.artNote = "marges gairebé uniformes"
	compact := []llm.Message{{Role: "user", Content: task}}
	third := c.prompt(compact)
	if !strings.Contains(third[0].Content, "marges gairebé uniformes") || third[0].Content == stable {
		t.Fatal("volatile guidance lost without a tool message")
	}
}

// A one-shot turn (limit <= 1) must not spend a full model call on a
// separate plan; a persistent turn keeps it.
func TestPlanRoundtripSkippedForOneShotTurns(t *testing.T) {
	ctx := context.Background()
	c := newCodeReview("Crea una web amb un formulari de reserva i la cúpula ben visible", agent.ModeCode, false)
	if c.limit != 1 {
		t.Fatalf("unexpected one-shot limit %d", c.limit)
	}
	calls := 0
	if c.prepare(ctx, func(context.Context, []llm.Message) (string, error) {
		calls++
		return "plan", nil
	}) || calls != 0 || !c.planned {
		t.Fatal("one-shot turn paid the planning roundtrip")
	}
	const oneShot = "Crea una web amb un formulari de reserva i la cúpula ben visible"
	got := c.prompt([]llm.Message{{Role: "user", Content: oneShot}})[0].Content
	if !strings.Contains(got, "hardest user journey") && !strings.Contains(got, "art direction") {
		t.Fatalf("inline planning brief missing: %.200s", got)
	}
	p := newCodeReview("Crea una web amb formulari de reserva", agent.ModeCode, true)
	plans := 0
	p.prepare(ctx, func(context.Context, []llm.Message) (string, error) {
		plans++
		return "pla persistent", nil
	})
	if plans != 1 || p.plan != "pla persistent" {
		t.Fatal("persistent turn lost its plan call")
	}
}
