package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestDraftReferenceLeavesRequirementsLastAndAccountsForEscaping(t *testing.T) {
	input := persistentPrompt(PersistentSpec{Task: "Mantén les instruccions originals", Scope: "draft"}, PersistentResult{}, []string{"Sense resum"})
	ref := DraftReference{Name: "Ada", Voice: strings.Repeat("<persona>", 200), Skills: []DraftProcedure{{Name: "guia", Text: "Passos"}, {Name: "fitxa", Text: strings.Repeat("\n", 6000)}}}
	got, names := withDraftReference(input, ref, 500)
	if !json.Valid([]byte(got)) || !strings.HasSuffix(got, input[1:]) || len(got)-len(input) > 500 || strings.Join(names, ",") != "guia" {
		t.Fatal("optional references corrupted a short request")
	}
	got, names = withDraftReference(input, ref, 1)
	if got != input || len(names) != 0 {
		t.Fatal("references displaced the requirements")
	}
}

func TestDraftRechecksWindEachRoundAndStopsIfGone(t *testing.T) {
	cfg, spec, opts, calls := scriptedPersistent(t, "El far", persistentNo)
	n := 0
	opts.DraftWind = func(ctx context.Context, q string, room int) (DraftReference, bool) {
		n++
		if q != spec.Task || room > 8192 || room <= 0 || ctx.Err() != nil {
			t.Fatalf("unexpected query %q or budget %d", q, room)
		}
		return DraftReference{Name: "Ada", Skills: []DraftProcedure{{Name: "guia", Text: "un pas"}}}, n == 1
	}
	out := RunPersistent(context.Background(), llm.New(), cfg, spec, opts)
	if out.Reason != "wind_changed" || out.Status != "blocked" || n != 2 || calls.Load() != 2 || strings.Join(out.Skills, ",") != "guia" {
		t.Fatalf("draft continued as another worker: %s %s, lookups %d, calls %d, skills %v", out.Status, out.Reason, n, calls.Load(), out.Skills)
	}
}
