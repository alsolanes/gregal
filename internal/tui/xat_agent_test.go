package tui

import "testing"

// El prompt de xat i de consulta diu "POTS llegir amb read/glob/grep". Perquè
// sigui veritat, tots dos han de passar per l'agent, que és l'única via que
// porta `tools` (la política ja hi denega escriure). Abans anaven per
// ChatStream i DeepSeek, sense esquema, escrivia la crida en DSML com a text.
func TestXatIConsultaVanPerLAgent(t *testing.T) {
	for _, mode := range []string{"chat", "inspect", "code"} {
		m := planTestModel(t)
		m.mode = mode
		mod, _ := m.submitText("revisa el projecte")
		got := mod.(Model)
		if !got.agentActive {
			t.Fatalf("mode %s: el torn havia d'anar per l'agent (amb eines)", mode)
		}
	}
}
