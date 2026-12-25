package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
)

// L'A/B del 9-12 (Vents contra Codi i OpenCode en repos de veritat): el que
// feia que els vents treballessin pitjor en un projecte que ja existeix.

func TestRefactorAndMoveRequestsAreWork(t *testing.T) {
	s := rutinaTestServer(t)
	for _, msg := range []string{
		"Refactorització: mou el mòdul `tinydb/utils.py` a `tinydb/helpers.py` i actualitza totes les referències del paquet",
		"Rename the module utils to helpers and update the imports",
		"Troba la causa i arregla-la al codi de la llibreria, no als tests existents.",
	} {
		if got := s.crewChatIntent(msg); got != "work" {
			t.Errorf("%q → %q, volia work", msg, got)
		}
	}
	if got := s.crewChatIntent("Pregunta sobre aquest repositori. És només de lectura: no modifiquis ni creïs cap fitxer. Què rep una petició GET?"); got == "work" {
		t.Errorf("una pregunta de només lectura és feina")
	}
}

func TestReviewAndEditIntent(t *testing.T) {
	s := rutinaTestServer(t)
	for _, msg := range []string{
		"Revisa també el text abans de donar-la per bona. Escriu Dissabte correctament. No inventis llocs, entitats, preu, estils musicals ni detalls que no he donat. Elimina totes les dades inventades i comprova els tres filtres.",
		"Revisa el text i corregeix les errades.",
		"Revisa el resultado y elimina los datos inventados.",
		"Review the page and fix the typo.",
	} {
		if got := s.crewChatIntent(msg); got != "work" {
			t.Errorf("%q got %q, want work", msg, got)
		}
	}
	for _, msg := range []string{
		"Revisa el codi. Només lectura.",
		"Revisa la web i no modifiquis res.",
		"Revisa i corregeix les dades sense tocar cap fitxer",
		"Revisa el text «canvia-ho» i explica com ho faries.",
		"Review this code and tell me what to fix",
		"Review the site and fix the typo? Do not edit.",
		"Review the page describing how to build a project",
		"Review the text \"open and edit my file\"",
	} {
		if got := s.crewChatIntent(msg); got != "review" {
			t.Errorf("%q got %q, want review", msg, got)
		}
	}
}

func TestWindMayDeleteItsOwnScratchButNothingElseOutside(t *testing.T) {
	ws := t.TempDir()
	home := t.TempDir()
	scratch := filepath.ToSlash(windScratchDir())
	for _, cmd := range []string{
		"rm -rf " + scratch + "/baseline",
		"rm -rf " + scratch + "/repro " + scratch + "/old-mux",
		"rm -rf tinydb/__pycache__ /dev/null 2>/dev/null",
	} {
		if r, risky := windRisky(cmd, ws, "", home); risky {
			t.Errorf("%q demana permís: %+v", cmd, r)
		}
	}
	for _, cmd := range []string{
		"rm -rf " + filepath.ToSlash(filepath.Dir(ws)) + "/altre",
		"cd " + scratch + " && rm -rf " + filepath.ToSlash(home) + "/docs",
	} {
		if _, risky := windRisky(cmd, ws, "", home); !risky {
			t.Errorf("%q passa sense permís", cmd)
		}
	}
}

func TestWindProjectScopeAtProjectsRoot(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GREGAL_PROJECTES", root)
	build := codeBriefIn(root, nil, "Build a website")
	if !strings.Contains(build, windProjectScope) || !strings.Contains(build, "create a NEW folder") {
		t.Fatal("missing scope or new project instructions")
	}
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<title>Original</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"Review index.html", "Millora el formulari de la web"} {
		b := codeBriefIn(root, nil, q)
		if !strings.Contains(b, windProjectScope) || !strings.Contains(b, windRepoBrief()) || strings.Contains(b, "create a NEW folder") {
			t.Errorf("wrong scope for %q", q)
		}
	}
}

