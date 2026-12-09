package web

import (
	"testing"
	"time"
)

// Els encàrrecs duradors surten al tauler amb la forma de les feines: fil
// «wind:<id>» (per obrir el xat del vent) i l'estat que entén l'app.
func TestEncarrecsLandOnTheBoard(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	rec := &windEncarrecRec{ID: "enc-prova", Owner: s.remindOwner(), Wind: "marinada",
		Goal: "Fes-me una web per a la botiga", State: encRunning, Steps: 12,
		Created: time.Now().Add(-time.Hour), Updated: time.Now()}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	out := s.encarrecSummaries()
	if len(out) != 1 {
		t.Fatalf("esperava un encàrrec al tauler, n'hi ha %d", len(out))
	}
	got := out[0]
	if got.Thread != "wind:marinada" {
		t.Fatalf("fil: %q", got.Thread)
	}
	if got.Status != "running" {
		t.Fatalf("estat: %q", got.Status)
	}
	if got.Task == "" || got.ID != "enc-enc-prova" {
		t.Fatalf("tasca o id: %+v", got)
	}
	// En espera també és «en marxa» (l'app la pinta a «ara»), i en acabar, «done».
	rec.State = encWaiting
	_ = s.saveEncarrec(rec)
	if st := s.encarrecSummaries()[0].Status; st != "running" {
		t.Fatalf("esperant una decisió: %q", st)
	}
	rec.State = encDone
	_ = s.saveEncarrec(rec)
	if st := s.encarrecSummaries()[0].Status; st != "done" {
		t.Fatalf("acabat: %q", st)
	}
}
