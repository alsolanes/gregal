package agent

import (
	"strings"
	"testing"
)

// Una correcció enviada a mig torn sobre una cosa ja feta s'ha d'aplicar al
// que ja existeix: la guia ho diu, i no prohibeix tocar la feina feta.
func TestGuiaInterjeccioCorrectionFixesDoneWork(t *testing.T) {
	g := GuiaInterjeccio("Que siguin vegetarianes")
	for _, want := range []string{"Que siguin vegetarianes", "fix that output", "say what you changed"} {
		if !strings.Contains(g, want) {
			t.Fatalf("la guia no diu %q:\n%s", want, g)
		}
	}
	if strings.Contains(g, "Do not redo work that is already done") {
		t.Fatalf("la frase que feia ignorar les correccions hi és encara:\n%s", g)
	}
}
