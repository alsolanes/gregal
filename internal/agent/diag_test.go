package agent

import (
	"encoding/json"
	"os"

	"path/filepath"
	"strings"
	"testing"
)

func escriu(t *testing.T, nom, cos string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), nom)
	if err := os.WriteFile(p, []byte(cos), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Un fitxer correcte no ha de dir res: callar és el cas normal i qualsevol
// soroll aquí se'l menja el context de cada edició.
func TestDiagnosticaCallaSiTotVaBe(t *testing.T) {
	casos := map[string]string{
		"bo.go":   "package calc\n\nfunc Suma(a, b int) int { return a + b }\n",
		"bo.json": `{"a": 1, "b": [2, 3]}`,
		"bo.yaml": "arrel:\n  clau: valor\n  llista:\n    - un\n",
		"bo.yml":  "a: 1\n",
		// Una extensió que no sabem comprovar tampoc no diu res.
		"bo.rs":  "fn main() { let x = ; }",
		"bo.txt": "el que sigui",
	}
	for nom, cos := range casos {
		if d := Diagnostica(escriu(t, nom, cos)); d != "" {
			t.Errorf("%s hauria de callar, diu: %q", nom, d)
		}
	}
}

// El cas que això ataca: l'agent deixa el fitxer trencat i l'eina responia
// «escrit, N bytes» i tan amples.
func TestDiagnosticaEnganxaElsTrencats(t *testing.T) {
	casos := map[string]struct{ cos, conte string }{
		"mal.go":   {"package calc\n\nfunc Suma(a, b int) int { return a + b\n", "sintaxi"},
		"mal.json": {"{\"a\": 1,\n \"b\": 2,,}", "JSON"},
		"mal.yaml": {"arrel:\n  clau: valor\n   mal: indentat\n", "YAML"},
	}
	for nom, c := range casos {
		d := Diagnostica(escriu(t, nom, c.cos))
		if d == "" {
			t.Errorf("%s està trencat i no ho diu", nom)
			continue
		}
		if !strings.HasPrefix(d, "[sintaxi] ") {
			t.Errorf("%s: falta la marca: %q", nom, d)
		}
		if !strings.Contains(d, c.conte) {
			t.Errorf("%s: hauria de dir %q: %q", nom, c.conte, d)
		}
	}
}

// El camí de debò per a .py i .go: el que torna l'eina write ha d'avisar
// si el fitxer ha quedat trencat (punt únic: apendixEdicio → Diagnostica).
func TestExecWriteAvisaDeLaSintaxiPyGo(t *testing.T) {
	SetPostEditHook("")
	t.Cleanup(func() { SetPostEditHook("") })
	dir := t.TempDir()
	casos := map[string]string{
		"trencat.py": "def f(:\n    pass\n",
		"trencat.go": "package calc\n\nfunc f( {\n",
		"trencat.js": "function f( {\n",
	}
	// Binari extern necessari per extensió ("": en procés, sempre hi és).
	// diagExtern calla si el binari no hi és: el test ha de saltar el cas,
	// no fallar, en màquines sense node/python.
	cal := map[string]func() bool{"trencat.py": tePython, "trencat.js": teNode}
	for nom, cos := range casos {
		nom, cos := nom, cos
		t.Run(nom, func(t *testing.T) {
			if c := cal[nom]; c != nil && !c() {
				t.Skipf("sense l'eina: salto %s", nom)
			}
			p := filepath.Join(dir, nom)
			args, _ := json.Marshal(map[string]string{"path": p, "content": cos})
			out, _, err := Exec("write", string(args))
			if err != nil {
				t.Fatal(err)
			}
			// El marcador amb claudàtors: el path de t.TempDir() du el nom del
			// test i un Contains sense claudàtors seria vacu.
			if !strings.Contains(strings.ToUpper(out), "[SINTAXI]") {
				t.Errorf("%s trencat i no avisa: %q", nom, out)
			}
		})
	}
}

// Un fitxer gros i correcte no pot costar car: això corre després de CADA
// edició.
func BenchmarkDiagnosticaGo(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("package gran\n")
	for i := 0; i < 400; i++ {
		sb.WriteString("func F" + string(rune('A'+i%26)) + "() int { return 1 }\n")
	}
	p := filepath.Join(b.TempDir(), "gran.go")
	os.WriteFile(p, []byte(sb.String()), 0o644)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Diagnostica(p)
	}
}

func TestDiagnosticaKotlinReservedName(t *testing.T) {
	for _, test := range []struct{ source, word string }{
		{"data class Needs(\r\n    val fun: Int = 58,\r\n)", "fun"},
		{"// clock\nprivate var when = 23", "when"},
		{"package demo\nfun class() {}", "class"},
		{"// plaça\nval object: String = \"object\"", "object"},
	} {
		d := Diagnostica(escriu(t, "state.kt", test.source))
		if !strings.HasPrefix(d, "[sintaxi] Kotlin line 2") || !strings.Contains(d, test.word) {
			t.Error(d, test.source)
		}
	}
	for _, s := range []string{
		"data class Needs(val funScore: Int)",
		"val `fun`: Int = 0",
		"val data = \"val fun: Int\"",
		"val text = \"\"\"\nval when = 1\n\"\"\"",
		"/* val fun = 3 */\n// val class = 1",
		"val field = false\nvar layout = 0",
		"fun interface Action { fun apply() }",
		"fun `object`() {}",
		"val funà: Int = 4",
	} {
		if d := diagKotlin([]byte(s)); d != "" {
			t.Error(s, d)
		}
	}
}

func TestKotlinRenamedPropertyUses(t *testing.T) {
	src := "data class Mood(var joy: Float) {\r\n" +
		"    fun clamp() { fun = fun.coerceIn(0f, 100f) }\r\n" +
		"}\r\nval old = Mood(fun = 3f)\r\n" +
		"val a = old.fun\r\nval b = user?.fun\r\n"
	got := diagKotlin([]byte(src))
	for _, expected := range []string{"line 2:", "line 4:", "line 5:", "line 6:", "serialized keys"} {
		if !strings.Contains(got, expected) {
			t.Errorf("missing %s in %q", expected, got)
		}
	}
	for _, clean := range []string{
		"fun clamp() { joy = joy.coerceIn(0f, 100f) }",
		"val v = prefs.getFloat(\"fun\", 68f)",
		"val a = f(`fun` = \"fun\")\nval b = user.`fun`",
		"val data = \"state.fun += 1\" // state.fun+=5",
		"/* fun = 3\nval b = f(class = 7) */",
		"val report = \"\"\"\nfun = left.fun\n\"\"\"",
		"fun interface Launch { fun go() }",
		"fun String.show() = this == \"fun\"",
		"val value = 5..10\nval lambda = fun(it:Int):Int = it + 1",
		"val k = Result::class.java\nif (null == x) return",
		"val r = value.whenReady()\nfoo.funà = 3",
		"val label = when(val c = input) { true -> 1; else -> 2 }",
	} {
		if d := diagKotlin([]byte(clean)); d != "" {
			t.Errorf("%s\n%s", clean, d)
		}
	}
}
