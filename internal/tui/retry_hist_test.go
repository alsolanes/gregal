package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// /verify on|off|toggle commuta la verificació automàtica i ho desa.
func TestVerifyToggleIDesat(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.cfgPath = filepath.Join(t.TempDir(), "config.yaml")
	m.cfg.Verify.Mode = "off"
	// Save valida: cal el trio chat/code/reviewer.
	m.cfg.Roles["reviewer"] = m.cfg.Roles["chat"]
	mod, _ := m.runCommand("/verify on")
	mm := mod.(Model)
	if mm.cfg.Verify.Mode != "auto" {
		t.Fatalf("/verify on ha de posar auto: %q", mm.cfg.Verify.Mode)
	}
	mod, _ = mm.runCommand("/verify toggle")
	mm = mod.(Model)
	if mm.cfg.Verify.Mode != "off" {
		t.Fatalf("toggle des d'auto ha de posar off: %q", mm.cfg.Verify.Mode)
	}
	mod, _ = mm.runCommand("/verify toggle")
	mm = mod.(Model)
	if mm.cfg.Verify.Mode != "auto" {
		t.Fatalf("toggle des d'off ha de posar auto: %q", mm.cfg.Verify.Mode)
	}
	raw, err := os.ReadFile(m.cfgPath)
	if err != nil || !strings.Contains(string(raw), "auto") {
		t.Fatalf("el mode s'ha de desar al config: %v", err)
	}
}

// Al mode xat el seleccionable també s'ha d'obrir: el circuit és el
// mateix que a code (ara el prompt també ho diu).
// ambTorn deixa el model amb un torn viu just després del primer pas,
// que és l'estat des del qual arriben els agentStepMsg.
func ambTorn(m Model, tasca string) Model {
	m.agentActive = true
	m.torn = m.nouTorn(tasca)
	m.torn.Seguent()
	return m
}

// ambPregunta deixa el model amb una pregunta oberta de debò: la fa el
// motor, que és qui després rep la resposta. Posar pendingQ a mà deixava
// la pregunta sense ningú a l'altra banda.
func ambPregunta(m Model, opcions ...string) Model {
	m = ambTorn(m, "una tasca")
	var opts []string
	for _, o := range opcions {
		opts = append(opts, `{"label":"`+o+`"}`)
	}
	args := `{"query":"Quin?","options":[` + strings.Join(opts, ",") + `]}`
	m.torn.RepPas("", []llm.ToolCall{crida("q1", "question", args)}, nil)
	mod, _ := m.avanca()
	return mod.(Model)
}

// Quan el model crida l'eina question, el TUI ha d'obrir el seleccionable
// (pregunta + opcions numerades) en comptes de seguir sol.
func TestPreguntaObreSeleccionable(t *testing.T) {
	m := modelDeBarra(t, 100)
	m = ambTorn(m, "una tasca")
	call := llm.ToolCall{ID: "c-q1"}
	call.Function.Name = "question"
	call.Function.Arguments = `{"query":"Quin format vols?","options":[{"label":"Markdown","description":"llegible"},{"label":"JSON","description":"estructurat"}]}`
	mod, _ := m.Update(agentStepMsg{content: "Necessito decidir el format.", calls: []llm.ToolCall{call}})
	mm := mod.(Model)
	if mm.pendingQ == nil {
		t.Fatal("cal pendingQ oberta")
	}
	if mm.pendingQ.query != "Quin format vols?" || len(mm.pendingQ.options) != 2 {
		t.Fatalf("pregunta mal parsejada: %+v", mm.pendingQ)
	}
	if vista := mm.View(); !strings.Contains(vista, "Quin format vols?") || !strings.Contains(vista, "Markdown") {
		t.Fatal("la pregunta s'ha de veure al View")
	}
	// Triar la 2 respon el tool_call i continua el torn.
	mod, _ = mm.answerQuestion(1, "")
	mm = mod.(Model)
	if mm.pendingQ != nil {
		t.Fatal("després de triar no hi ha d'haver pendingQ")
	}
	ultim := mm.histAgent()[len(mm.histAgent())-1]
	if ultim.Role != "tool" || !strings.Contains(ultim.Content, "JSON") {
		t.Fatalf("cal tool_result amb l'opció triada: %+v", ultim)
	}
}

