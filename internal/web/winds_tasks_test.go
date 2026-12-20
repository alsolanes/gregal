package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Els encàrrecs duradors surten al tauler amb la forma de les feines: fil
// «wind:<id>» (per obrir el xat del vent) i l'estat que entén l'app.
func TestEncarrecsLandOnTheBoard(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	rec := &windEncarrecRec{ID: "enc-prova", Owner: s.remindOwner(), Wind: "marinada", Thread: "company-marinada-s15",
		Goal: "Fes-me una web per a la botiga", State: encRunning, Steps: 12,
		Created: time.Now().Add(-time.Hour), Updated: time.Now()}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	out := s.encarrecSummaries()
	if len(out) != 1 {
		t.Fatalf("esperava un encàrrec al tauler, n'hi ha %d", len(out))
	}
	got := out[0]
	if got.Thread != "wind:marinada" || got.Session != "company-marinada-s15" {
		t.Fatalf("fil: %q, sessió: %q", got.Thread, got.Session)
	}
	if got.Status != "running" {
		t.Fatalf("estat: %q", got.Status)
	}
	if got.Task == "" || got.ID != "enc-enc-prova" {
		t.Fatalf("tasca o id: %+v", got)
	}
	// En espera també és «en marxa» (l'app la pinta a «ara»), i en acabar, «done».
	rec.State = encWaiting
	rec.MessageID = "previous-attempt"
	_ = s.saveEncarrec(rec)
	if row := s.encarrecSummaries()[0]; row.Status != "running" || row.State != encWaiting || row.MessageID != "" {
		t.Fatalf("esperant una decisió: %+v", row)
	}
	rec.State = encDone
	rec.MessageID = "final-message"
	_ = s.saveEncarrec(rec)
	if row := s.encarrecSummaries()[0]; row.Status != "done" || row.State != encDone || row.MessageID != "final-message" {
		t.Fatalf("acabat: %+v", row)
	}
	rec.Thread = "company-xaloc-s15"
	_ = s.saveEncarrec(rec)
	if row := s.encarrecSummaries()[0]; row.MessageID != "" {
		t.Fatal("no s’ha d’enllaçar un missatge d’un altre vent")
	}
}

// Una feina que ja no treballa (fallada, encallada, interrompuda, acabada) es
// pot treure del tauler; una que corre, no.
func TestDeleteWindTaskFromTheBoard(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	del := func(id string) int {
		rr := httptest.NewRecorder()
		s.handleWindTasks(rr, httptest.NewRequest(http.MethodDelete, "/api/winds/tasks?id="+url.QueryEscape(id), nil))
		return rr.Code
	}
	board := func() map[string]string {
		rr := httptest.NewRecorder()
		s.handleWindTasks(rr, httptest.NewRequest(http.MethodGet, "/api/winds/tasks?summary=1", nil))
		var out struct{ Tasks []windTaskSummary }
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		m := map[string]string{}
		for _, t := range out.Tasks {
			m[t.ID] = t.Status
		}
		return m
	}

	// Un encàrrec encallat ja no surt «En marxa» i es pot esborrar.
	stuck := &windEncarrecRec{ID: "enc-encallat", Owner: s.remindOwner(), Wind: "marinada", Goal: "Arregla la web",
		State: encBlocked, Reason: "errors anteriors", Created: time.Now(), Updated: time.Now()}
	running := &windEncarrecRec{ID: "enc-corre", Owner: s.remindOwner(), Wind: "xaloc", Goal: "Fes un joc",
		State: encRunning, Created: time.Now(), Updated: time.Now()}
	for _, r := range []*windEncarrecRec{stuck, running} {
		if err := s.saveEncarrec(r); err != nil {
			t.Fatal(err)
		}
	}
	if st := board()["enc-enc-encallat"]; st != "failed" {
		t.Fatalf("un encàrrec encallat surt %q", st)
	}
	if code := del("enc-enc-corre"); code != http.StatusConflict {
		t.Fatalf("esborrar un encàrrec que corre: %d", code)
	}
	if code := del("enc-enc-encallat"); code != http.StatusOK {
		t.Fatalf("esborrar un encàrrec encallat: %d", code)
	}
	if _, still := board()["enc-enc-encallat"]; still || s.loadEncarrec("enc-encallat") != nil {
		t.Fatal("l'encàrrec esborrat continua al tauler")
	}

	// Una feina d'un vent que el servidor va deixar a mitges: «interrupted», i fora.
	emit, err := s.recordWindTask("Resum del correu", t.TempDir(), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = emit
	var id string
	for k := range board() {
		if windTaskIDRe.MatchString(k) {
			id = k
		}
	}
	if id == "" {
		t.Fatal("la feina no surt al tauler")
	}
	if code := del(id); code != http.StatusConflict {
		t.Fatalf("esborrar una feina en marxa: %d", code)
	}
	liveWindTasks.Delete(id) // el servidor s'ha reiniciat
	rr := httptest.NewRecorder()
	s.handleWindTasks(rr, httptest.NewRequest(http.MethodGet, "/api/winds/tasks", nil))
	if !strings.Contains(rr.Body.String(), `"status": "interrupted"`) && !strings.Contains(rr.Body.String(), `"status":"interrupted"`) {
		t.Fatalf("una feina a mitges surt com si corregués:\n%s", rr.Body.String())
	}
	if code := del(id); code != http.StatusOK {
		t.Fatalf("esborrar una feina interrompuda: %d", code)
	}
	if _, still := board()[id]; still {
		t.Fatal("la feina esborrada continua al tauler")
	}
	for _, bad := range []string{"../config", "crew-x", "enc-no-hi-es", ""} {
		if code := del(bad); code == http.StatusOK {
			t.Fatalf("%q s'ha esborrat", bad)
		}
	}
}
