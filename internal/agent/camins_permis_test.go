package agent

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ~/x es resol a la carpeta de l'usuari tant per al permís com per a l'eina.
func TestCasaPermisIEinaVeuenElMateix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if !InsideProject(home, "~/x.txt") {
		t.Fatal("~/x.txt és dins de la carpeta d'usuari")
	}
	if InsideProject(filepath.Join(home, "proj-que-no-hi-es"), "~/x.txt") {
		t.Fatal("~/x.txt no és dins d'un projecte de dins de la casa")
	}
	got := resolArgs(filepath.Join(home, "proj"), `{"path":"~/x.txt"}`)
	if strings.Contains(got, "proj") {
		t.Fatalf("resolArgs ha enganxat ~ al projecte: %s", got)
	}
}

// A Windows, C:\Dev i c:\dev són la mateixa carpeta encara que no existeixi.
func TestInsideProjectMajusculesWindows(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Projecte-Nou")
	got := InsideProject(dir, filepath.Join(strings.ToLower(dir), "src", "a.go"))
	if got != (runtime.GOOS == "windows") {
		t.Fatalf("caixa diferent: %v (a Windows és la mateixa carpeta; fora, no)", got)
	}
}

// «Sempre» en una carpeta cobreix les de dins, però no puja a la casa ni a
// l'arrel del disc.
func TestRecordarCobreixSubcarpetes(t *testing.T) {
	base := t.TempDir()
	r := NewRemember()
	r.Allow("web", Sig("write", `{"path":"`+filepath.ToSlash(filepath.Join(base, "a", "x.txt"))+`"}`))
	if !r.Allowed("web", Sig("write", `{"path":"`+filepath.ToSlash(filepath.Join(base, "a", "sub", "y.txt"))+`"}`)) {
		t.Fatal("una subcarpeta d'una carpeta aprovada hauria de passar")
	}
	if r.Allowed("web", Sig("write", `{"path":"`+filepath.ToSlash(filepath.Join(base, "b", "y.txt"))+`"}`)) {
		t.Fatal("una carpeta germana no")
	}
	if r.Allowed("web", Sig("edit", `{"path":"`+filepath.ToSlash(filepath.Join(base, "a", "sub", "y.txt"))+`"}`)) {
		t.Fatal("un altre tipus d'eina no")
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		r2 := NewRemember()
		r2.Allow("web", Sig("write", `{"path":"`+filepath.ToSlash(filepath.Join(home, "solt.txt"))+`"}`))
		if r2.Allowed("web", Sig("write", `{"path":"`+filepath.ToSlash(filepath.Join(home, "Documents", "z.txt"))+`"}`)) {
			t.Fatal("un fitxer solt de la casa no obre tota la casa")
		}
	}
}

// Un camí entre cometes amb espais dins del projecte no és escriure fora.
func TestEscriuForaCamiAmbEspais(t *testing.T) {
	proj := filepath.Join(t.TempDir(), "Anna Puig", "proj")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.ToSlash(proj)
	if escriuFora(`cp a.txt "`+p+`/out/a.txt"`, proj) {
		t.Fatal("dins del projecte, amb espais")
	}
	if !escriuFora(`cp a.txt "`+filepath.ToSlash(filepath.Dir(proj))+`/b.txt"`, proj) {
		t.Fatal("fora del projecte, amb espais")
	}
}

// El motiu d'una escriptura que pregunta diu per què.
func TestMotiuEscripturaEnParaules(t *testing.T) {
	dir := t.TempDir()
	p := &Policy{ProjectDir: dir}
	_, why := p.decide(ModeCode, "write", `{"path":"`+filepath.ToSlash(filepath.Join(filepath.Dir(dir), "x.txt"))+`","content":"x"}`)
	if !strings.Contains(why, "outside the project folder") {
		t.Fatalf("motiu: %q", why)
	}
}
