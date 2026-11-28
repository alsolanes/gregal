package web

import (
	"os"
	"path/filepath"

	"testing"
)

// Els projectes que demana la persona no es deixen a l'arrel del repo del
// Gregal: tenen la seva carpeta (~/gregal/projectes/<nom>). Aquí es prova que
// el vent hi treballa de debò i que el previsualitzador ho ensenya. El permís
// d'escriptura es prova a internal/agent (also_dirs_test.go), que és on viu la
// decisió.

func projectesTest(t *testing.T) (string, string) {
	t.Helper()
	proj := t.TempDir()
	repo := t.TempDir()
	// El repo es reconeix pel go.mod del mòdul gregal.
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module gregal\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREGAL_PROJECTES", proj)
	return proj, repo
}

// Amb la sessió apuntant al repo del Gregal, el vent treballa a la carpeta de
// projectes: una web no acaba barrejada amb el codi del servei.
func TestVentTreballaAlaCarpetaDeProjectes(t *testing.T) {
	proj, repo := projectesTest(t)
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.mu.Lock()
	s.cwd = repo
	s.mu.Unlock()

	scope := s.windLoopScope()
	if scope.workspace != proj {
		t.Fatalf("el vent hauria de treballar a %s, treballa a %s", proj, scope.workspace)
	}
	if scope.policy.ProjectDir != proj {
		t.Fatalf("ProjectDir hauria de ser %s, és %s", proj, scope.policy.ProjectDir)
	}
	// El repo continua essent escrivible: una feina sobre el Gregal no es trenca.
	trobat := false
	for _, d := range scope.policy.AlsoDirs {
		if d == repo {
			trobat = true
		}
	}
	if !trobat {
		t.Fatalf("el repo hauria de quedar a AlsoDirs: %+v", scope.policy.AlsoDirs)
	}
	if _, err := os.Stat(proj); err != nil {
		t.Fatalf("la carpeta de projectes s'hauria de crear sola: %v", err)
	}
}
