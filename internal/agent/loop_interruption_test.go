package agent

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// A change of instructions can abandon the rest of a batch. A tool that
// already started must finish and keep its evidence, even across a checkpoint.
func TestLoopCorrectionBetweenWrites(t *testing.T) {
	for _, at := range []string{"approval", "execution"} {
		t.Run(at, func(t *testing.T) {
			const correction = "Give me the current state."
			loop, steps, _ := robustLoop(6, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
				if n == 1 {
					return "", []llm.ToolCall{mkCall("a", "write", `{"path":"one"}`), mkCall("b", "write", `{"path":"two"}`)}, nil
				}
				if len(h) < 3 || h[len(h)-1].Content != correction {
					t.Errorf("missing correction %v", h)
				}
				return "Updated.", nil, nil
			})
			var changed bool
			var saved []llm.Message
			decisions, ran := 0, 0
			loop.Superseded = func() bool { return changed }
			loop.BeforeStep = func(h []llm.Message) []llm.Message {
				if !changed {
					return h
				}
				changed = false
				return append(h, llm.Message{Role: "user", Kind: "steer", Content: correction})
			}
			loop.Checkpoint = func(h []llm.Message) error {
				if len(h) > 0 && h[len(h)-1].ToolCallID == "b" {
					saved = h
				}
				return nil
			}
			loop.Decide = func(string, string) (string, string) {
				decisions++
				changed = at == "approval"
				return "allow", ""
			}
			loop.RunTool = func(ctx context.Context, _ string, _ string) (string, []string, error) {
				ran++
				changed = true
				return "written", nil, ctx.Err()
			}
			out, _, err := loop.Run(t.Context(), "Prepare the files.")
			if err != nil || out != "Updated." || *steps != 2 || len(saved) < 2 {
				t.Fatalf("reply=%q, err=%v, steps=%d saved=%v", out, err, *steps, saved)
			}
			assertSupersededBatch(t, at, decisions, ran, saved)
		})
	}
}

func assertSupersededBatch(t *testing.T, at string, decisions, ran int, saved []llm.Message) {
	t.Helper()
	first, last := saved[len(saved)-2], saved[len(saved)-1]
	if first.ToolCallID != "a" || !strings.HasPrefix(last.Content, "NOT EXECUTED") || !notExecuted(last.Content) {
		t.Fatalf("wrong results %v", saved)
	}
	if at == "approval" && (decisions != 1 || ran != 0 || !strings.HasPrefix(first.Content, "NOT EXECUTED")) ||
		at == "execution" && (decisions != 2 || ran != 1 || first.Content != "written") {
		t.Errorf("decisions=%d ran=%d saved=%v", decisions, ran, saved)
	}
}
