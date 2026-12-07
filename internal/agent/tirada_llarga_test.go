package agent

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func readCall(id string) llm.ToolCall {
	c := llm.ToolCall{ID: id, Type: "function"}
	c.Function.Name, c.Function.Arguments = "read", `{"path":"`+id+`.go"}`
	return c
}

// Els reintents del motor compten fallades SEGUIDES: una tirada llarga que
// es recupera d'un tall no ha de morir al següent, hores més tard.
func TestStallAndStreamRetriesResetAfterAGoodStep(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: "code", Pol: DefaultPolicy()})
	stall := &ModelStallError{Idle: time.Second}
	for i := 0; i < 5; i++ {
		turn.Seguent()
		turn.repError(stall)
		if turn.fallit || turn.sintesiDemanada {
			t.Fatalf("round %d: a stall after a good step must retry, not end the turn", i)
		}
		turn.Seguent()
		turn.RepPas("", []llm.ToolCall{readCall(fmt.Sprintf("s%d", i))}, nil)
		p := turn.Seguent()
		turn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ok"}})

		turn.Seguent()
		turn.repError(&llm.StreamInterruptedError{})
		if turn.fallit || turn.sintesiDemanada {
			t.Fatalf("round %d: an interrupted stream must retry the step", i)
		}
		turn.Seguent()
		turn.RepPas("", []llm.ToolCall{readCall(fmt.Sprintf("t%d", i))}, nil)
		p = turn.Seguent()
		turn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ok"}})
	}
}

// Tres streams tallats seguits sí que tanquen: amb feina feta, en síntesi.
func TestStreamInterruptedThreeTimesInARowCloses(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: "code", Pol: DefaultPolicy()})
	turn.execs = 1
	for i := 0; i < 2; i++ {
		turn.Seguent()
		turn.repError(&llm.StreamInterruptedError{})
		if turn.sintesiDemanada || turn.fallit {
			t.Fatalf("interruption %d must retry", i+1)
		}
	}
	turn.Seguent()
	turn.repError(&llm.StreamInterruptedError{})
	if !turn.sintesiDemanada || turn.fallit {
		t.Fatalf("third interruption in a row must close with a summary: sintesi=%v fallit=%v", turn.sintesiDemanada, turn.fallit)
	}
}

// Una crida escrita com a text de tant en tant no gasta el topall del torn:
// només compten les seguides.
func TestTextCallRetriesAreConsecutive(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: "code", Pol: DefaultPolicy()})
	textCall := `<tool_call>{"name": "read", "arguments": {"path": "a.go"}}</tool_call>`
	if _, hiEra := SenseEinaText(textCall); !hiEra {
		t.Fatal("the sample must be seen as a text tool call")
	}
	for i := 0; i < 4; i++ {
		turn.Seguent()
		turn.RepPas(textCall, nil, nil)
		if turn.acabat {
			t.Fatalf("round %d: a lone text call must be guided, not end the turn", i)
		}
		turn.Seguent()
		turn.RepPas("", []llm.ToolCall{readCall(fmt.Sprintf("r%d", i))}, nil)
		p := turn.Seguent()
		turn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ok"}})
	}
}

