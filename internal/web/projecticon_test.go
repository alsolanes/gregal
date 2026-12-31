package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// pngIcon és un PNG de veritat prou petit (mínim PNG d'1×1).
const pngIcon = "\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89"

func iconTestServer(t *testing.T, project string) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	s.mu.Lock()
	s.cwd = project
	s.mu.Unlock()
	iconCache = sync.Map{}
	return s
}

func writeIconFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const androidManifest = `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android">
    <application android:icon="@mipmap/ic_launcher">
    </application>
</manifest>`

// La icona d'Android surt de la densitat més alta que tingui el projecte.
func TestProjectIconAndroidDensity(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "app/src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "app/src/main/res/mipmap-mdpi/ic_launcher.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "app/src/main/res/mipmap-xxxhdpi/ic_launcher.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "mipmap-xxxhdpi/ic_launcher.png") {
		t.Fatalf("volia la densitat més alta, he tingut %+v", got)
	}
}

// Una icona adaptativa (anydpi-v26) es resol pel seu foreground raster.
func TestProjectIconAndroidAdaptive(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "src/main/res/mipmap-anydpi-v26/ic_launcher.xml"),
		`<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@mipmap/ic_launcher_background"/>
    <foreground android:drawable="@mipmap/ic_launcher_foreground"/>
</adaptive-icon>`)
	writeIconFile(t, filepath.Join(root, "src/main/res/mipmap-xxhdpi/ic_launcher_foreground.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "mipmap-xxhdpi/ic_launcher_foreground.png") {
		t.Fatalf("volia el foreground de l'adaptativa, he tingut %+v", got)
	}
}

// Sense cap raster (només vectorial), no hi ha icona: cap invent.
func TestProjectIconAndroidVectorialNoRes(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "src/main/res/mipmap-anydpi-v26/ic_launcher.xml"),
		`<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android"><foreground android:drawable="@drawable/ic_fg"/></adaptive-icon>`)
	writeIconFile(t, filepath.Join(root, "src/main/res/drawable/ic_fg.xml"), `<vector xmlns:android="http://schemas.android.com/apk/res/android"/>`)
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel != "" {
		t.Fatalf("un vectorial no és cap icona: %+v", got)
	}
}

// Un XML d'icona adaptativa que torna al mateix àlies del manifest (un
// cicle) no pot penjar l'escaneig: es talla i no surt cap icona.
func TestProjectIconCicleAliases(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "src/main/res/mipmap-anydpi-v26/ic_launcher.xml"),
		`<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android"><foreground android:drawable="@mipmap/ic_launcher"/></adaptive-icon>`)
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel != "" {
		t.Fatalf("un cicle d'àlies no és cap icona: %+v", got)
	}
}

// El manifest de la web app dona la icona més gran.
func TestProjectIconWebManifest(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "public/manifest.json"),
		`{"icons":[{"src":"icon-192.png","sizes":"192x192","type":"image/png"},{"src":"icon-512.png","sizes":"512x512","type":"image/png"}]}`)
	writeIconFile(t, filepath.Join(root, "public/icon-192.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "public/icon-512.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "icon-512.png") {
		t.Fatalf("volia la icona de 512, he tingut %+v", got)
	}
}

// El <link rel="icon"> de l'index.html local, amb ruta relativa.
func TestProjectIconHtmlLink(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "index.html"),
		`<!doctype html><html><head><link rel="icon" href="assets/logo.png"><link rel="stylesheet" href="x.css"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "assets/logo.png"), pngIcon)
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel == "" || !strings.HasSuffix(got.Rel, "logo.png") {
		t.Fatalf("volia assets/logo.png, he tingut %+v", got)
	}
}

// Amb diversos <link>, guanya la icona gran (apple-touch-icon o sizes) al favicon petit.
func TestProjectIconHtmlPrefersLargeIcon(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "internal/web/index.html"),
		`<!doctype html><html><head><link rel="icon" type="image/png" sizes="32x32" href="/app/favicon-32.png"><link rel="apple-touch-icon" href="/app/app-icon.png"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "internal/web/app/favicon-32.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "internal/web/app/app-icon.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "internal/web/app/app-icon.png") {
		t.Fatalf("volia la icona gran d'internal/web, he tingut %+v", got)
	}
}

