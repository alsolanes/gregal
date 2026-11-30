package config

import (
	"os"
	"strings"
	"testing"
)

func legacyFile(t *testing.T) string {
	t.Helper()
	path := t.TempDir() + "/memory.md"
	if err := os.WriteFile(path, []byte(legacyMemory), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMemoryLegacyRead(t *testing.T) {
	path := legacyFile(t)
	got := strings.Join(RecallAt(path, ""), "|")
	if got != "Escric en català.|- 2026-02-01: treballo a Barcelona|- 2026-01-05: m'agrada el verd|- sense data" {
		t.Fatalf("legacy recall: %q", got)
	}
	if p := LoadUserMemoryAt(path); strings.Contains(p, "<!--") || !strings.Contains(p, "[Other]") {
		t.Fatalf("prompt: %s", p)
	}
}

// En escriure-hi, queda en format v2 amb índex, i els clients continuen
// veient les línies de sempre.
func TestMemoryLegacyMigratesOnWrite(t *testing.T) {
	path := legacyFile(t)
	if err := RememberAt(path, "prefereixo respostes curtes"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	s := string(raw)
	for _, want := range []string{"<!-- gregal-memory v2", "nous=1", "Escric en català.", "## Other", "- 2026-01-05: m'agrada el verd <!-- id=", "tipus=altre", "revisat=2026-01-05"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	d1 := ParseMemory(s)
	d2 := ParseMemory(d1.Render())
	if len(d1.Records) != 4 || len(d2.Records) != 4 || d1.Records[0] != d2.Records[0] || d1.Records[3] != d2.Records[3] {
		t.Fatalf("round trip: %+v / %+v", d1.Records, d2.Records)
	}
	if lines := strings.Join(RecallAt(path, ""), "|"); strings.Contains(lines, "<!--") {
		t.Fatalf("metadata leaked to clients: %q", lines)
	}
}

func TestReplaceNotesKeepsMetadata(t *testing.T) {
	cwd := t.TempDir()
	if _, err := NoteRecord(cwd, "ordre", "go build -o gregal ."); err != nil {
		t.Fatal(err)
	}
	if _, err := NoteRecord(cwd, "parany", "On Windows quote paths with spaces"); err != nil {
		t.Fatal(err)
	}
	before := LoadMemoryDoc(ProjectMemoryPath(cwd))
	// La consolidació torna línies planes (com abans).
	if err := ReplaceNotes(cwd, []string{Notes(cwd, "build")[0]}); err != nil {
		t.Fatal(err)
	}
	after := LoadMemoryDoc(ProjectMemoryPath(cwd))
	if len(after.Records) != 1 || after.Records[0].Type != TipusOrdre {
		t.Fatalf("after=%+v", after.Records)
	}
	for _, r := range before.Records {
		if r.Text == "go build -o gregal ." && r.ID != after.Records[0].ID {
			t.Fatal("id lost")
		}
	}
	if after.LastReview == "" {
		t.Fatal("a tidy counts as a review")
	}
}
