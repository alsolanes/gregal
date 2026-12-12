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
		"test scripts and checks included"} {
		if !strings.Contains(windCodeBrief, want) {
			t.Fatalf("el brief de construir ha de dir %q", want)
		}
	}
	for _, gone := range []string{"FIRST WORKING VERSION", "STOPS", "publishes only when they say it is ready"} {
		if strings.Contains(windCodeBrief, gone) {
			t.Fatalf("el brief de construir encara fa parar a mitja feina: %q", gone)
		}
	}
	if windAutoContinues < 4 {
		t.Fatalf("una web sencera no hi cap: windAutoContinues=%d", windAutoContinues)
	}
}