// El model escriu la crida d'eina al text: el torn NO s'acaba (abans sí,
// i l'usuari havia de tornar-ho a demanar a mà); es guia i continua sol.
func TestCridaTextReintentaEstructurada(t *testing.T) {
	m := modelDeBarra(t, 100)
	m = ambTorn(m, "una tasca")
	mod, _ := m.Update(agentStepMsg{content: "Miro el disc.\n<tool_call><function=glob><parameter=pattern>*</parameter></function></tool_call>"})
	mm := mod.(Model)
	if !mm.agentActive {
		t.Fatal("el torn s'hauria de reprendre, no tancar")
	}
	ultim := mm.histAgent()[len(mm.histAgent())-1]
	if ultim.Role != "user" || ultim.Content != agent.GuiaEinaText {
		t.Fatalf("cal guia a l'historial: %+v", ultim)
	}
	if tot := strings.Join(mm.lines, "\n"); !strings.Contains(tot, agent.AvisEinaText) {
		t.Fatal("l'usuari ha de veure què ha passat")
	}
}

// El model tanca el torn amb passos pendents: no es pot donar per
// acabat (el cas de l'usuari: anuncia què farà i s'atura amb 0/4).
func TestTodosPendentsContinuen(t *testing.T) {
	tools.TodoSet([]tools.TodoItem{{Title: "pas u", Status: "pending"}})
	t.Cleanup(tools.TodoClear)
	m := modelDeBarra(t, 100)
	m = ambTorn(m, "una tasca")
	mod, _ := m.Update(agentStepMsg{content: "Ara ho faig."})
	mm := mod.(Model)
	if !mm.agentActive {
		t.Fatal("amb passos pendents el torn ha de continuar")
	}
	ultim := mm.histAgent()[len(mm.histAgent())-1]
	if ultim.Role != "user" || !agent.EsGuiaInterna(ultim.Content) || !strings.Contains(ultim.Content, agent.GuiaTodosPendents) {
		t.Fatalf("cal guia a l'historial: %+v", ultim)
	}
}

// Doble Enter del mateix text mentre treballa: a la cua una sola vegada.
func TestEncuarNoDuplica(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.enqueue("fes-ho")
	m.enqueue("fes-ho")
	if len(m.queued) != 1 {
		t.Fatalf("encuat duplicat: %q", m.queued)
	}
	m.enqueue("una altra cosa")
	if len(m.queued) != 2 {
		t.Fatalf("la cua ha de créixer amb text nou: %q", m.queued)
	}
}

// Amb pregunta oberta i composer buit, les fletxes mouen el ressaltat
// (amb volta) i l'Enter el confirma: no cal escriure el número.
func TestFletxesTriaOpcioPregunta(t *testing.T) {
	nova := func(t *testing.T) Model {
		t.Helper()
		return ambPregunta(modelDeBarra(t, 100), "A", "B", "C")
	}
	m := nova(t)
	mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = mod.(Model)
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = mod.(Model)
	if m.pendingQ.sel != 2 {
		t.Fatalf("dues ↓ han de deixar sel=2: %d", m.pendingQ.sel)
	}
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = mod.(Model)
	if m.pendingQ.sel != 0 {
		t.Fatalf("al final dóna la volta: %d", m.pendingQ.sel)
	}
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = mod.(Model)
	if m.pendingQ.sel != 2 {
		t.Fatalf("↑ des de 0 va a l'última: %d", m.pendingQ.sel)
	}
	if vista := m.View(); !strings.Contains(vista, "▸") {
		t.Fatal("l'opció ressaltada s'ha de marcar amb ▸")
	}
	// Enter buit confirma la ressaltada (C), no renya.
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	mm := mod.(Model)
	if mm.pendingQ != nil {
		t.Fatal("l'Enter ha de resoldre la pregunta")
	}
	ultim := mm.histAgent()[len(mm.histAgent())-1]
	if !strings.Contains(ultim.Content, "C") {
		t.Fatalf("havia de triar C: %+v", ultim)
	}
}

