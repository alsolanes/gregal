package agent

import (
	"gregal/internal/verify"
	"testing"
)

func TestPersistentStallEvidence(t *testing.T) {
	row := func(next string) PersistentRound {
		return PersistentRound{Review: &verify.PersistentReview{Verdict: verify.PersistentMore, Next: next, Criteria: []verify.PersistentCriterion{{ID: 1, Status: "missing"}}}}
	}
	a, b := row("Check final results for project Ada"), row("Ada project: check final results for")
	if !samePendingReview(a, b) {
		t.Fatal("reworded")
	}
	b.Review.Criteria[0].Quote = "new evidence"
	if samePendingReview(a, b) {
		t.Fatal("new evidence")
	}
}
