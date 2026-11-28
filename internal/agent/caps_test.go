package agent

import (
	"context"

	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// --- mode debug ---

func TestDebugGateDemanaNetejarAbansDeTancar(t *testing.T) {
	dir := t.TempDir()
	// Una marca que ja hi era abans del torn no compta.
	os.WriteFile(filepath.Join(dir, "vell.go"), []byte("// GREGAL-DEBUG de sempre\n"), 0o644)
	cfg := &config.Config{Mode: ModeDebug, Agent: config.AgentCfg{MaxSteps: 10}}
	tn := NouTorn(OpcionsTorn{Cfg: cfg, Pol: &Policy{ProjectDir: dir}, Mode: ModeDebug, MaxSteps: 10,
		Tasca: "arregla el bug", Workspace: dir, Hist: []llm.Message{{Role: "user", Content: "arregla el bug"}}})
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("primer pas: %v", p.Ordre)
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("fmt.Println(\"GREGAL-DEBUG x\")\n"), 0o644)
	evs := tn.RepPas("Arreglat.", nil, nil)
	if tn.Acabat() {
		t.Fatal("no pot tancar amb instrumentació nova")
	}
	if last := tn.Hist[len(tn.Hist)-1]; last.Role != "user" || !strings.Contains(last.Content, "main.go") || strings.Contains(last.Content, "vell.go") {
		t.Fatalf("la guia ha d'apuntar a main.go: %+v", last)
	}
	if !strings.Contains(claus(evs), "asking the agent to clean up") {
		t.Fatalf("avís esperat: %s", claus(evs))
	}
	// El model neteja i torna a tancar: ara sí.
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("fmt.Println(\"ok\")\n"), 0o644)
	tn.Seguent()
	tn.RepPas("Arreglat i net.", nil, nil)
	if !tn.Acabat() || tn.Resposta() != "Arreglat i net." {
		t.Fatalf("havia de tancar: acabat=%v resposta=%q", tn.Acabat(), tn.Resposta())
	}
}

func TestDebugGateTopall(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{Mode: ModeDebug, Agent: config.AgentCfg{MaxSteps: 10}}
	tn := NouTorn(OpcionsTorn{Cfg: cfg, Pol: &Policy{ProjectDir: dir}, Mode: ModeDebug, MaxSteps: 10,
		Tasca: "x", Workspace: dir, Hist: []llm.Message{{Role: "user", Content: "x"}}})
	tn.Seguent()
	os.WriteFile(filepath.Join(dir, "a.py"), []byte("print('GREGAL-DEBUG')\n"), 0o644)
	for i := 0; i < 2; i++ {
		tn.RepPas("fet", nil, nil)
		if tn.Acabat() {
			t.Fatalf("intent %d: encara havia de demanar neteja", i)
		}
		tn.Seguent()
	}
	evs := tn.RepPas("espero que reprodueixis", nil, nil)
	if !tn.Acabat() || !strings.Contains(claus(evs), "instrumentation left in a.py") {
		t.Fatalf("després de dos avisos tanca amb avís: acabat=%v %s", tn.Acabat(), claus(evs))
	}
}

// --- apostes ---

func tornApostes(t *testing.T, bets string, aposta ApostaFunc) *Torn {
	t.Helper()
	cfg := &config.Config{Mode: ModeCode, Agent: config.AgentCfg{MaxSteps: 10, Bets: bets}}
	pol := &Policy{ProjectDir: t.TempDir(), BashAllow: []string{"go test"}}
	return NouTorn(OpcionsTorn{Cfg: cfg, Pol: pol, Mode: ModeCode, MaxSteps: 10, Tasca: "x", Sessio: "s1",
		Workspace: pol.ProjectDir, Hist: []llm.Message{{Role: "user", Content: "x"}}, Aposta: aposta,
		AutoAprova: func() bool { return true }})
}

func executaAposta(t *testing.T, tn *Torn, args, sortida string) []Event {
	t.Helper()
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("b1", "bash", args)}, nil)
	p := tn.Seguent()
	if p.Ordre != OrdreExecuta {
		t.Fatalf("esperava executar: %v", p.Ordre)
	}
	return tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: sortida}})
}

func apostaDe(evs []Event) *Aposta {
	for _, e := range evs {
		if e.Aposta != nil {
			return e.Aposta
		}
	}
	return nil
}

func TestApostaDelModelEsResolIEsRegistra(t *testing.T) {
	BetsPathOverride = filepath.Join(t.TempDir(), "bets.jsonl")
	t.Cleanup(func() { BetsPathOverride = "" })

	evs := executaAposta(t, tornApostes(t, "", nil), `{"command":"go test ./...","bet":80}`, "ok  \tgregal/x\t0.1s")
	a := apostaDe(evs)
	if a == nil || a.P != 0.8 || !a.Passed || a.Source != "model" || a.Session != "s1" {
		t.Fatalf("aposta verda inesperada: %+v", a)
	}
	evs = executaAposta(t, tornApostes(t, "on", nil), `{"command":"go test ./...","bet":"90%"}`, "--- FAIL: TestX\nFAIL\tgregal/x")
	if a := apostaDe(evs); a == nil || a.Passed || a.P != 0.9 {
		t.Fatalf("aposta vermella inesperada: %+v", a)
	}
	list := LlegeixApostes("s1", "")
	if len(list) != 2 {
		t.Fatalf("el registre ha de tenir dues apostes: %+v", list)
	}
	if c := Calibra(list); c.Count != 2 || *c.Brier != 0.425 {
		t.Fatalf("calibració: %+v", c)
	}
	// Una ordre que no és una comprovació no aposta, encara que porti bet.
	if a := apostaDe(executaAposta(t, tornApostes(t, "", nil), `{"command":"ls","bet":50}`, "a b")); a != nil {
		t.Fatalf("ls no és una comprovació: %+v", a)
	}
}

// --- crític del pla ---

func TestCriticaPlaAmbModelFals(t *testing.T) {
	var cos string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		cos = string(raw)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"MISSING: run the tests\nRISKY: rewrites config.go"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	cfg := testCfg(srv.URL)
	if c, _ := CriticaPla(context.Background(), llm.New(), cfg, "t", "p", ""); c.Skipped == "" {
		t.Fatal("sense rol reviewer el crític s'ha de saltar")
	}
	if CriticaPlaHook(llm.New(), cfg, "") != nil {
		t.Fatal("sense rol reviewer no hi ha ganxo")
	}
	cfg.Roles["reviewer"] = config.Role{Provider: "t", Model: "rev", MaxTokens: 200}
	c, err := CriticaPla(context.Background(), llm.New(), cfg, "afegeix X", "1. edita config.go", "")
	if err != nil || len(c.Issues) != 2 || c.Model != "t/rev" {
		t.Fatalf("crítica: %+v %v", c, err)
	}
	if !strings.Contains(cos, `"rev"`) || !strings.Contains(cos, "afegeix X") {
		t.Fatalf("ha de cridar el rol reviewer amb la tasca: %s", cos)
	}
	cfg.Plan.Critic = "off"
	if CriticaPlaHook(llm.New(), cfg, "") != nil {
		t.Fatal("plan.critic: off apaga el ganxo")
	}
}

// --- utilitats ---

// gitRepoProva crea un repo git temporal amb un commit.
func gitRepoProva(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("hola\n"), 0o644)
	run("add", "-A")
	run("commit", "-q", "-m", "init")
	return dir
}
