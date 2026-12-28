package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"errors"
	"gregal/internal/agent"
	"os"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// A regular file in place of the task directory reliably fails even when
// the test runner can bypass permission bits (Windows or root in CI).
func unwritableTasks(t *testing.T, s *Server) {
	t.Helper()
	s.goalDir = t.TempDir()
	if err := os.WriteFile(s.encarrecsDir(), []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestEncarrecInitialSaveRequired(t *testing.T) {
	actions := recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	unwritableTasks(t, s)
	raw := windChat(t, s, "Fes-me una app de notes EDITA")
	if !strings.Contains(raw, s.windTurnFailedNote(errWindCheckpoint)) || strings.Contains(raw, s.goalDir) || strings.Contains(raw, "Llest:") || len(actions.commands()) != 0 {
		t.Fatalf("storage failure ignored or exposed: %.700s actions=%d", raw, len(actions.commands()))
	}
}

func TestEncarrecStateSaveRequiredBeforeNotification(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	unwritableTasks(t, s)
	wind, _ := s.winds.ByID("xaloc")
	h := windHistory(s, wind.ID)
	original := []llm.Message{{Role: "user", Content: "report"}}
	rec := &windEncarrecRec{ID: "enc-test-state", Owner: s.remindOwner(), Wind: wind.ID, Thread: h.name, Hist: original, State: encRunning}
	e := &windEncarrec{s: s, r: rec}
	run := encarrecRun{s: s, e: e, wind: wind, hist: h}
	size := len(loadNovetats(s))
	if done, err := run.end(encDone, "", "done", nil); !done || !errors.Is(err, errWindCheckpoint) {
		t.Fatalf("save failure: %v", err)
	}
	after := e.snapshot()
	if len(after.Hist) != 1 || after.State != encFailed || after.Reason != "save" || len(loadNovetats(s)) != size {
		t.Fatalf("failed save lost history or generated a notice %+v", after)
	}
}

func TestEncarrecCheckpointFailureRetainsLatestEvidence(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	unwritableTasks(t, s)
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-test-step", State: encRunning}}
	if err := e.checkpoint([]llm.Message{{Role: "tool", ToolCallID: "write", Content: "receipt"}}); !errors.Is(err, errWindCheckpoint) {
		t.Fatal(err)
	}
	if h := e.snapshot().Hist; len(h) != 1 || h[0].Content != "receipt" {
		t.Fatal("lost the evidence needed to recover")
	}
}

func TestEncarrecInterruptedEffectNeedsOneFreshApproval(t *testing.T) {
	shortEncarrec(t)
	shortLive(t)
	actions := recordTools(t)
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if n.Add(1) == 1 {
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"new\",\"function\":{\"name\":\"write\",\"arguments\":%q}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", `{"content":"report","path":"out.txt"}`)
			return
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Revisat.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	s := decisionServer(t, server)
	h := windHistory(s, "xaloc")
	s.Hub()
	rec := &windEncarrecRec{ID: "enc-test-uncertain", Workspace: s.windLoopScope().workspace, Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: h.name,
		Goal: "Fes-me un informe", Origin: "app", State: encRunning, Created: time.Now().UTC(),
		Hist: []llm.Message{{Role: "user", Content: "Fes-me un informe"}, {Role: "assistant", ToolCalls: []llm.ToolCall{encTC("old", "write", `{"path":"out.txt","content":"report"}`)}}}}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	if err := s.runEncarrec(t.Context(), rec.ID, ""); err != nil {
		t.Fatal(err)
	}
	asks := pendingWindAsks(s)
	if len(asks) != 1 || asks[0].Kind != "interrupted" || asks[0].CanRemember || len(actions.commands()) != 0 {
		t.Fatalf("unattended replay or missing notice, decisions %v, runs %v", asks, actions.commands())
	}
	assertResumedApproval(t, s, asks, rec)
	if response := answerWindAsk(t, s, `{"key":"`+asks[0].ID+`","approve":true}`); response.Code != 200 {
		t.Fatal(response.Body.String())
	}
	if done := waitEncarrec(t, s, true); done.State != encDone || len(actions.commands()) != 1 || n.Load() != 2 {
		t.Fatalf("resume state %s actions %v requests %d", done.State, actions.commands(), n.Load())
	}
}

func TestInterruptedSignaturesAreBatchScoped(t *testing.T) {
	a := encTC("1", "write", `{"path":"a"}`)
	b := encTC("1", "write", `{"path":"b"}`)
	r := encTC("2", "read", `{"path":"a"}`)
	interrupted := encarrecInterrupted([]llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{a}}, agent.ToolMsg(a, "saved"),
		{Role: "assistant", ToolCalls: []llm.ToolCall{b, r}},
	})
	pending := interruptedWindCalls(interrupted)
	if len(pending) != 1 || !pending[agent.DoomSig("write", b.Function.Arguments)] {
		t.Fatal("mixed batches or blocked a read")
	}
}

func assertResumedApproval(t *testing.T, s *Server, asks []windAskReq, rec *windEncarrecRec) {
	t.Helper()
	if dr := s.decisionRec(asks[0].ID); dr == nil || dr.Resume == nil || dr.Resume.Workspace != rec.Workspace || dr.Resume.Encarrec != rec.ID {
		t.Fatal("approval lost its workspace or task")
	}
}
