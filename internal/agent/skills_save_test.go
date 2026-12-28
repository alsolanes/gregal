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

func TestSkillSaveAlwaysReviewedAndPrivate(t *testing.T) {
	saveSetup(t)
	p := &Policy{ServerPowers: true}
	const args = `{"action":" SaVe ","nom":"Weekly-Report","description":"  Make\n reports ","body":"  Check the total.\r\n Done. "}`
	sk, err := SkillToSave(args)
	if err != nil || sk.Nom != "weekly-report" || sk.Descripcio != "Make reports" || sk.Cos != "Check the total.\n Done." {
		t.Fatal(sk, err)
	}
	for _, mode := range []string{ModeCode, ModeAutonomous, ModeDebug} {
		if d, _, personal := p.DecideAmbPersona(mode, "skill", args); d != "ask" || !personal {
			t.Errorf("%s unexpectedly decided %s", mode, d)
		}
	}
	for _, mode := range []string{ModeChat, ModeGoal, ModeInspect, ModePlan} {
		if d, _ := p.Decide(mode, "skill", args); d != "deny" {
			t.Errorf("%s can save: %s", mode, d)
		}
	}
	for _, args := range []string{`{"action":"search","name":"report"}`, `{"name":"weekly-report"}`} {
		if d, _ := p.Decide(ModeCode, "skill", args); d != "allow" {
			t.Error(d)
		}
	}
}

func TestSkillSaveRespectsOwnership(t *testing.T) {
	_, dir := saveSetup(t)
	sk, err := SkillToSave(`{"action":"save","name":"weekly-report","description":"When weekly","body":"Read and review."}`)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "weekly-report.md")
	for _, content := range []string{
		"---\nname: weekly-report\ndescription: me\ncreated_by: agent\ncreated_by: owner\n---\nBody",
		"---\nname: weekly-report\ndescription: me\ncreated_by: owner\ncreated_by: agent\n---\nBody",
		"---\nname: weekly-report\ndescription: me\nmetadata:\n  created_by: agent\n---\nBody",
		"---\nname: weekly-report\ndescription: me\n---\nExample:\ncreated_by: agent\n", "Markdown without front matter", "---\nname: other\ndescription: hidden\n---\nHi"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := DesaSkill([]string{dir}, sk.Nom, sk.Descripcio, sk.Cos); err == nil {
			t.Error("overwrote a protected file")
		}
		if data, _ := os.ReadFile(path); string(data) != content {
			t.Fatal("altered file")
		}
	}
}

func TestSkillDestinationHandlesNestedLegacyFileAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "reports", "weekly-report")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(folder, "SKILL.md")
	body := "---\r\nname: weekly-report\r\ndescription: weekly\r\ncreated_by: agent\r\n---\r\n" + strings.Repeat("Long text\r\n", 80000)
	if err := os.WriteFile(legacy, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := SkillDestination([]string{dir}, "weekly-report"); err != nil || path != legacy {
		t.Fatal(path, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "weekly-report.md"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := SkillDestination([]string{dir}, "weekly-report"); err == nil {
		t.Fatal("two agent files with identical name", path)
	}
}
