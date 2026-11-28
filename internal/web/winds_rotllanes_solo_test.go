package web

import (
	"encoding/json"

	"testing"

	"gregal/internal/companion"

	"gregal/internal/llm"
)

// Un vent nou amb el nom d'un d'arxivat no hereta el seu historial.
func TestNewWindDoesNotInheritArchivedHistory(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#00C2A8","role":"cuina"}`)
	hist := windHistory(s, "llevant")
	w, _ := s.winds.ByID("llevant")
	if err := saveWindHistory(s, w, append(hist.messages, llm.Message{Role: "user", Content: "secret antic"})); err != nil {
		t.Fatal(err)
	}
	if err := s.archiveWind("llevant"); err != nil {
		t.Fatal(err)
	}
	rec := postJSON(t, s.handleWinds, `{"name":"Llevant","color":"#00C2A8","role":"cuina"}`)
	var out struct{ Wind companion.Wind }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Wind.ID == "llevant" {
		t.Fatal("el vent nou ha reaprofitat l'id de l'arxivat (i el seu historial)")
	}
	if out.Wind.Name != "Llevant" || out.Wind.ID != "llevant-2" {
		t.Fatalf("vent nou = %+v", out.Wind)
	}
}

// Una colla fallada que ha deixat l'estat al disc no bloqueja el fil.
func TestStaleFailedCrewStateDoesNotBlockTheThread(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	// La colla engegada de sota acaba en segon pla (i hi apunta la veu
	// «ha fallat»): s'espera abans d'esborrar el directori temporal.
	t.Cleanup(waitBackground)
	s, _ := companionTestServer(t)
	id := makeRotllanaTrio(t, s)
	rot, _ := s.rotllanaByID(id)
	if err := saveCrewState(s, rot.ID, &crewState{Task: "x", Ca: true, Round: 1}); err != nil {
		t.Fatal(err)
	}
	if err := (&crewJob{path: crewJobPath(s, rot.ID)}).set("failed"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.startCrewChat(rot, "Feu una pàgina web amb un comptador"); err != nil && err.Error() == "crew state needs recovery" {
		t.Fatal("un estat d'una colla fallada no pot bloquejar el fil")
	}
	// Una colla que espera la teva resposta, en canvi, sí que es respecta.
	if err := saveCrewState(s, rot.ID, &crewState{Task: "x", Ca: true, Waiting: true}); err != nil {
		t.Fatal(err)
	}
	if crewStateIsStale(s, rot.ID, &crewState{Waiting: true}) {
		t.Fatal("una colla que espera resposta no és estat vell")
	}
}
