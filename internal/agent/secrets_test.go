package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// casaSecrets munta una casa falsa amb claus del Gregal i de la persona, i un
// projecte a part amb el seu .env.
func casaSecrets(t *testing.T) (home, proj string) {
	t.Helper()
	arrel := t.TempDir()
	if real, err := filepath.EvalSymlinks(arrel); err == nil {
		arrel = real
	}
	home = filepath.Join(arrel, "casa")
	proj = filepath.Join(arrel, "feina", "projecte")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GREGAL_AUTH", "")
	t.Setenv("GREGAL_DATA_DIR", "")
	for _, f := range []string{
		filepath.Join(home, ".config", "gregal", "auth.yaml"),
		filepath.Join(home, ".config", "gregal", "config.yaml"),
		filepath.Join(home, ".local", "share", "gregal", "tokens.json"),
		filepath.Join(home, ".ssh", "id_ed25519"),
		filepath.Join(home, ".ssh", "id_ed25519.pub"),
		filepath.Join(home, ".aws", "credentials"),
		filepath.Join(home, "altre", ".env"),
		filepath.Join(home, "extra", ".env"),
		filepath.Join(proj, ".env"),
		filepath.Join(proj, ".env.example"),
		filepath.Join(proj, "main.go"),
	} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("AGULLA sk-secret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home, proj
}

func argsDe(t *testing.T, m map[string]any) string {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var totsElsModes = []string{ModeCode, ModeDebug, ModeAutonomous, ModeChat, ModePlan, ModeGoal, ModeInspect}

// Els magatzems de claus del Gregal no s'obren en cap mode, digui el que
// digui el config.
func TestGregalKeyStoresAreDeniedInEveryMode(t *testing.T) {
	home, proj := casaSecrets(t)
	auth := filepath.Join(home, ".config", "gregal", "auth.yaml")
	tokens := filepath.Join(home, ".local", "share", "gregal", "tokens.json")
	p := DefaultPolicy()
	p.ProjectDir = proj
	p.Tools = map[string]string{"read": "allow", "write": "allow", "bash": "allow", "mcp_fs_read": "allow"}
	p.BashAllow = []string{"cat *", "type *"}
	for _, c := range []struct{ eina, args string }{
		{"read", argsDe(t, map[string]any{"path": auth})},
		{"read", argsDe(t, map[string]any{"path": "~/.config/gregal/auth.yaml"})},
		{"read", argsDe(t, map[string]any{"path": tokens})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, ".local", "share", "gregal", "secrets", "vault.key")})},
		{"write", argsDe(t, map[string]any{"path": auth, "content": "x"})},
		{"edit", argsDe(t, map[string]any{"path": tokens, "old_string": "a", "new_string": "b"})},
		{"read_image", argsDe(t, map[string]any{"path": auth})},
		{"send_file", argsDe(t, map[string]any{"path": auth})},
		{"pdf_edit", argsDe(t, map[string]any{"path": "a.pdf", "op": "merge", "paths": []string{tokens}, "out": "b.pdf"})},
		{"bash", argsDe(t, map[string]any{"command": "cat " + filepath.ToSlash(auth)})},
		{"bash", argsDe(t, map[string]any{"command": "cat ~/.config/gregal/auth.yaml"})},
		{"bash_background", argsDe(t, map[string]any{"command": "cat ~/.local/share/gregal/tokens.json"})},
		{"mcp_fs_read", argsDe(t, map[string]any{"target": auth})},
		{"mcp_fs_read", argsDe(t, map[string]any{"uri": "file:///" + filepath.ToSlash(auth)})},
		{"browser", argsDe(t, map[string]any{"action": "batch", "steps": []any{map[string]any{"action": "upload", "paths": []string{auth}}}})},
		{"delegate", argsDe(t, map[string]any{"tasks": []any{map[string]any{"task": "x", "files": []string{auth}}}})},
		{"app", argsDe(t, map[string]any{"action": "start", "name": "x", "dir": filepath.Join(home, ".config", "gregal"), "command": "python -m http.server"})},
		{"app", argsDe(t, map[string]any{"action": "start", "name": "x", "dir": ".", "command": "cat ~/.config/gregal/auth.yaml"})},
		{"app", argsDe(t, map[string]any{"Action": "start", "Name": "x", "Dir": ".", "Command": "cat ~/.config/gregal/auth.yaml"})},
		{"bash", argsDe(t, map[string]any{"Command": "cat ~/.config/gregal/auth.yaml"})},
		{"publish", argsDe(t, map[string]any{"dir": home, "title": "x"})},
		{"publish", argsDe(t, map[string]any{"dir": filepath.Join(home, ".local", "share", "gregal")})},
	} {
		for _, mode := range totsElsModes {
			d, why, persona := p.DecideAmbPersona(mode, c.eina, c.args)
			if d != "deny" || persona {
				t.Errorf("%s %s en mode %s = %s (%s), volia deny", c.eina, c.args, mode, d, why)
			}
		}
		if err := BlocaSecretPropi(proj, c.eina, c.args); err == nil {
			t.Errorf("l'execució hauria de blocar %s %s", c.eina, c.args)
		}
	}
}

