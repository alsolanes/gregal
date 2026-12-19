package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
)

// Les decisions resoltes fa temps s'esborren en llistar; les pendents i les
// resoltes de fa poc es queden.
func TestOldResolvedDecisionsArePruned(t *testing.T) {
	d := &decisionDir{dir: t.TempDir()}
	now := time.Now()
	vella := now.Add(-decisionKeep - time.Hour).UnixMilli()
	recs := []*windDecisionRec{
		{windAskReq: windAskReq{ID: "wa-vella", State: "approved", ResolvedAt: vella}},
		{windAskReq: windAskReq{ID: "wa-recent", State: "rejected", ResolvedAt: now.Add(-time.Hour).UnixMilli()}},
		{windAskReq: windAskReq{ID: "wa-pendent", State: "pending"}},
	}
	for _, r := range recs {
		if err := d.save(r); err != nil {
			t.Fatal(err)
		}
	}
	// Una pendent no es poda mai, per vell que sigui el fitxer.
	antic := now.Add(-2 * decisionKeep)
	if err := os.Chtimes(filepath.Join(d.dir, "wa-pendent.json"), antic, antic); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range d.list() {
		ids = append(ids, r.ID)
	}
	got := strings.Join(ids, " ")
	if strings.Contains(got, "wa-vella") || !strings.Contains(got, "wa-recent") || !strings.Contains(got, "wa-pendent") {
		t.Fatalf("llista després de podar: %q", got)
	}
	if _, err := os.Stat(filepath.Join(d.dir, "wa-vella.json")); !os.IsNotExist(err) {
		t.Fatalf("el fitxer de la decisió vella encara hi és: %v", err)
	}
}

// Delegar una feina a un vent que té un encàrrec en segon pla no li obre un
// torn nou (que cancel·laria l'encàrrec): torna un error que ho explica.
func TestDelegateDoesNotCancelABackgroundTask(t *testing.T) {
	s := remindTestServer(t)
	var wind companion.Wind
	all, err := s.winds.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range all {
		if w.Name == "Xaloc" {
			wind = w
		}
	}
	if wind.ID == "" {
		t.Fatal("no hi ha el vent de prova")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tctx, done := s.beginWindTurn("wind", wind.ID, ctx)
	defer done()
	key := encarrecLiveKey(s, wind.ID)
	windEncarrecsLive.Store(key, &windEncarrec{s: s, r: &windEncarrecRec{ID: "enc-prova", Wind: wind.ID, State: encRunning}})
	defer windEncarrecsLive.Delete(key)

	_, _, err = s.windDelegate(context.Background(), wind, "mira això", companion.Wind{ID: gregalWindID, Name: "Gregal"})
	if err == nil || !strings.Contains(err.Error(), "busy with a background task") {
		t.Fatalf("la delegació havia de dir que el vent està ocupat: %v", err)
	}
	if tctx.Err() != nil {
		t.Fatal("la delegació ha cancel·lat el torn de l'encàrrec")
	}
}
