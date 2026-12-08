package web

import (
	"strings"
	"testing"
)

// Una app o una web amb adreces de l'arrel funciona sota el seu prefix.
func TestSiteShimsKeepRootURLsUnderThePrefix(t *testing.T) {
	page := []byte(`<!doctype html><html><head><link rel="stylesheet" href="/estil.css"><script src="/app.js"></script></head>` +
		`<body><a href="/">Inici</a><a href='/carta'>Carta</a><img src="//cdn.example.com/x.png"><a href="https://example.com/a">fora</a>` +
		`<form action="/api/tasques" method="post"></form><img src="foto.png"><a href="/apps/abc/ja">ja</a></body></html>`)
	out := string(injectSiteShims(page, "/apps/abc"))
	for _, want := range []string{
		`href="/apps/abc/estil.css"`, `src="/apps/abc/app.js"`, `href="/apps/abc/"`, `href='/apps/abc/carta'`,
		`action="/apps/abc/api/tasques"`, `src="//cdn.example.com/x.png"`, `href="https://example.com/a"`,
		`src="foto.png"`, `href="/apps/abc/ja"`, `var P="/apps/abc"`, `"localStorage","sessionStorage"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %s a:\n%s", want, out)
		}
	}
	if strings.Contains(out, "/apps/abc/apps/abc") {
		t.Fatalf("prefix doble: %s", out)
	}
	// El shim va al principi del <head>, abans dels scripts de la pàgina.
	if i, j := strings.Index(out, `var P=`), strings.Index(out, `src="/apps/abc/app.js"`); i < 0 || i > j {
		t.Fatalf("el shim ha d'anar abans dels scripts: %s", out)
	}
}

func TestSiteShimsWithTrailingSlashPrefixAndNoPrefix(t *testing.T) {
	page := []byte(`<html><head></head><body><img src="/logo.png"></body></html>`)
	if out := string(injectSiteShims(page, "/w/cafe/")); !strings.Contains(out, `src="/w/cafe/logo.png"`) {
		t.Fatalf("webs amb nom: %s", out)
	}
	if out := string(injectSiteShims(page, "")); out != string(page) {
		t.Fatalf("al seu propi domini no es toca: %s", out)
	}
	// Sense scripts no hi va cap shim (una pàgina de markdown queda sense scripts).
	if out := string(injectSiteShims(page, "/share/x1")); strings.Contains(out, "<script") {
		t.Fatalf("sense scripts no hi ha d'haver shim: %s", out)
	}
	// Un prefix estrany no entra mai dins el JavaScript.
	if out := string(injectSiteShims([]byte(`<head><script></script>`), `/a";alert(1)//`)); strings.Contains(out, "alert") {
		t.Fatalf("prefix insegur: %s", out)
	}
}
