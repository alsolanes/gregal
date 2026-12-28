package main

import (
	"gregal/internal/skills"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPack(t *testing.T) {
	home := t.TempDir()
	src := filepath.Join(home, "skills", "example")
	dst := filepath.Join(home, "wind-skills", "demo")
	for _, d := range []string{dst, filepath.Join(src, "templates")} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(src, "SKILL.md"), "---\nname: example\ndescription: Make pages\n---\nTest procedure")
	write(filepath.Join(src, "templates", "page.html"), "demo")
	write(filepath.Join(src, "templates", ".env"), "excluded")
	for _, apply := range []bool{false, true, true} {
		if err := run(home, dst, apply); err != nil {
			t.Fatal(err)
		}
		cat := skills.DeDir(dst)
		if !apply {
			if len(cat) != 0 {
				t.Fatal("dry run wrote documents")
			}
			continue
		}
		if len(cat) != 1 {
			t.Fatal(len(cat))
		}
		refs := skills.BundleFor(cat[0])
		if len(refs) != 1 || refs["templates/page.html"] != "demo" {
			t.Fatal("unexpected references")
		}
	}
	write(filepath.Join(dst, ".hermes-resources", "terms.json"), `{"example":"publica web"}`)
	cat := skills.HeadersIn(dst)
	if len(skills.MatchProcedures(cat, "Publica la web", skills.ProcedureOptions{})) != 1 {
		t.Fatal("missing localized match")
	}
	write(filepath.Join(dst, "example.md"), "---\nname: example\ndescription: Local\n---\nEdited")
	if err := run(home, dst, true); err != nil {
		t.Fatal(err)
	}
	s := skills.DeDir(dst)[0]
	if !strings.Contains(s.Cos, "Edited") || skills.BundleFor(s) != nil {
		t.Fatal("revision isolation")
	}
}
