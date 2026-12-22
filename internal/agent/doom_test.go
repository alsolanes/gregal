package agent

import (
	"fmt"
	"strings"
	"testing"
)

// Idèntica 3 cops = doom (comportament de sempre).
func TestDoomExacteATres(t *testing.T) {
	var d DoomTracker
	sig := Sig("bash", `{"command":"ls /tmp"}`)
	if d.Note(sig) || d.Note(sig) {
		t.Fatal("les 2 primeres passen")
	}
	if !d.Note(sig) {
		t.Fatal("la 3a idèntica és doom")
	}
}

func TestDoomReadsAllowNumberedFilesAndPagination(t *testing.T) {
	for _, arg := range []string{`{"path":"logs/%d.txt"}`, `{"path":"large.txt","offset":%d,"limit":100}`} {
		var d DoomTracker
		for i := 1; i <= 12; i++ {
			if d.Note(DoomSig("read", fmt.Sprintf(arg, i))) {
				t.Fatalf("distinct read %d incorrectly blocked", i)
			}
		}
	}
	var d DoomTracker
	sig := DoomSig("read", `{"path":"same.txt"}`)
	if d.Note(sig) || d.Note(sig) || !d.Note(sig) {
		t.Fatal("identical reads must still trigger loop detection")
	}
}

func TestDoomKeepsNumberedTargetsAndSearchFilters(t *testing.T) {
	for tool, pattern := range map[string]string{
		"glob":      `{"dir":"src","pattern":"*%d.go"}`,
		"grep":      `{"dir":"src","pattern":"field","glob":"table%d.go"}`,
		"web_fetch": `{"url":"https://example.org/page/%d"}`,
		"browser":   `{"action":"click","target":"e%d"}`,
	} {
		var d DoomTracker
		for i := 1; i <= 12; i++ {
			if d.Note(DoomSig(tool, fmt.Sprintf(pattern, i))) {
				t.Fatalf("%s blocked new target %d", tool, i)
			}
		}
		same := DoomSig(tool, fmt.Sprintf(pattern, 12))
		if d.Note(same) || !d.Note(same) {
			t.Fatalf("%s should still stop the third identical call", tool)
		}
	}
}

// Variant amb comptador (repro8 → repro11, cossos diferents): doom a la 4a.
func TestDoomDifusComptador(t *testing.T) {
	var d DoomTracker
	cap := "import { makePlayer, startGame, loadLevel } from './engine.js';\nconst cfg = "
	for i := 8; i <= 11; i++ {
		body := cap + fmt.Sprintf("{ nivell: %d, llavor: 'abc%ddef' };\nconsole.log('prova %d');", i, i*7, i)
		sig := Sig("bash", fmt.Sprintf(`{"command":"cd /proj && cat > repro%d.mjs <<'EOF'\n%s"}`, i, body))
		foc := d.Note(sig)
		if i < 11 && foc {
			t.Fatalf("la %da variant encara passa", i-7)
		}
		if i == 11 && !foc {
			t.Fatal("la 4a variant de plantilla ha de ser doom")
		}
	}
}

// Crear deu fitxers numerats (pas1.txt, pas2.txt…) és la feina demanada, no
// un bucle: la signatura normalitzada els convertia tots en «pas#.txt» i el
// torn s'aturava al quart fitxer (trobat amb TestWindTurnAcabaTascaLLarga).
func TestDoomEscripturesNumeradesSonProgres(t *testing.T) {
	var d DoomTracker
	for i := 0; i < 10; i++ {
		sig := DoomSig("write", fmt.Sprintf(`{"path":"pas%d.txt","content":"fet"}`, i))
		if d.Note(sig) {
			t.Fatalf("el fitxer pas%d.txt marcat com a repetit", i)
		}
	}
	// El mateix fitxer amb el mateix contingut sí que és bucle, encara que
	// porti números: la repetició exacta no es relaxa.
	var e DoomTracker
	same := DoomSig("write", `{"path":"informe1.txt","content":"igual"}`)
	e.Note(same)
	e.Note(same)
	if !e.Note(same) {
		t.Fatal("el mateix fitxer numerat 3 cops sí que és bucle")
	}
	// Les lectures numerades ja no comptaven i continuen sense comptar.
	var r DoomTracker
	for i := 0; i < 8; i++ {
		if r.Note(DoomSig("read", fmt.Sprintf(`{"path":"f%d.go"}`, i))) {
			t.Fatalf("llegir f%d.go marcat com a repetit", i)
		}
	}
}

// Esperar una feina de fons no és encallar-se: polls idèntics de
// bash_output no compten ni per signatura ni mentre la feina corre.
// Rellegir-la un cop acabada, sí.
func TestDoomPollingEnMarxaNoDispara(t *testing.T) {
	var d DoomTracker
	sig := DoomSig("bash_output", `{"id":"job1"}`)
	for i := 0; i < 6; i++ {
		if d.Note(sig) {
			t.Fatalf("el poll %d d'una feina no és repetició", i+1)
		}
	}
	running := "[job1] EN MARXA · sleep 20 · 3 línies\ncompilant…\n"
	for i := 0; i < 4; i++ {
		if d.NoteOut(running) {
			t.Fatalf("llegir feina en marxa %d cops no és repetició", i+1)
		}
	}
	done := "[job1] ACABAT (codi 0) · sleep 20 · 3 línies\nfet\n"
	if d.NoteOut(done) || d.NoteOut(done) {
		t.Fatal("les 2 primeres lectures d'acabat passen")
	}
	if !d.NoteOut(done) {
		t.Fatal("rellegir 3 cops una feina acabada sí és repetició")
	}
}

// TascaDeReparacio: verbs de reparació sí, preguntes no.
func TestTascaDeReparacio(t *testing.T) {
	si := []string{
		"Arregla el bug de calc.py",
		"Fes que passin els tests",
		"fix the failing build",
	}
	for _, s := range si {
		if !TascaDeReparacio(s) {
			t.Fatalf("hauria de ser reparació: %q", s)
		}
	}
	no := []string{
		"Per què falla el test?",
		"Quants fitxers hi ha?",
		"Explica què fa calc.py",
	}
	for _, s := range no {
		if TascaDeReparacio(s) {
			t.Fatalf("no hauria de ser reparació: %q", s)
		}
	}
}

func TestDoomCommonPrefixDoesNotBlockDistinctFixes(t *testing.T) {
	for _, tc := range []struct{ tool, key string }{{"bash", "command"}, {"edit", "new_string"}, {"write", "content"}} {
		var d DoomTracker
		for _, suffix := range []string{"left", "right", "up", "down", "start", "stop"} {
			args := fmt.Sprintf("{%q:%q}", tc.key, strings.Repeat("setup ", 100)+suffix)
			sig := DoomSig(tc.tool, args)
			if d.Note(sig) || d.NoteOutCall(sig, "one test failed") {
				t.Fatalf("%s blocked %s", tc.tool, suffix)
			}
		}
	}
}
