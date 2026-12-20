package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// Amb l'accés complet de Codi, un vent fa la feina normal sense preguntar;
// les portes dures continuen demanant el sí.
func TestWindFullAccessNomesFeinaNormal(t *testing.T) {
	ws := t.TempDir()
	altra := filepath.ToSlash(filepath.Join(t.TempDir(), "notes.md"))
	cases := []struct {
		full       bool
		rule, name string
		args       string
		volia      bool
	}{
		{true, "", "write", `{"path":"` + altra + `","content":"x"}`, true},
		{false, "", "write", `{"path":"` + altra + `","content":"x"}`, false},
		{true, "ask", "write", `{"path":"` + altra + `","content":"x"}`, false},
		{true, "", "bash", `{"command":"python build.py"}`, true},
		{true, "", "bash", `{"command":"rm -rf /home/someone/Documents"}`, false},
		{true, "", "bash", `{"command":"sudo apt install foo"}`, false},
		{true, "", "publish", `{"name":"x"}`, false},
		{true, "", "send_file", `{"path":"x"}`, false},
		{true, "", "browser", `{"action":"click"}`, false},
		{true, "", "tunnel", `{"action":"start"}`, false},
	}
	for _, c := range cases {
		if got := windFullAccess(c.full, c.rule, c.name, c.args, ws); got != c.volia {
			t.Errorf("windFullAccess(%v,%q,%s,%s)=%v, volia %v", c.full, c.rule, c.name, c.args, got, c.volia)
		}
	}
}

// Un torn de només lectura pot mirar (ls, git status), però no executar res
// que escrigui.
func TestWindReadOnlyShellDeixaLlegir(t *testing.T) {
	pol := &agent.Policy{ProjectDir: t.TempDir()}
	tr := func(_, en string) string { return en }
	for cmd, volia := range map[string]string{
		"ls -la":                   "allow",
		"git status && git log -5": "allow",
		"grep -rn TODO . | head":   "allow",
		"find . -name '*.go'":      "allow",
		"go test ./...":            "deny",
		"find . -delete":           "deny",
		"cat a > b":                "deny",
		"git commit -m x":          "deny",
		"git branch -D prova":      "deny",
		"git log --output=fitxer":  "deny",
		"rg --pre helper x":        "deny",
		"find . -fprintf x fmt":    "deny",
		"python -c 'print(1)'":     "deny",
		"ls $(rm -rf x)":           "deny",
	} {
		args, _ := json.Marshal(map[string]string{"command": cmd})
		d, why := windReadOnlyShell(pol, string(args), tr)
		if d != volia {
			t.Errorf("%q: %s (%s), volia %s", cmd, d, why, volia)
		}
		if d == "deny" && !strings.Contains(why, "only commands that read") {
			t.Errorf("%q: el motiu ha de dir què sí que es pot fer: %q", cmd, why)
		}
	}
}

// El brief diu al vent que busqui els fitxers a les carpetes recents.
func TestBriefDiuOnBuscarFitxers(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	b := carpetesRecentsBrief(t.TempDir(), "")
	if !strings.Contains(b, "FINDING FILES") || !strings.Contains(b, "home folder") {
		t.Fatalf("brief: %q", b)
	}
}

// De punta a punta: amb l'accés complet, un vent escriu en una carpeta que
// no és la del torn sense quedar-se esperant cap aprovació.
func TestWindFullAccessEscriuALaCarpetaAnomenada(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cwd = t.TempDir()
	s.mode = agent.ModeChat // Codi a Pregunta: el permís d'Actua és el que compta
	s.actMode = agent.ModeAutonomous
	makeRotllanaTrio(t, s)
	desti := filepath.Join(t.TempDir(), "informe.md")
	args, _ := json.Marshal(map[string]string{"path": filepath.ToSlash(desti), "content": "fet"})
	provider := windPermissionProvider(t, "write", string(args))
	s.cfg.Providers["p"] = config.Provider{BaseURL: provider.URL + "/v1"}
	out, err := windLoopStream(s, s.interactiveWindCtx(context.Background()), "escriu l'informe a la meva carpeta", nil)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(desti); err != nil || string(data) != "fet" {
		t.Fatalf("no s'ha escrit (%v); resposta=%s", err, out.text)
	}
}
