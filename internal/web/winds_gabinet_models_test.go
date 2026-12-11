package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/session"
)

// «Pla amb el bo, feina amb els ràpids»: el cap de gabinet i els
// treballadors tenen cadascun el seu model triable, com «A fons».
func TestGabinetModelsEndpointSavesChiefAndWorker(t *testing.T) {
	s := tempestaModelsServer(t, "fort", "rapid")
	post := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.handleGabinetModels(rec, httptest.NewRequest(http.MethodPost, "/api/winds/gabinet/models", strings.NewReader(body)))
		return rec
	}
	rec := httptest.NewRecorder()
	s.handleGabinetModels(rec, httptest.NewRequest(http.MethodGet, "/api/winds/gabinet/models", nil))
	if got := tempestaModelsOf(t, rec); len(got) != 2 || got["chief"] != "" || got["worker"] != "" {
		t.Fatalf("sense tria, tots dos automàtics: %+v", got)
	}
	if rec := post(`{"slot":"chief","model":"q/fort"}`); rec.Code != http.StatusOK {
		t.Fatalf("desa el cap: %d %s", rec.Code, rec.Body.String())
	}
	rec = post(`{"slot":"worker","model":"q/rapid"}`)
	if got := tempestaModelsOf(t, rec); got["chief"] != "q/fort" || got["worker"] != "q/rapid" {
		t.Fatalf("models desats: %+v", got)
	}
	if rec := post(`{"slot":"direct","model":"q/fort"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("un slot d'«A fons» no és del gabinet: %d", rec.Code)
	}
	if rec := post(`{"slot":"worker","model":"q/inexistent"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("un model que el proveïdor no té es rebutja: %d", rec.Code)
	}
	d, err := session.LoadModelDefaults(s.usuari())
	if err != nil || d["~gabinet.chief"] != "q/fort" || d["~gabinet.worker"] != "q/rapid" {
		t.Fatalf("no persisteix: %+v %v", d, err)
	}
	// Les tries del gabinet no toquen les d'«A fons».
	rec = httptest.NewRecorder()
	s.handleTempestaModels(rec, httptest.NewRequest(http.MethodGet, "/api/winds/tempesta/models", nil))
	if tempestaModelsOf(t, rec)["synth"] != "" {
		t.Fatal("el gabinet no ha de canviar «A fons»")
	}
}

// El cap fa servir el seu model amb el raonament del rol; els treballadors
// el seu, sense raonament ocult i amb sortida generosa. Sense tria, tots dos
// són el model dels vents, com abans.
func TestGabinetRolesFollowTheChosenModels(t *testing.T) {
	s := tempestaModelsServer(t, "fort", "rapid")
	_, base := s.gabinetWorkerRole()
	if _, c := s.gabinetChiefRole(); c.Model != base.Model || base.Think != "" {
		t.Fatalf("sense tria, el model dels vents: cap %q treballador %q think %q", c.Model, base.Model, base.Think)
	}
	s.mu.Lock()
	s.modelOverride[gabinetModelSlots.key("chief")] = "q/fort"
	s.modelOverride[gabinetModelSlots.key("worker")] = "q/rapid"
	s.mu.Unlock()
	p, c := s.gabinetChiefRole()
	if c.Model != "fort" || c.Provider != "q" || p.BaseURL == "" || c.Think != "" {
		t.Fatalf("cap: %+v", c)
	}
	_, w := s.gabinetWorkerRole()
	if w.Model != "rapid" || w.Think != "no" || w.MaxTokens < gabinetWorkerMaxTokens {
		t.Fatalf("treballador: %+v", w)
	}
}
