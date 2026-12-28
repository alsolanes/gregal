package web

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func TestEncarrecKeepsQueuedCheckAcrossRestart(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	call := encTC("t", "bash_background", `{"command":"go test ./..."}`)
	h := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{call}},
		agent.ToolMsg(call, "engegat en segon pla amb id p7 (go test ./...). Llegeix-ne la sortida amb bash_output."),
	}
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-check-restart", State: encRunning, Hist: h}}
	if !e.needsCheck(h, "Done") {
		t.Fatal("missing initial check")
	}
	reloaded := s.loadEncarrec(e.id())
	if reloaded == nil || !reloaded.Polled {
		t.Fatal("check was not saved")
	}
	restored := &windEncarrec{s: s, r: reloaded}
	start, err := restored.legPrompt()
	if err != nil {
		t.Fatal(err)
	}
	twice := &windEncarrec{s: s, r: s.loadEncarrec(e.id())}
	again, err := twice.legPrompt()
	if err != nil || len(again) != len(start) || len(twice.snapshot().Pending) != 0 || again[len(again)-1].Content != start[len(start)-1].Content {
		t.Fatal("the second restart lost or duplicated the instruction")
	}
	m := start[len(start)-1]
	if m.Content != encarrecPollPrompt || m.Kind == "steer" {
		t.Fatalf("lost or misattributed the reminder: %q, kind %q", m.Content, m.Kind)
	}
}

func TestEncarrecKeepsHandoffCorrectionAcrossRestart(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-handoff-restart", State: encRunning}}
	if err := e.checkpoint([]llm.Message{{Role: "user", Content: "Fes-me una app"}}); err != nil {
		t.Fatal(err)
	}
	const correction = "No publiquis res."
	if err := e.addPending(correction); err != nil {
		t.Fatal(err)
	}
	reloaded := s.loadEncarrec(e.id())
	restored := &windEncarrec{s: s, r: reloaded}
	start, err := restored.legPrompt()
	if err != nil {
		t.Fatal(err)
	}
	twice := &windEncarrec{s: s, r: s.loadEncarrec(e.id())}
	again, err := twice.legPrompt()
	if err != nil || len(again) != len(start) || len(twice.snapshot().Pending) != 0 || again[len(again)-1].Content != start[len(start)-1].Content {
		t.Fatal("the second restart lost or duplicated the instruction")
	}
	if m := start[len(start)-1]; m.Kind != "steer" || !strings.Contains(m.Content, correction) {
		t.Fatal("lost the user's correction during handoff")
	}
}

func TestEncarrecForwardsSideNotesDuringHandoff(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	live := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-writer-change", State: encRunning}}
	if err := live.addPending("first"); err != nil {
		t.Fatal(err)
	}
	background := &windEncarrec{s: s, r: s.loadEncarrec(live.id())}
	if err := live.addPending("while loading"); err != nil {
		t.Fatal(err)
	}
	if err := background.registerFrom(live); err != nil {
		t.Fatal(err)
	}
	if err := live.addPending("after registration"); err != nil {
		t.Fatal(err)
	}
	if err := background.addPending("current handle"); err != nil {
		t.Fatal(err)
	}
	want := []string{"first", "while loading", "after registration", "current handle"}
	if got := s.loadEncarrec(live.id()).Pending; !slices.Equal(got, want) {
		t.Fatalf("queued %q", got)
	}
	start, err := background.legPrompt()
	if err != nil || len(start) != len(want) {
		t.Fatalf("leg: %v, %d", err, len(start))
	}
	for i, m := range start {
		if m.Content != want[i] || m.Kind != "steer" {
			t.Fatalf("out of order or wrong author: %+v", m)
		}
	}
}

func TestEncarrecNeverConsumesCorrectionsIfPromptCannotBeSaved(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-disk-unavailable", State: encRunning, Pending: []string{"do not publish"}}}
	if err := os.MkdirAll(s.encarrecPath(e.id()), 0700); err != nil {
		t.Fatal(err)
	}
	if h, err := e.legPrompt(); !errors.Is(err, errWindCheckpoint) || h != nil {
		t.Fatal("allowed work without a checkpoint")
	}
	if err := e.addPending("unconfirmed"); !errors.Is(err, errWindCheckpoint) {
		t.Fatal("reported an unsaved correction as saved")
	}
	if got := e.snapshot(); len(got.Hist) != 0 || !slices.Equal(got.Pending, []string{"do not publish"}) {
		t.Fatal("lost the original queue")
	}
}