// El proveïdor cau a mig torn més temps del que duren els reintents del
// client: el conductor espera i hi torna. Sense feina feta, l'error surt de
// seguida.
func TestConductorWaitsOutAProviderOutage(t *testing.T) {
	base, max, jitter, esperes := llm.RetryBase, llm.RetryMax, llm.RetryJitter, EsperesCaiguda
	llm.RetryBase, llm.RetryMax, llm.RetryJitter = time.Millisecond, time.Millisecond, 0
	EsperesCaiguda = []time.Duration{5 * time.Millisecond, 5 * time.Millisecond}
	t.Cleanup(func() { llm.RetryBase, llm.RetryMax, llm.RetryJitter, EsperesCaiguda = base, max, jitter, esperes })

	var requests, down atomic.Int32
	var buit atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if requests.Add(1) <= down.Load() {
			http.Error(w, "loading model", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if buit.Load() {
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
			return
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"back\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	cfg := testCfg(server.URL)
	r := cfg.Roles["code"]
	pp := cfg.Providers[r.Provider]
	nou := func() (*Conductor, *int) {
		esperes := 0
		torn := NouTorn(OpcionsTorn{Mode: "code", Cfg: cfg, Pol: DefaultPolicy()})
		return &Conductor{Client: llm.New(), Cfg: cfg, Torn: torn,
			Rol:      func() (config.Provider, config.Role) { return pp, r },
			OnEspera: func(time.Duration, error) { esperes++ }}, &esperes
	}
	hist := []llm.Message{{Role: "user", Content: "hi"}}

	// Sense feina feta: l'error del client, sense esperes.
	down.Store(int32(llm.RetryAttempts) + 3)
	c, esp := nou()
	if _, _, _, err := c.PasModel(context.Background(), Pas{Hist: hist}, nil, nil, nil); err == nil || *esp != 0 {
		t.Fatalf("no work done yet: want the error at once, got err=%v waits=%d", err, *esp)
	}

	// Amb feina feta: la primera tanda de reintents falla, la segona respon.
	requests.Store(0)
	c, esp = nou()
	c.Torn.execs = 1
	content, _, _, err := c.PasModel(context.Background(), Pas{Hist: hist}, nil, nil, nil)
	if err != nil || content != "back" || *esp != 1 {
		t.Fatalf("outage after work: content=%q err=%v waits=%d", content, err, *esp)
	}

	// Una resposta buida no és una caiguda: esperar-hi no arregla res.
	buidaEspera, buidaMax := llm.EmptyRetryWait, llm.MaxEmptyRetries
	llm.EmptyRetryWait, llm.MaxEmptyRetries = time.Millisecond, 1
	t.Cleanup(func() { llm.EmptyRetryWait, llm.MaxEmptyRetries = buidaEspera, buidaMax })
	buit.Store(true)
	c, esp = nou()
	c.Torn.execs = 1
	if content, _, _, _ := c.PasModel(context.Background(), Pas{Hist: hist}, nil, nil, nil); content != "" || *esp != 0 {
		t.Fatalf("an empty answer must not be waited out: content=%q waits=%d", content, *esp)
	}
}

// Una ronda de l'objectiu que peta es repeteix un cop; dues seguides paren.
func TestGoalLoopRetriesAFailedRoundOnce(t *testing.T) {
	wait := GoalRetryWait
	GoalRetryWait = time.Millisecond
	t.Cleanup(func() { GoalRetryWait = wait })

	n := 0
	o := GoalLoopOpts{Goal: testGoal(), Run: RunOpts{Dir: t.TempDir()},
		runRound: func(context.Context, RunOpts) (RunResult, error) {
			n++
			if n == 1 {
				return RunResult{}, errors.New("provider down")
			}
			return RunResult{Answer: "done", Steps: 1}, nil
		},
		verifier: func(context.Context, string) (RunResult, error) {
			return RunResult{Answer: metReply}, nil
		},
	}
	r := RunGoalLoop(context.Background(), nil, nil, o)
	if !r.Met || n != 2 {
		t.Fatalf("a single failed round must be retried: met=%v rounds=%d stop=%s", r.Met, n, r.Stop)
	}

	n = 0
	o.runRound = func(context.Context, RunOpts) (RunResult, error) { n++; return RunResult{}, errors.New("boom") }
	if r := RunGoalLoop(context.Background(), nil, nil, o); r.Stop != GoalStopError || n != 2 || !strings.Contains(r.Summary, "boom") {
		t.Fatalf("two failed rounds in a row must stop: stop=%s rounds=%d", r.Stop, n)
	}
}

// Un pànic dins una eina és un error d'eina, no la mort del procés.
func TestExecCtxTurnsAToolPanicIntoAnError(t *testing.T) {
	const name = "zz_panic_test"
	RegisterExtra(llm.ToolSpec{Name: name}, func(string) (string, error) { panic("boom") })
	t.Cleanup(func() { UnregisterExtra(func(n string) bool { return n == name }) })
	_, _, err := ExecCtx(context.Background(), "s", t.TempDir(), name, `{}`)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("want the panic as a tool error, got %v", err)
	}
}

// Una crida tallada per max_tokens no és la resposta final: el model rep la
// guia de fer-ho per parts i el torn continua.
func TestTruncatedCallGuidesInsteadOfEnding(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: "code", Pol: DefaultPolicy()})
	turn.Seguent()
	turn.RepPas("half a file", nil, &llm.CallTruncatedError{Tool: "write", MaxTokens: 4096})
	if turn.acabat || turn.sintesiDemanada {
		t.Fatal("a truncated call must not end the turn")
	}
	last := turn.Hist[len(turn.Hist)-1]
	if last.Role != "user" || !strings.Contains(last.Content, "append: true") {
		t.Fatalf("want the split-it guide, got %q", last.Content)
	}
	if p := turn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("want another model step, got %v", p.Ordre)
	}
}

// La consigna literal sobreviu a més d'una compactació i no es confon amb
// els missatges d'usuari que escriu el motor.
func TestTascaDeSurvivesGuidesAndASecondCompaction(t *testing.T) {
	const task = "Port the parser to the new API and keep the public names."
	guides := []string{
		RenderCheckpoint(nil, "APROVAT"), DoomGuide, GuiaFracasRepetit, GuiaVerificacioFallida,
		AvisPassosRestants(2), GuiaInterjeccio("also update the docs"), GuiaCridaTallada("write"),
	}
	head := []llm.Message{{Role: "user", Content: task}}
	for _, g := range guides {
		head = append(head, llm.Message{Role: "assistant", Content: "working"}, llm.Message{Role: "user", Content: g})
	}
	if got := tascaDe(head); got != task {
		t.Fatalf("a guide was taken for the task: %q", got)
	}
	// Segona compactació: la consigna ja només és dins del resum anterior.
	resum := MarcaResum + "\n[Handoff note]\nGOAL: port the parser" + capTascaResum + task + "\n" + MarcaResumFinal
	head = []llm.Message{{Role: "user", Content: resum}, {Role: "assistant", Content: "more work"}, {Role: "user", Content: guides[0]}}
	if got := tascaDe(head); got != task {
		t.Fatalf("the task was lost at the second compaction: %q", got)
	}
	// I després d'un retall de recanvi.
	head = []llm.Message{{Role: "user", Content: capTascaRetall + task}, {Role: "assistant", Content: "x"}}
	if got := tascaDe(head); got != task {
		t.Fatalf("the task was lost after a trim: %q", got)
	}
}
