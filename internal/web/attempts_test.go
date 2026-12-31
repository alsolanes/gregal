package web

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// requireRepairEvidence checks that the reviewer evidence keeps the
// attempt count, the failed views, the elapsed time and the attempt
// guidance.
func requireRepairEvidence(t *testing.T, fields map[string]any) {
	t.Helper()
	if fields["repair_attempts"] != float64(1) {
		t.Fatalf("attempts missing from evidence: %v", fields["repair_attempts"])
	}
	if _, ok := fields["rejected_views"]; !ok {
		t.Fatal("rejected views missing from evidence")
	}
	if _, ok := fields["elapsed_minutes"]; !ok {
		t.Fatal("elapsed time missing from evidence")
	}
	if _, ok := fields["attempt_record"]; !ok {
		t.Fatal("attempt guidance missing from evidence")
	}
}

// checkInspectOrder checks that the independent review sees the failed
// view first and the current view last, so a slow-reader retry still
// receives the newest frame.
func checkInspectOrder(t *testing.T, ctx context.Context, c *codeReview, bad, good string) {
	t.Helper()
	seen := map[string][]string{}
	inspect := func(_ context.Context, h []llm.Message) (string, error) {
		seen["images"] = h[1].Images
		return "{}", nil
	}
	c.inspect(ctx, inspect)
	if len(seen["images"]) != 2 || seen["images"][0] != bad || seen["images"][1] != good {
		t.Fatalf("review order wrong: %d images", len(seen["images"]))
	}
}

// checkRepairRingBounded checks that the ring stays bounded when several
// repairs pile up.
func checkRepairRingBounded(t *testing.T, c *codeReview, bad string) {
	t.Helper()
	for range 4 {
		c.artNote = "still off"
		c.observe(reviewTool("screenshot", "ok", bad))
		c.observe(reviewTool("edit", "ok"))
	}
	if len(c.rejected) > 2 || len(c.rejectedSources) > 2 {
		t.Fatalf("rejected views unbounded: %d", len(c.rejected))
	}
}

// A repair after a visual critique must keep the pre-repair views, the
// attempt count and the elapsed time in the reviewer evidence, and the
// independent review must see the failed views next to the current ones.
func TestRepairKeepsBadViewsTimeAndAttempts(t *testing.T) {
	ctx := context.Background()
	c := newCodeReview("Crea un joc amb escenari", agent.ModeCode, true)
	bad := visualJPEG(testScene(true))
	good := visualJPEG(testScene(false))
	c.observe(reviewTool("write", "ok"))
	c.observe(reviewTool("screenshot", "ok", bad))
	read := func(_ context.Context, h []llm.Message) (string, error) {
		return `{"evidence":"actor diagonal","fix":"align to mattress"}`, nil
	}
	c.checkpoint(ctx, 6, 40, false, read)
	if c.artNote == "" {
		t.Fatal("critique not recorded")
	}
	// The repair edit keeps the bad view and counts the attempt.
	c.observe(reviewTool("edit", "ok"))
	if c.repairs != 1 || len(c.rejected) != 1 || c.rejected[0] != bad {
		t.Fatalf("lost the bad view: repairs=%d rejected=%d", c.repairs, len(c.rejected))
	}
	if !strings.Contains(c.rejectedSources[0], "before repair") {
		t.Fatalf("unlabelled rejected view: %q", c.rejectedSources[0])
	}
	// Additional edits in the same repair wave count once.
	c.observe(reviewTool("write", "ok"))
	if c.repairs != 1 {
		t.Fatal("double counted repair")
	}
	// A fresh capture re-arms the record for the next critique.
	c.observe(reviewTool("screenshot", "ok", good))
	if c.repairEdits != 0 {
		t.Fatal("record not re-armed")
	}
	var fields map[string]any
	if err := json.Unmarshal([]byte(c.evidence()), &fields); err != nil {
		t.Fatal(err)
	}
	requireRepairEvidence(t, fields)
	checkInspectOrder(t, ctx, c, bad, good)
	checkRepairRingBounded(t, c, bad)
	// A turn without critiques records nothing.
	other := newCodeReview("Crea una web amb hero", agent.ModeCode, true)
	other.observe(reviewTool("write", "ok"))
	if other.repairs != 0 || len(other.rejected) != 0 {
		t.Fatal("repair recorded without a critique")
	}
}

func TestEvidenceReportsElapsedWithoutRepairs(t *testing.T) {
	c := newCodeReview("Crea una web", agent.ModeCode, true)
	c.started = c.started.Add(-2 * time.Minute)
	var fields map[string]any
	if err := json.Unmarshal([]byte(c.evidence()), &fields); err != nil {
		t.Fatal(err)
	}
	if m, ok := fields["elapsed_minutes"].(float64); !ok || m < 1.9 || m > 2.1 {
		t.Fatalf("elapsed not reported: %v", fields["elapsed_minutes"])
	}
	if _, ok := fields["repair_attempts"]; ok {
		t.Fatal("attempts reported without repairs")
	}
}
