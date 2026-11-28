package telegram

import (
	"strings"
	"testing"
)

func TestHTMLDelModelSEscapa(t *testing.T) {
	out := md2html("<script>alert(1)</script> **ok**")
	if strings.Contains(out, "<script>") {
		t.Fatalf("HTML cru del model: %q", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") || !strings.Contains(out, "<b>ok</b>") {
		t.Fatalf("escapament: %q", out)
	}
}

func TestTruncatNoTrenquaEtiquetes(t *testing.T) {
	s := "<b>" + strings.Repeat("a", 100) + "</b> cua"
	out := truncHTML(s, 20)
	if strings.Contains(out, "<b") && !strings.Contains(out, ">") {
		t.Fatalf("etiqueta partida: %q", out)
	}
	if !strings.Contains(out, "…") {
		t.Fatalf("hauria de contenir …: %q", out)
	}
	if strings.Count(out, "<b>") != strings.Count(out, "</b>") {
		t.Fatalf("etiquetes desequilibrades: %q", out)
	}
	// Les entitats no es parteixen.
	s2 := "abc &amp; " + strings.Repeat("x", 50)
	out2 := truncHTML(s2, 6)
	if strings.Contains(out2, "&am") && !strings.Contains(out2, "&amp;") {
		t.Fatalf("entitat partida: %q", out2)
	}
}
