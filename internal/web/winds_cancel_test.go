package web

import (
	"context"
	"testing"
	"time"
)

func TestWindDelegateDoesNotReplaceActiveTurn(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	wind, _ := s.winds.ByID("xaloc")
	active, done := s.beginWindTurn("wind", wind.ID, t.Context())
	defer done()
	if _, _, err := s.windDelegate(t.Context(), wind, "queued", wind); err == nil {
		t.Fatal("delegation replaced the user's turn")
	}
	if active.Err() != nil {
		t.Fatal("delegation cancelled the active task")
	}
}

func TestWindQueuedWorkWaitsWithoutReplacingTheActiveTurn(t *testing.T) {
	s := decisionServer(t, decisionModel(t))
	wind, _ := s.winds.ByID("xaloc")
	key := turnKey{scope: s.sessDir(), kind: "wind", id: wind.ID}
	active, done := s.beginWindTurn("wind", wind.ID, t.Context())
	defer done()
	if !windSteerQueue(key, "keep it", false) {
		t.Fatal("missing active inbox")
	}
	rec := &windEncarrecRec{ID: "enc-waitturn", Wind: wind.ID, Owner: s.remindOwner(), State: encRunning, Thread: windHistory(s, wind.ID).name, Committed: true}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	started := make(chan *encarrecRun, 1)
	go func() { started <- s.startEncarrecRun(t.Context(), rec.ID, "") }()
	select {
	case <-started:
		t.Fatal("queued work replaced an active turn")
	case <-time.After(60 * time.Millisecond):
	}
	if active.Err() != nil || s.runningEncarrecFor(wind.ID) != nil {
		t.Fatal("live task changed before turn ended")
	}
	if got := windSteerDrain(key); len(got) != 1 || got[0] != "keep it" {
		t.Fatalf("lost steer: %v", got)
	}
	done()
	select {
	case run := <-started:
		if run == nil {
			t.Fatal("pending work disappeared")
		}
		defer run.doneTurn()
		defer run.unregister()
		if run.tctx.Err() != nil || s.runningEncarrecFor(wind.ID) != run.e {
			t.Fatal("incorrect active task")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("queue did not wake up")
	}
}

func TestWindWaitCanBeCancelledWithoutDroppingSteer(t *testing.T) {
	for _, direct := range []bool{false, true} {
		s := &Server{}
		id := "cancel-queued-wind"
		if direct {
			g := windDirectTurn(s, id)
			g.Lock()
			defer g.Unlock()
		}
		active, done := s.beginWindTurn("wind", id, t.Context())
		wait, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
		unlock, err := s.lockIdleWind(wait, id)
		cancel()
		if err == nil || unlock != nil || active.Err() != nil {
			t.Fatalf("lock error: %v, active %v", err, active.Err())
		}
		done()
	}
}

func TestWindTurnCancellationIsScopedToOwner(t *testing.T) {
	owner := &Server{}
	otherOwner := &Server{user: &User{Name: "wind-cancel-other-owner-test"}}
	id := "owner-scope-test-" + time.Now().Format("150405.000000000")
	ctx, done := owner.beginWindTurn("wind", id, context.Background())
	t.Cleanup(done)

	if otherOwner.cancelWindTurn("wind", id) {
		t.Fatal("a different user canceled this owner's turn")
	}
	select {
	case <-ctx.Done():
		t.Fatal("turn was canceled through another owner's registry scope")
	default:
	}
	if !owner.cancelWindTurn("wind", id) {
		t.Fatal("owner could not cancel its own turn")
	}
}

func TestReplacingWindTurnCancelsOldGenerationAndKeepsNewRegistered(t *testing.T) {
	s := &Server{}
	id := "replacement-test-" + time.Now().Format("150405.000000000")
	oldCtx, oldDone := s.beginWindTurn("rotllana", id, context.Background())
	newCtx, newDone := s.beginWindTurn("rotllana", id, context.Background())
	defer newDone()
	defer oldDone()

	select {
	case <-oldCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("replacement did not cancel the old generation")
	}
	oldDone() // A late cleanup from the previous generation must not remove the replacement.
	select {
	case <-newCtx.Done():
		t.Fatal("old generation cleanup canceled the replacement")
	default:
	}
	if !s.cancelWindTurn("rotllana", id) {
		t.Fatal("old generation cleanup removed the replacement from the registry")
	}
	select {
	case <-newCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("cancel did not reach the replacement")
	}
	newDone()
	if s.cancelWindTurn("rotllana", id) {
		t.Fatal("completed generation remained registered")
	}
}
