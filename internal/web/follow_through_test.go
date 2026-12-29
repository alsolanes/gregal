package web

import (
	"context"
	"gregal/internal/agent"
	"gregal/internal/llm"
	"testing"
	"time"
)

func TestFollowThroughPrivateTurn(t *testing.T) {
	base := context.Background()
	ctx, cancel := withFollow(base, 5)
	defer cancel()
	h := []llm.Message{{Role: "system", Content: "rules"}, {Role: "user", Content: "task"}}
	f := followFor(ctx)
	if followFor(base) != nil || f.prompt(h)[0].Content == "rules" || h[0].Content != "rules" {
		t.Fatal("scope")
	}
	for _, msg := range []string{"", "input?", "BLOCKED: input"} {
		if _, ok := f.check(h, msg, nil, nil); ok {
			t.Fatal(msg)
		}
	}
	if _, ok := f.check(h, "work", []llm.ToolCall{{}}, nil); ok {
		t.Fatal("pending call")
	}
	review, ok := f.check(h, "answer", nil, nil)
	if !ok || len(review) != 4 || review[2].Role != "assistant" {
		t.Fatal(review)
	}
	if got := agent.StepEvidence(agent.WithStepEvidence(ctx, h), review); len(got) != len(h) {
		t.Fatal("draft used as evidence")
	}
	if _, ok := f.check(h, "again", nil, nil); ok {
		t.Fatal("repeat")
	}
}
func TestPersistentRestartBudget(t *testing.T) {
	now := time.Now()
	d := persistentDetail{persistentRecord: persistentRecord{AutoRecover: true, First: 1, Started: now.Add(-time.Minute), Expires: now.Add(4 * time.Minute), Spec: agent.PersistentSpec{Scope: "draft", Rounds: 6, Minutes: 5}, Result: agent.PersistentResult{Status: "paused", Reason: "restart", Rounds: 2}}}
	if d.recoveryBudget(now, 1) || d.recoveryBudget(d.Expires, 0) {
		t.Fatal("cost or time")
	}
	for _, scope := range []string{"inspect", "code"} {
		other := d
		other.Spec.Scope = scope
		if other.recoveryBudget(now, 0) {
			t.Fatal(scope)
		}
	}
	if !d.recoveryBudget(now, 0) || d.Spec.Minutes != 4 || d.Spec.Rounds != 3 || d.hardStop != d.Expires {
		t.Fatal(d)
	}
}

func TestFollowThroughNoReplay(t *testing.T) {
	var call llm.ToolCall
	call.Function.Name = "send"
	call.Function.Arguments = `{"to":"a","text":"b"}`
	h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{call}}}
	call.Function.Arguments = `{"text":"b", "to":"a"}`
	if !repeatsFollowCall(h, []llm.ToolCall{call}) {
		t.Fatal("replayed")
	}
	h = append(h, llm.Message{Role: "user", Content: "send again"})
	if repeatsFollowCall(h, []llm.ToolCall{call}) {
		t.Fatal("previous turn")
	}
}
