package agent

import (
	"strings"
	"testing"
)

// Vist amb el model real: el torn s'acaba i el que arriba a la pantalla és
// l'XML d'una crida que el client no ha reconegut com a tal.
func TestTreuLaCridaDEinaEscritaComAText(t *testing.T) {
	cru := "El PATH no s'ha afegit bé a la subshell. Ho refaig i creo el `go.mod`.\n\n" +
		"<tool_call>\n<function=write>\n<parameter=path>\n/tmp/x/go.mod\n</parameter>\n" +
		"<parameter=content>\nmodule notes\n</parameter>\n</function>\n</tool_call>"
	net, hiEra := SenseEinaText(cru)
	if !hiEra {
		t.Fatal("no ha vist la crida escrita com a text")
	}
	if strings.Contains(net, "<tool_call") || strings.Contains(net, "<function") || strings.Contains(net, "parameter") {
		t.Errorf("queda XML al text:\n%s", net)
	}
	// La frase d'abans sí que val la pena ensenyar-la.
	if !strings.Contains(net, "Ho refaig") {
		t.Errorf("s'ha menjat el text de debò:\n%s", net)
	}
}
