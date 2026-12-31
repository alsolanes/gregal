package agent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Mesurat amb el model real: de dotze passos, set se'n van anar buscant on
// era el compilador de Go perquè no era al PATH. El cas que ha de sortir
// clar al prompt no és «hi és» sinó «hi és però no és al PATH».

func TestFetsEntornAvisaQuanLEinaNoEsAlPath(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "einafalsa")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := os.WriteFile(exe, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := descriuEina(einaTrobada{Nom: "einafalsa", Ruta: exe})
	if !strings.Contains(got, "NOT on PATH") || !strings.Contains(got, filepath.ToSlash(exe)) {
		t.Errorf("ha de dir que no és al PATH i on és:\n%s", got)
	}
	// Amb %q les contrabarres es doblaven i el que llegia el model era
	// «C:\\Program Files\\Go\\bin», que no és cap ruta.
	if strings.Contains(got, `\\`) {
		t.Errorf("contrabarres doblades al prompt:\n%s", got)
	}
	if got := descriuEina(einaTrobada{Nom: "git", Ruta: "/usr/bin/git", AlPath: true}); !strings.Contains(got, "on PATH") || strings.Contains(got, "NOT") {
		t.Errorf("una eina al PATH no ha de fer soroll:\n%s", got)
	}
}

func TestBlenderInstallPicksLatestWorkingVersion(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"Blender 5.3", "Blender 5.10", "Blender 6.0", "Other 9.0"} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if name != "Blender 6.0" {
			if err := os.WriteFile(filepath.Join(dir, "blender.exe"), nil, 0755); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got := blenderInstall(root); got != filepath.Join(root, "Blender 5.10", "blender.exe") {
		t.Fatal(got)
	}
}

func TestVisualLocalToolsDistinguishPythonExecutables(t *testing.T) {
	for _, e := range []einaTrobada{
		{Nom: "python", Ruta: "/usr/bin/python3"},
		{Nom: "python3", Ruta: "/usr/local/bin/python3", AlPath: true},
	} {
		d := descriuEina(e)
		if !strings.Contains(d, "python3") || strings.Contains(d, "export PATH") || strings.Contains(d, "- python: on PATH") {
			t.Error(d)
		}
	}
	if d := descriuEina(einaTrobada{Nom: "python", Ruta: "/bin/python", AlPath: true}); d != "- python: on PATH" {
		t.Error(d)
	}
}