// No cal que l'index.html sigui en una ruta coneguda: el recorregut del
// projecte el troba igualment, a qualsevol carpeta fonda.
func TestProjectIconHtmlNestedGeneric(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "packages/portal/src/site/index.html"),
		`<!doctype html><html><head><link rel="icon" href="assets/logo.png"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "packages/portal/src/site/assets/logo.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "packages/portal/src/site/assets/logo.png") {
		t.Fatalf("volia la icona del index.html dins del projecte, he tingut %+v", got)
	}
}

// Si no hi ha cap HTML ni manifest, també troba una icona amb nom
// convencional en una carpeta que no és de les de sempre.
func TestProjectIconConventionalNestedGeneric(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "branding/app-icon.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || got.Rel != "branding/app-icon.png" {
		t.Fatalf("volia branding/app-icon.png, he tingut %+v", got)
	}
}

// Un manifest Android dins una subcarpeta (app-android/...) guanya a una
// web antiga de Flutter que també té icones i manifest al projecte.
func TestProjectIconNestedAndroidBeatsLegacyWeb(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "app-android/app/src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "app-android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "app-android/web-legacy/index.html"),
		`<!doctype html><html><head><link rel="apple-touch-icon" href="icons/Icon-192.png"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "app-android/web-legacy/manifest.json"),
		`{"icons":[{"src":"icons/Icon-512.png","sizes":"512x512","type":"image/png"}]}`)
	writeIconFile(t, filepath.Join(root, "app-android/web-legacy/icons/Icon-512.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "app-android/web-legacy/icons/Icon-192.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "web/index.html"),
		`<!doctype html><html><head><link rel="manifest" href="marea.webmanifest?v=212"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "web/marea.webmanifest"),
		`{"icons":[{"src":"./assets/tile-512.png?v=212","sizes":"512x512","type":"image/png"}]}`)
	writeIconFile(t, filepath.Join(root, "web/assets/tile-512.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "app-android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png") {
		t.Fatalf("volia la icona Android de l'app, he tingut %+v", got)
	}
}

// Un subprojecte dins d'una carpeta (jocs/vida-android/...) no roba la
// icona del projecte pare: mana la icona pròpia del pare.
func TestProjectIconNestedSubprojectAndroidDoesNotSteal(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "internal/web/index.html"),
		`<!doctype html><html><head><link rel="apple-touch-icon" href="/app/app-icon.png"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "internal/web/app/app-icon.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "jocs/vida-android/app/src/main/AndroidManifest.xml"), androidManifest)
	writeIconFile(t, filepath.Join(root, "jocs/vida-android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || got.Rel != "internal/web/app/app-icon.png" {
		t.Fatalf("volia la icona del pare, he tingut %+v", got)
	}
}

// Els ?v=… i les rutes ./ dels manifests i enllaços web no impedeixen resoldre la icona.
func TestProjectIconQueryStringAndRelativeManifest(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "web/index.html"),
		`<!doctype html><html><head><link rel="manifest" href="marea.webmanifest?v=3"><link rel="icon" href="assets/tile-192.png?v=3" sizes="192x192"></head><body></body></html>`)
	writeIconFile(t, filepath.Join(root, "web/marea.webmanifest"),
		`{"icons":[{"src":"./assets/tile-512.png?v=3","sizes":"512x512","type":"image/png"}]}`)
	writeIconFile(t, filepath.Join(root, "web/assets/tile-512.png"), pngIcon)
	writeIconFile(t, filepath.Join(root, "web/assets/tile-192.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || got.Rel != "web/assets/tile-512.png" {
		t.Fatalf("volia la icona del manifest amb query, he tingut %+v", got)
	}
}

// El favicon convencional, en una de les carpetes de sempre.
func TestProjectIconFaviconConventional(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "static/favicon.png"), pngIcon)
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel == "" || !strings.HasSuffix(got.Rel, "favicon.png") {
		t.Fatalf("volia static/favicon.png, he tingut %+v", got)
	}
}

// Un SVG no surt mai, ni com a favicon ni com a enllaç de l'HTML.
func TestProjectIconSVGRefusat(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.svg"), "<svg xmlns='http://www.w3.org/2000/svg'/>")
	writeIconFile(t, filepath.Join(root, "index.html"), `<!doctype html><html><head><link rel="icon" href="favicon.svg"></head><body></body></html>`)
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel != "" {
		t.Fatalf("un SVG no es serveix mai: %+v", got)
	}
}

// Un enllaç simbòlic que apunta fora del projecte no serveix res.
func TestProjectIconEnllacSimbolicFora(t *testing.T) {
	fora := t.TempDir()
	secret := filepath.Join(fora, "secret.png")
	writeIconFile(t, secret, pngIcon)
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "index.html"), `<!doctype html><html><head><link rel="icon" href="favicon.png"></head><body></body></html>`)
	if err := os.Symlink(secret, filepath.Join(root, "favicon.png")); err != nil {
		t.Fatalf("no puc fer enllaços simbòlics aquí: %v", err)
	}
	s := iconTestServer(t, root)
	if got := s.projectIconFor(root); got.Rel != "" {
		t.Fatalf("la icona escapava del projecte: %+v", got)
	}
}

