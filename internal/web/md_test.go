package web

import (
	"strings"
	"testing"

	"gregal/internal/tema"
)

// El model no pot injectar HTML, ni escrivint-lo ni amb un enllaç
// javascript: ni amb un estil que no sigui un color.
func TestMarkdownNoDeixaInjectar(t *testing.T) {
	casos := []string{
		`<script>alert(1)</script>`,
		`<img src=x onerror="alert(1)">`,
		`[clica](javascript:alert(1))`,
		`<div style="position:fixed;top:0">tapa-ho tot</div>`,
		"<iframe src=\"http://mal.example\"></iframe>",
	}
	for _, src := range casos {
		got := Markdown(src, tema.Fosc())
		baix := strings.ToLower(got)
		for _, dolent := range []string{"<script", "onerror", "javascript:", "<iframe", "position:fixed"} {
			if strings.Contains(baix, dolent) {
				t.Fatalf("%q ha passat el sanejat amb %q:\n%s", src, dolent, got)
			}
		}
	}
}

// Els enllaços surten amb rel de seguretat i obrint en una pestanya nova.
func TestMarkdownEnllacosSegurs(t *testing.T) {
	got := Markdown("mira [go.dev](https://go.dev/blog)", tema.Fosc())
	if !strings.Contains(got, `href="https://go.dev/blog"`) {
		t.Fatalf("falta l'enllaç:\n%s", got)
	}
	for _, vol := range []string{"nofollow", `target="_blank"`} {
		if !strings.Contains(got, vol) {
			t.Fatalf("l'enllaç ha de portar %s:\n%s", vol, got)
		}
	}
}
