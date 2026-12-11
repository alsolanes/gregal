package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
)

// Un proveïdor que no respon no pot fer sortir "provider":null a /api/models:
// els clients deserialitzen map<string, list<string>> i un null trenca tot el
// JSON (l'app mostrava "Unexpected JSON token … $.models['local']").
func TestModelsFailingProviderSerialisesEmptyListNotNull(t *testing.T) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			return
		}
		conn, _, err := hj.Hijack()
		if err == nil {
			_ = conn.Close() // connexió tallada: el fetch del catàleg falla
		}
	}))
	defer dead.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{
		"local": {BaseURL: dead.URL, APIKey: "synthetic-key"},
	}
	w := httptest.NewRecorder()
	s.handleModels(w, httptest.NewRequest("GET", "/api/models", nil))

	body := w.Body.String()
	if strings.Contains(body, `"local":null`) {
		t.Fatalf("models.local surt null: %s", body)
	}
	if !strings.Contains(body, `"local":[]`) {
		t.Fatalf("esperava llista buida per local: %s", body)
	}
}
