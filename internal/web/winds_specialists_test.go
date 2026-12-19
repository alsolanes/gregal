package web

import (
	"testing"

	"gregal/internal/companion"
)

func TestMateixaParaula(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"joc", "jocs", true},
		{"web", "webs", true},
		{"game", "games", true},
		{"cuina", "cuines", true},
		{"cuina", "cuiner", true},
		{"recepta", "receptes", true},
		{"regressio", "regressions", true},
		{"programar", "programacio", true},
		{"organitzacio", "organitzar", true},
		{"comprar", "compres", true},
		{"music", "musica", true},
		{"estadistica", "estadistiques", true},
		{"viatge", "viatges", true},
		// Comparteixen 4 lletres però no són la mateixa paraula.
		{"estaria", "estadistica", false},
		{"estat", "estadistica", false},
		{"esta", "estadistica", false},
		{"estas", "estadistica", false},
		{"temps", "temporals", false},
		{"compres", "comparacions", false},
		{"recepta", "recerca", false},
	}
	for _, c := range cases {
		if got := mateixaParaula(c.a, c.b); got != c.want {
			t.Errorf("mateixaParaula(%q, %q) = %v, vull %v", c.a, c.b, got, c.want)
		}
		if got := mateixaParaula(c.b, c.a); got != c.want {
			t.Errorf("mateixaParaula(%q, %q) = %v, vull %v", c.b, c.a, got, c.want)
		}
	}
}

// Una represa d'una recepta («I amb ou, com estaria?») proposava la Lluerna
// («Estadística i regressions») perquè «estaria» i «estadística» comencen igual.
func TestSpecialistsNoConfonenArrelsCurtes(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	winds := []companion.Wind{
		{ID: "lluerna", Name: "Lluerna", Role: "Estadística i regressions"},
		{ID: "llevantada", Name: "Llevantada", Role: "Cuina i receptes"},
	}
	for _, task := range []string{"I amb ou, com estaria?", "Està bé si hi poso ou?", "En quin estat ha de quedar la massa?"} {
		for _, c := range s.rankWindSpecialists(winds, task) {
			if c.Score > 0 {
				t.Errorf("%q: %s puntua %.1f (%v)", task, c.Name, c.Score, c.Why)
			}
		}
	}
	got := s.rankWindSpecialists(winds, "Fes-me una recepta de pa sense blat")
	if got[0].ID != "llevantada" || got[0].Score < 2 {
		t.Fatalf("una recepta és de la Llevantada: %+v", got[0])
	}
	got = s.rankWindSpecialists(winds, "Fes una regressió lineal amb aquestes dades")
	if got[0].ID != "lluerna" || got[0].Score < 2 {
		t.Fatalf("una regressió és de la Lluerna: %+v", got[0])
	}
}