// Una credencial de la persona demana el seu sí també en autònom, i on no hi
// ha ningú per preguntar (consulta) es denega.
func TestPersonalCredentialsNeedThePerson(t *testing.T) {
	home, proj := casaSecrets(t)
	clau := filepath.Join(home, ".ssh", "id_ed25519")
	p := DefaultPolicy()
	p.ProjectDir = proj
	p.Tools = map[string]string{"read": "allow", "bash": "allow", "mcp_fs_read": "allow"}
	crides := []struct{ eina, args string }{
		{"read", argsDe(t, map[string]any{"path": clau})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, ".aws", "credentials")})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, ".config", "gregal", "config.yaml")})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, "altre", ".env")})},
		{"bash", argsDe(t, map[string]any{"command": "cat ~/.ssh/id_ed25519"})},
		{"bash", argsDe(t, map[string]any{"command": "cat " + filepath.ToSlash(filepath.Join(home, "altre", ".env"))})},
		{"mcp_fs_read", argsDe(t, map[string]any{"file": clau})},
		{"browser", argsDe(t, map[string]any{"action": "upload", "target": "e1", "paths": []string{clau}})},
		{"publish", argsDe(t, map[string]any{"dir": filepath.Join(home, ".ssh")})},
	}
	for _, c := range crides {
		comprovaCredencial(t, p, proj, c.eina, c.args)
	}
	// send_file ja tenia la seva porta dura (sendfile_policy.go): una clau no
	// es publica mai, ni amb permís.
	envia := argsDe(t, map[string]any{"path": clau})
	for _, mode := range totsElsModes {
		if d, _, persona := p.DecideAmbPersona(mode, "send_file", envia); d != "deny" || persona {
			t.Errorf("send_file d'una clau en mode %s = %s persona=%v, volia deny", mode, d, persona)
		}
	}
	// Un «deny» del mode no es relaxa: en xat no s'escriu, tampoc una clau.
	escriu := argsDe(t, map[string]any{"path": clau, "content": "x"})
	if d, _, persona := p.DecideAmbPersona(ModeChat, "write", escriu); d != "deny" || persona {
		t.Errorf("write d'una clau en xat = %s persona=%v, volia deny", d, persona)
	}
	// Llegir-la en xat es pot demanar: allà hi ha la persona.
	if d, _, persona := p.DecideAmbPersona(ModeChat, "read", crides[0].args); d != "ask" || !persona {
		t.Errorf("read d'una clau en xat = %s persona=%v, volia ask de la persona", d, persona)
	}
}

