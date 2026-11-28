package agent

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func teNode() bool   { _, ok := trobaBinari("node"); return ok }
func tePython() bool { _, _, ok := resolPython(); return ok }
func teShell() bool {
	for _, n := range []string{"bash", "sh"} {
		if p, ok := trobaBinari(n); ok && !esShellWSL(p) {
			return true
		}
	}
	return false
}

// Un fitxer bo calla i un de trencat avisa amb [sintaxi], per a cada
// llenguatge que es comprova amb una eina externa. Si l'eina no hi és, el
// cas se salta: el que es prova és la integració, no la màquina.
func TestDiagnosticaLlenguatgesExterns(t *testing.T) {
	SetDiagMode("full")
	t.Cleanup(func() { SetDiagMode("") })
	casos := []struct {
		nom, cos string
		cal      func() bool
		conte    string // "" = ha de callar
	}{
		{"bo.py", "def f(a):\n    return a + 1\n", tePython, ""},
		{"mal.py", "def f(:\n    pass\n", tePython, "Python"},
		{"bo.js", "function f(a) { return a + 1 }\n", teNode, ""},
		{"mal.js", "function f( {\n", teNode, "JavaScript"},
		{"bo.mjs", "export const a = 1\n", teNode, ""},
		{"mal.mjs", "export const = 1\n", teNode, "JavaScript"},
		{"mal.cjs", "module.exports = {\n", teNode, "JavaScript"},
		{"bo.sh", "#!/bin/sh\nif [ -n \"$1\" ]; then\n  echo \"$1\"\nfi\n", teShell, ""},
		{"mal.sh", "#!/bin/sh\nif true; then\n  echo hola\n", teShell, "shell"},
		{"mal.bash", "for i in 1 2; do\n  echo $i\n", teShell, "shell"},
	}
	for _, c := range casos {
		t.Run(c.nom, func(t *testing.T) {
			if !c.cal() {
				t.Skip("sense l'eina en aquesta màquina")
			}
			d := Diagnostica(escriu(t, c.nom, c.cos))
			if c.conte == "" {
				if d != "" {
					t.Fatalf("fitxer bo i diu: %q", d)
				}
				return
			}
			if !strings.HasPrefix(d, "[sintaxi] ") || !strings.Contains(d, c.conte) {
				t.Fatalf("trencat: vol [sintaxi] i %q, diu: %q", c.conte, d)
			}
		})
	}
}

// El topall és de debò: una eina que es penja no pot aturar el torn.
func TestExecCurtRespectaElTopall(t *testing.T) {
	node, ok := trobaBinari("node")
	if !ok {
		t.Skip("sense node")
	}
	t0 := time.Now()
	r := execCurt(300*time.Millisecond, "", nil, node, "-e", "setTimeout(() => {}, 20000)")
	if r.acabat {
		t.Fatalf("hauria d'haver saltat el topall: %+v", r)
	}
	if dt := time.Since(t0); dt > 3*time.Second {
		t.Fatalf("ha trigat %v amb un topall de 300ms", dt)
	}
	// Un binari que no existeix tampoc compta com a acabat.
	if r := execCurt(time.Second, "", nil, filepath.Join(t.TempDir(), "no-hi-es")); r.acabat {
		t.Fatalf("binari inexistent: %+v", r)
	}
}
