package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/session"
)

// oneModelServer: cada rol té un model diferent i «mine» encara no és triat.
func oneModelServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"mine"},{"id":"other"}]}`))
	}))
	t.Cleanup(up.Close)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: up.URL + "/v1"}, "cloud": {BaseURL: "http://127.0.0.1:9/v1"}}
	s.cfg.Roles = map[string]config.Role{}
	for _, name := range []string{"chat", "code", "think", "reviewer", "small", "delegate", "vision", "image"} {
		s.cfg.Roles[name] = config.Role{Provider: "cloud", Model: name + "-model", FallbackProvider: "cloud", FallbackModel: "backup"}
	}
	s.cfg.Router.EscalateAfter = 1
	s.role = "code"
	return s
}

func choose(t *testing.T, s *Server, body string) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleModel(rec, httptest.NewRequest(http.MethodPost, "/api/model", bytes.NewBufferString(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
	}
}

// Si la persona tria un model, cap rol no n'activa un altre: ni el revisor, ni
// el router, ni la reserva, ni els agents d'«A fons».
func TestChosenModelDoesEverything(t *testing.T) {
	s := oneModelServer(t)
	if _, r := s.roleRefFor("reviewer"); r.Model != "reviewer-model" {
		t.Fatalf("sense tria manen els rols: %+v", r)
	}
	choose(t, s, `{"model":"local/mine"}`)

	for _, name := range []string{"chat", "code", "think", "reviewer", "small", "delegate", "vision"} {
		if _, r := s.roleRefFor(name); r.Provider != "local" || r.Model != "mine" || s.cfg.FallbackTarget(r) != nil {
			t.Errorf("%s fa servir %s/%s (reserva %q)", name, r.Provider, r.Model, r.FallbackModel)
		}
	}
	if _, r := s.roleRefFor("image"); r.Model != "image-model" {
		t.Errorf("les imatges tenen el seu model: %+v", r)
	}
	if s.cfg.Roles["reviewer"].Model != "reviewer-model" {
		t.Error("la configuració no s'ha de tocar")
	}
}

// Les crides que no surten d'un rol: revisor, resums, retrospectiva i escalada.
func TestChosenModelDoesTheSideWork(t *testing.T) {
	s := oneModelServer(t)
	choose(t, s, `{"model":"local/mine"}`)
	cfg := s.chosenCfg()
	if name := agent.ReviewerRole(cfg); cfg.Roles[name].Model != "mine" {
		t.Errorf("revisor: %+v", cfg.Roles[name])
	}
	if _, r, _, ok := agent.SmallRole(cfg); ok && r.Model != "mine" {
		t.Errorf("rol petit: %+v", r)
	}
	if _, r, ok := s.sideRoleRef(); !ok || r.Model != "mine" || r.FallbackModel != "" {
		t.Errorf("crides al marge: %+v", r)
	}
	for _, target := range s.retroTargets() {
		if target.prim.Model != "mine" || target.fb != nil {
			t.Errorf("retro: %+v", target)
		}
	}
	s.trackVerdict(func(string, any) {}, "CAL REVISAR: no", "chat")
	if s.role != "code" {
		t.Errorf("ha escalat al rol %s", s.role)
	}
}

// Els vents segueixen la tria de Codi quan no en tenen cap de pròpia.
func TestChosenModelDoesTheWindsWork(t *testing.T) {
	s := oneModelServer(t)
	choose(t, s, `{"model":"local/mine"}`)
	for _, m := range s.tempestaModels(tempestaAgentCount) {
		if m.role.Model != "mine" {
			t.Errorf("agent d'«A fons»: %+v", m.role)
		}
	}
	if _, r := s.tempestaSynthRole(); r.Model != "mine" {
		t.Errorf("síntesi: %+v", r)
	}
	if _, r, why := s.windRouteRole("què és això?"); r.Model != "mine" || why != "" {
		t.Errorf("el router dels vents ha triat %s (%s)", r.Model, why)
	}
}

// Triar un model substitueix les tries d'abans, que eren una per rol.
func TestChoosingAModelReplacesOlderChoices(t *testing.T) {
	s := oneModelServer(t)
	slot := tempestaModelKey("synth")
	for key, model := range map[string]string{"chat": "local/other", "think": "local/other", windsModelScope: "local/other", slot: "local/other"} {
		s.modelOverride[key] = model
		if err := session.SaveModelDefault(s.usuari(), key, model); err != nil {
			t.Fatal(err)
		}
	}
	choose(t, s, `{"model":"local/mine"}`)
	saved, err := session.LoadModelDefaults(s.usuari())
	if err != nil || saved["code"] != "local/mine" || saved["chat"] != "" || saved["think"] != "" || saved[windsModelScope] != "local/other" {
		t.Fatalf("desat: %v %v", saved, err)
	}
	s.role = "chat"
	if _, r := s.roleRefFor("chat"); r.Model != "mine" {
		t.Fatalf("canviar de rol ha canviat el model: %+v", r)
	}
	choose(t, s, `{"model":"local/mine","scope":"vents"}`)
	if saved, _ = session.LoadModelDefaults(s.usuari()); saved[windsModelScope] != "local/mine" || saved[slot] != "" || s.modelOverride[slot] != "" {
		t.Fatalf("vents: %v", saved)
	}
}

// Un model triat que el provider ja no té no se substitueix d'amagat.
func TestUnavailableChosenModelStopsTheTurn(t *testing.T) {
	s := oneModelServer(t)
	s.modelOverride["code"] = "local/removed"
	if msg := s.chosenUnavailable(); !strings.Contains(msg, "local/removed") {
		t.Fatalf("avís: %q", msg)
	}
	if _, r := s.roleRefFor("code"); r.Model != "removed" {
		t.Fatalf("n'ha fet servir un altre: %+v", r)
	}
	choose(t, s, `{"model":"local/mine"}`)
	if msg := s.chosenUnavailable(); msg != "" {
		t.Fatalf("el model nou sí que hi és: %q", msg)
	}
}

// El model dels vents també fa la feina de fons: ofertes, records, regles…
// Abans agafava el de Codi, encara que els vents en tinguessin un altre.
func TestWindsModelDoesTheirSideWork(t *testing.T) {
	s := oneModelServer(t)
	if _, r, ok := s.windSideRoleRef(); !ok || r.Provider != "cloud" {
		t.Fatalf("sense tria, el de sempre: %+v", r)
	}
	choose(t, s, `{"model":"local/other"}`)
	if _, r, _ := s.windSideRoleRef(); r.Model != "other" {
		t.Fatalf("sense model propi, el triat per a la feina: %+v", r)
	}
	choose(t, s, `{"model":"local/mine","scope":"vents"}`)
	if _, r, ok := s.windSideRoleRef(); !ok || r.Provider != "local" || r.Model != "mine" || s.cfg.FallbackTarget(r) != nil {
		t.Errorf("la feina de fons dels vents fa servir %s/%s (reserva %q)", r.Provider, r.Model, r.FallbackModel)
	}
	if _, r, _ := s.sideRoleRef(); r.Model != "other" {
		t.Errorf("Codi ha de conservar el seu: %+v", r)
	}
}
