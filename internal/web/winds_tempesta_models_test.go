package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"testing"

	"gregal/internal/config"

	"gregal/internal/session"
)

// tempestaModelsServer: un servidor amb un segon proveïdor «q» que anuncia
// els models que es poden triar per a «A fons».
func tempestaModelsServer(t *testing.T, ids ...string) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	prov := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`{"data":[`)
		for i, id := range ids {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(`{"id":"` + id + `"}`)
		}
		b.WriteString(`]}`)
		if _, err := w.Write([]byte(b.String())); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(prov.Close)
	s := remindTestServer(t)
	s.cfg.Providers["q"] = config.Provider{BaseURL: prov.URL + "/v1"}
	return s
}

func tempestaModelsPost(s *Server, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.handleTempestaModels(rec, httptest.NewRequest(http.MethodPost, "/api/winds/tempesta/models", strings.NewReader(body)))
	return rec
}

func tempestaModelsOf(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var out struct {
		Models map[string]string `json:"models"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("resposta il·legible: %v %s", err, rec.Body.String())
	}
	return out.Models
}

// L'endpoint llegeix i desa el model de cada agent i de la síntesi; buit
// torna a la tria automàtica.
func TestTempestaModelsEndpointSavesAndClears(t *testing.T) {
	s := tempestaModelsServer(t, "fort", "rapid")

	rec := httptest.NewRecorder()
	s.handleTempestaModels(rec, httptest.NewRequest(http.MethodGet, "/api/winds/tempesta/models", nil))
	got := tempestaModelsOf(t, rec)
	for _, slot := range []string{"direct", "sources", "skeptic", "synth"} {
		if v, ok := got[slot]; !ok || v != "" {
			t.Fatalf("sense tria, %s ha de ser buit (automàtic): %+v", slot, got)
		}
	}

	rec = tempestaModelsPost(s, `{"slot":"synth","model":"q/fort"}`)
	if rec.Code != http.StatusOK || tempestaModelsOf(t, rec)["synth"] != "q/fort" {
		t.Fatalf("desa la síntesi: %d %s", rec.Code, rec.Body.String())
	}
	defaults, err := session.LoadModelDefaults(s.usuari())
	if err != nil || defaults["~tempesta.synth"] != "q/fort" {
		t.Fatalf("no persisteix: %+v %v", defaults, err)
	}

	rec = tempestaModelsPost(s, `{"slot":"synth","model":""}`)
	if rec.Code != http.StatusOK || tempestaModelsOf(t, rec)["synth"] != "" {
		t.Fatalf("buit ha de tornar a automàtic: %d %s", rec.Code, rec.Body.String())
	}
}
