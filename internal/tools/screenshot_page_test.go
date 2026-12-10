package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// target page només obre pàgines d'aquesta màquina: una web de fora és
// feina de l'eina browser, que en demana permís per lloc.
func TestPageTargetNomesLocal(t *testing.T) {
	for _, u := range []string{"http://localhost:3000/", "http://127.0.0.1:8080/x", "http://app.localhost/", "http://[::1]:5173/"} {
		if _, atura, err := pageTarget(ScreenshotArgs{URL: u}); err != nil {
			t.Errorf("%s: %v", u, err)
		} else {
			atura()
		}
	}
	for _, u := range []string{"https://example.com/", "http://192.168.1.10/", "file:///etc/passwd", "localhost:3000"} {
		if _, _, err := pageTarget(ScreenshotArgs{URL: u}); err == nil {
			t.Errorf("%s s'hauria de refusar", u)
		}
	}
}

// Un fitxer es serveix des de la seva carpeta; una carpeta, pel seu index.html.
func TestPageTargetServeixElFitxer(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := pageTarget(ScreenshotArgs{Path: dir}); err == nil || !strings.Contains(err.Error(), "index.html") {
		t.Fatalf("una carpeta sense index.html ha de dir-ho: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "joc.html"), []byte("<p>hola</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	u, atura, err := pageTarget(ScreenshotArgs{Path: filepath.Join(dir, "joc.html")})
	if err != nil {
		t.Fatal(err)
	}
	defer atura()
	if !strings.HasPrefix(u, "http://127.0.0.1:") || !strings.HasSuffix(u, "/joc.html") {
		t.Fatalf("url %q", u)
	}
	resp, err := cdpHTTP.Get(u)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("no se serveix: %v", err)
	}
	_ = resp.Body.Close()
}
