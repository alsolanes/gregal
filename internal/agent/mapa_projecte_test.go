package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func projecteProva(t *testing.T, git bool) string {
	t.Helper()
	dir := t.TempDir()
	for nom, cos := range map[string]string{
		"TASK.md":       "# Tasca\nFes que Suma sumi.\n",
		"main.go":       "package main\n",
		"pkg/util.go":   "package pkg\n",
		"docs/notes.md": "notes\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(nom))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(cos), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if git {
		for _, a := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"}} {
			c := exec.Command("git", a...)
			c.Dir = dir
			if out, err := c.CombinedOutput(); err != nil {
				t.Skipf("sense git: %v %s", err, out)
			}
		}
	}
	return dir
}

// El torn arrenca sabent quins fitxers hi ha, l'estat de git i el
// contingut dels fitxers petits que la tasca anomena.
func TestMapaProjecteLlistaIAdjunta(t *testing.T) {
	dir := projecteProva(t, true)
	c := MapaProjecte(dir, "Llegeix TASK.md i fes el que diu.", nil)
	for _, vol := range []string{MarcaContext, "main.go", "pkg/util.go", "Git status", "--- TASK.md", "Fes que Suma sumi."} {
		if !strings.Contains(c, vol) {
			t.Fatalf("hi falta %q:\n%s", vol, c)
		}
	}
	if strings.Contains(c, "--- main.go") {
		t.Fatal("només s'adjunten els fitxers que la tasca anomena")
	}
}

// Sense git, un recorregut que salta el que no és del projecte.
func TestMapaProjecteSenseGit(t *testing.T) {
	dir := projecteProva(t, false)
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "x", "i.js"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := MapaProjecte(dir, "mira-ho", nil)
	if !strings.Contains(c, "pkg/util.go") || strings.Contains(c, "node_modules") {
		t.Fatalf("recorregut sense git:\n%s", c)
	}
	if strings.Contains(c, "Estat de git") {
		t.Fatal("sense git no hi ha estat de git")
	}
}

// En una sessió llarga no es repeteix si no ha canviat; si canvia, sí.
func TestMapaProjecteNoEsRepeteix(t *testing.T) {
	dir := projecteProva(t, true)
	c := MapaProjecte(dir, "mira-ho", nil)
	hist := []llm.Message{{Role: "user", Content: "mira-ho\n\n" + c}, {Role: "assistant", Content: "fet"}}
	if again := MapaProjecte(dir, "i ara això", hist); again != "" {
		t.Fatalf("igual que l'anterior, no es repeteix:\n%s", again)
	}
	if err := os.WriteFile(filepath.Join(dir, "nou.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if again := MapaProjecte(dir, "i ara això", hist); !strings.Contains(again, "nou.go") {
		t.Fatalf("amb un fitxer nou, el context torna:\n%s", again)
	}
}

// Les sessions desades abans que el mapa passés a l'anglès porten la marca
// catalana: s'ha de continuar traient per pintar i reconeixent com a dita.
func TestMarcaAnticaDelMapa(t *testing.T) {
	vell := "Arregla-ho\n\n" + MarcaContextCA + " abcd1234] Directori de treball: /tmp/x.\nFitxers (1):\na.go\n"
	if got := SenseMapa(vell); got != "Arregla-ho" {
		t.Errorf("SenseMapa amb la marca antiga = %q", got)
	}
	nou := "Fix it\n\n" + MarcaContext + " abcd1234] Working directory: /tmp/x.\n"
	if got := SenseMapa(nou); got != "Fix it" {
		t.Errorf("SenseMapa amb la marca nova = %q", got)
	}
	hist := []llm.Message{{Role: "user", Content: vell}}
	if !jaHiEs(hist, "abcd1234") {
		t.Error("jaHiEs ha de reconèixer la marca antiga")
	}
}

func TestVisualProjectMapOnlyOffersActualAttachments(t *testing.T) {
	dir := projecteProva(t, false)
	for file, contents := range map[string]string{
		"big.md": strings.Repeat("X", maxAdjunt+1),
		"bin.md": "image\x00data",
		".env":   "TOKEN=redacted-sample",
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Some versions of Windows do not allow unprivileged symlinks.
	target := filepath.Join(t.TempDir(), "elsewhere.md")
	if err := os.WriteFile(target, []byte("outside project"), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(target, filepath.Join(dir, "out.md"))
	const request = "Llegeix TASK.md i també big.md bin.md out.md .env"
	for _, rule := range []string{"allow", "ask", "deny"} {
		var paths []string
		opts := AdjuntsMapa{Mode: ModeCode, Policy: &Policy{ProjectDir: dir, Tools: map[string]string{"read": rule}}, EnAdjuntar: func(path, contents string) {
			if path != "TASK.md" || contents != "# Tasca\nFes que Suma sumi.\n" {
				t.Errorf("wrong attachment %q", path)
			}
			paths = append(paths, path)
		}}
		m := MapaProjecteAmbAdjunts(dir, request, nil, opts)
		if strings.Contains(m, "redacted-sample") || strings.Contains(m, "outside project") || strings.Contains(m, "image\x00data") {
			t.Fatal("unexpected data")
		}
		if (rule == "allow") != strings.Contains(m, "Fes que Suma sumi.") || (rule == "allow") != (len(paths) == 1) {
			t.Errorf("rule %s, attachments %v", rule, paths)
		}
		if rule == "allow" {
			second := MapaProjecteAmbAdjunts(dir, request, []llm.Message{{Role: "user", Content: request + "\n\n" + m}}, opts)
			if !strings.Contains(second, "Fes que Suma sumi.") || len(paths) != 2 {
				t.Error("lost fresh attachment on unchanged project")
			}
		}
	}
}

func TestVisualProjectMapSelectiveRules(t *testing.T) {
	dir := projecteProva(t, false)
	for name, body := range map[string]string{
		"main.go":      "package main\nfunc NeverPrefetchRestrictedFile() {}\n",
		".env.local":   "not-for-automatic-attachment",
		".env.example": "sample-for-project",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	opts := AdjuntsMapa{Mode: ModeCode, Policy: &Policy{ProjectDir: dir, Rules: map[string][]config.PermRule{
		"read": {{Pattern: "*.go", Decision: "deny"}, {Pattern: "docs/*", Decision: "ask"}},
	}}}
	const task = "Fes els canvis a main.go amb docs/notes.md TASK.md .env.local .env.example"
	m := MapaProjecteAmbAdjunts(dir, task, nil, opts)
	if strings.Contains(m, "NeverPrefetchRestrictedFile") || strings.Contains(m, "--- docs/notes.md") || strings.Contains(m, "not-for-automatic-attachment") || !strings.Contains(m, "sample-for-project") || !strings.Contains(m, "Fes que Suma sumi.") {
		t.Fatal(m)
	}
}
