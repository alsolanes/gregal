package agent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gregal/internal/tools"
)

// projecteGitBash prepara un projecte i torna com l'escriuria el model des
// de Git Bash (/c/…/fitxer). A Windows és una carpeta temporal de debò; als
// altres sistemes es simula la unitat Q: com una carpeta relativa al
// directori de treball (Q:/… no hi és absolut), de manera que la prova
// corre igual a tot arreu.
func projecteGitBash(t *testing.T) (projecte string, gitBash func(rel string) string) {
	t.Helper()
	t.Cleanup(tools.SimulaGitBash(true))
	if runtime.GOOS == "windows" {
		projecte = t.TempDir()
		vol := filepath.VolumeName(projecte)
		if len(vol) != 2 || vol[1] != ':' {
			t.Fatalf("la carpeta temporal no té lletra d'unitat: %q", projecte)
		}
		arrel := "/" + strings.ToLower(vol[:1]) + filepath.ToSlash(projecte[len(vol):])
		return projecte, func(rel string) string { return arrel + "/" + rel }
	}
	base := t.TempDir()
	t.Chdir(base)
	projecte = filepath.Join(base, "Q:", "proj")
	if err := os.MkdirAll(projecte, 0o755); err != nil {
		t.Fatal(err)
	}
	return projecte, func(rel string) string { return "/q/proj/" + rel }
}

// A Windows el model passa camins de Git Bash a les eines de fitxers: Go hi
// llegia /c/dev/… com una arrel de la unitat actual i un write creava
// C:\c\dev\bench-ide\…\Cargo.toml dient «escrit», fora del projecte.
func TestEinesDeFitxersTradueixenCaminsGitBash(t *testing.T) {
	projecte, gb := projecteGitBash(t)
	sess := "gitbash-" + t.Name()

	out, _, err := ExecIn(sess, projecte, "write", `{"path":"`+gb("Cargo.toml")+`","content":"[package]\nname = \"x\"\n"}`)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	dins := filepath.Join(projecte, "Cargo.toml")
	if b, err := os.ReadFile(dins); err != nil || !strings.Contains(string(b), `name = "x"`) {
		t.Fatalf("el write havia d'anar al projecte (%s): %v %q; sortida %q", dins, err, b, out)
	}

	if err := os.WriteFile(filepath.Join(projecte, "llegeix.txt"), []byte("hola des de Git Bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err = ExecIn(sess, projecte, "read", `{"path":"`+gb("llegeix.txt")+`"}`)
	if err != nil || !strings.Contains(out, "hola des de Git Bash") {
		t.Fatalf("read d'un camí /c/…: %v %q", err, out)
	}

	out, _, err = ExecIn(sess, projecte, "edit", `{"path":"`+gb("llegeix.txt")+`","old_string":"hola","new_string":"adeu"}`)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(projecte, "llegeix.txt")); !strings.Contains(string(b), "adeu des de Git Bash") {
		t.Fatalf("l'edit havia de canviar el fitxer del projecte: %q (sortida %q)", b, out)
	}

	out, _, err = ExecIn(sess, projecte, "glob", `{"pattern":"*.toml","dir":"`+gb("")+`"}`)
	if err != nil || !strings.Contains(out, "Cargo.toml") {
		t.Fatalf("glob amb dir /c/…: %v %q", err, out)
	}
}

// El permís ha de jutjar el mateix camí que farà servir l'eina: un write a
// /c/…/projecte és dins del projecte (passa sol en mode codi), i /c/… fora
// del projecte continua preguntant.
func TestPermisVeuElCamiGitBashTraduit(t *testing.T) {
	projecte, gb := projecteGitBash(t)
	p := &Policy{ProjectDir: projecte}

	args := `{"path":"` + gb("src/main.rs") + `","content":"fn main() {}\n"}`
	if got := ToolPath("write", args); !InsideProject(projecte, got) {
		t.Fatalf("ToolPath(%s) = %q: havia de quedar dins de %s", args, got, projecte)
	}
	if d, why := p.Decide(ModeCode, "write", args); d != "allow" {
		t.Fatalf("write a %s dins del projecte: %s (%s)", gb("src/main.rs"), d, why)
	}
	if d, why := p.Decide(ModeAutonomous, "edit", `{"path":"`+gb("src/main.rs")+`","old_string":"a","new_string":"b"}`); d != "allow" {
		t.Fatalf("edit autònom dins del projecte: %s (%s)", d, why)
	}

	// La mateixa unitat, fora del projecte (una unitat sense muntar faria
	// esperar Windows uns segons).
	fora := gb("x")[:2] + "/fora-del-projecte/Cargo.toml"
	if d, _ := p.Decide(ModeCode, "write", `{"path":"`+fora+`","content":"x"}`); d == "allow" {
		t.Fatalf("%s és fora del projecte i no pot passar sol", fora)
	}
}

// Fora de Windows /c/… és un camí POSIX normal, i /mnt/c/… no es toca mai.
func TestCaminsGitBashNomesAWindows(t *testing.T) {
	defer tools.SimulaGitBash(false)()
	if got := resolArgs("", `{"path":"/c/dev/x"}`); got != `{"path":"/c/dev/x"}` {
		t.Fatalf("fora de Windows no es tradueix: %s", got)
	}
	if got := ToolPath("write", `{"path":"/c/dev/x"}`); got != "/c/dev/x" {
		t.Fatalf("ToolPath fora de Windows: %q", got)
	}
	tools.SimulaGitBash(true)
	if got := resolArgs("", `{"path":"/mnt/c/dev/x"}`); got != `{"path":"/mnt/c/dev/x"}` {
		t.Fatalf("/mnt/c/… no és Git Bash: %s", got)
	}
}
