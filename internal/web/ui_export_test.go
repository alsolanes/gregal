package web

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestUIStaticCacheIsScopedToCurrentVersion(t *testing.T) {
	first := fstest.MapFS{"app/a.js": {Data: []byte("v1")}}
	second := fstest.MapFS{"app/a.js": {Data: []byte("v2")}}
	if uiDigest(nil, first) == uiDigest(nil, second) || uiDigest(nil, first) == uiDigest([]byte("v2"), first) {
		t.Fatal("modifying a module or just the HTML must invalidate the build")
	}
	if linkedUI() == "" {
		t.Fatal("incomplete embedded assets")
	}
	s, _ := companionTestServer(t)
	h := s.Hub().mux()
	query := "?fgv=" + newUIBuild().version
	for path, immutable := range map[string]bool{
		"/app/rail.js" + query: true, "/app/rail.css" + query: true,
		"/app/rail.js": false, "/app/rail.js?fgv=old": false,
		"/app/rail.js" + query + "&other=1": false, "/vents/" + query: false, "/": false,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		cache := rec.Header().Get("Cache-Control")
		if rec.Code != 200 || strings.Contains(cache, "immutable") != immutable ||
			immutable && !strings.Contains(cache, "private") || !immutable && !strings.Contains(cache, "no-cache") {
			t.Errorf("%s → %d, cache=%q", path, rec.Code, cache)
		}
	}
}

// La web exportada per a l'escriptori és, fitxer a fitxer, la que serveix el servidor.
func TestExportUIMatchesWhatTheServerServes(t *testing.T) {
	dir := t.TempDir()
	if err := ExportUI(dir, "v9.9.9"); err != nil {
		t.Fatal(err)
	}
	info := readUIInfo(t, dir)
	s, _ := companionTestServer(t)
	h := s.Hub().mux()
	get := func(p string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != 200 {
			t.Fatalf("%s: %d", p, rec.Code)
		}
		return rec.Body.String()
	}
	file := func(rel string) string {
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if file("index.html") != get("/") || file("vents.html") != get("/vents/") {
		t.Fatal("les pàgines exportades no són les que serveix el servidor")
	}
	if !strings.Contains(file("index.html"), "?fgv="+info.UI) {
		t.Error("la pàgina no porta la versió dels fitxers")
	}
	n := 0
	_ = filepath.WalkDir(filepath.Join(dir, "app"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if got := get("/" + rel); got != file(rel) {
			t.Errorf("%s no és el que serveix el servidor", rel)
		}
		n++
		return nil
	})
	if n < 10 || file("app/i18n-boot.js") == "" {
		t.Fatalf("només %d fitxers a app/", n)
	}
}

func readUIInfo(t *testing.T, dir string) UIInfo {
	t.Helper()
	var info UIInfo
	raw, _ := os.ReadFile(filepath.Join(dir, "ui.json"))
	if err := json.Unmarshal(raw, &info); err != nil || info.Gregal != "v9.9.9" || info.Protocol != APIProtocol || info.UI == "" {
		t.Fatalf("ui.json: %s %v", raw, err)
	}
	return info
}
