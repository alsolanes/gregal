package web

import (
	"os"
	"path/filepath"
	"testing"
)

// La còpia d'un constructor no duplica el .venv ni el node_modules: hi
// apunta (o, si el sistema no deixa fer enllaços, se'n queda sense).
func TestCopyProjectNoCopiaDependencies(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, f := range []string{"app.py", ".venv/lib/site.py", "web/node_modules/x/i.js", "web/index.js"} {
		p := filepath.Join(src, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := copyProject(src, dst); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"app.py", "web/index.js"} {
		if _, err := os.Stat(filepath.Join(dst, filepath.FromSlash(f))); err != nil {
			t.Fatalf("hi falta %s: %v", f, err)
		}
	}
	for _, d := range []string{".venv", "web/node_modules"} {
		fi, err := os.Lstat(filepath.Join(dst, filepath.FromSlash(d)))
		if err == nil && fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s s'ha copiat sencer", d)
		}
	}
}
