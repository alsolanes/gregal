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
	for _, u := range []string{"https://example.com/", "http://10.0.0.5/", "file:///etc/passwd", "localhost:3000"} {
		if _, _, err := pageTarget(ScreenshotArgs{URL: u}); err == nil {
			t.Errorf("%s s'hauria de refusar", u)
		}
	}
}

func TestScreenshotPageRetriesOnlyOwnBlockedPort(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<title>Prova</title>"), 0600); err != nil {
		t.Fatal(err)
	}
	old := launchPageChrome
	t.Cleanup(func() { launchPageChrome = old })
	const blocked = "net::ERR_UNSAFE_PORT"
	for _, tt := range []struct {
		url      string
		failures []string
		tries    int
		ok       bool
	}{
		{"", []string{blocked}, 2, true},
		{"", []string{blocked, blocked, blocked}, 3, false},
		{"http://127.0.0.1:1723/", []string{blocked}, 1, false},
		{"", []string{"net::ERR_CONNECTION_REFUSED"}, 1, false},
	} {
		f := newFakeCDP(t)
		t.Cleanup(f.srv.Close)
		f.mu.Lock()
		f.navErrors = tt.failures
		f.mu.Unlock()
		tries := 0
		launchPageChrome = func() (*Browser, func(), error) {
			tries++
			b, err := attachCDP(strings.TrimPrefix(f.srv.URL, "http://"))
			if err != nil {
				return nil, nil, err
			}
			return b, b.Close, nil
		}
		out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, URL: tt.url, Width: 390})
		if tries != tt.tries || (err == nil) != tt.ok || (len(imgs) == 1) != tt.ok || (out != "") != tt.ok {
			t.Errorf("%+v: %d attempts, %d images, %v, %s", tt, tries, len(imgs), err, out)
		}
	}
}

func TestPageTestOnlyOnLocalHarnessNames(t *testing.T) {
	for _, name := range []string{"test.html", "qa.html", "game.test.html", "creator_test.html", "smoke-test.html", "tests.html?run=1"} {
		if !IsPageTest("http://localhost:9000/" + name) {
			t.Error(name)
		}
	}
	for _, name := range []string{"contest.html", "testament.html", "index.html?q=test.html", "test/index.html", "index.html#test"} {
		if IsPageTest("http://localhost:9000/" + name) {
			t.Error(name)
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

func TestVisualPageConfirmsLocalDocument(t *testing.T) {
	f := newFakeCDP(t)
	defer f.srv.Close()
	b, err := attachCDP(strings.TrimPrefix(f.srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, n := range []string{"https://example.test/other", "about:blank", "file:///local.html", "ftp://localhost/file"} {
		f.mu.Lock()
		f.url = n
		f.mu.Unlock()
		const target = "http://127.0.0.1:8080/"
		text, imgs, err := pageReport(b, ScreenshotArgs{URL: target}, target, []int{390, 1280})
		if err == nil || text != "" || len(imgs) != 0 {
			t.Fatal("unconfirmed preview accepted")
		}
	}
}

func TestPageReportTemporaryOrigin(t *testing.T) {
	const origin = "http://127.0.0.1:43393"
	const doc = origin + "/index.html"
	const body = "Uncaught Error at " + origin + "/app.js:14. Missing " + origin + "/assets/icon.png and http://127.0.0.1:433930/different"
	if s := pagePreviewReport(ScreenshotArgs{Path: "index.html"}, doc, body); s != "Uncaught Error at ./app.js:14. Missing ./assets/icon.png and http://127.0.0.1:433930/different" {
		t.Error(s)
	}
	if s := pagePreviewReport(ScreenshotArgs{URL: doc}, doc, body); s != body {
		t.Error(s)
	}
}
