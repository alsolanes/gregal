package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Un .venv o un node_modules sense .gitignore no entra a la foto: ni hi
// compta per al límit de fitxers nous, ni va a .git/objects, ni desfer els
// canvis l'esborra.
func TestGitCheckpointSaltaDependencies(t *testing.T) {
	dir := tempRepo(t)
	writeTmp(t, filepath.Join(dir, ".venv", "pyvenv.cfg"), "home = /usr\n")
	writeTmp(t, filepath.Join(dir, "web", "node_modules", "x", "index.js"), "x\n")
	st := NewGitCheckpointStore(NewJournal())
	cp, err := st.Snapshot("s1", dir, "turn", "turn 1", 0)
	if err != nil || cp == nil {
		t.Fatalf("snapshot: %v %v", cp, err)
	}
	if tree := gitT(t, dir, "ls-tree", "-r", "--name-only", cp.Commit); strings.Contains(tree, ".venv") || strings.Contains(tree, "node_modules") {
		t.Fatalf("la foto conté dependències:\n%s", tree)
	}
	// Després de la foto, pip/npm instal·len més paquets i es crea un fitxer.
	writeTmp(t, filepath.Join(dir, ".venv", "lib", "site.py"), "pkg\n")
	writeTmp(t, filepath.Join(dir, "nou.txt"), "nou\n")
	if _, err := st.Restore("s1", cp.N); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "nou.txt")); !os.IsNotExist(err) {
		t.Fatal("el fitxer nou hauria de marxar")
	}
	for _, f := range []string{".venv/pyvenv.cfg", ".venv/lib/site.py", "web/node_modules/x/index.js"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
			t.Fatalf("desfer ha tocat les dependències (%s): %v", f, err)
		}
	}
}

// Quan la foto no es pot fer, el missatge diu què vol dir i quina carpeta
// cal ignorar.
func TestGitCheckpointMissatgeEntenedor(t *testing.T) {
	dir := tempRepo(t)
	gran := filepath.Join(dir, "dades", "model.bin")
	writeTmp(t, gran, "x")
	if err := os.Truncate(gran, gitCPMaxFileBytes+1); err != nil {
		t.Fatal(err)
	}
	err := checkUntracked(dir, "")
	if err == nil {
		t.Fatal("volia un error pel fitxer gran")
	}
	for _, w := range []string{"desfer canvis", "dades/model.bin", ".gitignore", "La feina continua"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("al missatge hi falta %q: %v", w, err)
		}
	}
}
