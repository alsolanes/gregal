package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func localPost(t *testing.T, s *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindsLocal(rec, httptest.NewRequest(http.MethodPost, "/api/winds/local", strings.NewReader(body)))
	return rec
}

const localReply = "He mirat l'agenda.\n```local\n" +
	"ahead :: concerts :: Concert de Txarango a la Plaça del Sol, dissabte 22 h :: Gratuït · Plaça del Sol :: https://www.ajuntament.barcelona.cat/gracia/agenda/txarango\n" +
	"fyi :: news :: Tallen el carrer Gran de Gràcia per obres :: Fins al 30 de novembre :: https://www.elnacional.cat/gracia-obres.\n" +
	"ahead :: festes :: Festa Major sense font :: demà :: sense url\n" +
	"fyi :: openings :: Obre una llibreria al carrer Verdi :: Llibres i cafè :: https://example.org/llibreria\n" +
	"```"

func TestLocalPlaceNameIsTownOrNeighbourhoodNeverTheStreet(t *testing.T) {
	p := photonPlace(map[string]any{"name": "Carrer de Verdi", "type": "street", "street": "Carrer de Verdi", "housenumber": "12",
		"district": "Gràcia", "city": "Barcelona", "state": "Catalunya", "country": "Espanya"})
	if p.Label != "Gràcia, Barcelona" || p.Region != "Catalunya" || strings.Contains(p.Label, "Verdi") {
		t.Fatalf("place: %+v", p)
	}
	if p := photonPlace(map[string]any{"name": "Puigcerdà", "type": "city", "state": "Catalunya"}); p.Label != "Puigcerdà" {
		t.Fatalf("town: %+v", p)
	}
	if roundCoord(41.403712) != 41.4 || roundCoord(2.156789) != 2.16 {
		t.Fatal("coordinates must be rounded to ~1 km")
	}
}

func TestLocalLocateRoundsAndStoresNothing(t *testing.T) {
	s := localTestServer(t)
	var gotLat, gotLon float64
	old := localReverseGeocode
	localReverseGeocode = func(lat, lon float64, _ string) (localPlace, error) {
		gotLat, gotLon = lat, lon
		return localPlace{Label: "Gràcia, Barcelona", Region: "Catalunya"}, nil
	}
	t.Cleanup(func() { localReverseGeocode = old })
	rec := httptest.NewRecorder()
	s.handleWindsLocalLocate(rec, httptest.NewRequest(http.MethodPost, "/api/winds/local/locate", strings.NewReader(`{"lat":41.403712,"lon":2.156789,"source":"browser"}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"label":"Gràcia, Barcelona"`) || !strings.Contains(rec.Body.String(), `"source":"browser"`) {
		t.Fatalf("locate: %d %s", rec.Code, rec.Body.String())
	}
	if gotLat != 41.4 || gotLon != 2.16 {
		t.Fatalf("exact coordinates left the server: %v,%v", gotLat, gotLon)
	}
	if _, err := os.Stat(localPath(s)); err == nil {
		t.Fatal("locating must not store anything")
	}
	rec = httptest.NewRecorder()
	s.handleWindsLocalLocate(rec, httptest.NewRequest(http.MethodPost, "/api/winds/local/locate", strings.NewReader(`{"lat":141}`)))
	if rec.Code != 400 {
		t.Fatalf("bad coordinates: %d", rec.Code)
	}
}

func TestLocalSettingsNeedConsentAndForgetClearsEverything(t *testing.T) {
	s := localTestServer(t)
	if rec := localPost(t, s, `{"enabled":true,"place":{"label":"Gràcia, Barcelona"}}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), s.tr("consentiment", "consent")) {
		t.Fatalf("enabling without consent must fail: %d %s", rec.Code, rec.Body.String())
	}
	if rec := localPost(t, s, `{"enabled":true,"consent":true}`); rec.Code != 400 {
		t.Fatalf("enabling without a place must fail: %d", rec.Code)
	}
	if rec := localPost(t, s, `{"time":"9h"}`); rec.Code != 400 {
		t.Fatalf("bad time must fail: %d", rec.Code)
	}
	rec := localPost(t, s, `{"enabled":true,"consent":true,"place":{"label":"Gràcia, Barcelona","source":"device"},"topics":["concerts","news","bogus"],"radius_km":5,"frequency":"weekly","time":"18:30","voice":true}`)
	if rec.Code != 200 {
		t.Fatalf("enable: %d %s", rec.Code, rec.Body.String())
	}
	var view struct {
		Settings localSettings `json:"settings"`
		Topics   []struct{ ID, Label string }
		Job      map[string]any
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &view)
	st := view.Settings
	if !st.Enabled || st.Consent == 0 || st.RadiusKm != 5 || st.Frequency != "weekly" || len(st.Topics) != 2 || !st.Voice || st.Place.Source != "device" {
		t.Fatalf("settings: %+v", st)
	}
	if len(view.Topics) != len(localTopics) || view.Job["next_due_at"] == nil {
		t.Fatalf("view: %+v", view)
	}
	id := localJobID("")
	list, _ := s.jobs.List()
	if len(list) != 1 || list[0].ID != id || list[0].Kind != "daily" || list[0].Wind == "" {
		t.Fatalf("job: %+v", list)
	}
	// Lo que ja s'ha dit no surt a l'API.
	st.Seen = []string{"Una cosa"}
	_ = s.saveLocalSettings(st)
	if raw, _ := json.Marshal(s.localView()); strings.Contains(string(raw), "Una cosa") {
		t.Fatal("seen titles must not leave the server")
	}
	// Retirar el consentiment l'apaga.
	if rec := localPost(t, s, `{"consent":false}`); rec.Code != 200 || s.localSettings().Enabled || s.jobs.Has(id) {
		t.Fatalf("withdrawing consent must turn it off: %d", rec.Code)
	}
	if rec := localPost(t, s, `{"action":"forget"}`); rec.Code != 200 {
		t.Fatalf("forget: %d", rec.Code)
	}
	if st := s.localSettings(); st.Place.Label != "" || st.Consent != 0 || len(st.Seen) != 0 || st.Enabled {
		t.Fatalf("forget must clear the place, consent and history: %+v", st)
	}
	raw, _ := os.ReadFile(localPath(s))
	if strings.Contains(string(raw), "lat") || strings.Contains(string(raw), "Gràcia") {
		t.Fatalf("no place left on disk: %s", raw)
	}
}

func localTestServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	return remindTestServer(t)
}
