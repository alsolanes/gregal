package web

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func specNamed(n string, size int) llm.ToolSpec {
	return llm.ToolSpec{Name: n, Description: "Does " + n + ". " + strings.Repeat("More detail. ", size), Parameters: map[string]any{"type": "object"}}
}

func TestToolLoaderLoadsAndRejectsOnce(t *testing.T) {
	_, def := deferWindSpecs([]llm.ToolSpec{specNamed("read", 1), specNamed("browser", 3)})
	l := newWindToolLoader(def)
	// Crida sense carregar: no s'executa i torna la definició, un cop.
	msg, ok := l.Needs("browser")
	if !ok || !strings.Contains(msg, `"name":"browser"`) {
		t.Fatalf("needs: %v %q", ok, msg)
	}
	if _, ok := l.Needs("browser"); ok {
		t.Fatal("la segona crida ja ha de passar")
	}
	if _, ok := l.Needs("read"); ok {
		t.Fatal("una eina de base no es difereix")
	}
	// Carregar-la abans: la crida passa directa.
	l2 := newWindToolLoader(def)
	out := l2.Load(`{"names":["browser","nope","read"]}`)
	if !strings.Contains(out, `"name":"browser"`) || !strings.Contains(out, "nope: unknown") || !strings.Contains(out, "read: already") {
		t.Fatalf("load: %s", out)
	}
	if _, ok := l2.Needs("browser"); ok {
		t.Fatal("carregada: no s'ha de tornar a rebutjar")
	}
}
