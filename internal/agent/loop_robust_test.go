package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

// robustLoop munta un Loop els passos del qual els decideix script: n és el
// número de crida a Step (des d'1) i h l'historial rebut. Una sortida amb err
// nil i sense crides és la resposta final.
func robustLoop(max int, script func(n int, h []llm.Message) (string, []llm.ToolCall, error)) (*Loop, *int, *[][]llm.Message) {
	n := 0
	var seen [][]llm.Message
	l := &Loop{
		MaxSteps: max,
		Lang:     "en",
		Step: func(_ context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			n++
			seen = append(seen, append([]llm.Message(nil), h...))
			return script(n, h)
		},
		RunTool:  func(context.Context, string, string) (string, []string, error) { return "ok", nil, nil },
		Decide:   allowAll,
		Finalize: func(context.Context, []llm.Message) (string, error) { return "resum", nil },
	}
	return l, &n, &seen
}

func uniqueRead(n int) []llm.ToolCall {
	return []llm.ToolCall{mkCall(fmt.Sprintf("c%d", n), "read", fmt.Sprintf(`{"path":"f%d.go"}`, n))}
}

func TestLoopStalledCallsStopEvenWithAutomaticRounds(t *testing.T) {
	for _, tt := range []struct {
		name, args, decision string
		prompts, executions  int
	}{
		{"same call", `{"path":"same.go"}`, "allow", 2, 2},
		{"bad JSON", `{"path":`, "allow", 0, 0},
		{"different denials", "", "deny", 4, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			l, n, _ := robustLoop(2, func(step int, _ []llm.Message) (string, []llm.ToolCall, error) {
				calls := uniqueRead(step)
				if tt.args != "" {
					calls[0].Function.Arguments = tt.args
				}
				return "", calls, nil
			})
			l.SenseTancarPassos = true
			asked, ran := 0, 0
			l.Decide = func(string, string) (string, string) {
				asked++
				return tt.decision, ""
			}
			l.RunTool = func(context.Context, string, string) (string, []string, error) {
				ran++
				return "read", nil, nil
			}
			if _, _, err := l.Run(t.Context(), "task"); err != nil || !l.Esgotat {
				t.Fatalf("premature stop: %v", err)
			}
			out, hist, err := l.Segueix(t.Context())
			if err != nil || out != "resum" || *n != 4 || !l.Parcial || l.Esgotat || l.Motiu != MotiuEncallat {
				t.Fatalf("steps %d, out %q, reason %q, err %v", *n, out, l.Motiu, err)
			}
			results := 0
			for _, m := range hist {
				if m.Role == "tool" {
					results++
				}
			}
			if got, want := [3]int{results, asked, ran}, [3]int{*n, tt.prompts, tt.executions}; got != want {
				t.Fatalf("results=%d asked=%d ran=%d", results, asked, ran)
			}
		})
	}
}

func TestLoopSteeringAndProgressClearStalls(t *testing.T) {
	l, n, _ := robustLoop(16, func(step int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if step == 11 {
			return "done", nil, nil
		}
		calls := uniqueRead(step)
		if step <= 4 {
			calls[0].Function.Arguments = `{"path":"same.go"}`
		}
		return "", calls, nil
	})
	guided := false
	l.BeforeStep = func(h []llm.Message) []llm.Message {
		if *n == 3 && !guided {
			guided = true
			return append(h, llm.Message{Role: "user", Content: "I just edited same.go. Read it again."})
		}
		return h
	}
	l.Decide = func(_, args string) (string, string) {
		if strings.Contains(args, "same.go") || strings.Contains(args, "f8.go") {
			return "allow", ""
		}
		return "deny", "blocked"
	}
	out, h, err := l.Run(t.Context(), "task")
	if err != nil || !guided || out != "done" || l.Parcial {
		t.Fatalf("out=%q reason=%q err=%v", out, l.Motiu, err)
	}
	for _, msg := range h {
		if msg.ToolCallID == "c4" && msg.Content != "ok" {
			t.Fatalf("correction ignored: %s", msg.Content)
		}
	}
}

func TestLoopPollsRunningWorkButStopsReadingCompletedJobs(t *testing.T) {
	for _, running := range []bool{false, true} {
		l, n, _ := robustLoop(20, func(step int, _ []llm.Message) (string, []llm.ToolCall, error) {
			if step > 8 {
				return "done", nil, nil
			}
			calls := []llm.ToolCall{mkCall(fmt.Sprint("a", step), "bash_output", `{"id":"job-a"}`)}
			if running {
				calls = append(calls, mkCall(fmt.Sprint("b", step), "bash_output", `{"id":"job-b"}`))
			}
			return "", calls, nil
		})
		l.RunTool = func(context.Context, string, string) (string, []string, error) {
			if running {
				return fmt.Sprintf("[job] EN MARXA · building · %d línies", *n), nil, nil
			}
			return "[job] EXIT · done", nil, nil
		}
		out, _, err := l.Run(t.Context(), "task")
		if err != nil || (running && (out != "done" || l.Parcial)) || (!running && (*n != 6 || l.Motiu != MotiuEncallat)) {
			t.Fatalf("running=%v steps=%d out=%q reason=%q err=%v", running, *n, out, l.Motiu, err)
		}
	}
}

