package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestLoopStopBetweenWrites(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l, steps, _ := robustLoop(1, func(int, []llm.Message) (string, []llm.ToolCall, error) {
		return "", []llm.ToolCall{mkCall("a", "write", "{}"), mkCall("b", "write", "{}")}, nil
	})
	ran := 0
	l.RunTool = func(context.Context, string, string) (string, []string, error) {
		ran++
		cancel()
		return "saved", nil, nil
	}
	l.Finalize = func(context.Context, []llm.Message) (string, error) { t.Fatal("unexpected synthesis"); return "", nil }
	_, h, err := l.Run(ctx, "task")
	if !errors.Is(err, context.Canceled) || ran != 1 || *steps != 1 || l.Parcial || len(h) < 2 {
		t.Fatalf("ran=%d steps=%d err=%v history=%v", ran, *steps, err, h)
	}
	a, b := h[len(h)-2], h[len(h)-1]
	if a.Content != "saved" || b.ToolCallID != "b" || !strings.HasPrefix(b.Content, "NOT EXECUTED") {
		t.Fatal(h)
	}
}

func TestLoopStopBeforeStep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l, steps, _ := robustLoop(1, func(int, []llm.Message) (string, []llm.ToolCall, error) { return "late", nil, nil })
	_, _, err := l.Run(ctx, "task")
	if !errors.Is(err, context.Canceled) || *steps != 0 {
		t.Fatal(err, *steps)
	}
}
