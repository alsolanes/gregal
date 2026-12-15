package web

import (
	"context"
	"errors"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindDraftRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, progress  string
		budget          int
		stop, wantRetry bool
	}{
		{"long draft", "", 40, false, true},
		{"explicit mode", "", 0, false, false},
		{"user stop", "", 40, true, false},
		{"after text", llm.ProgressText, 40, false, false},
		{"after tool", llm.ProgressTool, 40, false, false},
		{"short draft", "", 60, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			tries, events := 0, 0
			req := func(attempt context.Context) (string, []llm.ToolCall, error) {
				tries++
				if tries == 1 {
					if progress := llm.StreamProgressFrom(attempt); progress != nil {
						if tc.progress != "" {
							progress(tc.progress, 3)
						}
						progress(llm.ProgressReasoning, 25)
						progress(llm.ProgressReasoning, 25)
					}
					if tc.stop {
						cancel()
					}
					if attempt.Err() != nil {
						return "", nil, attempt.Err()
					}
				} else if llm.AutoThinking(attempt) {
					t.Fatal("did not reduce effort")
				}
				return "ok", nil, nil
			}
			got, _, err := windDraftRequest(ctx, tc.budget, req, func() { events++ })
			if tc.wantRetry != (tries == 2) || events != tries-1 {
				t.Fatalf("tries=%d refocus=%d", tries, events)
			}
			if tc.stop {
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("stop lost: %v", err)
				}
			} else if err != nil || got != "ok" {
				t.Fatalf("result %q: %v", got, err)
			}
		})
	}
}

func TestWindDraftPaceLimitsRetriesWithoutOverridingNewWork(t *testing.T) {
	var p windDraftPace
	tool := []llm.Message{{Role: "tool", Content: "ok"}}
	if p.take(6000, tool) {
		t.Fatal("only after a stalled draft")
	}
	p.refocused()
	for i := 0; i < 4; i++ {
		if p.take(6000, tool) != (i < 3) {
			t.Fatalf("unexpected pacing at step %d", i+1)
		}
	}
	for _, next := range []struct {
		budget int
		msg    []llm.Message
	}{{0, tool}, {6000, []llm.Message{{Role: "user", Content: "change the task"}}}, {6000, nil}} {
		p.refocused()
		if p.take(next.budget, next.msg) || p.take(6000, tool) {
			t.Fatal("new work must reset pacing")
		}
	}
}

func TestWindDraftBudgetHonorsUserChoice(t *testing.T) {
	ctx := context.Background()
	r := config.Role{Model: "halogen-qwen3.8-flash-next"}
	base := "http://127.0.0.1:8080/v1"
	h := []llm.Message{{Role: "user", Content: windContextOpen + "old project: architecture" + windContextClose + "Crea un joc per al mòbil"}}
	if agent.QwenDraftBudget(ctx, base, r, h) <= 0 {
		t.Fatal("ordinary task inherited context effort")
	}
	if agent.QwenDraftBudget(llm.WithThink(ctx, "high"), base, r, h) != 0 {
		t.Fatal("explicit context overridden")
	}
	r.Think = "high"
	if agent.QwenDraftBudget(ctx, base, r, h) != 0 {
		t.Fatal("explicit role overridden")
	}
	r.Think = "auto"
	h[0].Content = "Revisa l'arquitectura a fons"
	if agent.QwenDraftBudget(ctx, base, r, h) != 0 {
		t.Fatal("deep task shortened")
	}
}
