package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/session"
)

// TestModelScopeVentsDesaPreferènciaPròpia: POST /api/model amb
// scope "vents" desa el model per defecte dels vents sense tocar el de la
// feina, i /api/models l'exposa.
func TestModelScopeVentsDesaPreferènciaPròpia(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"id":"model-vent"}]}`))
	}))
	defer llm.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: llm.URL + "/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "model-feina"}
	s.role = "chat"

	rec := httptest.NewRecorder()
	s.handleModel(rec, httptest.NewRequest(http.MethodPost, "/api/model",
		bytes.NewBufferString(`{"model":"local/model-vent","scope":"vents"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("scope vents: %d %s", rec.Code, rec.Body.String())
	}
	if got := s.modelOverride["vents"]; got != "local/model-vent" {
		t.Fatalf("override vents: %q", got)
	}
	if got := s.modelOverride["chat"]; got != "" {
		t.Fatalf("el model de la feina no s'ha de tocar: %q", got)
	}
	defaults, err := session.LoadModelDefaults(s.usuari())
	if err != nil || defaults["vents"] != "local/model-vent" {
		t.Fatalf("no persisteix: %+v %v", defaults, err)
	}

	rec2 := httptest.NewRecorder()
	s.handleModels(rec2, httptest.NewRequest(http.MethodGet, "/api/models", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("models: %d %s", rec2.Code, rec2.Body.String())
	}
	if !strings.Contains(rec2.Body.String(), `"vents_selected":"local/model-vent"`) {
		t.Fatalf("models hauria d'exposar el model dels vents: %s", rec2.Body.String())
	}
}

// TestModelScopeVentsRebutjaPeticionsMalformades: sense provider explícit o
// amb un model que el provider no anuncia, 400 i sense canvis.
func TestModelScopeVentsRebutjaPeticionsMalformades(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"id":"model-vent"}]}`))
	}))
	defer llm.Close()

	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: llm.URL + "/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "model-feina"}
	s.role = "chat"

	for _, body := range []string{
		`{"model":"model-vent","scope":"vents"}`,
		`{"model":"local/noexisteix","scope":"vents"}`,
	} {
		rec := httptest.NewRecorder()
		s.handleModel(rec, httptest.NewRequest(http.MethodPost, "/api/model", bytes.NewBufferString(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s hauria de ser 400: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	if got := s.modelOverride["vents"]; got != "" {
		t.Fatalf("un error no pot desar res: %q", got)
	}
}

// TestWindRoleRefOverrideInvalid: un override que ja no existeix al config
// no tomba el vent: cau al rol base.
func TestWindRoleRefOverrideInvalid(t *testing.T) {
	s := goalTestServer(t)
	s.role = "code"
	s.modelOverride["vents"] = "fantasma/model-x"
	p, r := s.windRoleRef()
	if r.Provider != "p" || r.Model != "m" {
		t.Fatalf("amb override invàlid hauria de caure al rol base: %+v %+v", p, r)
	}
	_ = p
}
