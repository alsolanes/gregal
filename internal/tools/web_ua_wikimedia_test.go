package tools

import "testing"

// La Viquipèdia i Commons tornen 429 a un navegador fals: sense un agent que
// s'identifiqui no hi havia foto principal de l'article i les cerques de
// fotos sortien buides o amb una foto qualsevol.
func TestUAForWikimediaIdentifiesTheApp(t *testing.T) {
	for _, h := range []string{"en.wikipedia.org", "ca.wikipedia.org", "commons.wikimedia.org", "upload.wikimedia.org", "en.m.wikipedia.org:443", "wikipedia.org"} {
		if got := uaFor(h); got != apiUA {
			t.Errorf("uaFor(%q) = %q, want the app's own agent", h, got)
		}
	}
	for _, h := range []string{"example.com", "notwikipedia.org", "wikipedia.org.evil.example"} {
		if got := uaFor(h); got != webUA {
			t.Errorf("uaFor(%q) = %q, want the browser agent", h, got)
		}
	}
}
