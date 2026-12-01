package web

import (
	"strings"
	"testing"
)

// «Fes una web X» és fer-la sencera, provar-la i ensenyar-la en un enllaç
// privat sense anar demanant permís; només fer-la pública és decisió de la
// persona. Abans el brief manava parar cada torn en una «primera versió».
func TestWindCodeBriefFinishesAndShowsWithoutAsking(t *testing.T) {
	for _, want := range []string{"FINISH what was asked", "publish {dir, title} WITHOUT name", "PUBLIC only when they ask"} {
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
