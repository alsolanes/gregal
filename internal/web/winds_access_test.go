package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// La política que porta el config de l'usuari amb «Demana abans de canviar»
// (access: ask) i la plantilla (write/edit: ask). A la prova real amb Qwen,
// un «fes una web» d'un vent va demanar 9 aprovacions: write, edit, bash,
// rm dins del projecte i la publicació privada.
func askEditsPolicy(dir string) *agent.Policy {
	cfg := &config.Config{Permissions: config.PermissionsCfg{
		Access: config.AccessAsk,
		Tools:  map[string]string{"write": "ask", "edit": "ask"},
	}}
	return agent.PolicyFromConfig(cfg, dir)
}

func argsJSON(t *testing.T, v map[string]any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWindWorkInProjectesDoesNotInheritCodiAskEdits(t *testing.T) {
	root := t.TempDir()
	pd := filepath.Join(root, "projectes")
	web := filepath.Join(pd, "calculadora")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREGAL_PROJECTES", pd)

	codi := askEditsPolicy(pd)
	wind := windProjectesAccess(codi, pd)

	feina := []struct{ name, args string }{
		{"write", argsJSON(t, map[string]any{"path": filepath.Join(web, "index.html"), "content": "<h1>hola</h1>"})},
		{"edit", argsJSON(t, map[string]any{"path": filepath.Join(web, "index.html"), "old": "hola", "new": "adéu"})},
		{"bash", argsJSON(t, map[string]any{"command": `cd "` + web + `" && node --check app.js && python -m py_compile tools.py`})},
		{"publish", argsJSON(t, map[string]any{"dir": web, "title": "Calculadora"})},
	}
	for _, f := range feina {
		if d, why := wind.Decide(agent.ModeCode, f.name, f.args); d != "allow" {
			t.Errorf("vent: %s dins de projectes ha de passar sol, no %q (%s)", f.name, d, why)
		}
	}

	// Codi no canvia: amb «Demana abans de canviar» continua preguntant, i la
	// seva política no s'ha tocat (windProjectesAccess en fa una còpia).
	if !codi.AskEdits {
		t.Fatal("la política de Codi ha perdut AskEdits")
	}
	for _, f := range feina[:2] {
		if d, _ := codi.Decide(agent.ModeCode, f.name, f.args); d != "ask" {
			t.Errorf("Codi amb access: ask ha de preguntar %s, no %q", f.name, d)
		}
	}

	// Fora de la carpeta de projectes, el vent continua preguntant.
	fora := filepath.Join(root, "Documents", "nota.txt")
	if d, _ := wind.Decide(agent.ModeCode, "write", argsJSON(t, map[string]any{"path": fora, "content": "x"})); d == "allow" {
		t.Error("escriure fora de la carpeta de projectes no pot passar sol")
	}
	// Un workspace que no és la carpeta de projectes (el projecte obert de
	// la persona) es queda amb AskEdits.
	if p := windProjectesAccess(askEditsPolicy(root), root); !p.AskEdits {
		t.Error("fora de la carpeta de projectes el vent ha de respectar «Demana abans de canviar»")
	}
	// Escriure a projectes des d'un altre workspace: la còpia que en fa
	// windProjectesPolicy tampoc no pregunta.
	other := windProjectesPolicy(askEditsPolicy(root), "write", feina[0].args)
	if d, why := other.Decide(agent.ModeCode, "write", feina[0].args); d != "allow" {
		t.Errorf("escriure a projectes des d'un altre workspace: %q (%s)", d, why)
	}
}

// Les portes dures no es relaxen: esborrar fora del projecte, instal·lar al
// sistema i les ordres perilloses continuen demanant el sí de la persona.
func TestWindHardGatesStayWithRelaxedAccess(t *testing.T) {
	root := t.TempDir()
	pd := filepath.Join(root, "projectes")
	web := filepath.Join(pd, "calculadora")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREGAL_PROJECTES", pd)
	wind := windProjectesAccess(askEditsPolicy(pd), pd)
	for _, cmd := range []string{
		`rm -rf "` + filepath.Join(root, "Documents", "vell") + `"`,
		"apt-get install -y ffmpeg",
		"npm install -g serve",
		"pip install --user requests",
	} {
		if _, risky := windRisky(cmd, pd, pd, root); !risky {
			t.Errorf("porta dura perduda: %q ja no és arriscada", cmd)
		}
		if d, _ := wind.Decide(agent.ModeCode, "bash", argsJSON(t, map[string]any{"command": cmd})); d == "allow" {
			t.Errorf("el vent no pot fer sol %q", cmd)
		}
	}
	// Publicar amb nom en públic: la primera vegada és decisió de la persona
	// (webNeedsPublicDecision, al Decide del vent, fora de la política).
	s := &Server{}
	if need, _ := s.webNeedsPublicDecision(argsJSON(t, map[string]any{"dir": web, "name": "calculadora-prova", "visibility": "public"})); !need {
		t.Error("la primera publicació pública amb nom ha de demanar confirmació")
	}
}
