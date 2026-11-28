package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gregal/internal/events"
)

func statsEv(t *testing.T, at time.Time, sess string, run int, kind string, payload any) events.Event {
	t.Helper()
	e := events.Event{At: at, SessionID: sess, RunID: run, Kind: kind}
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		e.Payload = raw
	}
	return e
}

func TestStatsAndReplayEndpoints(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	s.Hub()
	now := time.Now()
	for _, e := range []events.Event{
		statsEv(t, now, s.id, 7, "run_started", nil),
		statsEv(t, now, s.id, 7, "tool_call", map[string]string{"id": "c1", "name": "bash", "args": `{"command":"go test ./..."}`}),
		statsEv(t, now, s.id, 7, "token", nil),
		statsEv(t, now, s.id, 7, "tool_result", map[string]string{"id": "c1", "name": "bash", "output": "ok"}),
		statsEv(t, now, s.id, 7, "delegate", map[string]any{"id": "d1", "task": "t", "status": "working"}),
		statsEv(t, now, s.id, 7, "run_completed", nil),
		statsEv(t, now, s.id, 8, "run_started", nil),
		statsEv(t, now, "other", 9, "run_started", nil),
	} {
		e.User = s.usuari()
		if _, err := s.Hub().eventStore.Append(e); err != nil {
			t.Fatal(err)
		}
	}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	rec := get("/api/stats?range=week")
	var rep statsReport
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &rep) != nil || rep.Turns != 3 || rep.ToolCalls != 1 || rep.CheckRuns != 1 {
		t.Fatalf("stats: %d %s", rec.Code, rec.Body.String())
	}
	if rec := get("/api/stats?range=year"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad range must be 400, got %d", rec.Code)
	}

	rec = get("/api/replay")
	var list struct {
		Runs []replayRun `json:"runs"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list.Runs) != 2 {
		t.Fatalf("runs: %d %s", rec.Code, rec.Body.String())
	}
	if r := list.Runs[1]; r.RunID != 7 || r.State != "completed" || r.Tools != 1 || r.Agents != 1 || list.Runs[0].State != "running" {
		t.Fatalf("run summary: %+v", list.Runs)
	}
	rec = get("/api/replay?run_id=7")
	var one struct {
		Events []events.Event `json:"events"`
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &one) != nil || len(one.Events) != 5 {
		t.Fatalf("replay events (tokens must be skipped): %d %s", rec.Code, rec.Body.String())
	}
	if rec := get("/api/replay?run_id=9"); rec.Code != http.StatusNotFound {
		t.Fatalf("a run of another conversation must be 404, got %d", rec.Code)
	}
	if rec := get("/api/replay?run_id=x"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad run id must be 400, got %d", rec.Code)
	}
}
