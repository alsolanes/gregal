package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gregal/internal/tools"
)

func sendArgs(path string) string {
	raw, _ := json.Marshal(map[string]string{"path": path})
	return string(raw)
}

// send_file fa un enllaç públic: dins de les carpetes de la feina passa sol,
// fora pregunta i els secrets no surten mai.
func TestSendFilePolitica(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	vell := tools.ArrelsEnviables
	t.Cleanup(func() { tools.ArrelsEnviables = vell })
	projectes := t.TempDir()
	tools.ArrelsEnviables = func() []string { return []string{projectes} }

	proj := t.TempDir()
	docs := t.TempDir()
	fora := t.TempDir()
	pol := &Policy{ProjectDir: proj, SendDirs: []string{docs}}
	apk := filepath.Join(proj, "dist", "app.apk")

	cases := []struct {
		nom     string
		pol     *Policy
		mode    string
		path    string
		decisio string
	}{
		{"dins del projecte", pol, ModeCode, apk, "allow"},
		{"relativa al projecte", pol, ModeCode, "dist/app.apk", "allow"},
		{"carpeta de documents del vent", pol, ModeCode, filepath.Join(docs, "informe.pdf"), "allow"},
		{"carpeta de projectes dels vents", pol, ModeCode, filepath.Join(projectes, "joc", "joc.zip"), "allow"},
		{"render del Gregal", pol, ModeCode, filepath.Join(os.TempDir(), "gregal-render", "abc", "p1.png"), "allow"},
		{"fora del projecte pregunta", pol, ModeCode, filepath.Join(fora, "dades.csv"), "ask"},
		{"escapada amb .. pregunta", pol, ModeCode, filepath.Join(proj, "..", filepath.Base(fora), "dades.csv"), "ask"},
		{"fora pregunta també a xat", pol, ModeChat, filepath.Join(fora, "dades.csv"), "ask"},
		{"dins passa també a xat", pol, ModeChat, apk, "allow"},
		{"consulta no pregunta: fora es denega", pol, ModeInspect, filepath.Join(fora, "dades.csv"), "deny"},
		{"consulta dins passa", pol, ModeInspect, apk, "allow"},
		{"amb poders de servidor fora continua preguntant", &Policy{ProjectDir: proj, ServerPowers: true}, ModeCode, filepath.Join(fora, "dades.csv"), "ask"},
		{"sense projecte pregunta", &Policy{}, ModeCode, filepath.Join(fora, "dades.csv"), "ask"},
		{"autònom dins passa", pol, ModeAutonomous, apk, "allow"},
		{"autònom fora es denega: ningú no pot aprovar", pol, ModeAutonomous, filepath.Join(fora, "dades.csv"), "deny"},
		{"clau SSH", pol, ModeCode, "~/.ssh/id_rsa", "deny"},
		{"config.yaml dins del projecte", pol, ModeCode, filepath.Join(proj, "config.yaml"), "deny"},
		{".env dins del projecte", pol, ModeCode, filepath.Join(proj, ".env.local"), "deny"},
		{"magatzem de claus d'Android", pol, ModeCode, filepath.Join(proj, "app", "upload.keystore"), "deny"},
		{"secret amb el config que ho permet tot", &Policy{ProjectDir: proj, Tools: map[string]string{"send_file": "allow"}}, ModeCode, filepath.Join(proj, ".env"), "deny"},
		{"secret en autònom amb el config que ho permet", &Policy{ProjectDir: proj, Tools: map[string]string{"send_file": "allow"}}, ModeAutonomous, filepath.Join(fora, "id_ed25519"), "deny"},
		{"el config pot permetre un fitxer normal de fora", &Policy{ProjectDir: proj, Tools: map[string]string{"send_file": "allow"}}, ModeCode, filepath.Join(fora, "dades.csv"), "allow"},
	}
	for _, c := range cases {
		t.Run(c.nom, func(t *testing.T) {
			got, why := c.pol.Decide(c.mode, "send_file", sendArgs(c.path))
			if got != c.decisio {
				t.Fatalf("%s: %s (%s), volia %s", c.path, got, why, c.decisio)
			}
			if got != "allow" && why == "" {
				t.Fatal("una negativa o una pregunta ha de dir per què")
			}
		})
	}
	// For sol (el que fan servir els torns sense mode) diu el mateix.
	if d, _ := pol.For("send_file", sendArgs(filepath.Join(fora, "x.zip"))); d != "ask" {
		t.Fatalf("For fora: %s", d)
	}
	if d, _ := DefaultPolicy().For("send_file", sendArgs(filepath.Join(proj, ".env"))); d != "deny" {
		t.Fatalf("For secret: %s", d)
	}
}

// Un enllaç simbòlic dins del projecte que porta fora no passa sol.
func TestSendFileEnllacQueSurtDelProjecte(t *testing.T) {
	proj := t.TempDir()
	fora := filepath.Join(t.TempDir(), "privat.txt")
	if err := os.WriteFile(fora, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(proj, "public.txt")
	if err := os.Symlink(fora, link); err != nil {
		// Sense permís per fer enllaços (Windows sense mode de
		// desenvolupador) no hi ha res a provar: el CI de Linux ho prova.
		t.Logf("no es poden fer enllaços simbòlics aquí: %v", err)
		return
	}
	pol := &Policy{ProjectDir: proj}
	if d, why := pol.Decide(ModeCode, "send_file", sendArgs(link)); d != "ask" {
		t.Fatalf("un enllaç que surt del projecte hauria de preguntar: %s (%s)", d, why)
	}
}
