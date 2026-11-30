package agent

import (
	"context"
	"testing"

	"gregal/internal/config"
)

func TestRememberNotesWritesAndSkipsDuplicates(t *testing.T) {
	cwd := t.TempDir()
	if err := config.Note(cwd, "Run go test ./... before committing"); err != nil {
		t.Fatal(err)
	}
	saved := RememberNotes(context.Background(), nil, cwd, []MemoryNote{
		{Text: "run go test ./... before committing."}, // ja hi era
		{Type: "convencio", Text: "Use gofmt on changed files only"},
		{Text: "use gofmt on changed files only"}, // repetida dins la mateixa tanda
	})
	if len(saved) != 1 || saved[0] != "Use gofmt on changed files only" {
		t.Fatalf("saved=%q", saved)
	}
	if notes := config.Notes(cwd, ""); len(notes) != 2 {
		t.Fatalf("notes=%q", notes)
	}
	d := config.LoadMemoryDoc(config.ProjectMemoryPath(cwd))
	found := false
	for _, r := range d.Records {
		if r.Text == "Use gofmt on changed files only" {
			found = r.Type == config.TipusConvencio
		}
	}
	if !found {
		t.Fatalf("el tipus de la nota no s'ha desat: %+v", d.Records)
	}
	// Sense projecte no s'escriu res enlloc.
	if got := RememberNotes(context.Background(), nil, "", []MemoryNote{{Text: "something"}}); len(got) != 0 {
		t.Fatalf("empty cwd saved=%q", got)
	}
}

func TestMemoryNoteAcceptsPlainStrings(t *testing.T) {
	var parsed struct {
		Notes []MemoryNote `json:"notes"`
	}
	if err := sideJSON(`{"notes":["old style", {"type":"ordre","text":"go test ./internal/x"}]}`, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Notes) != 2 || parsed.Notes[0].Text != "old style" || parsed.Notes[1].Type != "ordre" {
		t.Fatalf("parsed=%+v", parsed.Notes)
	}
}
