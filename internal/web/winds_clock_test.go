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

// Cada ronda d'auto-continuació té el seu temps: tres rondes de 80 ms no
// vencen un límit de 120 ms per ronda.
func TestWindTurnClockRestartsEachRound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		withFastWindClock(t, 120*time.Millisecond)
		ctx, cancel := withWindTurnClock(context.Background())
		defer cancel()
		for round := 0; round < 3; round++ {
			windClockNewRound(ctx)
			time.Sleep(80 * time.Millisecond)
			if err := ctx.Err(); err != nil {
				t.Fatalf("ronda %d: el temps no s'ha reiniciat: %v", round, err)
			}
		}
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
