package agent

import (
	"strings"
	"testing"
)

func TestSmallTalkNoTocaFeina(t *testing.T) {
	// Tot això TÉ feina a fer: ha d'anar a l'agent, mai a la via ràpida.
	feina := []string{
		"", "   ", "hola, resumeix el document", "hola i adeu",
		"hol", "holaaa", "fes una web amb three.js",
		"què diu el document?", "llegeix main.go",
		"gràcies per res, ara esborra-ho tot",
		"ok, executa el pla", "bon dia, com puc compilar?",
		strings.Repeat("hola ", 10),
		"hola\nadeu",
	}
	for _, text := range feina {
		if _, ok := SmallTalk(text, false); ok {
			t.Fatalf("%q té feina: no pot ser cortesia", text)
		}
	}
}
