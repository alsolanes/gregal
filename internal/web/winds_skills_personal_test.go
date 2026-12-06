package web

import (
	"os"
	"path/filepath"
	"testing"

	"gregal/internal/skills"
)

// Els vents veuen les skills de la persona (també les importades de
// Hermes, en carpeta) a més dels seus coneixements; amb el mateix nom mana
// la de la persona, com quan l'eina `skill` en busca una.
func TestWindsSeePersonalSkills(t *testing.T) {
	personal := t.TempDir()
	if err := os.MkdirAll(filepath.Join(personal, "productivity", "cloud-sync"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(personal, "productivity", "cloud-sync", "SKILL.md"), []byte("---\nname: cloud-sync\ndescription: fix sync conflicts\n---\nBody."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(personal, "cuina.md"), []byte("---\nname: cuina\ndescription: la de la persona\n---\nBody."), 0o600); err != nil {
		t.Fatal(err)
	}
	wind := []skills.Skill{{Nom: "cuina", Descripcio: "la del vent", Cos: "x"}, {Nom: "jardi", Descripcio: "plantes", Cos: "y"}}
	got := windAndPersonalSkills(wind, []string{personal, ""})
	if len(got) != 3 || got[0].Nom != "cloud-sync" || got[1].Descripcio != "la de la persona" || got[2].Nom != "jardi" {
		t.Fatalf("%+v", got)
	}
}
