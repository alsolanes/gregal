package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hermesSkills fa una carpeta de skills com les de Hermes: SKILL.md amb
// capçalera YAML (claus niades a metadata, descripció en diverses línies) i
// references/, una sense `name` i una de plana.
func hermesSkills(t *testing.T) (dir, sk string) {
	t.Helper()
	dir = t.TempDir()
	sk = filepath.Join(dir, "research", "cloud-sync")
	if err := os.MkdirAll(filepath.Join(sk, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(sk, "SKILL.md"), "---\nname: cloud-sync\ndescription: >\n  Diagnose cloud sync conflicts\n  and merge data safely.\ncreated_by: agent\nmetadata:\n  hermes:\n    name: not-this-one\n    description: nor this\n---\n\n# Cloud sync\n\nRead the logs first.\n")
	write(filepath.Join(sk, "references", "nextcloud.md"), "Case collisions on Nextcloud.")
	write(filepath.Join(sk, ".hidden"), "no")
	// Sense `name`, el nom és el de la carpeta.
	if err := os.MkdirAll(filepath.Join(dir, "plain"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "plain", "SKILL.md"), "---\ndescription: \"A skill without a name\"\n---\nBody.")
	write(filepath.Join(dir, "flat.md"), "---\nname: flat\ndescription: a flat one\n---\nFlat body.")
	// Res de dins d'una carpeta amagada (còpies, arxivades).
	if err := os.MkdirAll(filepath.Join(dir, ".archive", "gone"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, ".archive", "gone", "SKILL.md"), "---\nname: gone\ndescription: archived\n---\nNo.")
	return dir, sk
}

func skillsByName(dir string) map[string]Skill {
	got := map[string]Skill{}
	for _, s := range DeDir(dir) {
		got[s.Nom] = s
	}
	return got
}

func TestFolderSkillsLikeHermes(t *testing.T) {
	dir, sk := hermesSkills(t)
	got := skillsByName(dir)
	cs, ok := got["cloud-sync"]
	if !ok || cs.Descripcio != "Diagnose cloud sync conflicts and merge data safely." || cs.Dir != sk || !strings.HasPrefix(cs.Cos, "# Cloud sync") {
		t.Fatalf("cloud-sync: %+v", cs)
	}
	if got["plain"].Descripcio != "A skill without a name" || got["flat"].Dir != "" || len(got) != 3 {
		t.Fatalf("%+v", got)
	}
}

// Els fitxers d'una skill en carpeta s'obren pel camí relatiu, sense sortir-ne.
func TestFolderSkillFiles(t *testing.T) {
	dir, _ := hermesSkills(t)
	got := skillsByName(dir)
	cs := got["cloud-sync"]
	if fs := Fitxers(cs); len(fs) != 1 || fs[0] != "references/nextcloud.md" {
		t.Fatalf("fitxers: %v", fs)
	}
	if text, err := Fitxer(cs, "references/nextcloud.md"); err != nil || text != "Case collisions on Nextcloud." {
		t.Fatalf("%q %v", text, err)
	}
	for _, bad := range []string{"../plain/SKILL.md", "../../flat.md", "references", "nope.md"} {
		if _, err := Fitxer(cs, bad); err == nil {
			t.Fatalf("%q s'hauria de refusar", bad)
		}
	}
	if _, err := Fitxer(got["flat"], "x.md"); err == nil {
		t.Fatal("una skill d'un sol fitxer no té fitxers")
	}
}