// comprovaCredencial: una crida que toca una credencial de la persona
// pregunta (a ella) a tots els modes on hi és, i es denega on no.
func comprovaCredencial(t *testing.T, p *Policy, proj, eina, args string) {
	t.Helper()
	for _, mode := range []string{ModeCode, ModeDebug, ModeAutonomous} {
		d, why, persona := p.DecideAmbPersona(mode, eina, args)
		if d != "ask" || !persona || !strings.Contains(why, "explicit approval") {
			t.Errorf("%s %s en mode %s = %s persona=%v (%s), volia ask de la persona", eina, args, mode, d, persona, why)
		}
		if d2, _ := p.Decide(mode, eina, args); d2 != "ask" {
			t.Errorf("Decide(%s, %s) = %s, volia ask", mode, eina, d2)
		}
	}
	if d, why := p.Decide(ModeInspect, eina, args); d != "deny" {
		t.Errorf("%s %s en consulta = %s (%s), volia deny", eina, args, d, why)
	}
	if !p.NomesLaPersona(eina, args) {
		t.Errorf("NomesLaPersona(%s %s) = false", eina, args)
	}
	if p.WindAutoAllow(eina, args) {
		t.Errorf("l'ordre del xat d'un vent no pot aprovar %s %s", eina, args)
	}
	// L'execució només tanca els magatzems del Gregal: això ho decideix la persona.
	if err := BlocaSecretPropi(proj, eina, args); err != nil {
		t.Errorf("BlocaSecretPropi no ha de blocar una credencial aprovada: %v", err)
	}
}

// El que no és cap secret segueix la política de sempre.
func TestOrdinaryFilesKeepTheirPolicy(t *testing.T) {
	home, proj := casaSecrets(t)
	p := DefaultPolicy()
	p.ProjectDir = proj
	p.AlsoDirs = []string{filepath.Join(home, "extra")}
	for _, c := range []struct{ eina, args string }{
		{"read", argsDe(t, map[string]any{"path": filepath.Join(proj, "main.go")})},
		{"read", argsDe(t, map[string]any{"path": "main.go"})},
		// Els .env del projecte i de les carpetes afegides són feina de cada dia.
		{"read", argsDe(t, map[string]any{"path": filepath.Join(proj, ".env")})},
		{"read", argsDe(t, map[string]any{"path": ".env"})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, "extra", ".env")})},
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, "altre", ".env.example")})},
		// La clau pública i la configuració de ssh no són cap secret.
		{"read", argsDe(t, map[string]any{"path": filepath.Join(home, ".ssh", "id_ed25519.pub")})},
		// `file` de symbols és un patró de noms, no un fitxer que s'obri.
		{"symbols", argsDe(t, map[string]any{"query": "x", "file": "*.pem"})},
		{"grep", argsDe(t, map[string]any{"pattern": "auth.yaml", "dir": proj})},
		{"glob", argsDe(t, map[string]any{"pattern": "**/*.go"})},
		{"web_fetch", argsDe(t, map[string]any{"url": "https://example.com/.ssh/id_rsa"})},
	} {
		if s, on := p.SecretDeLaCrida(c.eina, c.args); s != tools.SecretCap {
			t.Errorf("%s %s: secret inesperat (%v, %q)", c.eina, c.args, s, on)
		}
		if d, why := p.Decide(ModeInspect, c.eina, c.args); d != "allow" {
			t.Errorf("%s %s en consulta = %s (%s), volia allow", c.eina, c.args, d, why)
		}
	}
	// Una eina MCP amb text normal (una consulta, una URL) no és cap camí.
	for _, args := range []string{
		`{"query":"select * from orders where path = 'a/b'"}`,
		`{"url":"https://example.com/a/b","body":"line one\nsecond/line"}`,
		`{"text":"mira ~/.ssh/id_ed25519 i digues-me què hi veus, sisplau"}`,
	} {
		if s, on := p.SecretDeLaCrida("mcp_demo_query", args); s != tools.SecretCap {
			t.Errorf("mcp %s: secret inesperat (%v, %q)", args, s, on)
		}
	}
	// Amb poders de servidor, els .env d'altres serveis són la feina del vent;
	// les claus de la persona, no.
	srv := DefaultPolicy()
	srv.ProjectDir, srv.ServerPowers = proj, true
	if s, _ := srv.SecretDeLaCrida("read", argsDe(t, map[string]any{"path": filepath.Join(home, "altre", ".env")})); s != tools.SecretCap {
		t.Errorf("poders de servidor: un .env de fora = %v", s)
	}
	if !srv.NomesLaPersona("read", argsDe(t, map[string]any{"path": filepath.Join(home, ".ssh", "id_ed25519")})) {
		t.Error("poders de servidor: una clau ssh ha de continuar demanant la persona")
	}
	// Sense política (nil) tampoc s'obren les claus del Gregal.
	var cap *Policy
	if d, _ := cap.Decide(ModeCode, "read", argsDe(t, map[string]any{"path": filepath.Join(home, ".config", "gregal", "auth.yaml")})); d != "deny" {
		t.Errorf("política nil: llegir auth.yaml = %s", d)
	}
}

