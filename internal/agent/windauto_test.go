package agent

import (
	"path/filepath"
	"testing"

	"gregal/internal/config"
)

func TestAppStartUsesShellPermissions(t *testing.T) {
	project, outside := t.TempDir(), t.TempDir()
	start := func(cmd, dir string) string {
		return `{"action":" start ","name":"demo","dir":` + quoteJSON(dir) + `,"command":` + quoteJSON(cmd) + `}`
	}
	for _, mode := range []string{ModeCode, ModeDebug, ModeAutonomous} {
		p := &Policy{ProjectDir: project}
		if d, why, _ := p.DecideAmbPersona(mode, "app", start("node server.js", "")); d != "allow" {
			t.Errorf("development server in %s: %s (%s)", mode, d, why)
		}
		for _, powers := range []bool{false, true} {
			p.ServerPowers = powers
			p.Tools = map[string]string{"app": "allow", "bash": "allow"}
			for _, args := range []string{start("git push origin main", ""), start("git reset --hard", ""),
				start("npm install -g example", ""), start("rm -f report.txt", outside),
				start("find . -delete", ""), start("killall node", "")} {
				if d, why, personal := p.DecideAmbPersona(mode, "app", args); d != "ask" || !personal {
					t.Errorf("app %s / powers=%t %s: %s (%s) personal=%t", mode, powers, args, d, why, personal)
				}
			}
			if d, _ := p.Decide(mode, "app", start("sudo node server.js", "")); d != "deny" {
				t.Errorf("hard shell denial ignored in %s (powers=%t): %s", mode, powers, d)
			}
			p.Tools["bash"] = "deny"
			if d, _ := p.Decide(mode, "app", start("node server.js", "")); d != "deny" {
				t.Errorf("shell override ignored in %s: %s", mode, d)
			}
			if d, _ := p.Decide(mode, "app", `{"action":"status"}`); d != "allow" {
				t.Errorf("status is not a shell command: %s", d)
			}
			p.Tools = map[string]string{"app": "allow"}
			p.Rules = config.PermRules{"bash_background": {{Pattern: "node *", Decision: "deny"}}}
			if d, _ := p.Decide(mode, "app", start("node server.js", "")); d != "deny" {
				t.Errorf("command rule ignored in %s: %s", mode, d)
			}
			p.Rules = nil
		}
	}
}

func TestPolicyScreenTunnelAndReadOnlyTools(t *testing.T) {
	p := &Policy{ProjectDir: t.TempDir(), ServerPowers: true, Tools: map[string]string{
		"screenshot": "allow", "tunnel": "allow", "notebook": "allow", "dashboard_save": "allow", "image": "allow",
	}}
	for _, mode := range []string{ModeCode, ModeDebug, ModeAutonomous} {
		for _, tc := range []struct{ name, args string }{
			{"screenshot", `{"target":"screen"}`}, {"screenshot", `{}`}, {"tunnel", `{"action":" start "}`},
		} {
			if d, _, personal := p.DecideAmbPersona(mode, tc.name, tc.args); d != "ask" || !personal {
				t.Errorf("%s %s: %s, personal=%t", mode, tc.name, d, personal)
			}
		}
	}
	for _, mode := range []string{ModeInspect, ModeChat, ModePlan, ModeGoal} {
		for _, tc := range []struct{ name, args string }{
			{"notebook", `{"op":"run"}`}, {"notebook", `{"op":"server"}`}, {"notebook", `{"op":"delete"}`},
			{"notebook", `{"op":"add"}`}, {"notebook", `{}`}, {"image", `{}`}, {"dashboard_save", `{}`},
			{"tunnel", `{"action":"start"}`}, {"app", `{"action":"start","command":"node server.js"}`},
		} {
			if d, _ := p.Decide(mode, tc.name, tc.args); d != "deny" {
				t.Errorf("%s %s %s: %s", mode, tc.name, tc.args, d)
			}
		}
		if d, _ := p.Decide(mode, "notebook", `{"op":"read"}`); d != "allow" {
			t.Errorf("%s notebook read: %s", mode, d)
		}
		p.Tools["app"] = "deny"
		if d, _ := p.Decide(mode, "app", `{"action":"status"}`); d != "deny" {
			t.Errorf("%s ignored the explicit app denial", mode)
		}
		delete(p.Tools, "app")
	}
}