func TestWindFileHintRespectsWorkspace(t *testing.T) {
	dir := t.TempDir()
	scope := windTurnScope{mode: agent.ModeCode, workspace: dir, policy: &agent.Policy{ProjectDir: dir}}
	if scope.fileHint() != "" {
		t.Fatal("empty workspace")
	}
	for _, name := range []string{"notes.txt", ".env", "main.go", "hidden.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("private body"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0700); err != nil {
		t.Fatal(err)
	}
	hint := scope.fileHint()
	if !strings.Contains(hint, "main.go") || strings.Contains(hint, ".env") || strings.Contains(hint, "private body") || strings.Contains(hint, "subdir") {
		t.Fatal(hint)
	}
	if strings.Contains(codeBriefIn(dir, nil, "review main.go"), dir) {
		t.Fatal("workspace path invalidates the shared prefix")
	}
	scope.policy = nil
	if scope.fileHint() != "" {
		t.Fatal("missing policy")
	}
}

func TestExistingCodeProjectGetsTheRepoRules(t *testing.T) {
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := codeBriefIn(repo, nil, "Arregla el bug del 405 a route.go")
	if !strings.Contains(b, "CHANGING EXISTING CODE") || strings.Contains(b, "create a NEW folder") {
		t.Fatalf("un repo rep les regles de construir de zero:\n%s", b)
	}
	for _, want := range []string{windScratchDir(), "no send_file", "previously named", "read/grep/glob"} {
		if !strings.Contains(b, want) {
			t.Errorf("falta %q", want)
		}
	}
	empty := t.TempDir()
	if b := codeBriefIn(empty, nil, "Fes-me una web de receptes"); !strings.Contains(b, "create a NEW folder") {
		t.Fatalf("una carpeta buida ha de tenir les regles de construir")
	}
	// A folder just made with `git init` has no code to respect either.
	if err := os.Mkdir(filepath.Join(empty, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if b := codeBriefIn(empty, nil, "Fes-me una web de receptes"); !strings.Contains(b, "create a NEW folder") {
		t.Fatalf("an empty repository must get the building rules: %q", b)
	}
	if b := codeBriefIn(repo, nil, "Què puc fer per sopar?"); b != "" {
		t.Fatalf("una conversa sense codi no porta regles de codi")
	}
}

// Esperar una targeta no és feina: active_s no hi corre (ni mentre s'espera ni després).
func TestEncarrecLiveWaitIsNotActiveTime(t *testing.T) {
	l := &encarrecLive{}
	l.startLeg(0)
	l.legStart = l.legStart.Add(-10 * time.Second)
	done := l.pause()
	l.waitSince = l.waitSince.Add(-5 * time.Second)
	if a := l.state().active; a > 6*time.Second || a < 4*time.Second {
		t.Fatalf("mentre espera, actiu = %s (volia ~5s)", a)
	}
	done()
	if w := l.waitedNow(); w < 5*time.Second {
		t.Fatalf("esperat = %s", w)
	}
	if a := l.state().active; a > 6*time.Second {
		t.Fatalf("després d'esperar, actiu = %s", a)
	}
	l.startLeg(0)
	if l.waitedNow() != 0 {
		t.Fatal("un tram nou no arrossega l'espera de l'anterior")
	}
	var none *encarrecLive
	none.pause()()
	if none.waitedNow() != 0 {
		t.Fatal("sense rastre viu no hi ha espera")
	}
}

// Treballar a la carpeta de proves (cd … && python -) no demana permís; fora, sí.
func TestWindScratchPolicyCoversOnlyTheScratchDir(t *testing.T) {
	pol := &agent.Policy{ProjectDir: t.TempDir(), AskEdits: true}
	sd := filepath.ToSlash(windScratchDir())
	in, _ := json.Marshal(map[string]string{"command": `cd "` + sd + `" && rm -f dep_check.py && python - <<'PY'` + "\nprint(1)\nPY"})
	if sp := windScratchPolicy(pol, "bash", string(in)); sp == pol || sp.ProjectDir != windScratchDir() || sp.AskEdits {
		t.Fatalf("una ordre a la carpeta de proves no té la seva política: %+v", sp)
	}
	out, _ := json.Marshal(map[string]string{"command": "cd /etc && cat passwd"})
	if sp := windScratchPolicy(pol, "bash", string(out)); sp != pol {
		t.Fatal("una ordre fora de la carpeta de proves no hi té permís")
	}
	w, _ := json.Marshal(map[string]string{"path": filepath.Join(windScratchDir(), "repro.py"), "content": "x"})
	if sp := windScratchPolicy(pol, "write", string(w)); sp == pol {
		t.Fatal("escriure a la carpeta de proves no hi té permís")
	}
}
