package web

import (
	"encoding/json"

	"net/http/httptest"
	"testing"
	"time"

	"gregal/internal/jobs"
)

func programatsGet(t *testing.T, s *Server) (hearts, stats int) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindsProgramats(rec, httptest.NewRequest("GET", "/api/winds/programats", nil))
	var got struct {
		Hearts []json.RawMessage `json:"hearts"`
		Stats  []json.RawMessage `json:"stats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("codi %d: %v", rec.Code, err)
	}
	return len(got.Hearts), len(got.Stats)
}

// Amb comptes, ni el cor sense amo ni els seus batecs surten a cap compte;
// el cor amb amo, només al seu.
func TestProgramatsOnlyOwnHeartbeatWithAccounts(t *testing.T) {
	rig := sharedTestRig(t)
	sameWindTwoAccounts(t, rig)
	seedLegacyHeart(t, rig.aleix, rig.mestral.ID)
	for name, s := range map[string]*Server{"aleix": rig.aleix, "carla": rig.carla} {
		if hearts, stats := programatsGet(t, s); hearts != 0 || stats != 0 {
			t.Fatalf("%s veu un cor sense amo: %d cors, %d stats", name, hearts, stats)
		}
	}
	if _, err := rig.aleix.jobs.Save(jobs.Job{ID: WindJobID(rig.mestral.ID), Name: "Cor", Prompt: "vigila", Kind: "event",
		Enabled: true, Wind: rig.mestral.ID, WindOwner: "aleix"}); err != nil {
		t.Fatal(err)
	}
	if err := rig.aleix.jobs.AddRun(jobs.Run{ID: "run-cor-aleix", JobID: WindJobID(rig.mestral.ID), Wind: rig.mestral.ID,
		WindOwner: "aleix", Status: "ok", FinishedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if hearts, stats := programatsGet(t, rig.aleix); hearts != 1 || stats != 1 {
		t.Fatalf("l'Aleix: %d cors, %d stats", hearts, stats)
	}
	if hearts, stats := programatsGet(t, rig.carla); hearts != 0 || stats != 0 {
		t.Fatalf("la Carla veu el cor de l'Aleix: %d cors, %d stats", hearts, stats)
	}
}
