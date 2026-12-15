package web

import (
	"slices"
	"testing"
)

func TestRecoverPosterProgramme(t *testing.T) {
	brief := "Programa de «Nits al pati». 8 de juliol. 19 h Obertura, 19.30 h Coral de l’Estany, 21 h Mar Serra i 23 h Els Satèl·lits. Entrada lliure. Sense imatge."
	want := []string{"Obertura | 19 h", "Coral de l’Estany | 19.30 h", "Mar Serra | 21 h", "Els Satèl·lits | 23 h"}
	for _, items := range [][]string{nil, {"Mar Serra | 23 h", "Els Satèl·lits | 21 h"}} {
		p := posterPlan{Title: "Nits al pati", Items: items}
		p.keepAgenda(brief)
		if !slices.Equal(p.Items, want) {
			t.Fatalf("expected a complete set, got %+v", p.Items)
		}
	}
	if got := agendaItems("18:00 — Doors open\n20:30 — String quartet"); !slices.Equal(got, []string{"Doors open | 18:00", "String quartet | 20:30"}) {
		t.Errorf("unexpected line-up: %v", got)
	}
	for _, input := range []string{"Obert de 10 h a 15 h", "19.30 h, 21 h", "De 19:00 a 21:00 i de 22:00 a 23:00", "Cafè 2.50 €, te 1.80 €", "A les 19 h comença el concert. A les 20 h ja haurà acabat."} {
		if items := agendaItems(input); items != nil {
			t.Errorf("ambiguous %q: %v", input, items)
		}
	}
}
