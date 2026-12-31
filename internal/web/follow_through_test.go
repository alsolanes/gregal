package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/runs"
)

func TestFollowThroughPrivateTurn(t *testing.T) {
	base := context.Background()
	ctx, cancel := withFollow(base, 5)
	defer cancel()
	h := []llm.Message{{Role: "system", Content: "rules"}, {Role: "user", Content: "task"}}
	f := followFor(ctx)
	if followFor(base) != nil || !strings.Contains(f.prompt(h)[0].Content, "Do not republish") || h[0].Content != "rules" {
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

func TestRunStartedRecordsTheRequestedPersistentMode(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	for _, persistent := range []bool{true, false} {
		base := s.Hub().eventStore.Cursor()
		b, _ := json.Marshal(map[string]any{"task": "Hola", "persistent": persistent})
		rec := v2Do(t, s, http.MethodPost, "/api/v2/runs", string(b))
		if rec.Code != http.StatusAccepted {
			t.Fatal(rec.Code, rec.Body.String())
		}
		var out struct{ Run struct{ ID int64 } }
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		waitRunState(t, s, out.Run.ID, runs.Completed)
		page, err := s.Hub().eventStore.After(base, 100)
		if err != nil {
			t.Fatal(err)
		}
		seen := false
		for _, e := range page {
			if e.RunID != int(out.Run.ID) || e.Kind != "run_started" {
				continue
			}
			var payload map[string]any
			if err := json.Unmarshal(e.Payload, &payload); err != nil {
				t.Fatal(err)
			}
			if payload["task"] != "Hola" || (payload["persistent"] == true) != persistent {
				t.Fatal("missing or stale mode", payload)
			}
			seen = true
		}
		if !seen {
			t.Fatal("missing run_started")
		}
	}
}

func TestTurnLogIncludesEffortForAgentAndWind(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	for _, kind := range []string{"agent", "wind"} {
		ctx, cancel := withFollow(t.Context(), 5)
		for _, src := range []context.Context{ctx, t.Context()} {
			tl := startTurnLog(kind, "account", config.Role{})
			tl.withUsage(src)
			tl.finish(nil, false, false, nil)
		}
		cancel()
	}
	lines := readTurnLog(t)
	if len(lines) != 4 || !lines[0].Persistent || lines[1].Persistent || !lines[2].Persistent || lines[3].Persistent {
		t.Fatal("missing or stale effort setting", lines)
	}
}

func TestPersistentRuleKeepsTheInitialBudget(t *testing.T) {
	ctx, cancel := withFollow(t.Context(), 360)
	defer cancel()
	f := followFor(ctx)
	h := []llm.Message{{Role: "system", Content: "original"}}
	rule := f.prompt(h)[0].Content
	if !strings.Contains(rule, "360 minutes") || !strings.Contains(rule, f.until.UTC().Format(time.RFC3339)) || strings.Contains(rule, "Time remaining") {
		t.Fatal("mutable countdown in system prefix or wrong deadline")
	}
	f.checked = true
	if f.prompt(h)[0].Content != rule || h[0].Content != "original" {
		t.Fatal("unstable prefix")
	}
}

func TestFollowThroughReviewSurvivesCompactedCalls(t *testing.T) {
	var request llm.ToolCall
	request.Function.Name = "write"
	request.Function.Arguments = `{"path":"game.js","content":"` + strings.Repeat("x", 8192) + `"}`
	f := &followTurn{until: time.Now().Add(time.Hour)}
	f.remember([]llm.ToolCall{request})
	copy := request
	copy.ID = "fresh-id"
	copy.Function.Arguments = `{"content":"` + strings.Repeat("x", 8192) + `","path":"game.js"}`
	history := []llm.Message{{Role: "user", Content: "summary"}}
	if !f.repeated(history, []llm.ToolCall{copy}) {
		t.Fatal("lost the original call when the earlier write body left the context")
	}
	copy.Function.Name = "edit"
	if f.repeated(history, []llm.ToolCall{copy}) {
		t.Fatal("different tool denied")
	}
	copy.Function.Name = "write"
	copy.Function.Arguments = `{"path":"game.js","content":"improved"}`
	if f.repeated(history, []llm.ToolCall{copy}) {
		t.Fatal("blocked a repair")
	}
	f.attempts = nil
	if f.repeated(history, []llm.ToolCall{request}) {
		t.Fatal("attempt crossed a user correction")
	}
}

func TestFollowThroughOnlyRealUserInputResetsReplay(t *testing.T) {
	var call llm.ToolCall
	call.Function.Name = "publish"
	call.Function.Arguments = `{"path":"dist"}`
	calls := []llm.ToolCall{call}
	turn := agent.NouTorn(agent.OpcionsTorn{Mode: agent.ModeCode, Hist: []llm.Message{{Role: "assistant", ToolCalls: calls}}})
	turn.RequestRevision("Check the original goal")
	if !repeatsFollowCall(turn.Hist, calls) {
		t.Fatal("automatic review forgot the previous action")
	}
	turn.Hist = append(turn.Hist, llm.Message{Role: "user", Content: agent.GuiaInterjeccio("Torna-ho a fer")})
	if repeatsFollowCall(turn.Hist, calls) {
		t.Fatal("ignored human steering")
	}
}
