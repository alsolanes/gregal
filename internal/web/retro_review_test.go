package web

import (
	"strings"
	"testing"
)

// En obrir el retro, cada especialista revisa en paral·lel: publica el
// veredicte i com a molt tres troballes (gravetat normalitzada, rebuts
// filtrats, arranjament), sempre després del resum; el que no hi aplica
// calla i el que falla no trenca res.
func TestRetroParallelReviewsPublishFindings(t *testing.T) {
	fake := &retroFake{reviews: true}
	s := retroTestServer(t, fake)
	c := retroChannelFrom(t, retroPost(t, s, "/api/retro/start", `{}`))
	if c.Degraded {
		t.Fatal("a failing reviewer must not degrade the channel")
	}
	var qa []retroMessage
	standupDone := false
	for _, m := range c.Messages {
		switch m.Author {
		case "qa":
			if !standupDone {
				t.Fatal("reviews must come after the stand-up")
			}
			qa = append(qa, m)
		case "coordinator", "builder", "reviewer":
			if len(qa) > 0 {
				t.Fatalf("stand-up message after a review: %+v", m)
			}
			standupDone = true
		default:
			t.Fatalf("%s should stay silent (applies=false or invalid JSON): %+v", m.Author, m)
		}
	}
	if len(qa) != 4 {
		t.Fatalf("qa: verdict + 3 findings expected, got %d: %+v", len(qa), qa)
	}
	if qa[0].Kind != retroKindVerdict || qa[0].Text != "The parser has no tests." {
		t.Fatalf("verdict first: %+v", qa[0])
	}
	f := qa[1]
	if f.Kind != retroKindFinding || f.Severity != "high" || f.Title != "Parser helper untested" ||
		strings.Join(f.Receipts, ",") != "e6" || f.FixSuggestion == "" {
		t.Fatalf("finding: %+v", f)
	}
	if qa[2].Severity != "low" {
		t.Fatalf("unknown severity becomes low: %+v", qa[2])
	}
	if n := retroFindingCounts(c); n["high"] != 1 || n["low"] != 2 {
		t.Fatalf("counts: %v", n)
	}
	// El revisor ha vist el diff i només els agents que han fet la feina.
	body := fake.body(t, "(id qa)")
	if !strings.Contains(body, "calc.go") || strings.Contains(body, "- security (") {
		t.Fatal("review prompt: evidence of the workers only")
	}
	// Les respostes posteriors veuen les troballes.
	if ctx := retroRenderChannel(c, ""); !strings.Contains(ctx, "FINDING (high) Parser helper untested") {
		t.Fatalf("reply context lacks findings:\n%s", ctx)
	}
	// Una troballa amb arranjament es pot engegar com un torn.
	if rec := retroPost(t, s, "/api/retro/fix", `{"message_id":"`+f.ID+`"}`); rec.Code != 202 && rec.Code != 200 {
		t.Fatalf("fix from a finding: %d %s", rec.Code, rec.Body.String())
	}
}
