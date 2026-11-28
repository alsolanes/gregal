package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"testing"

	"gregal/internal/jobs"
)

func automationsGet(t *testing.T, s *Server, query string) (items []AutomationItem, counts AutomationCounts) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindsAutomations(rec, httptest.NewRequest(http.MethodGet, "/api/winds/automations"+query, nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Items  []AutomationItem `json:"items"`
		Counts AutomationCounts `json:"counts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Items, out.Counts
}

// L'esborrat de /rutines/delete només toca automatitzacions pròpies: abans
// qualsevol job sense vent (el de l'administrador) hi passava.
func TestAutomationDeleteOnlyOwn(t *testing.T) {
	s := rutinaTestServer(t)
	if _, err := s.jobs.Save(jobs.Job{ID: "admin-backup", Prompt: "backup", Kind: "daily", Time: "03:00", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if code := rutinaPost(t, s, "/api/winds/rutines/delete", map[string]any{"id": "admin-backup"}, nil); code != 404 {
		t.Fatalf("esborrar job d'admin: %d", code)
	}
	if _, err := s.jobs.Save(jobs.Job{ID: "wind-xaloc", Prompt: "vigila", Kind: "event", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if code := rutinaPost(t, s, "/api/winds/rutines/delete", map[string]any{"id": "wind-xaloc"}, nil); code != 200 {
		t.Fatalf("esborrar el cor propi: %d", code)
	}
}

// Amb comptes, un cor sense amo no és de ningú; el que porta amo només
// el veu el seu compte.
func TestAutomationsOnlyOwnHeartbeatWithAccounts(t *testing.T) {
	rig := sharedTestRig(t)
	sameWindTwoAccounts(t, rig)
	seedLegacyHeart(t, rig.aleix, rig.mestral.ID)
	for name, s := range map[string]*Server{"aleix": rig.aleix, "carla": rig.carla} {
		if items, _ := automationsGet(t, s, ""); len(items) != 0 {
			t.Fatalf("%s veu un cor sense amo: %+v", name, items)
		}
	}
	if _, err := rig.aleix.jobs.Save(jobs.Job{ID: WindJobID(rig.mestral.ID), Name: "Cor", Prompt: "vigila", Kind: "event",
		Enabled: true, Wind: rig.mestral.ID, WindOwner: "aleix"}); err != nil {
		t.Fatal(err)
	}
	if items, _ := automationsGet(t, rig.aleix, ""); len(items) != 1 {
		t.Fatalf("l'Aleix no veu el seu cor: %+v", items)
	}
	if items, _ := automationsGet(t, rig.carla, ""); len(items) != 0 {
		t.Fatalf("la Carla veu el cor de l'Aleix: %+v", items)
	}
}
