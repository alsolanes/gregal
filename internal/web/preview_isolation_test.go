package web

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"gregal/internal/session"
)

// El que hi ha sota /p/ ho ha escrit un model: no pot córrer amb l'origen de
// l'API. Aquestes proves fixen l'aïllament.

func previewGet(t *testing.T, s *Server, u string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handlePreview(rec, httptest.NewRequest("GET", u, nil))
	return rec
}

func TestPreviewRunsInItsOwnOpaqueOrigin(t *testing.T) {
	s, dir := previewServer(t)
	page := "<!doctype html><html><head><title>joc</title></head><body><script type=module src=joc.js></script></body></html>"
	plain := "<!doctype html><title>sense scripts</title><p>hola"
	for name, body := range map[string]string{"index.html": page, "plain.html": plain, "joc.js": "export const a = 1;", "dades.json": `{"a":1}`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	base := s.previewBase()
	for _, rel := range []string{"index.html", "plain.html", "joc.js", "dades.json", "", "carpeta/", "carpeta/sub/"} {
		rec := previewGet(t, s, base+rel)
		if rec.Code != 200 {
			t.Fatalf("%q: %d %s", rel, rec.Code, rec.Body.String())
		}
		comprovaCapcaleresPreview(t, rel, rec)
	}
	// localStorage peta als orígens opacs: la pàgina amb scripts rep el shim,
	// just després del <head>; la que no en té queda idèntica.
	got := previewGet(t, s, base+"index.html").Body.String()
	if !strings.HasPrefix(got, "<!doctype html><html><head><script>") || !strings.Contains(got, `"localStorage","sessionStorage"`) {
		t.Fatalf("falta el shim de localStorage: %s", got)
	}
	if !strings.HasSuffix(got, strings.TrimPrefix(page, "<!doctype html><html><head>")) {
		t.Fatalf("la pàgina ha de quedar sencera darrere del shim: %s", got)
	}
	if got := previewGet(t, s, base+"plain.html").Body.String(); got != plain {
		t.Fatalf("una pàgina sense scripts no es toca: %q", got)
	}
	if got := previewGet(t, s, base+"joc.js").Body.String(); got != "export const a = 1;" {
		t.Fatalf("el que no és HTML no es toca: %q", got)
	}
}

// comprovaCapcaleresPreview: una previsualització surt en un origen opac que
// només el Gregal pot enquadrar, sense memòria cau ni Referer.
func comprovaCapcaleresPreview(t *testing.T, rel string, rec *httptest.ResponseRecorder) {
	t.Helper()
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.HasPrefix(csp, "sandbox ") || !strings.Contains(csp, "allow-scripts") {
		t.Fatalf("%q: ha de sortir amb CSP sandbox, té %q", rel, csp)
	}
	if strings.Contains(csp, "allow-same-origin") {
		t.Fatalf("%q: allow-same-origin li tornaria l'origen de l'API: %q", rel, csp)
	}
	// El xat posa la web d'un vent en un iframe (md-preview.js): el mateix
	// origen la pot enquadrar, i ningú més.
	if !strings.Contains(csp, "frame-ancestors 'self'") {
		t.Fatalf("%q: el xat del Gregal ha de poder enquadrar la previsualització: %q", rel, csp)
	}
	// Sense això, amb l'origen opac, no carregarien ni els mòduls ni els
	// fetch() als seus propis fitxers.
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("%q: Access-Control-Allow-Origin = %q", rel, got)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%q: capçaleres = %v", rel, rec.Header())
	}
	if rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("%q: l'enllaç porta la clau i no ha de sortir en cap Referer", rel)
	}
}

