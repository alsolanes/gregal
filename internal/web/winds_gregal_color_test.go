package web

import (
	"testing"

	"gregal/internal/companion"
)

// El Gregal que encara té el color per defecte d'abans (el groc daurat) passa
// al blau de la marca; el que té un color triat, el conserva.
func TestGregalDefaultColourFollowsTheBrand(t *testing.T) {
	s := remindTestServer(t)
	if _, err := s.winds.SaveNew(companion.Wind{Name: "Gregal", Color: "#ffc857"}, gregalWindID); err != nil {
		t.Fatal(err)
	}
	w, ok := s.ensureGregalWind()
	if !ok || w.Color != capColor {
		t.Fatalf("el color per defecte vell no s'ha migrat: %q", w.Color)
	}
	w.Color = "#D98B6A"
	if _, err := s.winds.Save(w); err != nil {
		t.Fatal(err)
	}
	if w, _ = s.ensureGregalWind(); w.Color != "#D98B6A" {
		t.Fatalf("un color triat s'ha canviat: %q", w.Color)
	}
}
