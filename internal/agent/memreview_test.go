package agent

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"gregal/internal/config"
)

func docOf(records ...config.Record) config.MemoryDoc {
	return config.MemoryDoc{Records: records}
}

func rec(id, typ, text, created string) config.Record {
	return config.Record{ID: id, Type: typ, Text: text, Created: created, Reviewed: created}
}

func reviewFixture() config.MemoryDoc {
	d := docOf(
		rec("a1", "altre", "Run go test ./internal/<pkg>", "2026-01-10"),
		rec("b2", "altre", "Tests: go test ./internal/<pkg> per package", "2026-03-01"),
		rec("c3", "altre", "Deploy with ./ship.sh", "2026-02-01"),
		rec("d4", "altre", "Node 18 is required", "2025-12-01"),
	)
	// Una proposta pendent que contradeia b2: ha de seguir el record fusionat.
	pend := rec("p9", "ordre", "Never run go test per package", "2026-04-01")
	pend.Conflict = "b2"
	d.Records = append(d.Records, pend)
	return d
}

var reviewFixtureOut = []ReviewedRecord{
	{From: []int{1, 2}, Type: "command", Text: "Run go test ./internal/<pkg> (one package at a time)"},
	{From: []int{3}, Type: "ordre", Text: "Deploy with ./ship.sh"},
	{From: []int{4}, Type: "context", Text: "Node 18 is required", Stale: true},
	{From: []int{1, 99}, Text: "reused number and invented number are ignored"},
}

func TestApplyReviewMergesAndClassifies(t *testing.T) {
	next, rep, err := ApplyReview(reviewFixture(), reviewFixtureOut)
	if err != nil {
		t.Fatal(err)
	}
	if rep != (ReviewReport{Before: 4, After: 4, Merged: 1, Stale: 1}) {
		t.Fatalf("report=%+v", rep)
	}
	if next.LastReview == "" || next.NewSince != 0 {
		t.Fatalf("header not reset: %+v", next)
	}
	merged, ok := next.Find("a1")
	if !ok || merged.Type != config.TipusOrdre || merged.Created != "2026-01-10" || !strings.Contains(merged.Text, "one package") {
		t.Fatalf("merged=%+v", merged)
	}
	if _, ok := next.Find("b2"); ok {
		t.Fatal("b2 should have been merged into a1")
	}
	if p, _ := next.Find("p9"); p.Conflict != "a1" {
		t.Fatalf("pending should follow the merge, got %q", p.Conflict)
	}
}

func TestApplyReviewMarksStaleThenDrops(t *testing.T) {
	next, _, err := ApplyReview(reviewFixture(), reviewFixtureOut)
	if err != nil {
		t.Fatal(err)
	}
	if stale, _ := next.Find("d4"); !stale.Stale || stale.Active() {
		t.Fatalf("d4 should be stale: %+v", stale)
	}
	// A la revisió següent, un obsolet que continua obsolet s'esborra.
	merged, _ := next.Find("a1")
	again, rep, err := ApplyReview(next, []ReviewedRecord{
		{From: []int{1}, Text: merged.Text},
		{From: []int{2}, Text: "Deploy with ./ship.sh"},
		{From: []int{3}, Text: "Node 18 is required", Stale: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Find("d4"); ok || rep.Dropped != 1 {
		t.Fatalf("stale twice should be dropped: %+v", rep)
	}
}

func TestApplyReviewRejectsWipingMemory(t *testing.T) {
	var rs []config.Record
	for i := 0; i < 8; i++ {
		rs = append(rs, rec(string(rune('a'+i)), "altre", "fact number "+string(rune('a'+i)), "2026-01-01"))
	}
	d := docOf(rs...)
	if _, _, err := ApplyReview(d, nil); err == nil {
		t.Fatal("an empty review must not wipe the memory")
	}
	_, _, err := ApplyReview(d, []ReviewedRecord{{From: []int{1}, Text: "fact number a"}})
	if !errors.Is(err, errReviewTooDestructive) {
		t.Fatalf("err=%v", err)
	}
}

func TestReviewMemoryFileSkipsWhenNotDue(t *testing.T) {
	path := t.TempDir() + "/memory.md"
	if err := os.WriteFile(path, []byte("- 2026-01-01: one\n- 2026-01-02: two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Dos records: no toca, i per tant no es crida cap model (client nil).
	rep, ok, err := ReviewMemoryFile(context.Background(), nil, &config.Config{}, config.Provider{}, config.Role{}, path, false)
	if ok || err != nil {
		t.Fatalf("rep=%+v ok=%v err=%v", rep, ok, err)
	}
	off := &config.Config{Memory: config.MemoryCfg{Review: config.MemoryReviewCfg{Enabled: "off"}}}
	if err := os.WriteFile(path, []byte("- a one\n- b two\n- c three\n- d four\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := ReviewMemoryFile(context.Background(), nil, off, config.Provider{}, config.Role{}, path, false); ok {
		t.Fatal("review disabled in config must not run")
	}
}
