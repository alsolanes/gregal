package web

import "testing"

// Una vigilància sense novetats respon «(res)», però sovint amb una frase
// davant: el text sencer, amb el «(res)» literal, entrava a qualsevol
// conversa oberta del vent.
func TestJobOutputSilentWithTrailingMarker(t *testing.T) {
	for _, out := range []string{
		"(res)",
		"  (res).  ",
		"He mirat les novetats del model i no n'hi ha cap de nova.\n(res)",
		"Avui no hi ha res que valgui la pena. (res)",
		"",
	} {
		if !jobOutputSilent(out) {
			t.Errorf("hauria de ser silenci: %q", out)
		}
	}
	for _, out := range []string{
		"Ha sortit la versió 4 del model: [notes](https://example.org/notes).",
		"El preu ha baixat a 329 € (res de nou a la resta de botigues, però aquesta sí).",
	} {
		if jobOutputSilent(out) {
			t.Errorf("no és silenci: %q", out)
		}
	}
}
