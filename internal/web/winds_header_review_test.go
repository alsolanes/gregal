package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/skills"
)

func TestWindRevisionIndexSeparatesMemoryQualityAndRestrictions(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- Fins demà")
	a := skills.Skill{Nom: "albarans", Descripcio: "Revisa albarans", Cos: "Primer pas"}
	b := skills.Skill{Nom: "factures", Descripcio: "Revisa factures", Cos: "Primera prova"}
	for _, sk := range []skills.Skill{a, b} {
		if err := s.saveWindSkill(id, sk); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	shelf, err := s.readShelf(id, now)
	if err != nil || len(shelf.Notes) != 3 {
		t.Fatal(err, shelf)
	}
	shelf.Marks[shelf.Notes[0].ID] = shelfMark{Kind: "temporary", Due: 1}
	shelf.Learning.Quality = map[string]skillQuality{procedureKey(id, b): {Passed: 1}}
	if err := s.storeShelf(id, shelf); err != nil {
		t.Fatal(err)
	}
	// Usage accounting writes only the sidecar. It must keep the association.
	state, err := s.loadShelfState(id, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.storeShelf(id, state); err != nil {
		t.Fatal(err)
	}
	d, err := s.procedureShelf(id)
	if err != nil {
		t.Fatal(err)
	}
	prompt := d.revisionChecks(now.Unix(), false)
	rank := d.revisionChecks(now.Unix(), true)
	if len(prompt) != 0 || rank.matches(a) || !rank.matches(b) {
		t.Fatalf("unrelated reads: prompt %v, rank %v", prompt, rank)
	}
	checkRevisionRestriction(t, s, id, shelf, a, b)
}
func checkRevisionRestriction(t *testing.T, s *Server, id string, shelf *windShelf, a, b skills.Skill) {
	t.Helper()
	now := time.Now()
	shelf.Marks[procedureKey(id, a)] = shelfMark{Kind: "conflict"}
	if err := s.storeShelf(id, shelf); err != nil {
		t.Fatal(err)
	}
	d, err := s.procedureShelf(id)
	if err != nil {
		t.Fatal(err)
	}
	prompt := d.revisionChecks(now.Unix(), false)
	if !prompt.matches(a) || prompt.matches(b) || s.currentProcedure(id, a, "") || !s.currentProcedure(id, b, "") {
		t.Fatalf("unrelated restriction: %v", prompt)
	}
	if strings.Contains(s.windSkillsSystem(id), "albarans") {
		t.Fatal("blocked revision advertised")
	}
	// Same header, new text: the hash is a lookup hint, not a verdict.
	a.Cos = "Una altra versió"
	if err = s.saveWindSkill(id, a); err != nil {
		t.Fatal(err)
	}
	if !s.currentProcedure(id, a, "") || !strings.Contains(s.windSkillsSystem(id), "albarans") {
		t.Fatal("new version inherited old restriction")
	}
	d.Marks[procedureKey(id, b)] = shelfMark{Kind: "conflict"}
	if !d.revisionChecks(now.Unix(), false).matches(skills.Skill{Nom: "old"}) {
		t.Fatal("skipped legacy mark")
	}
}

func TestImportDestinationsReadOnlyChosenCollision(t *testing.T) {
	wind, account := t.TempDir(), t.TempDir()
	write := func(dir, name, desc, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte("---\nname: "+name+"\ndescription: "+desc+"\n---\n"+body+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(wind, "prova-desti", "Precaució", "Al vent")
	write(wind, "no-triada", "Altra", strings.Repeat("x", maxProcedureSize))
	write(account, "prova-desti", "Precaució", "Al compte")
	next := skills.Skill{Nom: "prova-desti", Descripcio: "Precaució", Cos: "Al compte"}
	present := importDestinations([]string{wind, account}, []skills.Skill{next})
	file := present[next.Nom]
	if len(present) != 1 || file.header.Cos != "" || file.root != account || !file.identical(next) {
		t.Fatalf("expected a single winning header, got %d from %s", len(present), file.root)
	}
	write(account, "prova-desti", "Canvi", "Al compte")
	if file.identical(next) {
		t.Fatal("replaced header accepted")
	}
	write(account, "prova-desti", "Precaució", strings.Repeat("y", maxProcedureSize*2))
	if file.identical(next) {
		t.Fatal("oversized destination accepted")
	}
}
