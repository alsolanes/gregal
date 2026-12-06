package skillimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/skills"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func skill(name, desc string) string {
	return "---\nname: " + name + "\ndescription: \"" + desc + "\"\nversion: 1.0.0\nmetadata:\n  hermes:\n    tags: [x]\n---\n\n# " + name + "\n\nBody.\n"
}

// Una carpeta de Hermes falsa: una skill apresa per l'agent (amb
// references/ i un .venv que no s'ha de copiar), una instal·lada per la
// persona, una que ve amb Hermes (a tres nivells), una d'arxivada, una que
// ja hi és a Gregal i les còpies del curator, que no compten.
func fakeHermes(t *testing.T) (home, dest string) {
	home, dest = t.TempDir(), t.TempDir()
	sk := filepath.Join(home, "skills")
	write(t, filepath.Join(sk, "productivity", "cloud-sync", "SKILL.md"), skill("cloud-sync", "Fix sync conflicts"))
	write(t, filepath.Join(sk, "productivity", "cloud-sync", "references", "nextcloud.md"), "Case collisions.")
	write(t, filepath.Join(sk, "productivity", "cloud-sync", ".venv", "lib.py"), "no")
	write(t, filepath.Join(sk, "research", "arxiv-orchestrator", "SKILL.md"), skill("arxiv-orchestrator", "Draft papers"))
	write(t, filepath.Join(sk, "mlops", "inference", "vllm", "SKILL.md"), skill("vllm", "Serve models with vLLM"))
	write(t, filepath.Join(sk, "notes", "old", "SKILL.md"), skill("old", "An archived one"))
	write(t, filepath.Join(sk, "notes", "kept", "SKILL.md"), skill("kept", "Already in Gregal"))
	write(t, filepath.Join(sk, ".curator_backups", "2026", "x", "SKILL.md"), skill("backup", "Not a skill to import"))
	write(t, filepath.Join(sk, ".bundled_manifest"), "vllm:abc\nold:def\n")
	write(t, filepath.Join(sk, ".usage.json"), `{"cloud-sync":{"created_by":"agent","state":"active","use_count":3},"old":{"created_by":"agent","state":"archived"},"vllm":{"created_by":null,"state":"stale"}}`)
	write(t, filepath.Join(dest, "kept.md"), "---\nname: kept\ndescription: mine\n---\nMine.")
	return home, dest
}

func discovered(t *testing.T) (home, dest string, found []Found) {
	t.Helper()
	home, dest = fakeHermes(t)
	found, err := Discover(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 5 {
		t.Fatalf("5 skills, sense les còpies del curator: %+v", found)
	}
	return home, dest, found
}

func TestHermesImportPlan(t *testing.T) {
	home, dest, found := discovered(t)
	plan := MakePlan(found, dest, false)
	var add []string
	for _, f := range plan.Add {
		add = append(add, f.Name)
	}
	if strings.Join(add, ",") != "arxiv-orchestrator,cloud-sync" {
		t.Fatalf("per defecte, l'apresa i la instal·lada: %v", add)
	}
	if !plan.Add[1].ByAgent || plan.Add[0].ByAgent {
		t.Fatalf("%+v", plan.Add)
	}
	report := Report(home, plan)
	for _, w := range []string{"cloud-sync (learned by Hermes)", "kept: already in Gregal", "old: archived in Hermes", "1 skipped: comes with Hermes"} {
		if !strings.Contains(report, w) {
			t.Fatalf("falta %q a l'informe:\n%s", w, report)
		}
	}
	if all := MakePlan(found, dest, true); len(all.Add) != 3 {
		t.Fatalf("amb --all també vllm: %+v", all.Add)
	}
}

func TestHermesImportCopy(t *testing.T) {
	_, dest, found := discovered(t)
	plan := MakePlan(found, dest, false)
	done, err := Apply(plan, dest, []string{"Cloud-Sync"})
	if err != nil || len(done) != 1 {
		t.Fatalf("només la d'--only: %v %v", done, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "cloud-sync", "references", "nextcloud.md")); err != nil {
		t.Fatal("les referències venen amb la skill")
	}
	if _, err := os.Stat(filepath.Join(dest, "cloud-sync", ".venv")); err == nil {
		t.Fatal("un .venv no es copia")
	}
	// Gregal la llegeix com una skill en carpeta, amb el seu fitxer.
	var got skills.Skill
	for _, s := range skills.DeDir(dest) {
		if s.Nom == "cloud-sync" {
			got = s
		}
	}
	if got.Descripcio != "Fix sync conflicts" || len(skills.Fitxers(got)) != 1 {
		t.Fatalf("%+v %v", got, skills.Fitxers(got))
	}
	// Tornar-hi no toca res: la que ja hi és queda com a «ja hi és».
	again := MakePlan(found, dest, false)
	if len(again.Add) != 1 || again.Add[0].Name != "arxiv-orchestrator" {
		t.Fatalf("%+v", again.Add)
	}
}

func TestHermesHomes(t *testing.T) {
	home, _ := fakeHermes(t)
	t.Setenv("HERMES_HOME", home)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if got := Homes(t.TempDir()); len(got) != 1 || got[0] != home {
		t.Fatalf("%v", got)
	}
	t.Setenv("HERMES_HOME", "")
	if got := Homes(t.TempDir()); len(got) != 0 {
		t.Fatalf("sense Hermes, cap: %v", got)
	}
}