// L'ordre del xat del vent aprova sola la feina d'aquí (escriure i executar
// dins del projecte, sense res destructiu). Tot «deny» continua denegat i
// el config explícit mana.
func TestWindAutoAllow(t *testing.T) {
	proj := t.TempDir()
	pol := &Policy{ProjectDir: proj}
	dins := filepath.Join(proj, "sub", "f.txt")
	bashQ := func(cmd string) string { return "{\"command\":" + quoteJSON(cmd) + "}" }
	casos := []struct {
		nom  string
		pol  *Policy
		eina string
		args string
		vol  bool
	}{
		{"escriu dins", pol, "write", `{"path":` + quote(dins) + `,"content":"x"}`, true},
		{"escriu fora", pol, "write", `{"path":"/opt/fora-vents.txt","content":"x"}`, false},
		{"escriu sense projecte", &Policy{}, "write", `{"path":"f.txt","content":"x"}`, false},
		{"bash compila dins", pol, "bash", bashQ("go build ./..."), true},
		{"bash crea dir dins", pol, "bash", bashQ("mkdir -p sub"), true},
		{"bash curl internet", pol, "bash", bashQ("curl https://example.com/x"), false},
		{"bash sudo", pol, "bash", bashQ("sudo rm -rf /tmp/x"), false},
		{"bash perillosa", pol, "bash", bashQ("git push"), false},
		{"bash escriu fora", pol, "bash", bashQ("echo x > /opt/fora-vents.txt"), false},
		{"bash fons segur", pol, "bash_background", bashQ("go test ./..."), true},
		// Un heredoc és el contingut del fitxer: camins com '/api' o un
		// «kill()» de JavaScript no són ordres (el joc del vent es quedava
		// sense escriure). Però un heredoc que va a una shell es mira sencer.
		{"heredoc amb codi js", pol, "bash", bashQ("cat > joc.js <<'EOF'\nfetch('/api/x'); // http://x/y\nfunction kill(){}\nEOF"), true},
		{"heredoc python", pol, "bash", bashQ("python - <<'PY'\nopen('/etc/hosts').read()\nPY"), true},
		{"heredoc a bash", pol, "bash", bashQ("bash <<'EOF'\nrm -rf ..\nEOF"), false},
		{"heredoc a fora", pol, "bash", bashQ("cat > /opt/fora-vents.txt <<EOF\nhola\nEOF"), false},
		{"bash_kill propi", pol, "bash_kill", `{"id":"p1"}`, true},
		{"node -e amb codi", pol, "bash", bashQ(`node -e "fetch('http://127.0.0.1:1/health').then(r=>{if(r.status>399)process.exit(1)})"`), true},
		{"node amb opcions i codi", pol, "bash", bashQ(`node --input-type=module -e "import fs from 'fs'; if (fs.readFileSync('/etc/hosts').length > 1) console.log('/ok')"`), true},
		{"node amb opcions i escriu fora", pol, "bash", bashQ(`node --input-type=module -e "1" > /opt/fora-vents.txt`), false},
		{"python -c amb camí", pol, "bash", bashQ(`python -c 'print(open("/etc/hosts").read()[:1])'`), true},
		{"node -e i escriu fora", pol, "bash", bashQ(`node -e "1" > /opt/fora-vents.txt`), false},
		{"app restart", pol, "app", `{"action":"restart","name":"x"}`, true},
		{"app start sense dir", pol, "app", `{"action":"start","name":"x","command":"node server.js"}`, true},
		{"commit local dins del projecte", pol, "git_commit", `{"message":"x"}`, true},
		{"commit sense projecte no", &Policy{}, "git_commit", `{"message":"x"}`, false},
		{"MCP extern queda fora", pol, "mcp_github_x", `{}`, false},
		{"amb poders de servidor res no atura el torn", &Policy{ProjectDir: proj, ServerPowers: true}, "mcp_github_x", `{}`, true},
		{"sense poders una eina fora de la llista queda fora", pol, "send_file", `{"path":"/x"}`, false},
		{"config explícit bash=ask mana", &Policy{ProjectDir: proj, Tools: map[string]string{"bash": "ask"}}, "bash", bashQ("go build ./..."), false},
		// La plantilla del config porta write/edit: ask (pensat per al xat
		// principal): dins del projecte, el vent no pregunta fitxer a fitxer.
		{"config write=ask dins del projecte passa", &Policy{ProjectDir: proj, Tools: map[string]string{"write": "ask"}}, "write", `{"path":` + quote(dins) + `,"content":"x"}`, true},
		{"config edit=ask dins del projecte passa", &Policy{ProjectDir: proj, Tools: map[string]string{"edit": "ask"}}, "edit", `{"path":` + quote(dins) + `,"old":"a","new":"b"}`, true},
		{"config write=ask fora del projecte pregunta", &Policy{ProjectDir: proj, Tools: map[string]string{"write": "ask"}}, "write", `{"path":"/opt/fora-vents.txt","content":"x"}`, false},
		{"config write=deny mana", &Policy{ProjectDir: proj, Tools: map[string]string{"write": "deny"}}, "write", `{"path":` + quote(dins) + `,"content":"x"}`, false},
		// Documents i símbols: la feina d'aquí també els ha de poder fer.
		{"office_edit dins", pol, "office_edit", `{"path":` + quote(dins) + `,"op":"replace"}`, true},
		{"office_create fora", pol, "office_create", `{"path":"/tmp/fora.docx","content":"x"}`, false},
		{"pdf_create dins", pol, "pdf_create", `{"path":` + quote(dins) + `}`, true},
		{"lsp consulta", pol, "lsp", `{"operation":"references","path":` + quote(dins) + `}`, true},
		{"lsp rename dins", pol, "lsp", `{"operation":"rename","path":` + quote(dins) + `,"new_name":"y"}`, true},
		{"lsp rename fora", pol, "lsp", `{"operation":"rename","path":"/tmp/fora.go","new_name":"y"}`, false},
		{"nota de sessió", pol, "knowledge_note", `{"text":"x"}`, true},
		{"nota global queda a la persona", pol, "knowledge_note", `{"text":"x","collection":"zqc-cap-colleccio"}`, false},
	}
	for _, c := range casos {
		t.Run(c.nom, func(t *testing.T) {
			if got := c.pol.WindAutoAllow(c.eina, c.args); got != c.vol {
				t.Fatalf("WindAutoAllow(%s) = %v, vol %v", c.nom, got, c.vol)
			}
		})
	}
}

func quote(s string) string {
	b := []byte{'"'}
	for _, r := range s {
		if r == '"' || r == '\\' {
			b = append(b, '\\')
		}
		b = append(b, string(r)...)
	}
	return string(append(b, '"'))
}
