package web

import (
	"context"
	"errors"

	"testing"
	"time"
)

// Un run que no dona senyals de vida s'ha de tallar: si el proveïdor penja,
// no podem esperar els 45 minuts.
func TestVigilaEstancTallaaSenseProgres(t *testing.T) {
	ctx, _, atura := vigilaEstanc(context.Background(), 80*time.Millisecond)
	defer atura()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("el gos guardià no ha tallat un run sense progrés")
	}
	if !errors.Is(context.Cause(ctx), errTeamEstancat) {
		t.Fatalf("el motiu hauria de ser estancament, i és %v", context.Cause(ctx))
	}
}

// Mentre arribin senyals de progrés, el run ha de poder durar molt més que el
// llindar d'estancament: una feina llarga i productiva no mor pel rellotge.
func TestVigilaEstancDeixaViureUnaFeinaLlarga(t *testing.T) {
	ctx, toc, atura := vigilaEstanc(context.Background(), 120*time.Millisecond)
	defer atura()
	fi := time.Now().Add(600 * time.Millisecond)
	for time.Now().Before(fi) {
		toc()
		time.Sleep(20 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatalf("no havia de tallar-se mentre hi ha progrés: %v", context.Cause(ctx))
	}
}