// Una referència externa (https) del manifest de la web no es toca mai.
func TestProjectIconReferenciaExternaIgnorada(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "manifest.json"),
		`{"icons":[{"src":"https://exemple.com/icona.png","sizes":"512x512"},{"src":"/favicon.png","sizes":"48x48"}]}`)
	writeIconFile(t, filepath.Join(root, "favicon.png"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "favicon.png") {
		t.Fatalf("volia el favicon local, he tingut %+v", got)
	}
}

// Sense res que s'assembli a una icona: 404 i la web es queda el fallback.
func TestProjectIconCap(t *testing.T) {
	root := t.TempDir()
	s := iconTestServer(t, root)
	w := httptest.NewRecorder()
	s.handleProjectIcon(w, httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+root, nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("volia 404, he tingut %d", w.Code)
	}
}

// Rutes fora dels projectes autoritzats: ni un byte del disc.
func TestProjectIconRutaNoAutoritzada(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.png"), pngIcon)
	s := iconTestServer(t, root)
	altra := t.TempDir()
	writeIconFile(t, filepath.Join(altra, "favicon.png"), pngIcon)
	w := httptest.NewRecorder()
	s.handleProjectIcon(w, httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+altra, nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("una ruta no autoritzada no es serveix: %d", w.Code)
	}
	// Un projecte fill del d'ara tampoc no hi és: la icona és del projecte.
	sub := filepath.Join(root, "sub")
	writeIconFile(t, filepath.Join(sub, "favicon.png"), pngIcon)
	w2 := httptest.NewRecorder()
	s.handleProjectIcon(w2, httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+sub, nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("un subdirectori no és cap projecte autoritzat: %d", w2.Code)
	}
}

// Un projecte recent (workspaces.json) també és autoritzat encara que no
// sigui el workspace d'ara, i un worktree hi va amb el repo mare.
func TestProjectIconWorkspaceRecent(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.png"), pngIcon)
	s := hubTestServer(t)
	s.mu.Lock()
	s.cwd = t.TempDir()
	s.mu.Unlock()
	iconCache = sync.Map{}
	rememberWorkspace(root)
	w := httptest.NewRecorder()
	s.handleProjectIcon(w, httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+root, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("un projecte recent és autoritzat: %d %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type: %q", ct)
	}
}

// El handler serveix bytes amb ETag i 304.
func TestProjectIconHandlerETag(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.png"), pngIcon)
	s := iconTestServer(t, root)
	w := httptest.NewRecorder()
	s.handleProjectIcon(w, httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+root, nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "image/png") {
		t.Fatalf("primer servei: %d %v", w.Code, w.Header())
	}
	etag := w.Header().Get("ETag")
	if etag == "" {
		t.Fatal("manca ETag")
	}
	w2 := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/project-icon?path="+root, nil)
	req.Header.Set("If-None-Match", etag)
	s.handleProjectIcon(w2, req)
	if w2.Code != http.StatusNotModified {
		t.Fatalf("volia 304, he tingut %d", w2.Code)
	}
}

// La cau evita rescans: amb els mateixos fitxers marcadors, un sol escaneig.
func TestProjectIconCauSenseRescan(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.png"), pngIcon)
	s := iconTestServer(t, root)
	_ = s.projectIconFor(root)
	primer := iconScans.Load()
	for i := 0; i < 3; i++ {
		if got := s.projectIconFor(root); got.Rel == "" {
			t.Fatal("la cau ha perdut la icona")
		}
	}
	if after := iconScans.Load(); after != primer {
		t.Fatalf("rescan sense canvis: %d → %d", primer, after)
	}
	// Tocar un marcador (mida nova) fa reescanejar i trobar la nova.
	writeIconFile(t, filepath.Join(root, "public/favicon.png"), pngIcon)
	if got := s.projectIconFor(root); got.Rel == "" || !strings.HasSuffix(got.Rel, "favicon.png") {
		t.Fatalf("després del canvi: %+v", got)
	}
	if after := iconScans.Load(); after != primer+1 {
		t.Fatalf("amb canvi d'un marcador cal un rescan: %d → %d", primer, after)
	}
}

// La màgia del contingut mana: un fitxer .png que és text no passa.
func TestProjectIconContingutNoImatge(t *testing.T) {
	root := t.TempDir()
	writeIconFile(t, filepath.Join(root, "favicon.png"), "aixo no es una imatge")
	writeIconFile(t, filepath.Join(root, "favicon.ico"), pngIcon)
	s := iconTestServer(t, root)
	got := s.projectIconFor(root)
	if got.Rel == "" || !strings.HasSuffix(got.Rel, "favicon.ico") {
		t.Fatalf("el fals PNG s'ha d'ignorar i agafar el següent: %+v", got)
	}
}
