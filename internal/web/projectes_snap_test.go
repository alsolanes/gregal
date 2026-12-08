package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Una carpeta de projectes mal copiada (s'ha menjat una peça del camí) es
// corregeix; una d'existent i les relatives no es toquen.
func TestSnapProjectesFixesAMiscopiedProjectsPath(t *testing.T) {
	root := t.TempDir()
	pd := filepath.Join(root, "stress", "home", "gregal", "projectes")
	if err := os.MkdirAll(pd, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREGAL_PROJECTES", pd)
	wrong := filepath.Join(root, "home", "gregal", "projectes", "llista", "server.js")

	args, _ := json.Marshal(map[string]any{"path": wrong, "content": "<p>a & b</p>", "n": 3})
	got := snapProjectesArgs(pd, string(args))
	var m map[string]any
	if err := json.Unmarshal([]byte(got), &m); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(pd, "llista", "server.js"); m["path"] != want {
		t.Fatalf("path = %v, vull %s", m["path"], want)
	}
	if m["content"] != "<p>a & b</p>" || !strings.Contains(got, "<p>a & b</p>") || m["n"] != float64(3) {
		t.Fatalf("la resta no es toca: %s", got)
	}

	// Barres de Git Bash i la carpeta sola, sense res més.
	slash := filepath.ToSlash(filepath.Join(root, "home", "gregal", "projectes"))
	if got := snapProjectesPath(pd, "gregal", "projectes", slash); got != filepath.ToSlash(pd) {
		t.Fatalf("carpeta sola: %s", got)
	}

	// Una ordre: cd «…» && node … amb el camí mal copiat.
	cmd := `cd "` + filepath.Join(root, "home", "gregal", "projectes", "llista") + `" && node --check server.js`
	fixed := snapProjectesText(pd, "gregal", "projectes", cmd)
	if !strings.Contains(fixed, `"`+filepath.Join(pd, "llista")+`"`) || !strings.HasSuffix(fixed, "&& node --check server.js") {
		t.Fatalf("ordre: %s", fixed)
	}

	// El bo, un que existeix de debò i un de relatiu queden com són.
	other := filepath.Join(root, "altre", "gregal", "projectes")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(pd, "x", "a.js"), filepath.Join(other, "x", "a.js"), "gregal/projectes/x/a.js"} {
		if got := snapProjectesPath(pd, "gregal", "projectes", p); got != p {
			t.Errorf("%s ha canviat a %s", p, got)
		}
	}
	if got := snapProjectesText(pd, "gregal", "projectes", "ls foo/gregal/projectes/x"); got != "ls foo/gregal/projectes/x" {
		t.Errorf("relatiu dins una ordre: %s", got)
	}
	// Sense cap esment de la carpeta, els arguments són els mateixos bytes.
	plain := `{"path":"` + filepath.ToSlash(filepath.Join(root, "x.txt")) + `"}`
	if got := snapProjectesArgs(pd, plain); got != plain {
		t.Errorf("arguments sense la carpeta: %s", got)
	}
}
