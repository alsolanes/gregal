package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

const decisioProva = "REQUIREMENTS: 1. editor 2. terminal\nOPTIONS: A web, B native\nDECISION: A, mature components\nRISK FIRST: the terminal"

func TestParseDecisio(t *testing.T) {
	for _, buit := range []string{"", "NONE", " none. ", "**NONE**", "I would use Rust.", "<think>DECISION: x</think>NONE"} {
		if got := ParseDecisio(buit); got != "" {
			t.Errorf("%q no és cap decisió: %q", buit, got)
		}
	}
	if got := ParseDecisio("<think>mmm</think>\n" + decisioProva + "\n"); got != decisioProva {
		t.Errorf("ha de quedar la decisió sense el raonament: %q", got)
	}
}

func TestProjecteNou(t *testing.T) {
	if projecteNou("") {
		t.Fatal("sense carpeta no hi ha projecte nou")
	}
	dir := t.TempDir()
	escriu := func(rel string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !projecteNou(dir) {
		t.Fatal("una carpeta buida és un projecte nou")
	}
	// El que no és codi del projecte no compta.
	for i := 0; i < 10; i++ {
		escriu(fmt.Sprintf(".git/objects/o%d", i))
		escriu(fmt.Sprintf("node_modules/m/f%d.js", i))
		escriu(fmt.Sprintf("target/debug/f%d", i))
	}
	escriu(".gitignore")
	escriu("task.md")
	if !projecteNou(dir) {
		t.Fatal("les carpetes ocultes, de dependències i de sortida no compten")
	}
	for i := 0; i < decisioMaxFitxers; i++ {
		escriu(fmt.Sprintf("src/f%d.rs", i))
	}
	if projecteNou(dir) {
		t.Fatal("amb més fitxers que el límit el projecte ja existeix")
	}
}

func TestDecisioRole(t *testing.T) {
	if _, _, ok := DecisioRole(nil); ok {
		t.Fatal("sense config no hi ha rol")
	}
	cfg := testCfg("http://x")
	if _, _, ok := DecisioRole(cfg); ok {
		t.Fatal("sense think ni reviewer no hi ha rol")
	}
	cfg.Roles["reviewer"] = config.Role{Provider: "t", Model: "rev"}
	if _, r, ok := DecisioRole(cfg); !ok || r.Model != "rev" {
		t.Fatalf("sense think decideix el reviewer: %+v %v", r, ok)
	}
	cfg.Roles["think"] = config.Role{Provider: "t", Model: "pensa"}
	if _, r, ok := DecisioRole(cfg); !ok || r.Model != "pensa" {
		t.Fatalf("amb think decideix think: %+v %v", r, ok)
	}
	cfg.Roles["think"] = config.Role{Provider: "no-existeix", Model: "pensa"}
	if _, r, ok := DecisioRole(cfg); !ok || r.Model != "rev" {
		t.Fatalf("un think sense proveïdor cau al reviewer: %+v %v", r, ok)
	}
}

// modelDecisio és un model fals: respon *resposta i desa l'última petició.
type modelDecisio struct {
	cos      string
	crides   int
	resposta string
}

func (m *modelDecisio) servidor(t *testing.T) *config.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		m.cos = string(raw)
		m.crides++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, "{\"choices\":[{\"message\":{\"role\":\"assistant\",\"content\":%q},\"finish_reason\":\"stop\"}]}", m.resposta)
	}))
	t.Cleanup(srv.Close)
	cfg := testCfg(srv.URL)
	cfg.Roles["reviewer"] = config.Role{Provider: "t", Model: "rev", MaxTokens: 200}
	cfg.Roles["think"] = config.Role{Provider: "t", Model: "pensa", MaxTokens: 200}
	return cfg
}

func TestDecisioHookAmbModelFals(t *testing.T) {
	if DecisioHook(llm.New(), testCfg("http://x"), t.TempDir()) != nil {
		t.Fatal("sense rol per decidir no hi ha ganxo")
	}
	m := &modelDecisio{resposta: decisioProva}
	ganxo := DecisioHook(llm.New(), m.servidor(t), t.TempDir())
	if ganxo == nil {
		t.Fatal("amb rol think hi ha d'haver ganxo")
	}
	d, err := ganxo(context.Background(), "fes un IDE")
	if err != nil || d.Text != decisioProva || d.Model != "t/pensa" {
		t.Fatalf("decisió: %+v %v", d, err)
	}
	if !strings.Contains(m.cos, "\"pensa\"") || !strings.Contains(m.cos, "fes un IDE") || !strings.Contains(m.cos, "RISK FIRST") {
		t.Fatalf("ha de cridar el rol think amb la tasca i la consigna: %s", m.cos)
	}
	// El model diu que no hi ha res a decidir.
	m.resposta = "NONE"
	if d, err := ganxo(context.Background(), "arregla el typo"); err != nil || d.Text != "" {
		t.Fatalf("NONE no és cap decisió: %+v %v", d, err)
	}
}

