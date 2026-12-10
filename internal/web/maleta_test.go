package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
