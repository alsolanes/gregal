package tui

import (
	"strings"
	"testing"
	"time"

	"gregal/internal/ownership"
)

func TestOwnershipTextsTUI(t *testing.T) {
	ara := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	txt := mapaText(ownership.TheoryMap{Modules: []ownership.Module{
		{Name: "app", ADRs: []string{"0001-x.md"}, Lines: 10, User: 4, UserShare: 0.4, AgentShare: 0.6, LastDefended: &ara},
		{Name: "docs"},
	}})
	if !strings.Contains(txt, "| app | 1 | 40% | 60% | 2026-12-04 |") || !strings.Contains(txt, "| docs | 0 | – | – | – |") {
		t.Fatalf("mapa:\n%s", txt)
	}
	if mapaText(ownership.TheoryMap{}) != T("mapa.buit") {
		t.Fatal("mapa buit")
	}
	notes := notesText([]ownership.Note{{File: "app/q.go", Line: 3, Why: "Absorbeix pics.", Concept: "cua"}})
	if !strings.Contains(notes, "`app/q.go:3` Absorbeix pics. _(cua)_") {
		t.Fatalf("notes: %s", notes)
	}
	trobades := 0
	for _, c := range ordres() {
		if c.name == "perque" || c.name == "mapa" {
			trobades++
		}
	}
	if trobades != 2 {
		t.Fatal("/perque i /mapa han de sortir a l'autocompletat")
	}
}
