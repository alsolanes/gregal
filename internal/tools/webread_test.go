package tools

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const paginaArticle = `<!doctype html><html><head>
<title>Com funciona el gregal | El Blog</title>
<meta property="og:title" content="Com funciona el gregal">
<meta name="author" content="Usera">
<meta property="article:published_time" content="2026-09-01T10:00:00Z">
<link rel="canonical" href="https://exemple.cat/gregal">
<style>body{}</style><script>var x=1;</script>
</head><body>
<header><a href="/">Inici</a> <a href="/blog">Blog</a></header>
<nav><ul><li><a href="/a">Secció A</a></li><li><a href="/b">Secció B</a></li></ul></nav>
<div class="cookie-banner">Acceptes les galetes? <button>Sí</button></div>
<main>
<article>
<h1>Com funciona el gregal</h1>
<p>El gregal és un agent de programació que viu en un terminal. Aquesta frase és prou llarga per comptar com a paràgraf, amb comes, punts i tot el que cal.</p>
<p>Té eines de lectura i d'escriptura, i un <a href="/docs/pla">mode pla</a> que explora abans d'actuar. També sap <strong>cercar a la web</strong> i llegir pàgines.</p>
<h2>Instal·lació</h2>
<pre><code class="language-sh">go build .
./gregal init</code></pre>
<ul><li>Primer pas de la llista</li><li>Segon pas amb <code>codi</code></li></ul>
<table><tr><th>Eina</th><th>Permís</th></tr><tr><td>read</td><td>allow</td></tr><tr><td>write</td><td>ask</td></tr></table>
<img src="/foto.png" alt="captura">
<p>Un darrer paràgraf que tanca l'article amb prou paraules perquè el lector el consideri contingut de debò i no soroll.</p>
</article>
</main>
<aside class="sidebar"><h3>Relacionats</h3><a href="/x">Un altre article</a><a href="/y">I un altre</a></aside>
<footer>© 2026 El Blog · <a href="/legal">Avís legal</a></footer>
</body></html>`

func TestArticlePublicationNotLastEdit(t *testing.T) {
	base, _ := url.Parse("https://example.org/article")
	const edits = `<meta property="og:updated_time" content="2027-01-01"><meta name="last-modified" content="2027-01-01">`
	for extra, want := range map[string]string{
		`<time datetime="2027-01-01">Edited</time>`:                             "",
		`<meta property="article:published_time" content="2023-01-01">`:         "2023-01-01",
		`<time itemprop="datePublished" datetime="2023-01-01">Published</time>`: "2023-01-01",
	} {
		html := strings.Replace(paginaArticle, `<meta property="article:published_time" content="2026-09-01T10:00:00Z">`, edits+extra, 1)
		if got := ReadableHTML(html, base).Published; got != want {
			t.Errorf("%s: got %q want %q", extra, got, want)
		}
	}
}

func TestReadableArticle(t *testing.T) {
	base, _ := url.Parse("https://exemple.cat/blog/gregal")
	doc := ReadableHTML(paginaArticle, base)
	if doc.Title != "Com funciona el gregal" {
		t.Fatalf("títol: %q", doc.Title)
	}
	if doc.Byline != "Usera" || doc.Published != "2026-09-01" || doc.Canonical != "https://exemple.cat/gregal" {
		t.Fatalf("metadades: %q %q %q", doc.Byline, doc.Published, doc.Canonical)
	}
	md := doc.Markdown
	for _, vol := range []string{"# Com funciona el gregal", "## Instal·lació", "```sh", "./gregal init", "- Primer pas", "`codi`", "| Eina | Permís |", "| read | allow |", "[mode pla](https://exemple.cat/docs/pla)", "**cercar a la web**", "darrer paràgraf"} {
		if !strings.Contains(md, vol) {
			t.Errorf("falta %q a:\n%s", vol, md)
		}
	}
	for _, noVol := range []string{"Secció A", "galetes", "Relacionats", "Avís legal", "var x=1", "foto.png", "captura", "Inici"} {
		if strings.Contains(md, noVol) {
			t.Errorf("soroll %q present a:\n%s", noVol, md)
		}
	}
	if doc.Whole {
		t.Fatal("hauria d'haver trobat el bloc principal")
	}
	if doc.Words < 40 {
		t.Fatalf("poques paraules: %d", doc.Words)
	}
}

func TestParseDuckDuckGo(t *testing.T) {
	src := `<html><body><div class="results">
<div class="result"><h2 class="result__title"><a class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fgithub.com%2Fcharmbracelet%2Fbubbletea&amp;rut=abc">Bubble Tea</a></h2>
<a class="result__snippet" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fgithub.com%2Fcharmbracelet%2Fbubbletea">A powerful little TUI framework</a></div>
<div class="result"><a class="result__a" href="https://example.com/x">Exemple</a><div class="result__snippet">Resum dos</div></div>
</div></body></html>`
	hits, err := parseDuckDuckGo(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 || hits[0].URL != "https://github.com/charmbracelet/bubbletea" || hits[0].Title != "Bubble Tea" ||
		hits[0].Snippet != "A powerful little TUI framework" || hits[1].URL != "https://example.com/x" || hits[1].Snippet != "Resum dos" {
		t.Fatalf("hits: %+v", hits)
	}
}

func TestParseBingRSS(t *testing.T) {
	src := `<?xml version="1.0" encoding="utf-8" ?><rss version="2.0"><channel><title>Bing: q</title>
<item><title>T&amp;1 &lt;b&gt;bold&lt;/b&gt;</title><link>https://a.cat/1</link><description>D1</description></item>
<item><title>T2</title><link>https://b.cat/2</link><description>D2 &amp; més</description></item>
</channel></rss>`
	hits, err := parseBingRSS([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 || hits[0].Title != "T&1 bold" || hits[1].Snippet != "D2 & més" || hits[1].URL != "https://b.cat/2" {
		t.Fatalf("hits: %+v", hits)
	}
}

func TestWebSearchFusionaMotors(t *testing.T) {
	// El SearXNG (principal) no respon: la cerca passa als de reserva,
	// DuckDuckGo i Bing falsos, i en fusiona els resultats.
	WebCacheClear()
	PausesClear()
	t.Cleanup(func() { WebCacheClear(); PausesClear() })
	srv := newFakeSearch(t)
	defer srv.Close()
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(`<rss><channel><item><title>Comú</title><link>https://x.cat/comu</link><description>c</description></item><item><title>Només bing</title><link>https://x.cat/nomes-bing</link></item></channel></rss>`))
	}))
	defer bing.Close()
	t.Setenv("SEARXNG_URL", "http://127.0.0.1:1/searx")
	oldD, oldB := duckduckgoBase, bingBase
	duckduckgoBase, bingBase = srv.URL+"/ddg", bing.URL
	defer func() { duckduckgoBase, bingBase = oldD, oldB }()
	out, err := WebSearch("comu ddg bing", 8)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "via duckduckgo+bing") || !strings.Contains(out, "https://x.cat/nomes-ddg") || !strings.Contains(out, "https://x.cat/nomes-bing") {
		t.Fatalf("fusió: %s", out)
	}
	// El resultat comú (als dos motors) ha de sortir primer.
	if i, j := strings.Index(out, "x.cat/comu"), strings.Index(out, "x.cat/nomes-ddg"); i > j {
		t.Fatalf("ordre: %s", out)
	}
}
