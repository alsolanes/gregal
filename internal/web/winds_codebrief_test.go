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

// Asking for a thing by its name ("a minigolf") is asking to build it: the rules
// never depend on the words of the message.
func TestBuildingRulesDoNotDependOnTheWords(t *testing.T) {
	s := &Server{cwd: t.TempDir()}
	for _, msg := range []string{"Fes-me un minigolf", "Make me a puzzle game", "Què puc fer per sopar?"} {
		if !strings.Contains(s.projectBrief(s.cwd, msg), "BUILDING websites, games or software") {
			t.Errorf("%q changes the instructions", msg)
		}
	}
}
