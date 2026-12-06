package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// L'agent desa el que ha après com a skill (com Hermes): la torna a
// escriure si és seva, però no toca les de la persona ni tapa les
// integrades. Un vent (carpeta extra al context) la desa a la seva carpeta.
func saveSetup(t *testing.T) (work, personal string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	work = t.TempDir()
	personal = DirsSkills("")[0]
	if err := os.MkdirAll(personal, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(personal, "deploy.md"), []byte("---\r\nname: deploy\r\ndescription: mine\r\n---\r\nMine."), 0o600); err != nil {
		t.Fatal(err)
	}
	return work, personal
}

func TestSkillSaveLikeHermes(t *testing.T) {
	work, personal := saveSetup(t)
	save := `{"name":"Fix-Flaky-Tests","action":"save","description":"when go tests fail only in the full run","body":"1. Run the package alone.\n2. Look for shared temp dirs."}`
	out, _, err := ExecCtx(context.Background(), "", work, "skill", save)
	if err != nil || !strings.Contains(out, "Saved the skill fix-flaky-tests") {
		t.Fatalf("%q %v", out, err)
	}
	raw, _ := os.ReadFile(filepath.Join(personal, "fix-flaky-tests.md"))
	if !strings.Contains(string(raw), "created_by: agent") || !strings.Contains(string(raw), "shared temp dirs") {
		t.Fatalf("%s", raw)
	}
	// Al catàleg des del missatge següent, i es pot corregir.
	if out, _, err := ExecIn("", work, "skill", `{"name":"fix-flaky-tests"}`); err != nil || !strings.Contains(out, "Run the package alone") {
		t.Fatalf("%q %v", out, err)
	}
	if _, _, err := ExecCtx(context.Background(), "", work, "skill", `{"name":"fix-flaky-tests","action":"save","description":"when go tests fail only in the full run","body":"Updated."}`); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(personal, "fix-flaky-tests.md")); !strings.Contains(string(raw), "Updated.") {
		t.Fatalf("no s'ha corregit: %s", raw)
	}
}

func TestSkillSaveRefusesAndWinds(t *testing.T) {
	work, personal := saveSetup(t)
	for _, bad := range []string{
		`{"name":"deploy","action":"save","description":"x","body":"y"}`,   // de la persona
		`{"name":"sessions","action":"save","description":"x","body":"y"}`, // integrada
		`{"name":"a","action":"save","description":"x","body":"y"}`,        // nom massa curt
		`{"name":"ok-name","action":"save","description":"","body":"y"}`,   // sense descripció
	} {
		if _, _, err := ExecCtx(context.Background(), "", work, "skill", bad); err == nil {
			t.Fatalf("s'hauria de refusar: %s", bad)
		}
	}
	if raw, _ := os.ReadFile(filepath.Join(personal, "deploy.md")); !strings.Contains(string(raw), "Mine.") {
		t.Fatal("la de la persona no es toca")
	}

	windDir := t.TempDir()
	ctx := WithSkillsDirs(context.Background(), windDir)
	if _, _, err := ExecCtx(ctx, "", work, "skill", `{"name":"wind-trick","action":"save","description":"a wind's own","body":"Body."}`); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(windDir, "wind-trick.md")); err != nil {
		t.Fatal("un vent la desa a la seva carpeta")
	}
	if _, err := os.Stat(filepath.Join(personal, "wind-trick.md")); err == nil {
		t.Fatal("no a la de la persona")
	}
}
