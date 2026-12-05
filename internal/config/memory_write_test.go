package config

import (
	"strings"
	"testing"
)

func TestMemoryIndexGroupsByTypeAndHidesStale(t *testing.T) {
	d := MemoryDoc{Records: []Record{
		{ID: "1", Type: TipusParany, Text: "Windows paths need quotes", Created: "2026-01-01", Reviewed: "2026-01-01"},
		{ID: "2", Type: TipusOrdre, Text: "go build -o gregal .", Created: "2026-01-01", Reviewed: "2026-01-01"},
		{ID: "3", Type: TipusOrdre, Text: "uv run scripts/check.py", Created: "2026-01-01", Reviewed: "2026-03-01"},
		{ID: "4", Type: TipusOrdre, Text: "make all", Created: "2025-01-01", Reviewed: "2025-01-01", Stale: true},
	}}
	out := d.Render()
	cmds, gotchas := strings.Index(out, "## Commands"), strings.Index(out, "## Gotchas")
	if cmds < 0 || gotchas < cmds {
		t.Fatalf("sections out of order:\n%s", out)
	}
	if strings.Index(out, "uv run") > strings.Index(out, "go build") {
		t.Fatalf("most recently reviewed first:\n%s", out)
	}
	if !strings.Contains(out, "## Stale") || !strings.Contains(out, "obsolet") {
		t.Fatalf("stale section missing:\n%s", out)
	}
	if p := d.PromptText(); strings.Contains(p, "make all") {
		t.Fatalf("stale record injected: %s", p)
	}
}

func TestAddRecordUpdatesInsteadOfDuplicating(t *testing.T) {
	var d MemoryDoc
	first := d.AddRecord(NewRecord("ordre", "Deploy with ./ship.sh"))
	if first.Action != SaveAdded {
		t.Fatal(first)
	}
	same := d.AddRecord(NewRecord("", "deploy with ./ship.sh."))
	if same.Action != SaveRefreshed || len(d.Records) != 1 {
		t.Fatalf("same=%+v n=%d", same, len(d.Records))
	}
	more := d.AddRecord(NewRecord("", "Deploy with ./ship.sh (needs the VPN up)"))
	if more.Action != SaveUpdated || len(d.Records) != 1 || d.Records[0].ID != first.Record.ID || d.Records[0].Type != TipusOrdre {
		t.Fatalf("more=%+v records=%+v", more, d.Records)
	}
	if sim := d.SimilarRecords("Deploy with the new pipeline, not ship.sh"); len(sim) != 1 {
		t.Fatalf("similar=%+v", sim)
	}
	if sim := d.SimilarRecords("The database is Postgres 16"); len(sim) != 0 {
		t.Fatalf("unrelated=%+v", sim)
	}
}