func TestLoopBatchDefersExcessWithoutPrompting(t *testing.T) {
	var calls []llm.ToolCall
	for i := 0; i < MaxCridesPerPas+3; i++ {
		calls = append(calls, mkCall(fmt.Sprint(i), "write", fmt.Sprintf(`{"path":"f%d"}`, i)))
	}
	asked, ran := 0, 0
	l := Loop{Decide: func(string, string) (string, string) {
		asked++
		if asked == 1 {
			return "deny", "blocked"
		}
		return "allow", ""
	}, RunTool: func(context.Context, string, string) (string, []string, error) {
		ran++
		return "saved", nil, nil
	}}
	h, err := l.lot(t.Context(), nil, calls, &DoomTracker{})
	if err != nil || asked != MaxCridesPerPas+1 || ran != MaxCridesPerPas || len(h) != len(calls) {
		t.Fatalf("asked=%d ran=%d results=%d err=%v", asked, ran, len(h), err)
	}
	for i, m := range h {
		if m.ToolCallID != calls[i].ID || (i > MaxCridesPerPas) != strings.HasPrefix(m.Content, "DEFERRED:") {
			t.Fatalf("unexpected result for %d: %+v", i, m)
		}
	}
}

func shortWaits(t *testing.T) {
	t.Helper()
	old := EsperesCaiguda
	EsperesCaiguda = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { EsperesCaiguda = old })
}

// Un stream tallat a mig torn es torna a demanar; tres de seguits tanquen.
func TestLoopRetriesAnInterruptedStream(t *testing.T) {
	l, n, _ := robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		switch {
		case k == 3:
			return "", nil, &llm.StreamInterruptedError{}
		case k < 5:
			return "", uniqueRead(k), nil
		}
		return "done", nil, nil
	})
	out, _, err := l.Run(context.Background(), "task")
	if err != nil || out != "done" || l.Parcial {
		t.Fatalf("out=%q err=%v parcial=%v", out, err, l.Parcial)
	}
	if *n != 5 {
		t.Fatalf("steps=%d, want 5 (one retried)", *n)
	}

	l, _, _ = robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if k >= 3 {
			return "", nil, &llm.StreamInterruptedError{}
		}
		return "", uniqueRead(k), nil
	})
	out, _, err = l.Run(context.Background(), "task")
	if err != nil || !l.Parcial || out != "resum" {
		t.Fatalf("three in a row must close as today: out=%q err=%v parcial=%v", out, err, l.Parcial)
	}
}

// Una crida tallada per max_tokens: el model rep el text parcial i la guia.
func TestLoopGuidesAfterATruncatedCall(t *testing.T) {
	l, _, seen := robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		switch k {
		case 1:
			return "", uniqueRead(k), nil
		case 2:
			return "half a file", nil, &llm.CallTruncatedError{Tool: "write", MaxTokens: 4096}
		}
		return "done", nil, nil
	})
	out, _, err := l.Run(context.Background(), "task")
	if err != nil || out != "done" || l.Parcial {
		t.Fatalf("out=%q err=%v parcial=%v", out, err, l.Parcial)
	}
	h := (*seen)[2]
	last, prev := h[len(h)-1], h[len(h)-2]
	if last.Role != "user" || last.Content != GuiaCridaTallada("write") {
		t.Fatalf("the next step must end with the split-it guide, got %+v", last)
	}
	if prev.Role != "assistant" || prev.Content != "half a file" {
		t.Fatalf("the partial text must precede the guide, got %+v", prev)
	}
}

// Una caiguda del proveïdor amb feina feta s'espera; al primer pas, no.
func TestLoopWaitsOutAnOutageOnlyAfterWork(t *testing.T) {
	shortWaits(t)
	outage := errors.New("provider p: HTTP 503: loading model")
	l, n, _ := robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		switch k {
		case 1:
			return "", uniqueRead(k), nil
		case 2, 3:
			return "", nil, outage
		}
		return "done", nil, nil
	})
	out, _, err := l.Run(context.Background(), "task")
	if err != nil || out != "done" || l.Parcial || *n != 4 {
		t.Fatalf("out=%q err=%v parcial=%v steps=%d", out, err, l.Parcial, *n)
	}

	// Més caigudes seguides que esperes: tanca com avui.
	l, _, _ = robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if k == 1 {
			return "", uniqueRead(k), nil
		}
		return "", nil, outage
	})
	if out, _, err = l.Run(context.Background(), "task"); err != nil || !l.Parcial || out != "resum" {
		t.Fatalf("out=%q err=%v parcial=%v", out, err, l.Parcial)
	}

	// Sense feina feta: l'error, de seguida.
	l, n, _ = robustLoop(10, func(int, []llm.Message) (string, []llm.ToolCall, error) { return "", nil, outage })
	if _, _, err = l.Run(context.Background(), "task"); err == nil || *n != 1 {
		t.Fatalf("first step must return the error at once: err=%v steps=%d", err, *n)
	}
}

