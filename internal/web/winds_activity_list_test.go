package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"path/filepath"

	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/jobs"
)

func activityGet(t *testing.T, s *Server, query string) (int, []ActivityItem) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindsActivity(rec, httptest.NewRequest(http.MethodGet, "/api/winds/activity"+query, nil))
	if rec.Code != 200 {
		return rec.Code, nil
	}
	var out struct {
		Items []ActivityItem `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return rec.Code, out.Items
}

func activityKeys(items []ActivityItem) string {
	var keys []string
	for _, it := range items {
		keys = append(keys, it.Kind+":"+it.Ref)
	}
	return strings.Join(keys, ",")
}

// seedActivity deixa a s una cosa de cada mena, del vent wind, amb hores
// fixes: base-1h la feina … base-5h el recordatori.
func seedActivity(t *testing.T, s *Server, wind companion.Wind, owner, tag string, base time.Time) {
	t.Helper()
	at := func(h int) time.Time { return base.Add(-time.Duration(h) * time.Hour) }
	// Les feines només es llisten si la carpeta és dins les arrels del compte.
	ws := t.TempDir()
	s.user.Roots = append(s.user.Roots, ws)
	rec := windTaskRecord{ID: "task-" + tag, Task: "Fes una web " + tag, Workspace: ws, Created: at(1), Status: "done",
		Agents: map[string]string{"build-1": wind.Name}}
	if err := writeWindJSON(filepath.Join(s.windStateDir(), "wind-tasks", rec.ID+".json"), rec); err != nil {
		t.Fatal(err)
	}
	novetatsMu.Lock()
	saveNovetats(s, append(loadNovetats(s), windNovetat{Ts: at(2).Unix(), Wind: wind.ID, Name: wind.Name, Source: "cor",
		Text: "Ha nevat " + tag, ID: "n-" + tag, Owner: owner}))
	novetatsMu.Unlock()
	routine := jobs.Job{ID: "rutina-" + tag, Name: "Discos " + tag, Kind: "daily", Time: "08:00", Enabled: true, Wind: wind.ID, WindOwner: owner}
	heartAt, remindAt := at(4), at(5)
	for _, j := range []jobs.Job{
		routine,
		{ID: "wind-" + wind.ID, Name: "Cor", Prompt: "vigila", Kind: "event", Enabled: true, LastAt: &heartAt, LastStatus: "ok", Wind: wind.ID, WindOwner: owner},
		{ID: "remind-" + wind.ID + "-" + tag, Prompt: "Rega " + tag, Kind: "remind", LastAt: &remindAt, LastStatus: "ok", Wind: wind.ID, WindOwner: owner},
	} {
		if _, err := s.jobs.Save(j); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.jobs.AddRun(jobs.Run{ID: "run-" + tag, Wind: wind.ID, WindOwner: owner, JobID: routine.ID, JobName: routine.Name,
		StartedAt: at(3).Add(-time.Minute), FinishedAt: at(3), Status: "ok"}); err != nil {
		t.Fatal(err)
	}
}

// Els elements d'un altre compte no surten mai, ni quan el seu vent té el
// mateix id que un de propi.
func TestActivityOnlyOwnAccount(t *testing.T) {
	rig := sharedTestRig(t)
	carlaMestral, err := rig.carla.winds.Save(companion.Wind{Name: "Mestral", Role: "mar"})
	if err != nil {
		t.Fatal(err)
	}
	if carlaMestral.ID != rig.mestral.ID {
		t.Fatalf("el test vol el mateix id als dos comptes: %s / %s", carlaMestral.ID, rig.mestral.ID)
	}
	base := time.Now().Add(-time.Hour).Truncate(time.Second)
	seedActivity(t, rig.carla, carlaMestral, "carla", "c", base)

	if _, items := activityGet(t, rig.aleix, ""); len(items) != 0 {
		t.Fatalf("l'Aleix veu activitat de la Carla: %s", activityKeys(items))
	}
	_, mine := activityGet(t, rig.carla, "")
	if len(mine) != 5 {
		t.Fatalf("la Carla no veu la seva: %s", activityKeys(mine))
	}
}

// seedLegacyHeart deixa el cor wind-<id> com el desava l'app antiga: sense
// Wind ni WindOwner, amb un batec fet. Amb dos comptes que tenen un vent amb
// aquest id, no se sap de qui és.
func seedLegacyHeart(t *testing.T, s *Server, windID string) {
	t.Helper()
	last, next := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	if _, err := s.jobs.Save(jobs.Job{ID: WindJobID(windID), Name: "Cor", Prompt: "vigila", Kind: "event", Enabled: true,
		LastAt: &last, LastStatus: "ok", NextAt: &next}); err != nil {
		t.Fatal(err)
	}
	if err := s.jobs.AddRun(jobs.Run{ID: "run-cor-antic", JobID: WindJobID(windID), Status: "ok", Output: "Ha nevat",
		StartedAt: last.Add(-time.Minute), FinishedAt: last}); err != nil {
		t.Fatal(err)
	}
}

// sameWindTwoAccounts: la Carla també té un Mestral, amb el mateix id que el
// de l'Aleix.
func sameWindTwoAccounts(t *testing.T, rig *sharedRig) {
	t.Helper()
	w, err := rig.carla.winds.Save(companion.Wind{Name: "Mestral", Role: "mar"})
	if err != nil {
		t.Fatal(err)
	}
	if w.ID != rig.mestral.ID {
		t.Fatalf("el test vol el mateix id als dos comptes: %s / %s", w.ID, rig.mestral.ID)
	}
}
