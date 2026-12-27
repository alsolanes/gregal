package tools

import (
	"bytes"
	"context"
	"image/jpeg"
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
	card := `<div style="overflow-x:clip;display:flex"><div style="flex:none;width:345px">Nom</div><span class="preu" style="min-width:0;white-space:nowrap">12,50 €</span></div>`
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": page("card.html", card)}); err != nil {
		t.Fatal(err)
	}
	txt, _, err = BrowserAction(t.Context(), "screenshot", map[string]any{"width": 360})
	if err != nil || !strings.Contains(txt, "span.preu") {
		t.Fatalf("missed text beyond the viewport in a shrinking flex item: %v %s", err, txt)
	}
	menu := strings.Repeat("<p>Navigation item</p>", 18) + "<main>Filtered results</main>"
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": page("menu.html", menu)}); err != nil {
		t.Fatal(err)
	}
	txt, _, err = BrowserAction(t.Context(), "batch", map[string]any{"steps": []any{map[string]any{"action": "read"}}})
	if err != nil || !strings.Contains(txt, "Filtered results") {
		t.Fatalf("batch read cut off after the header: %v %s", err, txt)
	}
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": page("joc.html", `<div style="height:710px">Joc</div>`)}); err != nil {
		t.Fatal(err)
	}
	shots := &TurnShots{}
	txt, _, err = BrowserAction(WithTurnShots(context.Background(), shots), "screenshot", map[string]any{"width": 360, "height": 654})
	if err != nil || !strings.Contains(txt, "360 px wide × 654 px high") || !strings.Contains(txt, "56 px of vertical scroll") {
		t.Fatalf("cal indicar el desplaçament del joc al visor de Vents: %v %s", err, txt)
	}
	got := shots.Shots()
	if len(got) != 1 {
		t.Fatalf("el xat ha de rebre una captura, en té %d", len(got))
	}
	size, err := jpeg.DecodeConfig(bytes.NewReader(got[0].Image))
	if err != nil || size.Width != 720 || size.Height != 1308 {
		t.Fatalf("la captura del fil ha de ser la que ha comprovat el model: %dx%d %v", size.Width, size.Height, err)
	}
	txt, _, err = BrowserAction(t.Context(), "screenshot", map[string]any{"width": 360})
	if err != nil || !strings.Contains(txt, "0 px of vertical scroll") {
		t.Fatalf("sense alçada explícita el joc hi cap: %v %s", err, txt)
	}
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": page("llarga.html", `<body style="margin:0"><div style="height:1200px">Dalt</div><div style="height:654px;background:#00f">Baix</div>`)}); err != nil {
		t.Fatal(err)
	}
	lower := &TurnShots{}
	txt, _, err = BrowserAction(WithTurnShots(context.Background(), lower), "screenshot", map[string]any{"width": 360, "height": 654, "y": 1200})
	if err != nil || !strings.Contains(txt, "image starts at y=1200") || len(lower.Shots()) != 1 {
		t.Fatalf("a phone screenshot must reach below the fold: %v %s", err, txt)
	}
	img, err := jpeg.Decode(bytes.NewReader(lower.Shots()[0].Image))
	if err != nil {
		t.Fatal(err)
	}
	if r, _, b, _ := img.At(360, 1000).RGBA(); b < 0xe000 || r > 0x2000 {
		t.Fatalf("the image is not the lower part of the page: r=%x b=%x", r, b)
	}
	// On a computer too: what lies below the fold is not in the image.
	if _, _, err := BrowserAction(t.Context(), "open", map[string]any{"url": page("tauler.html", `<body style="margin:0"><div style="height:5000px">Tauler</div>`)}); err != nil {
		t.Fatal(err)
	}
	txt, _, err = BrowserAction(t.Context(), "screenshot", map[string]any{})
	if err != nil || !strings.Contains(txt, "px high") || !strings.Contains(txt, "px of vertical scroll") || strings.Contains(txt, " 0 px of vertical scroll") {
		t.Fatalf("a plain screenshot must say how much is below the fold: %v %s", err, txt)
	}
}
