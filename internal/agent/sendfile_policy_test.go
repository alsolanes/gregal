package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
		{"un enllaç públic en mode xat requereix confirmació", pol, ModeChat, apk, "ask"},
		{"consulta no pregunta: fora es denega", pol, ModeInspect, filepath.Join(fora, "dades.csv"), "deny"},
		{"consulta no publica ni fitxers del projecte", pol, ModeInspect, apk, "deny"},
		{"un pla no publica", pol, ModePlan, apk, "deny"},
		{"la definició d'un objectiu no publica", pol, ModeGoal, apk, "deny"},
		{"una regla general no deixa publicar durant la consulta", &Policy{ProjectDir: proj, Tools: map[string]string{"send_file": "allow"}}, ModeInspect, apk, "deny"},
		{"amb poders de servidor fora continua preguntant", &Policy{ProjectDir: proj, ServerPowers: true}, ModeCode, filepath.Join(fora, "dades.csv"), "ask"},
		{"sense projecte pregunta", &Policy{}, ModeCode, filepath.Join(fora, "dades.csv"), "ask"},
		{"autònom dins passa", pol, ModeAutonomous, apk, "allow"},
		{"autònom fora es denega: ningú no pot aprovar", pol, ModeAutonomous, filepath.Join(fora, "dades.csv"), "deny"},
		{"clau SSH", pol, ModeCode, "~/.ssh/id_rsa", "deny"},
		{"config.yaml dins del projecte", pol, ModeCode, filepath.Join(proj, "config.yaml"), "deny"},
		{".env dins del projecte", pol, ModeCode, filepath.Join(proj, ".env.local"), "deny"},
		{"magatzem de claus d'Android", pol, ModeCode, filepath.Join(proj, "app", "upload.keystore"), "deny"},
		{"config.yaml pel flux alternatiu de Windows", pol, ModeCode, filepath.Join(proj, "config.yaml") + "::$DATA", "deny"},
		{"flux alternatiu en autònom", pol, ModeAutonomous, filepath.Join(proj, ".env") + "::$DATA", "deny"},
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
	if d, _, personal := pol.DecideAmbPersona(ModeChat, "send_file", sendArgs(apk)); d != "ask" || !personal {
		t.Fatal("a chat attachment must be approved personally")
	}
	if d, _ := pol.For("send_file", sendArgs(filepath.Join(fora, "x.zip"))); d != "ask" {
		t.Fatalf("For fora: %s", d)
	}
	if d, _ := DefaultPolicy().For("send_file", sendArgs(filepath.Join(proj, ".env"))); d != "deny" {
		t.Fatalf("For secret: %s", d)
	}
}

// En autònom ningú no pot aprovar l'enviament d'un fitxer de fora, i la
// negativa no ha d'ensenyar la drecera: «copia'l al projecte» és una ordre
// que l'autònom fa sola, i la còpia sortiria sense que ningú ho veiés.
func TestSendFileAutonomNoSuggereixCopiar(t *testing.T) {
	proj := t.TempDir()
	fora := filepath.Join(t.TempDir(), "dades.csv")
	d, why := (&Policy{ProjectDir: proj}).Decide(ModeAutonomous, "send_file", sendArgs(fora))
	if d != "deny" {
		t.Fatalf("fora del projecte en autònom: %s (%s)", d, why)
	}
	baix := strings.ToLower(why)
	for _, pista := range []string{"copy", "copia", "move the file", "into the project"} {
		if strings.Contains(baix, pista) {
			t.Fatalf("la negativa no ha de dir com esquivar-la (%q): %s", pista, why)
		}
	}
	if !strings.Contains(baix, "approv") {
		t.Fatalf("la negativa ha de dir que cal l'aprovació de l'usuari: %s", why)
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
