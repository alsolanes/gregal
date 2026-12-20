package web

import (
	"os"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

// Un encàrrec que ha mirat una captura (read_image) es desa amb el content en
// parts: s'ha de poder tornar a llegir, o el segon pla no arrenca mai.
func TestEncarrecWithAScreenshotLoadsBack(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	rec := &windEncarrecRec{ID: "enc-imatge1", Wind: "xaloc", Thread: "company-xaloc", Goal: "fes una web", State: encRunning,
		Hist: []llm.Message{{Role: "user", Content: "fes una web"},
			{Role: "tool", ToolCallID: "c1", Content: "captura", Images: []string{"data:image/png;base64,AAAA"}}},
		Created: time.Now().UTC()}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	got := s.loadEncarrec(rec.ID)
	if got == nil || len(got.Hist) != 2 || len(got.Hist[1].Images) != 1 || got.Hist[1].Content != "captura" {
		t.Fatalf("l'encàrrec amb una imatge no es torna a llegir: %+v", got)
	}
}

// Si tot i així no es pot llegir, el vent no queda «treballant» per sempre:
// es treu la marca i el fil ho diu.
func TestUnloadableEncarrecReleasesTheWind(t *testing.T) {
	s := decisionServer(t, encarrecModel(t))
	wind, _ := s.winds.ByID("xaloc")
	rec := &windEncarrecRec{ID: "enc-trencat1", Wind: wind.ID, Thread: s.windSessionName(wind.ID), Goal: "fes una web", State: encRunning, Created: time.Now().UTC()}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	e := &windEncarrec{s: s, r: rec}
	windEncarrecsLive.Store(encarrecLiveKey(s, wind.ID), e)
	_ = os.WriteFile(s.encarrecPath(rec.ID), []byte("{trencat"), 0o600)
	if s.runningEncarrecFor(wind.ID) == nil {
		t.Fatal("abans de provar-ho, l'encàrrec consta en marxa")
	}
	if run := s.startEncarrecRun(t.Context(), rec.ID, ""); run != nil {
		t.Fatal("un encàrrec il·legible no ha de córrer")
	}
	if s.runningEncarrecFor(wind.ID) != nil {
		t.Fatal("el vent havia de quedar lliure")
	}
	if th := threadText(s); !strings.Contains(th, s.tr("No he pogut continuar l'encàrrec", "I couldn't carry on with the task")) {
		t.Fatalf("el fil havia de dir que no ha pogut continuar:\n%s", th)
	}
}