// Sense token, la clau sortia només de la ruta de la carpeta: qualsevol web
// la podia calcular i llegir la carpeta de treball.
func TestPreviewKeyWithoutTokenIsNotGuessable(t *testing.T) {
	s, dir := previewServer(t)
	if s.Token != "" {
		t.Fatal("la prova és per al servidor sense token")
	}
	old := func(root string) string {
		sum := sha256.Sum256([]byte("gregal-local-preview|" + root + "|preview|v1"))
		return hex.EncodeToString(sum[:])[:16]
	}
	sig := s.previewSig()
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(sig) {
		t.Fatalf("clau estranya: %q", sig)
	}
	if sig == old(dir) {
		t.Fatal("la clau encara es pot calcular des de la ruta de la carpeta")
	}
	if previewGet(t, s, previewPrefix+old(dir)+"/").Code != http.StatusNotFound {
		t.Fatal("la clau vella (endevinable) encara obre la carpeta")
	}
	if s.previewSig() != sig {
		t.Fatal("la clau ha de ser estable")
	}

	// El secret es desa al costat de les altres claus i aguanta un reinici.
	keyFile := filepath.Join(filepath.Dir(session.DefaultDir()), "preview-key")
	raw, err := os.ReadFile(keyFile)
	if err != nil || len(strings.TrimSpace(string(raw))) != 64 {
		t.Fatalf("preview-key: %v %q", err, raw)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(keyFile); info.Mode().Perm() != 0o600 {
			t.Fatalf("preview-key ha de ser 0600, és %v", info.Mode().Perm())
		}
	}
	oblida := func() {
		previewLocal.Lock()
		previewLocal.dir, previewLocal.secret = "", ""
		previewLocal.Unlock()
	}
	oblida() // com una arrencada nova
	if s.previewSig() != sig {
		t.Fatal("la clau ha de ser la mateixa després de reiniciar")
	}

	// Una altra instal·lació, amb la mateixa carpeta de treball, té una altra clau.
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	if altra := s.previewSig(); altra == sig || altra == "" {
		t.Fatalf("dues instal·lacions no poden compartir clau: %q", altra)
	}
	// I canviar de carpeta de treball la continua canviant.
	abans := s.previewSig()
	s.mu.Lock()
	s.cwd = t.TempDir()
	s.mu.Unlock()
	if s.previewSig() == abans {
		t.Fatal("la clau depèn de la carpeta de treball")
	}
}

// Un nom de fitxer no pot sortir de l'atribut de l'índex.
func TestPreviewIndexKeepsFileNamesInsideTheirLinks(t *testing.T) {
	s, dir := previewServer(t)
	// A Windows no hi pot haver «"», «<» ni «?» en un nom; la cometa simple i
	// el «#» sí, i l'índex tanca els atributs amb cometa simple.
	noms := []string{"a' onmouseover='alert(1).html", "b#c.html", "amb espai.html"}
	if runtime.GOOS != "windows" {
		noms = append(noms, `d"><script>alert(1).html`, "e?f.html")
	}
	for _, n := range noms {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("contingut de "+n), 0o644); err != nil {
			t.Fatalf("%q: %v", n, err)
		}
	}
	body := previewGet(t, s, s.previewBase()+"carpeta/").Body.String()
	if strings.Contains(body, "onmouseover='alert") || strings.Contains(body, "<script>alert") {
		t.Fatalf("un nom de fitxer ha sortit del seu atribut: %s", body)
	}
	hrefs := regexp.MustCompile(`<a href='([^']*)'`).FindAllStringSubmatch(body, -1)
	if len(hrefs) != len(noms)+1 { // +1: «↑ ..»
		t.Fatalf("esperava %d enllaços, n'hi ha %d: %s", len(noms)+1, len(hrefs), body)
	}
	// I cada enllaç obre el seu fitxer.
	trobats := 0
	for _, h := range hrefs[1:] {
		u, err := url.Parse(strings.NewReplacer("&#39;", "'", "&amp;", "&", "&#34;", `"`, "&lt;", "<", "&gt;", ">").Replace(h[1]))
		if err != nil {
			t.Fatalf("enllaç %q: %v", h[1], err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		req.URL = u
		s.handlePreview(rec, req)
		if rec.Code != 200 || !strings.HasSuffix(rec.Body.String(), "contingut de "+filepath.Base(u.Path)) {
			t.Fatalf("%q no obre el seu fitxer: %d %s", h[1], rec.Code, rec.Body.String())
		}
		trobats++
	}
	if trobats != len(noms) {
		t.Fatalf("oberts %d de %d", trobats, len(noms))
	}
}

// La pàgina aïllada truca amb «Origin: null»: la guarda li tanca l'API, que és
// el que abans podia fer servir (executar ordres) pel sol fet de ser a /p/.
func TestPreviewedPageCannotCallTheAPI(t *testing.T) {
	s, dir := previewServer(t)
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<script>fetch('/api/exec',{method:'POST',body:'{}'})</script>"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	page := httptest.NewRecorder()
	h.ServeHTTP(page, reqLocal("GET", s.previewBase()+"index.html", nil))
	if page.Code != 200 || !strings.HasPrefix(page.Header().Get("Content-Security-Policy"), "sandbox ") {
		t.Fatalf("la pàgina: %d %v", page.Code, page.Header())
	}
	for _, hdr := range []map[string]string{
		{"Origin": "null", "Sec-Fetch-Site": "cross-site"},
		{"Origin": "null"},
		{"Sec-Fetch-Site": "cross-site"}, // navegació o <img> des de la pàgina aïllada
	} {
		for _, target := range []struct{ method, path string }{{"POST", "/api/exec"}, {"GET", "/api/state"}, {"GET", "/api/preview"}} {
			req := reqLocal(target.method, target.path, strings.NewReader(`{"cmd":"echo no"}`))
			for k, v := range hdr {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s amb %v: %d, havia de ser 403", target.method, target.path, hdr, rec.Code)
			}
		}
	}
}