// El límit de 15 minuts d'un pas (plan.go) no és una caiguda: no s'espera.
func TestLoopDoesNotWaitOutAStepDeadline(t *testing.T) {
	old := EsperesCaiguda
	EsperesCaiguda = []time.Duration{time.Hour}
	t.Cleanup(func() { EsperesCaiguda = old })
	l, _, _ := robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if k == 1 {
			return "", uniqueRead(k), nil
		}
		return "", nil, fmt.Errorf("provider p: Post: %w", context.DeadlineExceeded)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		out, _, err := l.Run(context.Background(), "task")
		if err != nil || !l.Parcial || out != "resum" {
			t.Errorf("out=%q err=%v parcial=%v", out, err, l.Parcial)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a step deadline was waited out")
	}
}

// Cancel·lar mentre s'espera torna l'error de seguida.
func TestLoopOutageWaitHonoursCancel(t *testing.T) {
	old := EsperesCaiguda
	EsperesCaiguda = []time.Duration{time.Hour}
	t.Cleanup(func() { EsperesCaiguda = old })
	ctx, cancel := context.WithCancel(context.Background())
	l, _, _ := robustLoop(10, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if k == 1 {
			return "", uniqueRead(k), nil
		}
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		return "", nil, errors.New("provider p: HTTP 503")
	})
	done := make(chan error, 1)
	go func() { _, _, err := l.Run(ctx, "task"); done <- err }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "503") {
			t.Fatalf("want the step error back, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not interrupt the wait")
	}
}

// Auto-continuació: Segueix no afegeix cap missatge, el pressupost és nou i
// el detector de repeticions veu la crida repetida a través del límit.
func TestLoopSegueixResumesSilentlyKeepingTheDoomTracker(t *testing.T) {
	l, n, seen := robustLoop(2, func(k int, _ []llm.Message) (string, []llm.ToolCall, error) {
		if k <= 3 {
			return "", []llm.ToolCall{mkCall(fmt.Sprintf("r%d", k), "read", `{"path":"same.go"}`)}, nil
		}
		return "done", nil, nil
	})
	l.SenseTancarPassos = true
	if out, _, err := l.Run(context.Background(), "task"); err != nil || out != "" || !l.Esgotat {
		t.Fatalf("round 1: out=%q err=%v esgotat=%v", out, err, l.Esgotat)
	}
	before := len(l.Hist)
	out, hist, err := l.Segueix(context.Background())
	if err != nil || out != "done" || l.Esgotat {
		t.Fatalf("round 2: out=%q err=%v esgotat=%v", out, err, l.Esgotat)
	}
	if *n != 4 {
		t.Fatalf("steps=%d, want 2 + 2 (fresh budget)", *n)
	}
	if first := (*seen)[2]; len(first) != before {
		t.Fatalf("Segueix must not append anything: %d messages, want %d", len(first), before)
	}
	if userPrompted(hist) {
		t.Fatal("no continue prompt expected in the history")
	}
	guided := false
	for _, m := range hist {
		guided = guided || (m.Role == "tool" && m.Content == DoomGuide)
	}
	if !guided {
		t.Fatal("a call repeated across the round boundary must get the DoomGuide")
	}
}

func userPrompted(h []llm.Message) bool {
	for _, m := range h {
		if m.Role == "user" && (m.Content == PromptContinuaExploracio || m.Content == PromptSegueixFeina) {
			return true
		}
	}
	return false
}

// Si l'historial no acaba en resultats d'eina, consigna neutra (mai la
// d'exploració).
func TestLoopSegueixFallsBackToANeutralPrompt(t *testing.T) {
	l, _, seen := robustLoop(3, func(int, []llm.Message) (string, []llm.ToolCall, error) { return "done", nil, nil })
	l.Hist = []llm.Message{{Role: "user", Content: "task"}, {Role: "assistant", Content: "partial"}}
	if _, _, err := l.Segueix(context.Background()); err != nil {
		t.Fatal(err)
	}
	h := (*seen)[0]
	if got := h[len(h)-1]; got.Role != "user" || got.Content != PromptSegueixFeina {
		t.Fatalf("want the neutral prompt, got %+v", got)
	}
}
