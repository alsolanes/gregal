package web

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func withFastWindClock(t *testing.T, round time.Duration) {
	t.Helper()
	oldRound, oldTick := windRoundTimeout, windClockTick
	windRoundTimeout, windClockTick = round, 5*time.Millisecond
	t.Cleanup(func() { windRoundTimeout, windClockTick = oldRound, oldTick })
}

// L'espera de la persona (una aprovació) no compta, i quan la ronda venç el
// context acaba com un termini (DeadlineExceeded), no com un «atura»: el
// bucle tanca amb una resposta parcial en lloc de llençar la feina.
func TestWindTurnClockPausesForApprovalsAndExpiresAsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		withFastWindClock(t, 120*time.Millisecond)
		ctx, cancel := withWindTurnClock(context.Background())
		defer cancel()
		child, cancelChild := context.WithTimeout(ctx, time.Hour)
		defer cancelChild()

		resume := windClockPause(ctx)
		time.Sleep(300 * time.Millisecond) // la persona pensa: no compta
		if err := ctx.Err(); err != nil {
			t.Fatalf("l'espera d'una aprovació ha consumit el temps de la ronda: %v", err)
		}
		resume()

		select {
		case <-child.Done():
		case <-time.After(2 * time.Second):
			t.Fatal("la ronda no ha vençut")
		}
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) || !errors.Is(child.Err(), context.DeadlineExceeded) {
			t.Fatalf("una ronda vençuda és un termini, no una aturada: ctx=%v fill=%v", ctx.Err(), child.Err())
		}
		if tornAturat(child.Err()) {
			t.Fatal("una ronda vençuda no pot semblar que la persona ha aturat el torn")
		}
	})
}

func TestWindTurnClockKeepsOneDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		withFastWindClock(t, 120*time.Millisecond)
		ctx, cancel := withWindTurnClock(context.Background())
		defer cancel()
		time.Sleep(80 * time.Millisecond)
		child, stop := context.WithCancel(ctx)
		defer stop()
		time.Sleep(60 * time.Millisecond)
		if !errors.Is(child.Err(), context.DeadlineExceeded) {
			t.Fatalf("shared deadline: %v", child.Err())
		}
		ctx, cancel = withWindTurnClock(context.Background())
		defer cancel()
		// Aturar el torn (la persona) continua sent Canceled.
		cancel()
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
			t.Fatal("cancel·lar el torn no l'atura")
		}
		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Fatalf("aturar el torn ha de ser Canceled: %v", ctx.Err())
		}
	})
}

func TestWindProcessWaitLeavesLongJobsAndParentAlive(t *testing.T) {
	s := goalTestServer(t)
	old := windToolExec
	defer func() { windToolExec = old }()
	windToolExec = func(ctx context.Context, session, cwd, name, args string) (string, []string, error) {
		deadline, limited := ctx.Deadline()
		if windEncarrecOf(ctx) != nil {
			if limited {
				t.Fatal("durable build got the chat deadline")
			}
		} else if !limited || time.Until(deadline) > 10*time.Second {
			t.Fatal("unbounded process wait")
		}
		return "[job] EN MARXA · build", nil, nil
	}
	runner := windLoopTools{server: s, workspace: t.TempDir(), times: &loopTemps{}, events: &windLoopEvents{}}
	for _, ctx := range []context.Context{context.Background(), withWindEncarrec(context.Background(), &windEncarrec{})} {
		out, _, err := runner.run(ctx, "bash_output", `{"id":"job","wait":300}`)
		if err != nil || out == "" || ctx.Err() != nil {
			t.Fatalf("lost process or parent: %q, %v", out, err)
		}
	}
}

// Un model lent que va acabant passos continua; si s'encalla, es talla.
func TestWindTurnClockOnlyCutsATurnThatStopsAdvancing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		withFastWindClock(t, 120*time.Millisecond)
		ctx, cancel := withWindTurnClock(context.Background())
		defer cancel()
		step, stop := context.WithTimeout(ctx, time.Hour)
		defer stop()
		for range 5 {
			time.Sleep(90 * time.Millisecond)
			windClockProgress(step)
		}
		if err := ctx.Err(); err != nil {
			t.Fatalf("a slow but advancing turn was cut: %v", err)
		}
		time.Sleep(150 * time.Millisecond)
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Fatalf("a stuck turn went on: %v", ctx.Err())
		}
	})
}
