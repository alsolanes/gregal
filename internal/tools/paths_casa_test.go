package tools

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// ~/x és la carpeta de l'usuari, també per a l'eina (no <projecte>/~/x).
func TestExpandHomeALesEines(t *testing.T) {
	casa := t.TempDir()
	old := homeDir
	homeDir = func() string { return casa }
	defer func() { homeDir = old }()
	if got := ExpandHome("~/notes/a.md"); got != filepath.Join(casa, "notes", "a.md") {
		t.Fatalf("ExpandHome=%q", got)
	}
	if got := ExpandHome("~anna/x"); got != "~anna/x" {
		t.Fatalf("~usuari no es toca: %q", got)
	}
	var m struct{ Path string }
	if err := json.Unmarshal([]byte(GitBashArgs(`{"path":"~/notes/a.md","content":"x"}`)), &m); err != nil || m.Path != filepath.Join(casa, "notes", "a.md") {
		t.Fatalf("GitBashArgs: %q %v", m.Path, err)
	}
}

// Un camí entre cometes amb espais és una sola paraula per a Risky.
func TestRiskyCamiAmbEspais(t *testing.T) {
	proj := filepath.Join(t.TempDir(), "Anna Puig", "proj")
	if _, ok := Risky(`rm -rf "`+filepath.ToSlash(proj)+`/tmp"`, proj, ""); ok {
		t.Fatal("esborrar dins del projecte (camí amb espais) no ha de preguntar")
	}
	if r, ok := Risky(`rm -rf "`+filepath.ToSlash(filepath.Dir(proj))+`/altres"`, proj, ""); !ok || r.Kind != "delete" {
		t.Fatalf("fora del projecte sí: %v %v", r, ok)
	}
	if got := fields(`cp 'a b.txt' "C:/x y/z" plain`); len(got) != 4 || got[1] != "a b.txt" || got[2] != "C:/x y/z" {
		t.Fatalf("fields=%q", got)
	}
}
