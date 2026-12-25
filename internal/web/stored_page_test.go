package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestPublishedPageKeepsWhatItSavesOnTheVisitorsDevice(t *testing.T) {
	r := newWebsRig(t, "")
	open := func(name, dest string) (string, string) {
		p := r.do("", "GET", "http://gregal.test/w/"+name+"/", "", func(q *http.Request) { q.Header.Set("Sec-Fetch-Dest", dest) })
		if p.Code != 200 {
			t.Fatalf("%s: %d", name, p.Code)
		}
		return p.Body.String(), p.Header().Get("Content-Security-Policy")
	}
	r.publish("anna", "torns", `<title>Torns & "més" </title><p>Hola</p><script>localStorage.setItem("a", 1)</script>`, "public", 200)
	r.publish("anna", "forn", `<title>Forn</title><script>console.log(1)</script>`, "public", 200)

	page, csp := open("torns", "document")
	if strings.Contains(page, "Hola") || !strings.Contains(page, `"gregal_site:/w/torns"`) || !strings.Contains(page, "<title>Torns &amp; &#34;més&#34;</title>") {
		t.Fatalf("top page: %s", page)
	}
	if strings.Contains(csp, "sandbox") || !strings.Contains(csp, "script-src 'nonce-") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("top policy: %s", csp)
	}
	// The site itself keeps its opaque origin, framed or without the header.
	for _, dest := range []string{"iframe", ""} {
		if page, csp = open("torns", dest); !strings.Contains(page, "Hola") || !strings.Contains(csp, "sandbox") || strings.Contains(csp, "allow-same-origin") {
			t.Fatalf("%q: %s %s", dest, csp, page)
		}
	}
	// Nothing to keep: no frame.
	if page, csp = open("forn", "document"); !strings.Contains(csp, "sandbox") || strings.Contains(page, "gregal_site:") {
		t.Fatalf("plain site: %s", page)
	}
}
