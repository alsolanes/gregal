package web

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

func maletaReq(method, path string, body io.Reader, user string) *http.Request {
	r := httptest.NewRequest(method, path, body)
	u := &User{Name: user, Roots: []string{"/"}}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, u))
}

func TestMaletaPujaLlistaBaixaIBorra(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)

	rec := httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodPost, "/api/maleta?name=Informe%20final.pdf", strings.NewReader("PDF de prova"), "alice"))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST: codi %d cos %s", rec.Code, rec.Body.String())
	}
	var e maletaEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if e.Name != "Informe final.pdf" || e.Size != int64(len("PDF de prova")) || e.ID == "" {
		t.Fatalf("entrada estranya: %+v", e)
	}

	rec = httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodGet, "/api/maleta", nil, "alice"))
	if !strings.Contains(rec.Body.String(), e.ID) || !strings.Contains(rec.Body.String(), "Informe final.pdf") {
		t.Fatalf("la llista no hi és: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodGet, "/api/maleta/"+e.ID+"/Informe%20final.pdf", nil, "alice"))
	if rec.Code != http.StatusOK || rec.Body.String() != "PDF de prova" {
		t.Fatalf("baixada: codi %d cos %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodDelete, "/api/maleta/"+e.ID, nil, "alice"))
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE: codi %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodGet, "/api/maleta", nil, "alice"))
	if strings.Contains(rec.Body.String(), e.ID) {
		t.Fatalf("el fitxer esborrat encara surt: %s", rec.Body.String())
	}
}

func TestMaletaEsPerUsuari(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)

	rec := httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodPost, "/api/maleta?name=privat.txt", strings.NewReader("meu"), "alice"))
	var e maletaEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("JSON: %v", err)
	}

	rec = httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodGet, "/api/maleta", nil, "bob"))
	if strings.Contains(rec.Body.String(), e.ID) {
		t.Fatalf("bob veu la maleta d'alice: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodGet, "/api/maleta/"+e.ID+"/privat.txt", nil, "bob"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("bob ha baixat el fitxer d'alice: codi %d", rec.Code)
	}
}

func TestMaletaNoTravessaCarpetes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)

	rec := httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodPost, "/api/maleta?name=..%2F..%2Fevil.txt", strings.NewReader("x"), "alice"))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST: codi %d", rec.Code)
	}
	var e maletaEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if e.Name != "evil.txt" {
		t.Fatalf("el nom s'havia de netejar, és %q", e.Name)
	}

	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodGet, "/api/maleta/"+e.ID+"/..%2F..%2Fsecret.txt", nil, "alice"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("traversal: codi %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodGet, "/api/maleta/curt/x.txt", nil, "alice"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("id no vàlid: codi %d", rec.Code)
	}
}

// Noms amb cometes o accents baixen amb una capçalera vàlida, i dos noms d'usuari que es netegen igual no comparteixen maleta.
func TestMaletaNomsDifícilsIUsuarisSemblants(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)

	rec := httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodPost, "/api/maleta?name="+url.QueryEscape(`Pla "nou" d'àvia.pdf`), strings.NewReader("x"), "anna.b"))
	var e maletaEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("JSON: %v (%s)", err, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	s.handleMaletaFile(rec, maletaReq(http.MethodGet, "/api/maleta/"+e.ID+"/"+url.PathEscape(e.Name), nil, "anna.b"))
	if rec.Code != http.StatusOK {
		t.Fatalf("baixada: codi %d", rec.Code)
	}
	if e.Name != "Pla _nou_ d'àvia.pdf" {
		t.Fatalf("nom desat: %q", e.Name)
	}
	if _, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition")); err != nil || params["filename"] != e.Name {
		t.Fatalf("Content-Disposition %q: %v %v", rec.Header().Get("Content-Disposition"), params, err)
	}

	rec = httptest.NewRecorder()
	s.handleMaleta(rec, maletaReq(http.MethodGet, "/api/maleta", nil, "anna_b"))
	if strings.Contains(rec.Body.String(), e.ID) {
		t.Fatalf("anna_b veu la maleta d'anna.b: %s", rec.Body.String())
	}

	if n, err := nomMaleta(strings.Repeat("à", 200)); err != nil || !utf8.ValidString(n) || len(n) > 181 {
		t.Fatalf("nom llarg: %q %v", n, err)
	}
	if _, err := nomMaleta(".part"); err == nil {
		t.Fatal(".part és el fitxer d'una pujada a mitges")
	}
}