// Sense tasca, en un projecte que ja existeix o amb plan.decision: off no
// es crida cap model.
func TestDecisioHookNoCrida(t *testing.T) {
	m := &modelDecisio{resposta: decisioProva}
	cfg := m.servidor(t)
	dir := t.TempDir()
	ganxo := DecisioHook(llm.New(), cfg, dir)
	if d, _ := ganxo(context.Background(), "  "); d.Text != "" {
		t.Fatalf("sense tasca: %+v", d)
	}
	for i := 0; i <= decisioMaxFitxers; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d.go", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if d, _ := ganxo(context.Background(), "fes un IDE"); d.Text != "" {
		t.Fatalf("en un projecte que ja existeix no es decideix res: %+v", d)
	}
	if m.crides != 0 {
		t.Fatalf("no s'havia de cridar el model: %d crides", m.crides)
	}
	cfg.Plan.Decision = "off"
	if DecisioHook(llm.New(), cfg, t.TempDir()) != nil {
		t.Fatal("plan.decision: off apaga el ganxo")
	}
}

// tornDecisio munta un torn amb el ganxo de decisió i compta les crides.
func tornDecisio(t *testing.T, mode string, hist []llm.Message, d Decisio, err error) (*Torn, *int) {
	t.Helper()
	n := new(int)
	cfg := &config.Config{Mode: mode, Agent: config.AgentCfg{MaxSteps: 10}}
	pol := &Policy{ProjectDir: t.TempDir()}
	return NouTorn(OpcionsTorn{Cfg: cfg, Pol: pol, Mode: mode, MaxSteps: 10, Tasca: "fes un IDE", Sessio: "s1",
		Workspace: pol.ProjectDir, Hist: hist, AutoAprova: func() bool { return true },
		Decisio: func(_ context.Context, task string) (Decisio, error) {
			*n++
			if task != "fes un IDE" {
				t.Errorf("tasca que rep qui decideix: %q", task)
			}
			return d, err
		}}), n
}

func textEvents(evs []Event) string {
	var b strings.Builder
	for _, e := range evs {
		b.WriteString(e.Text + "\n")
	}
	return b.String()
}

func TestDecisioIniciAutonom(t *testing.T) {
	d := Decisio{Text: decisioProva, Model: "t/pensa"}
	tn, n := tornDecisio(t, ModeAutonomous, []llm.Message{{Role: "user", Content: "fes un IDE"}}, d, nil)
	p := tn.Seguent()
	if *n != 1 {
		t.Fatalf("s'ha de decidir una vegada abans del primer pas: %d", *n)
	}
	if got := tn.Hist[0].Content; !strings.HasPrefix(got, "fes un IDE") || !strings.Contains(got, decisioProva) || !strings.Contains(got, "RISK FIRST check") {
		t.Fatalf("la decisió ha d'anar a la tasca: %q", got)
	}
	if ev := textEvents(p.Events); !strings.Contains(ev, "design decision (t/pensa)") || !strings.Contains(ev, "DECISION: A") {
		t.Fatalf("la decisió s'ha de veure amb el primer pas: %q", ev)
	}
	if p.Ordre == OrdrePasModel {
		tn.RepPas("fet", nil, nil)
	}
	p = tn.Seguent()
	if *n != 1 || strings.Contains(textEvents(p.Events), "design decision") {
		t.Fatalf("només es decideix i es pinta una vegada: %d %q", *n, textEvents(p.Events))
	}
}

func TestDecisioIniciNoSempre(t *testing.T) {
	d := Decisio{Text: decisioProva, Model: "t/pensa"}
	// Fora del mode autònom la persona hi és per decidir.
	tn, n := tornDecisio(t, ModeCode, []llm.Message{{Role: "user", Content: "fes un IDE"}}, d, nil)
	tn.Seguent()
	if *n != 0 {
		t.Fatal("fora del mode autònom no hi ha pas de decisió")
	}
	// En una conversa que ja ha començat, l'stack ja està triat.
	tn, n = tornDecisio(t, ModeAutonomous, []llm.Message{{Role: "user", Content: "fes un IDE"},
		{Role: "assistant", Content: "fet"}, {Role: "user", Content: "fes un IDE"}}, d, nil)
	tn.Seguent()
	if *n != 0 {
		t.Fatal("en reprendre una conversa no es torna a decidir")
	}
	// Res a decidir: la tasca queda com era.
	tn, _ = tornDecisio(t, ModeAutonomous, []llm.Message{{Role: "user", Content: "fes un IDE"}}, Decisio{Model: "t/pensa"}, nil)
	if p := tn.Seguent(); tn.Hist[0].Content != "fes un IDE" || strings.Contains(textEvents(p.Events), "design decision") {
		t.Fatalf("sense decisió no s'afegeix res: %q", tn.Hist[0].Content)
	}
	// Un error no atura el torn.
	tn, _ = tornDecisio(t, ModeAutonomous, []llm.Message{{Role: "user", Content: "fes un IDE"}}, Decisio{}, errors.New("timeout"))
	p := tn.Seguent()
	if tn.Hist[0].Content != "fes un IDE" || !strings.Contains(textEvents(p.Events), "design decision: timeout") || p.Ordre == OrdreError {
		t.Fatalf("un error es diu i es continua: %v %q", p.Ordre, textEvents(p.Events))
	}
}