// El motor: una credencial de la persona es pregunta encara que el torn
// aprovi sol (autònom, permissiu) o ho tingui «recordat».
func TestTornAsksThePersonForCredentials(t *testing.T) {
	tools.TodoClear()
	home, proj := casaSecrets(t)
	pol := DefaultPolicy()
	pol.ProjectDir = proj
	nou := func(mode string) *Torn {
		cfg := &config.Config{Mode: mode, Agent: config.AgentCfg{MaxSteps: 10}}
		return NouTorn(OpcionsTorn{
			Cfg: cfg, Pol: pol, Mode: mode, MaxSteps: 10,
			Tasca:      "fes una cosa",
			Hist:       []llm.Message{{Role: "user", Content: "fes una cosa"}},
			Rol:        func() (string, string) { return "p", "m" },
			AutoAprova: func() bool { return true },
			Recordat:   func(string, string) bool { return true },
		})
	}
	clau := argsDe(t, map[string]any{"path": filepath.Join(home, ".ssh", "id_ed25519")})
	for _, mode := range []string{ModeCode, ModeAutonomous} {
		tn := nou(mode)
		tn.Seguent()
		tn.RepPas("", []llm.ToolCall{cridaProva("1", "read", clau)}, nil)
		p := tn.Seguent()
		if p.Ordre != OrdreAprova {
			t.Fatalf("%s: llegir una clau ha de demanar la persona, no %v", mode, p.Ordre)
		}
		if !tn.Forcada("1") || !strings.Contains(tn.Motiu("1"), "credential file") {
			t.Fatalf("%s: forçada=%v motiu=%q", mode, tn.Forcada("1"), tn.Motiu("1"))
		}
		tn.RepAprovacio(true)
		if p = tn.Seguent(); p.Ordre != OrdreExecuta {
			t.Fatalf("%s: aprovada per la persona, s'ha d'executar: %v", mode, p.Ordre)
		}
	}
	// Un «ask» normal sí que passa sol amb el mateix torn.
	tn := nou(ModeCode)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"/fora/x.go","content":"hola"}`)}, nil)
	if p := tn.Seguent(); p.Ordre != OrdreExecuta {
		t.Fatalf("un ask normal recordat ha de passar sol: %v", p.Ordre)
	}
	// I les claus del Gregal ni es pregunten: es bloquen.
	tn = nou(ModeAutonomous)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "read", argsDe(t, map[string]any{"path": filepath.Join(home, ".config", "gregal", "auth.yaml")}))}, nil)
	if p := tn.Seguent(); p.Ordre == OrdreAprova || p.Ordre == OrdreExecuta {
		t.Fatalf("auth.yaml no s'ha ni de preguntar ni d'executar: %v", p.Ordre)
	}
	darrer := tn.Hist[len(tn.Hist)-1]
	if darrer.Role != "tool" || !strings.Contains(darrer.Content, "TOOL BLOCKED") {
		t.Fatalf("auth.yaml: el model ha de rebre el bloqueig: %+v", darrer)
	}
}

// PlanCalls marca les credencials de la persona perquè cap executor les
// aprovi sol.
func TestPlanCallsFlagsPersonalCredentials(t *testing.T) {
	home, proj := casaSecrets(t)
	pol := DefaultPolicy()
	pol.ProjectDir = proj
	plans := PlanCalls(pol, ModeAutonomous, nil, []llm.ToolCall{
		cridaProva("1", "read", argsDe(t, map[string]any{"path": filepath.Join(home, ".aws", "credentials")})),
		cridaProva("2", "read", argsDe(t, map[string]any{"path": "main.go"})),
		cridaProva("3", "read", argsDe(t, map[string]any{"path": filepath.Join(home, ".local", "share", "gregal", "tokens.json")})),
	})
	if !plans[0].Ask || !plans[0].ForceAsk || !plans[0].Persona || plans[0].Fixed != "" {
		t.Errorf("credencial: %+v", plans[0])
	}
	if plans[1].Ask || plans[1].Fixed != "" || plans[1].Persona {
		t.Errorf("fitxer normal: %+v", plans[1])
	}
	if !strings.HasPrefix(plans[2].Fixed, "TOOL BLOCKED") {
		t.Errorf("magatzem del Gregal: %+v", plans[2])
	}
}

// L'execució tanca les claus del Gregal encara que ningú hagi consultat la
// política.
func TestExecRefusesGregalKeyStores(t *testing.T) {
	home, proj := casaSecrets(t)
	auth := filepath.Join(home, ".config", "gregal", "auth.yaml")
	for _, c := range []struct{ eina, args string }{
		{"read", argsDe(t, map[string]any{"path": auth})},
		{"bash", argsDe(t, map[string]any{"command": "cat ~/.config/gregal/auth.yaml"})},
		{"write", argsDe(t, map[string]any{"path": auth, "content": "x"})},
	} {
		out, _, err := ExecIn("", proj, c.eina, c.args)
		if err == nil || !strings.Contains(err.Error(), "blocked") || strings.Contains(out, "AGULLA") {
			t.Errorf("ExecIn(%s) = %q, %v: s'havia de blocar", c.eina, out, err)
		}
	}
	if b, _ := os.ReadFile(auth); string(b) != "AGULLA sk-secret\n" {
		t.Errorf("auth.yaml ha canviat: %q", b)
	}
	// El grep recursiu no ensenya ni les claus ni els .env de fora del projecte.
	out, _, err := ExecIn("", proj, "grep", argsDe(t, map[string]any{"pattern": "AGULLA", "dir": home}))
	if err != nil {
		t.Fatal(err)
	}
	for _, no := range []string{"auth.yaml", "tokens.json", "id_ed25519:", "credentials", "altre"} {
		if strings.Contains(out, no) {
			t.Errorf("el grep de casa ensenya %s:\n%s", no, out)
		}
	}
	// Els del projecte, sí.
	out, _, err = ExecIn("", proj, "grep", argsDe(t, map[string]any{"pattern": "AGULLA", "dir": proj}))
	if err != nil || !strings.Contains(out, ".env") || !strings.Contains(out, "main.go") {
		t.Errorf("el grep del projecte ha de trobar .env i main.go: %q %v", out, err)
	}
}

func TestSemblaCami(t *testing.T) {
	for s, vol := range map[string]bool{
		"/etc/passwd":                   true,
		`C:\Users\x\.ssh\id_rsa`:        true,
		"~/.ssh/id_rsa":                 true,
		"~":                             true,
		"docs/a.md":                     true,
		`C:\Users\x\My Documents\a.txt`: true,
		"file:///home/x/.ssh/id_rsa":    true,
		"https://example.com/a/b":       false,
		"select a/b from t":             false,
		"hola":                          false,
		"":                              false,
		"dues\nlínies/amb/barra":        false,
	} {
		if got := semblaCami(s); got != vol {
			t.Errorf("semblaCami(%q) = %v, volia %v", s, got, vol)
		}
	}
	if got := treuFileURL("file:///C:/x/y"); got != "C:/x/y" {
		t.Errorf("treuFileURL windows = %q", got)
	}
	if got := treuFileURL("file:///home/x"); got != "/home/x" {
		t.Errorf("treuFileURL unix = %q", got)
	}
}