func TestEncarrecChecksLateCorrectionsBeforeSuccess(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	w, ok := s.winds.ByID("xaloc")
	if !ok {
		t.Fatal("missing wind")
	}
	hist := windHistory(s, w.ID)
	task := []llm.Message{{Role: "user", Content: "Revisa els comptes."}}
	e := &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-test-late", Wind: w.ID, Thread: hist.name, Goal: task[0].Content, Hist: task, State: encRunning, Committed: true}}
	run := &encarrecRun{s: s, e: e, wind: w, hist: hist, ctx: t.Context(), tctx: t.Context()}
	const msg = "Fes servir la skill conciliacio-bancaria."
	if err := e.addPending(msg); err != nil {
		t.Fatal(err)
	}
	leg := encarrecLegOut{res: exploracio{text: "Ja està revisat.", hist: task}, lctx: t.Context()}
	if done, err := run.outcome(leg); err != nil || done {
		t.Fatalf("final response ignored a confirmed message: done=%t err=%v", done, err)
	}
	if text := threadText(s); strings.Contains(text, "Ja està revisat.") {
		t.Fatal("published outdated result")
	}
	next, err := e.legPrompt()
	if err != nil || len(next) != 2 || next[1].Kind != "steer" || next[1].Content != msg {
		t.Fatalf("the next step should include the correction: %#v %v", next, err)
	}
	if done, err := run.outcome(leg); err != nil || !done {
		t.Fatal("a completed correction cannot restart forever", done, err)
	}
	if err := e.addPending("Arribo tard."); err == nil {
		t.Fatal("accepted after success")
	}
}

func checkLiveQueue(t *testing.T, run *encarrecRun, expected []string, n int) {
	t.Helper()
	saved := run.s.loadEncarrec(run.e.id())
	if saved == nil || !slices.Equal(saved.Pending, expected) || len(saved.Hist) != n {
		t.Fatalf("did not persist the expected messages: %#v", saved)
	}
}

func checkLatestCorrection(t *testing.T, prompt []llm.Message, n int, text string) {
	t.Helper()
	if len(prompt) != n || agent.TextInterjeccio(prompt[n-1].Content) != text || prompt[n-1].Kind != "steer" {
		t.Fatalf("missing correction %#v", prompt)
	}
}

func TestEncarrecActiveCorrectionsSurviveUntilCheckpoint(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	w, ok := s.winds.ByID("xaloc")
	if !ok {
		t.Fatal("missing wind")
	}
	hist := windHistory(s, w.ID)
	task := []llm.Message{{Role: "user", Content: "Revisa els comptes."}}
	rec := &windEncarrecRec{ID: "enc-test-busy-active", Wind: w.ID, Thread: hist.name, Goal: task[0].Content, Hist: task, State: encRunning, Committed: true}
	run := s.registerEncarrec(t.Context(), rec, w, "")
	if run == nil {
		t.Fatal("missing background task")
	}
	defer run.doneTurn()
	defer run.unregister()
	key := turnKey{scope: s.sessDir(), kind: "wind", id: w.ID}
	const msg = "Fes servir la skill conciliacio-bancaria."
	const later = "No ho comparteixis."
	if !windSteerPost(key, hist.name, msg, true) {
		t.Fatal("missing inbox")
	}
	checkLiveQueue(t, run, []string{msg}, 1)
	prompted := injectaSteer(key, task)
	checkLatestCorrection(t, prompted, 2, msg)
	checkLiveQueue(t, run, []string{msg}, 1)
	if !windSteerPost(key, hist.name, later, false) {
		t.Fatal("missing second correction")
	}
	if err := run.e.checkpoint(prompted); err != nil {
		t.Fatal(err)
	}
	checkLiveQueue(t, run, []string{later}, 2)
	prompted = injectaSteer(key, prompted)
	checkLatestCorrection(t, prompted, 3, later)
	if err := run.e.checkpoint(prompted); err != nil {
		t.Fatal(err)
	}
	checkLiveQueue(t, run, nil, 3)
	if saved := threadText(s); strings.Count(saved, msg) != 1 || strings.Count(saved, later) != 1 {
		t.Fatal("background guidance should also be visible in the conversation")
	}
	if len(injectaSteer(key, prompted)) != 3 {
		t.Fatal("duplicated correction")
	}
}
