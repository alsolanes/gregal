package agent

import (
	"context"
	"errors"
	"testing"

	"gregal/internal/llm"
)

func TestCheckpointFailureStopsEvenOnResume(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fail   int
		parked bool
	}{
		{"before", 1, false}, {"after", 2, false}, {"approval", 1, true}, {"approved tool", 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write := []llm.ToolCall{mkCall("w", "write", `{"path":"a","content":"new"}`)}
			l, n, _ := robustLoop(8, func(_ int, _ []llm.Message) (string, []llm.ToolCall, error) { return "", write, nil })
			saves, asked, claims, actions := 0, 0, 0, 0
			fail := errors.New("storage failed")
			l.Checkpoint = func(h []llm.Message) error {
				saves++
				assertSavedStep(t, saves, h)
				if saves == tc.fail {
					return fail
				}
				return nil
			}
			l.Decide = func(string, string) (string, string) { asked++; return "allow", "" }
			l.Pausa = func() error { claims++; return nil }
			l.RunTool = func(context.Context, string, string) (string, []string, error) { actions++; return "saved", nil, nil }
			var err error
			wantRequests := 1
			if tc.parked {
				wantRequests = 0
				_, _, err = l.Repren(t.Context(), []llm.Message{{Role: "user", Content: "report"}, {Role: "assistant", ToolCalls: write}})
			} else {
				_, _, err = l.Run(t.Context(), "report")
			}
			if !errors.Is(err, fail) || *n != wantRequests || saves != tc.fail || claims != tc.fail-1 || asked != claims || actions != claims || l.Parcial || len(l.Hist) == 0 {
				t.Fatalf("error %v requests %d saves %d permissions %d/%d actions %d", err, *n, saves, asked, claims, actions)
			}
		})
	}
}

func TestCheckpointFailureOnSteer(t *testing.T) {
	for _, interrupt := range []bool{false, true} {
		l, n, _ := robustLoop(5, func(_ int, _ []llm.Message) (string, []llm.ToolCall, error) {
			return "", uniqueRead(1), ErrStepInterrupted
		})
		l.BeforeStep = func(h []llm.Message) []llm.Message {
			if interrupt && *n == 0 {
				return h
			}
			return append(h, llm.Message{Role: "user", Content: "stop and check"})
		}
		fail := errors.New("disk full")
		l.Checkpoint = func(h []llm.Message) error { return fail }
		_, h, err := l.Run(t.Context(), "report")
		if !errors.Is(err, fail) || *n > 1 || h[len(h)-1].Content != "stop and check" {
			t.Fatalf("steer lost %v %d", err, *n)
		}
	}
}

func TestCancelPreservesCompletedResults(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	l, _, _ := robustLoop(4, func(_ int, _ []llm.Message) (string, []llm.ToolCall, error) {
		return "", []llm.ToolCall{mkCall("a", "write", `{}`), mkCall("b", "write", `{}`)}, nil
	})
	l.RunTool = func(context.Context, string, string) (string, []string, error) { cancel(); return "saved", nil, nil }
	var last []llm.Message
	l.Checkpoint = func(h []llm.Message) error { last = h; return nil }
	_, _, err := l.Run(ctx, "report")
	o := ToolOutcomes(last)
	if !errors.Is(err, context.Canceled) || len(o) != 2 || !o[0].HasResult() || o[1].HasResult() {
		t.Fatalf("invalid receipt %v %+v", err, o)
	}
}

func assertSavedStep(t *testing.T, saves int, h []llm.Message) {
	t.Helper()
	last := h[len(h)-1]
	if saves == 1 && (last.Role != "assistant" || len(last.ToolCalls) != 1) {
		t.Fatalf("missing intent %#v", last)
	}
	if saves == 2 && (last.Role != "tool" || last.ToolCallID != "w" || last.Content != "saved") {
		t.Fatalf("missing receipt %#v", last)
	}
}