func TestAmpliacioCancelladaAtura(t *testing.T) {
	m := ambTorn(modelDeBarra(t, 100), "una tasca")
	m.busy = true
	m.cancelRequested = true
	mod, _ := m.Update(agentExtensioMsg{resp: "CONTINUA 5"})
	mm := mod.(Model)
	if mm.agentActive || mm.busy {
		t.Fatal("cancel·lat ha d'aturar el torn")
	}
}

// Escriure lletres no mou la conversa: el KeyMap de pager del viewport
// (u/d/k/j/b/f/espai…) està buit i l'scroll va per dreceres explícites.
func TestEscriureNoMouLaConversa(t *testing.T) {
	m := modelDeBarra(t, 100)
	for i := 0; i < 100; i++ {
		m.push("línia de farciment")
	}
	max := m.vp.YOffset
	if max <= 0 {
		t.Fatal("cal contingut amb scroll per provar")
	}
	for _, r := range []rune{'u', 'd', 'k', 'j', 'b', 'f', ' ', 'u'} {
		mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = mod.(Model)
		if m.vp.YOffset != max {
			t.Fatalf("escriure %q ha mogut el viewport a %d", r, m.vp.YOffset)
		}
	}
	if got := m.input.Value(); got != "udkjbf u" {
		t.Fatalf("el text ha d'arribar sencer al composer: %q", got)
	}
}

// La ↑ avança EXACTAMENT una entrada per pulsació, sense salts ni
// repeticions: [A,B,C] → C,B,A,A… i ↓ desfà el camí fins a l'esborrany.
func TestFletxaAvançaDUnaEnUna(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.histEntries = []string{"ordre A", "ordre B", "ordre C"}
	amunt := []string{"ordre C", "ordre B", "ordre A", "ordre A"}
	for i, vol := range amunt {
		mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = mod.(Model)
		if got := m.input.Value(); got != vol {
			t.Fatalf("↑ %d: volem %q, tenim %q", i+1, vol, got)
		}
	}
	avall := []string{"ordre B", "ordre C", ""}
	for i, vol := range avall {
		mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = mod.(Model)
		if got := m.input.Value(); got != vol {
			t.Fatalf("↓ %d: volem %q, tenim %q", i+1, vol, got)
		}
	}
}

// Drenar la cua no pot duplicar l'historial: l'Enter ja ho havia desat.
// Abans [A,B] encuats acabaven en [A,B,A] i la ↑ passava per repetits.
func TestDrenarCuaNoDuplicaHistorial(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.histEntries = []string{"tasca A", "tasca B"}
	m.queued = []string{"tasca A", "tasca B"}
	mod, _ := m.drainQueue()
	mm := mod.(Model)
	if len(mm.histEntries) != 2 || mm.histEntries[0] != "tasca A" || mm.histEntries[1] != "tasca B" {
		t.Fatalf("l'historial no s'ha de tocar en drenar: %q", mm.histEntries)
	}
	if len(mm.queued) != 1 || mm.queued[0] != "tasca B" {
		t.Fatalf("n'ha de sortir una de la cua: %q", mm.queued)
	}
}

// La ↑ ha de repescar l'entrada anterior també mentre l'agent treballa:
// el que s'escrigui llavors s'encua, i sense historial no hi ha res a encuar.
func TestFletxaAmuntFuncionaMentreTreballa(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.histEntries = []string{"primera ordre", "segona ordre"}
	m.busy = true
	m.agentActive = true
	mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	mm := mod.(Model)
	if got := mm.input.Value(); got != "segona ordre" {
		t.Fatalf("↑ en feina ha de mostrar l'última entrada, tenim %q", got)
	}
}

// /retry no duplica l'usuari al transcript (via cortesia local, sense model).
func TestRetryNoDuplicaUsuari(t *testing.T) {
	m := modelDeBarra(t, 100)
	m.lastPrompt = "hola"
	m.convo = []llm.Message{{Role: "user", Content: "hola"}}
	mod, _ := m.retryLast()
	mm := mod.(Model)
	users := 0
	for _, msg := range mm.convo {
		if msg.Role == "user" {
			users++
		}
	}
	if users != 1 {
		t.Fatalf("l'usuari ha de sortir una sola vegada, en surt %d: %+v", users, mm.convo)
	}
	if len(mm.convo) != 2 || mm.convo[1].Role != "assistant" {
		t.Fatalf("cal resposta local de cortesia: %+v", mm.convo)
	}
}
