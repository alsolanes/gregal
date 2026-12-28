package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func alternatingQuery(n int) llm.ToolCall {
	args := `{"command":"grep sample records"}`
	if n%2 == 0 {
		args = `{"command":"grep missing records"}`
	}
	return mkCall(fmt.Sprintf("q%d", n), "bash", args)
}

// Two different commands, each with a fresh call ID. The first repeats
// the same output, the other always fails. Neither repeats consecutively.
func TestLoopAlternatingQueriesAcrossRounds(t *testing.T) {
	l, steps, _ := robustLoop(4, func(n int, _ []llm.Message) (string, []llm.ToolCall, error) {
		return "", []llm.ToolCall{alternatingQuery(n)}, nil
	})
	l.SenseTancarPassos = true
	l.RunTool = func(_ context.Context, _, args string) (string, []string, error) {
		if strings.Contains(args, "missing") {
			return "", nil, errors.New("no match")
		}
		return "sample line", nil, nil
	}
	var checkpoint []llm.Message
	l.Checkpoint = func(h []llm.Message) error { checkpoint = h; return nil }
	out, _, err := l.Run(context.Background(), "find the record")
	for l.Esgotat && *steps < 60 && err == nil {
		out, _, err = l.Segueix(context.Background())
	}
	if err != nil || !l.Parcial || l.Motiu != MotiuEncallat || l.Esgotat || out != "resum" || *steps != 10 {
		t.Fatalf("alternating results: %d steps, partial=%t, reason=%q, out=%q, err=%v", *steps, l.Parcial, l.Motiu, out, err)
	}
	assertCycleCheckpoint(t, checkpoint, *steps)
}

func assertCycleCheckpoint(t *testing.T, checkpoint []llm.Message, steps int) {
	t.Helper()
	results, warnings := 0, 0
	for _, m := range checkpoint {
		if m.Role == "tool" {
			results++
		}
		if m.Role == "user" && m.Content == GuiaCicleRepetit {
			warnings++
			if results != 6 || !EsGuiaInterna(m.Content) {
				t.Fatal("guide must follow the third complete sequence and stay out of user input")
			}
		}
	}
	if results != steps || warnings != 1 {
		t.Fatalf("checkpoint has %d results and %d warnings for %d steps", results, warnings, steps)
	}
}

func TestStepSequenceLengthsAndRotations(t *testing.T) {
	for period := 2; period <= maxStepPeriod; period++ {
		var s stepSequence
		for i := 1; i <= 5*period; i++ {
			guide, stuck := s.observe(1, func(int) (llm.ToolCall, string, bool) {
				return mkCall(fmt.Sprint(i), "read", fmt.Sprintf(`{"path":"file-%d"}`, i%period)), "unchanged", false
			})
			if (guide != "") != (i == 3*period) || stuck != (i == 5*period) {
				t.Fatalf("period=%d step=%d guide=%q stuck=%v", period, i, guide, stuck)
			}
		}
	}
}

func TestStepSequenceAllowsProgressLivePollsAndImages(t *testing.T) {
	for _, mode := range []string{"changing", "running", "images", "different arguments"} {
		t.Run(mode, func(t *testing.T) {
			var s stepSequence
			for i := 0; i < 80; i++ {
				guide, stuck := s.observe(2, func(index int) (llm.ToolCall, string, bool) {
					call := alternatingQuery(index)
					if index == 0 {
						return call, "always the same", false
					}
					switch mode {
					case "changing":
						return call, fmt.Sprint(i), false
					case "running":
						return mkCall("p", "bash_output", `{"id":"job"}`), fmt.Sprintf("[job] EN MARXA · build · %d línies", i), false
					case "images":
						return call, "same caption", true
					default:
						return mkCall("q", "grep", fmt.Sprintf(`{"pattern":"item%d"}`, i)), "no matches", false
					}
				})
				if stuck || guide != "" {
					t.Fatalf("unexpected interruption at step %d", i)
				}
			}
		})
	}
}

func TestLoopCanChangeApproachOrAcceptNewInput(t *testing.T) {
	for _, steer := range []bool{false, true} {
		l, steps, _ := robustLoop(22, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
			if !steer && teGuia(h, GuiaCicleRepetit) || steer && n > 13 {
				return "new approach", nil, nil
			}
			return "", []llm.ToolCall{alternatingQuery(n)}, nil
		})
		l.BeforeStep = func(h []llm.Message) []llm.Message {
			if steer && *steps == 8 {
				return append(h, llm.Message{Role: "user", Content: "check against the updated source"})
			}
			return h
		}
		out, _, err := l.Run(context.Background(), "task")
		if err != nil || out != "new approach" || l.Parcial || !steer && *steps != 7 || steer && *steps != 14 {
			t.Fatalf("steer=%v steps=%d out=%q err=%v partial=%v", steer, *steps, out, err, l.Parcial)
		}
	}
}

func TestMotorAlternatingResultsAndNewInput(t *testing.T) {
	tn := tornRobust(t, "find the record")
	for i := 1; i <= 8; i++ {
		lot(t, tn, []llm.ToolCall{alternatingQuery(i)}, "same")
	}
	if !teGuia(tn.Hist, GuiaCicleRepetit) || tn.Esgotat() || !tn.Interjeccio("try the updated source") {
		t.Fatal("the model must have a chance to change strategy")
	}
	for i := 9; i <= 18; i++ {
		lot(t, tn, []llm.ToolCall{alternatingQuery(i)}, "same")
		if tn.Esgotat() != (i == 18) {
			t.Fatalf("unexpected stop state after step %d", i)
		}
	}
}

func TestSilentPollsShareOneProgressBudget(t *testing.T) {
	var s stepSequence
	for i := 1; i <= 6; i++ {
		guide, stuck := s.observe(1, func(int) (llm.ToolCall, string, bool) {
			call := mkCall("poll", "bash_output", fmt.Sprintf(`{"id":"job","wait":%d}`, i))
			return call, fmt.Sprintf("(waited %ds: still running)\n[job] EN MARXA · build · 2 línies\nold", i), false
		})
		if stuck != (i == 6) || (guide != "") != (i%3 == 0) {
			t.Fatalf("step %d: guide=%q stuck=%v", i, guide, stuck)
		}
	}
}

func TestLoopPollMetricsResetForNextTurn(t *testing.T) {
	l, _, _ := robustLoop(12, func(n int, _ []llm.Message) (string, []llm.ToolCall, error) {
		return "", []llm.ToolCall{mkCall(fmt.Sprint(n), "bash_output", `{"id":"job"}`)}, nil
	})
	l.RunTool = func(context.Context, string, string) (string, []string, error) {
		return "[job] EN MARXA · build · 0 línies", nil, nil
	}
	for range 2 {
		_, _, err := l.Run(context.Background(), "observe")
		if err != nil || l.Motiu != MotiuEncallat || l.ProgressSteps != 1 || l.StalledSteps != 5 {
			t.Fatalf("progress=%d stalled=%d reason=%q err=%v", l.ProgressSteps, l.StalledSteps, l.Motiu, err)
		}
	}
}
