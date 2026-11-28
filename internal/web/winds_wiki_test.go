package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWikiCRUD desa, llista, llegeix i esborra una pàgina de la wiki.
func TestWikiCRUD(t *testing.T) {
	s, _ := companionTestServer(t)
	rec := postJSON(t, s.handleWindsWiki, `{"nom":"camp-nou","titol":"Obres del Camp Nou","descripcio":"Estat de les obres","cos":"# Obres\n\n- Fase 1C enllestida"}`)
	if rec.Code != 200 {
		t.Fatalf("desa: %d %s", rec.Code, rec.Body.String())
	}
	req := httptest.NewRequest(http.MethodGet, "/api/winds/wiki", nil)
	out := httptest.NewRecorder()
	s.handleWindsWiki(out, req)
	var list struct {
		Pages []wikiPage
	}
	if err := json.Unmarshal(out.Body.Bytes(), &list); err != nil || len(list.Pages) != 1 {
		t.Fatalf("llista: %v %s", err, out.Body.String())
	}
	if list.Pages[0].Nom != "camp-nou" || list.Pages[0].Cos != "" {
		t.Fatalf("llista malament: %+v", list.Pages[0])
	}
	req = httptest.NewRequest(http.MethodGet, "/api/winds/wiki/camp-nou", nil)
	out = httptest.NewRecorder()
	s.handleWindsWiki(out, req)
	var got struct {
		Page wikiPage
	}
	if err := json.Unmarshal(out.Body.Bytes(), &got); err != nil {
		t.Fatalf("llegeix: %v", err)
	}
	if got.Page.Titol != "Obres del Camp Nou" || !strings.Contains(got.Page.Cos, "Fase 1C") {
		t.Fatalf("pàgina malament: %+v", got.Page)
	}
	raw, err := os.ReadFile(filepath.Join(s.windWikiDir(), "camp-nou.md"))
	if err != nil || !strings.Contains(string(raw), "titol: Obres del Camp Nou") {
		t.Fatalf("fitxer disc: %v %s", err, string(raw))
	}
	req = httptest.NewRequest(http.MethodDelete, "/api/winds/wiki/camp-nou", nil)
	out = httptest.NewRecorder()
	s.handleWindsWiki(out, req)
	if out.Code != 200 {
		t.Fatalf("esborra: %d", out.Code)
	}
	if _, err := os.Stat(filepath.Join(s.windWikiDir(), "camp-nou.md")); !os.IsNotExist(err) {
		t.Fatal("no esborrat")
	}
}

// TestWikiReadRejectsBackslash: el nom d'una pàgina no pot sortir de la carpeta.
func TestWikiReadRejectsBackslash(t *testing.T) {
	s, _ := companionTestServer(t)
	out := httptest.NewRecorder()
	s.handleWindsWiki(out, httptest.NewRequest(http.MethodGet, `/api/winds/wiki/..\..\config`, nil))
	if out.Code != http.StatusBadRequest {
		t.Fatalf("volia 400, tinc %d", out.Code)
	}
}
