package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/backlog"
	"gregal/internal/config"
	"gregal/internal/goal"
	"gregal/internal/llm"
)

func goalTestModel(t *testing.T) Model {
	t.Helper()
	old := gitBranchFn
	t.Cleanup(func() { gitBranchFn = old })
	gitBranchFn = func(string) string { return "main" }
	cfg := &config.Config{Language: "ca",
		Mode: "code",
		Roles: map[string]config.Role{
			"chat": {Provider: "p", Model: "m", ContextWindow: 32768},
			"code": {Provider: "p", Model: "m", ContextWindow: 32768},
		},
		Providers:   map[string]config.Provider{"p": {BaseURL: "http://127.0.0.1", APIKey: "k"}},
		Permissions: config.PermissionsCfg{Tools: map[string]string{}},
		Verify:      config.VerifyCfg{Mode: "off"},
		Agent:       config.AgentCfg{MaxSteps: 3},
	}
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	m := New(cfg, filepath.Join(t.TempDir(), "config.yaml"), llm.New(), "test")
	mod, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 32})
	m = asModel(t, mod)
	m.cwd = t.TempDir()
	return m
}

// tascaDeProva desa al backlog una tasca que es pot començar (amb perquè i
// criteris, com demana la regla d'«a punt»).
func tascaDeProva(t *testing.T, m Model, titol string) backlog.Item {
	t.Helper()
	it, _, err := goal.Record("```goal\ntitle: "+titol+"\nwhy: per provar-ho\ncriteria:\n- funciona\n```\n", m.cwd)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

// El goal passa per l'agent (amb eines de només lectura), no pel xat
// simple sense tools: si no, el model intenta llegir escrivint la crida
// en text i el torn mor.
func TestGoalPassaPerAgent(t *testing.T) {
	m := goalTestModel(t)
	m.mode = agent.ModeGoal
	mod, _ := m.submitText("mira el projecte i concreta")
	mm := asModel(t, mod)
	if !mm.agentActive {
		t.Fatal("en goal el text ha d'engegar l'agent, no el xat sense eines")
	}
}

// El bloc ```goal de la resposta final de l'agent es desa igual que
// abans (ara arriba per agentStepMsg, no per streamDoneMsg).
func TestGoalDesaBlocFinalAgent(t *testing.T) {
	m := goalTestModel(t)
	m.mode = agent.ModeGoal
	m = ambTorn(m, "concreta l'objectiu")
	reply := "Ho tinc.\n\n```goal\ntasca: Fer un videojoc\ncontext: web\ncriteris:\n- 2 nivells\n```\n"
	mod, _ := m.Update(agentStepMsg{content: reply})
	mm := asModel(t, mod)
	if mm.agentActive {
		t.Fatal("la resposta final ha de tancar el torn")
	}
	llista, err := goal.Open(mm.cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(llista) != 1 || llista[0].Title != "Fer un videojoc" {
		t.Fatalf("esperava 1 tasca al backlog: %+v", llista)
	}
}

// En goal l'agent és només-lectura: un write del model es denega amb
// missatge i no s'executa (la gràcia del canvi: eines sí, escriptura no).
func TestGoalDenegaEscriptura(t *testing.T) {
	m := goalTestModel(t)
	m.mode = agent.ModeGoal
	m.agentActive = true
	m.torn = m.nouTorn("escriu una cosa")
	prova := filepath.Join(t.TempDir(), "no-s'ha-de-crear.txt")
	call := llm.ToolCall{ID: "c-w1"}
	call.Function.Name = "write"
	call.Function.Arguments = `{"path":` + strconv.Quote(prova) + `,"content":"x"}`
	mod, _ := m.Update(agentStepMsg{content: "Ho escric.", calls: []llm.ToolCall{call}})
	mm := asModel(t, mod)
	if _, err := os.Stat(prova); !os.IsNotExist(err) {
		t.Fatal("en goal no es pot escriure cap fitxer")
	}
	ultim := mm.histAgent()[len(mm.histAgent())-1]
	if ultim.Role != "tool" || !strings.Contains(ultim.Content, "TOOL BLOCKED") {
		t.Fatalf("cal denegació a l'historial: %+v", ultim)
	}
}

// Si estaves escrivint, la targeta no obre cap menú.
func TestRecordGoalNoRobaTeclat(t *testing.T) {
	m := goalTestModel(t)
	m.mode = agent.ModeGoal
	m.input.SetValue("estic escrivint")
	mod, _ := m.Update(agentStepMsg{content: "Fet.\n\n```goal\ntasca: Fer un joc\n```\n"})
	if mod.(Model).menu != nil {
		t.Fatal("amb text al composer no s'ha d'obrir cap menú")
	}
}

// Triar Executa al menú arrenca l'agent de debò (el Cmd arriba via
// deferred): abans es perdia i el torn quedava penjat en busy.
func TestMenuObjectiuExecutaArrenca(t *testing.T) {
	m := goalTestModel(t)
	g := tascaDeProva(t, m, "Fer un joc")
	m.lastGoalID = strconv.Itoa(g.ID)
	m.menu = goalActionMenu(g)
	mod, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mm := asModel(t, mod)
	if cmd == nil {
		t.Fatal("l'execució ha d'arribar com a deferred")
	}
	if !mm.agentActive {
		t.Fatal("l'agent s'ha d'haver engegat")
	}
	if mm.menu != nil {
		t.Fatal("el menú s'ha de tancar en triar")
	}
	if mm.mode != agent.ModeCode {
		t.Fatalf("mode=%q, volia code", mm.mode)
	}
	// L'estat del pas (comptador, busy, stream) també ha de tornar al
	// model viu, no només el Cmd: si no, el torn va coix.
	if mm.passosAgent() != 1 || !mm.busy {
		t.Fatalf("estat del pas perdut: steps=%d busy=%v", mm.passosAgent(), mm.busy)
	}
}

// asModel accepta tant Model com *Model (runCommand pot tornar-los tots dos).
func asModel(t *testing.T, x tea.Model) Model {
	t.Helper()
	switch v := x.(type) {
	case Model:
		return v
	case *Model:
		return *v
	}
	t.Fatalf("model inesperat: %T", x)
	return Model{}
}

func pressTab(t *testing.T, m Model) Model {
	t.Helper()
	mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	return asModel(t, mod)
}

func TestTabCyclesQuatreModes(t *testing.T) {
	m := goalTestModel(t)
	if m.mode != "code" {
		t.Fatalf("mode inicial=%q, volia code", m.mode)
	}
	// Tab ja no canvia de mode sol (provocava caure a "goal" sense eines i
	// semblava que l'agent no acabava). El cicle explícit és Shift+Tab.
	// Pregunta → Planifica → Actua, com a la web i l'Android.
	modes := []string{"chat", "plan", "code"}
	for i, volia := range modes {
		m.cycleMode()
		if m.mode != volia {
			t.Fatalf("cicle %d=%q, volia %s", i+1, m.mode, volia)
		}
	}
	// I el Tab sense ordre a mitges no toca el mode.
	m2 := goalTestModel(t)
	m2 = pressTab(t, m2)
	if m2.mode != "code" {
		t.Fatalf("Tab sense completar ha canviat el mode a %q (hauria de quedar code)", m2.mode)
	}
}

// Tornar a Actua des de Planifica recupera l'Autonomia total, i el permís
// queda al config.
func TestPermisDActua(t *testing.T) {
	m := goalTestModel(t)
	m.setAccess("full")
	if m.mode != "autonomous" || !m.permissive {
		t.Fatalf("full: mode=%q permissive=%v", m.mode, m.permissive)
	}
	m.cycleMode() // → Pregunta
	if m.mode != "chat" || m.permissive {
		t.Fatalf("Pregunta: mode=%q permissive=%v", m.mode, m.permissive)
	}
	m.cycleMode() // → Planifica
	m.cycleMode() // → Actua
	if m.mode != "autonomous" {
		t.Fatalf("tornar a Actua = %q, volia autonomous", m.mode)
	}
	m.setAccess("ask")
	if m.mode != "code" || !m.cfg.Permissions.AskEdits() || !m.policy.AskEdits || m.access() != "ask" {
		t.Fatalf("ask: mode=%q access=%q", m.mode, m.access())
	}
	menu := accessMenu(&m)
	var vals []string
	for _, it := range menu.items {
		vals = append(vals, it.val)
	}
	if strings.Join(vals, ",") != "ask,edits,full,tools" {
		t.Fatalf("accessMenu=%v", vals)
	}
}

// Els noms visibles (Ask/Act, Pregunta/Actua) valen a /mode i els ids
// interns de sempre també.
func TestModeFromWordAcceptaNomsNousIAntics(t *testing.T) {
	casos := map[string]string{
		"ask": "chat", "Pregunta": "chat", "chat": "chat",
		"act": "code", "ACTUA": "code", "code": "code",
		"inspect": "inspect", "goal": "goal", "objectiu": "goal",
		"autonomous": "autonomous", "autònom": "autonomous",
		"debug": "debug", "depuració": "debug", "res": "",
	}
	for in, want := range casos {
		if got := modeFromWord(in); got != want {
			t.Errorf("modeFromWord(%q)=%q, vull %q", in, got, want)
		}
	}
	m := goalTestModel(t)
	mod, _ := m.runCommand("/mode ask")
	if m = asModel(t, mod); m.mode != "chat" {
		t.Fatalf("/mode ask ha deixat el mode a %q", m.mode)
	}
}

func TestObjectiuNoEsDesaEnModeCode(t *testing.T) {
	m := goalTestModel(t)
	reply := "```goal\ntasca: No s'havia de desar\n```\n"
	mod, _ := m.Update(streamDoneMsg{reply: reply})
	m = asModel(t, mod)
	llista, _ := goal.Open(m.cwd)
	if len(llista) != 0 {
		t.Fatalf("en mode code no s'hauria de desar cap objectiu: %+v", llista)
	}
}
