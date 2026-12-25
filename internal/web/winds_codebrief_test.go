package web

import (
	"strings"
	"testing"
)

// «Fes una web X» és fer-la sencera, provar-la i ensenyar-la en un enllaç
// privat sense anar demanant permís; només fer-la pública és decisió de la
// persona. Abans el brief manava parar cada torn en una «primera versió».
func TestWindCodeBriefFinishesAndShowsWithoutAsking(t *testing.T) {
	for _, want := range []string{"FINISH what was asked", "preview:true", "defaults to public", "PUBLIC only when they ask",
		// Un segon vent va reaprofitar i canviar la web d'un altre amb el mateix nom de carpeta.
		"is not the project you made earlier in this conversation", "choose another slug",
		// Els scripts de prova quedaven a la carpeta de treball, fora del projecte.
		"test scripts and checks included",
		// Qualitat abans que pressa, i sense passar per real el que és inventat.
		"Quality matters more than speed", "list in your reply what is invented"} {
		if !strings.Contains(windCodeBrief, want) {
			t.Fatalf("el brief de construir ha de dir %q", want)
		}
	}
	for _, gone := range []string{"FIRST WORKING VERSION", "STOPS", "publishes only when they say it is ready"} {
		if strings.Contains(windCodeBrief, gone) {
			t.Fatalf("el brief de construir encara fa parar a mitja feina: %q", gone)
		}
	}
	if encarrecLegSteps <= windTurnSteps {
		t.Fatal("durable tasks need more steps than ordinary chat")
	}
}

func TestBuildingAGameGetsTheBuildingBrief(t *testing.T) {
	for _, msg := range []string{"Fes-me un joc de plataformes amb una guineu", "Make me a puzzle game"} {
		if codeBriefFor(nil, msg) == "" {
			t.Fatalf("%q no rep les regles de construir", msg)
		}
	}
	if codeBriefFor(nil, "Què puc fer per sopar amb el que tinc a la nevera?") != "" {
		t.Fatal("una pregunta de cuina no és una feina de construir")
	}
}
