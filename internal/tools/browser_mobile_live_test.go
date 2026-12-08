package tools

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// screenshot mobile:true mostra la pàgina a 390 px i diu què sobresurt, i
// després el navegador torna a la mida normal.
func TestLiveBrowserMobileScreenshot(t *testing.T) {
	if os.Getenv("GREGAL_LIVE_BROWSER") == "" {
		t.Skip("sense GREGAL_LIVE_BROWSER=1")
	}
	if BrowserExecutable() == "" {
		t.Skip("cap Chrome/Edge a la màquina")
	}
	t.Setenv("GREGAL_BROWSER_HEADLESS", "1")
	t.Setenv("GREGAL_BROWSER_PROFILE", t.TempDir())
	defer CloseBrowser()
	pages := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width"><body style="margin:0">` + pages[r.URL.Path]))
	}))
	defer srv.Close()
	page := func(name, body string) string {
		pages["/"+name] = body
		return srv.URL + "/" + name
	}
	if _, _, err := BrowserAction(nil, "open", map[string]any{"url": page("ample.html", `<div class="taula" style="width:600px">ample</div>`)}); err != nil {
		t.Fatal(err)
	}
	txt, imgs, err := BrowserAction(nil, "screenshot", map[string]any{"mobile": true})
	if err != nil || len(imgs) != 1 {
		t.Fatalf("captura mòbil: %v %d", err, len(imgs))
	}
	if !strings.Contains(txt, "390 px") || !strings.Contains(txt, "OVERFLOW") || !strings.Contains(txt, "div.taula") {
		t.Fatalf("havia de dir que div.taula sobresurt a 390 px: %s", txt)
	}
	w, _, err := BrowserAction(nil, "eval", map[string]any{"js": "'w=' + innerWidth"})
	if err != nil || strings.Contains(w, "w=390") {
		t.Fatalf("després de la captura el navegador ha de tornar a la seva mida, innerWidth=%s %v", w, err)
	}
	if _, _, err := BrowserAction(nil, "open", map[string]any{"url": page("be.html", `<div style="max-width:100%">bé</div>`)}); err != nil {
		t.Fatal(err)
	}
	txt, _, err = BrowserAction(nil, "screenshot", map[string]any{"width": 360})
	if err != nil || !strings.Contains(txt, "360 px") || !strings.Contains(txt, "nothing overflows") {
		t.Fatalf("una pàgina que cap no ha de sobresortir: %v %s", err, txt)
	}
}
