package tui

import (
	"strings"
	"testing"
)

// Una traducció a mitges no fa cap error: només et deixa mitja pantalla en
// l'idioma que no toca. Els dos diccionaris han de tenir les mateixes claus.
func TestDiccionarisAmbLesMateixesClaus(t *testing.T) {
	for k := range catala {
		if _, ok := angles[k]; !ok {
			t.Errorf("%q només és al català", k)
		}
	}
	for k := range angles {
		if _, ok := catala[k]; !ok {
			t.Errorf("%q només és a l'anglès", k)
		}
	}
	for nom, d := range diccionaris {
		for k, v := range d {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s: %q és buida", nom, k)
			}
		}
	}
}
