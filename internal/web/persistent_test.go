package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/runs"
)

func testPersistentHTTP(t *testing.T, s *Server, code int, id string, req *persistentRequest) persistentDetail {
	t.Helper()
	method := "GET"
	if req != nil {
		method = "POST"
	}
	data, _ := json.Marshal(req)
	rec := httptest.NewRecorder()
	s.handlePersistent(rec, httptest.NewRequest(method, "/api/persistent?id="+id, bytes.NewReader(data)))
	if rec.Code != code {
		t.Fatalf("got %d expected %d: %s", rec.Code, code, rec.Body.String())
	}
	var detail persistentDetail
	if code == 200 {
		if strings.Contains(rec.Body.String(), "private-key") || strings.Contains(rec.Body.String(), "127.0.0.1:") {
			t.Fatal("secret or origin leak")
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
	}
	return detail
}

func TestPersistentHTTPPauseQueuedResumeAndRestart(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "not available", 400) }))
	defer srv.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.cfg.Providers["p"] = config.Provider{BaseURL: srv.URL, APIKey: "private-key"}
	p := s.persistentContext()
	target := p.models["code"].Target
	testPersistentHTTP(t, s, 200, "", nil)
	testPersistentHTTP(t, s, 400, "../bad", nil)
	req := persistentRequest{Action: "start", Spec: agent.PersistentSpec{Scope: "code", Task: "Prova de cua", Rounds: 2, Minutes: 3}, Workspace: s.cwd, Target: "stale", ReviewTarget: target}
	testPersistentHTTP(t, s, 409, "", &req)
	req.Target = target
	q := s.Hub().Queue()
	block, _, err := q.Submit(func(ctx context.Context, r runs.Run) error { <-ctx.Done(); return runs.ErrCancelled }, runs.Run{Session: "held", Workspace: s.cwd})
	if err != nil {
		t.Fatal(err)
	}
	defer q.Cancel(block.ID)
	d := testPersistentHTTP(t, s, 200, "", &req)
	id := d.ID
	if !persistentID.MatchString(id) || d.Result.Status != "queued" {
		t.Fatal(d)
	}
	testPersistentHTTP(t, s, 409, "", &persistentRequest{ID: id, Action: "delete"})
	testPersistentHTTP(t, s, 409, "", &persistentRequest{ID: id, Action: "resume"})
	readTag := func(tag string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/api/persistent?id="+id, nil)
		r.Header.Set("If-None-Match", tag)
		s.handlePersistent(w, r)
		if w.Code != code || w.Header().Get("ETag") == "" || code == 304 && w.Body.Len() != 0 {
			t.Fatalf("status %d tag %s", w.Code, w.Header().Get("ETag"))
		}
		return w.Header().Get("ETag")
	}
	tag := readTag("", 200)
	readTag(tag, 304)
	testPersistentHTTP(t, s, 200, "", &persistentRequest{ID: id, Action: "note", Note: "Mantén les dates."})
	readTag(tag, 200)
	// A separate process sees just the saved state. It cannot inherit a
	// grant or silently start a queued run.
	other := new(persistentJobs)
	path := filepath.Join(p.dir, id+".json")
	onDisk, err := other.load(path)
	if err != nil || onDisk.Result.Status != "paused" || onDisk.Result.Reason != "restart" || len(onDisk.Notes) != 1 {
		t.Fatal(onDisk, err)
	}
	testPersistentHTTP(t, s, 200, "", &persistentRequest{ID: id, Action: "pause"})
	await := func(state string) {
		t.Helper()
		for until := time.Now().Add(4 * time.Second); time.Now().Before(until); {
			if d = testPersistentHTTP(t, s, 200, id, nil); d.Result.Status == state {
				return
			}
			time.Sleep(time.Millisecond * 10)
		}
		t.Fatalf("didn't reach %s: %+v", state, d)
	}
	await("paused")
	req.ID, req.Action = id, "resume"
	req.Renew = &persistentRenewal{Rounds: 4, Minutes: 9999}
	testPersistentHTTP(t, s, 400, "", &req)
	req.Renew.Minutes = 7
	renewed := testPersistentHTTP(t, s, 200, "", &req)
	if renewed.Spec.Rounds != 4 || renewed.Spec.Minutes != 7 || renewed.Spec.Scope != "code" || len(renewed.Notes) != 1 {
		t.Fatal(renewed)
	}
	testPersistentHTTP(t, s, 200, "", &persistentRequest{ID: id, Action: "stop"})
	await("stopped")
	testPersistentHTTP(t, s, 409, "", &req)
	testPersistentHTTP(t, s, 204, "", &persistentRequest{ID: id, Action: "delete"})
	testPersistentHTTP(t, s, 404, id, nil)
}

func TestPersistentApprovalHasFreshTokenAndNeverPersistsArguments(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	s.user = &User{Name: "A"}
	p := &s.Hub().persistent
	j := &persistentJob{record: persistentRecord{ID: newPersistentID(), Result: agent.PersistentResult{Status: "running"}}}
	id := j.record.ID
	path := filepath.Join(s.persistentContext().dir, id+".json")
	p.live = map[string]*persistentJob{path: j}
	done := make(chan bool, 1)
	var call llm.ToolCall
	call.Function.Name = "write"
	call.Function.Arguments = `{"path":"sample","content":"ephemeral-string"}`
	go func() { done <- p.approve(context.Background(), j, call, "manual", 2*time.Second) }()
	var d persistentDetail
	for until := time.Now().Add(time.Second); time.Now().Before(until); {
		d = testPersistentHTTP(t, s, 200, id, nil)
		if d.Approval != nil {
			break
		}
		time.Sleep(time.Millisecond * 10)
	}
	if d.Approval == nil || d.Approval.Args != call.Function.Arguments {
		t.Fatal("missing approval")
	}
	testPersistentHTTP(t, s, 200, "", &persistentRequest{ID: id, Action: "note", Note: "Canvi"})
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, []byte(d.Approval.Token)) || bytes.Contains(data, []byte("ephemeral-string")) {
		t.Fatal("stored live request", err)
	}
	yes := true
	req := persistentRequest{Action: "answer", ID: id, Token: "old", Approve: &yes}
	testPersistentHTTP(t, s, 409, "", &req)
	req.Token = d.Approval.Token
	s.user = &User{Name: "B"}
	testPersistentHTTP(t, s, 404, "", &req)
	s.user = &User{Name: "A"}
	testPersistentHTTP(t, s, 200, "", &req)
	testPersistentHTTP(t, s, 409, "", &req)
	if !<-done {
		t.Fatal("did not confirm")
	}
}

func TestPersistentActivityStaysLiveAndImmutable(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example.json")
	j := &persistentJob{record: persistentRecord{ID: "example", Result: agent.PersistentResult{Status: "running"}}}
	p := persistentJobs{live: map[string]*persistentJob{file: j}}
	start := time.Now().UTC()
	j.noteActivity(agent.PersistentActivity{At: start, Round: 1, Kind: "read", Sequence: 1, State: "running", File: "once.txt"})
	old, err := p.load(file)
	if err != nil {
		t.Fatal(err)
	}
	j.noteActivity(agent.PersistentActivity{At: start, Round: 1, Kind: "read", Sequence: 1, State: "ok", File: "once.txt"})
	d, err := p.load(file)
	if err != nil || len(d.Activity) != 1 || d.Activity[0].State != "ok" || old.Activity[0].State != "running" || old.etag() == d.etag() {
		t.Fatalf("snapshot mutation or stale tag: %+v %+v", old.Activity, d.Activity)
	}
	for i := 1; i <= 38; i++ {
		j.noteActivity(agent.PersistentActivity{At: start.Add(time.Duration(i) * time.Second), Round: 2, Kind: "read", Sequence: i})
	}
	if len(j.activity) != 18 || j.activity[0].Sequence != 21 || j.activity[17].Sequence != 38 {
		t.Fatal("unbounded live progress")
	}
	if err := persistentSave(file, d.persistentRecord); err != nil {
		t.Fatal(err)
	}
	delete(p.live, file)
	after, err := p.load(file)
	raw, _ := os.ReadFile(file)
	if err != nil || after.Result.Status != "paused" || len(after.Activity) > 0 || bytes.Contains(raw, []byte("once.txt")) || bytes.Contains(raw, []byte("activity")) {
		t.Fatal("live activity leaked to storage")
	}
}

func TestPersistentReconnectRestoresOnlyOptedInDraft(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadRequest)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	s.cfg.Providers["p"] = config.Provider{BaseURL: srv.URL, APIKey: "private-key"}
	s.Hub()
	c := s.persistentContext()
	now := time.Now().UTC()
	d := persistentRecord{ID: newPersistentID(), First: 1, AutoRecover: true, Started: now, Expires: now.Add(5 * time.Minute), Worker: c.models["draft"], Reviewer: c.models["draft"], Spec: agent.PersistentSpec{Scope: "draft", Task: "Prova de represa", Minutes: 5, Rounds: 6}, Result: agent.PersistentResult{Status: "running", Rounds: 1, Steps: 1}}
	save := func(d persistentRecord) {
		if err := persistentSave(filepath.Join(c.dir, d.ID+".json"), d); err != nil {
			t.Fatal(err)
		}
	}
	save(d)
	stale := d
	stale.ID = newPersistentID()
	stale.Worker.Target = "changed"
	save(stale)
	queued := d
	queued.ID = newPersistentID()
	queued.Result.Status = "queued"
	save(queued)
	s.recoverDrafts()
	s.recoverDrafts()
	got := testPersistentHTTP(t, s, 200, d.ID, nil)
	if got.Result.Reason == "restart" || got.AutoRecover || got.Spec.Rounds != 4 || got.Spec.Minutes > 4 {
		t.Fatalf("invalid recovery %+v", got)
	}
	for _, id := range []string{queued.ID, stale.ID} {
		if other := testPersistentHTTP(t, s, 200, id, nil); other.Result.Reason != "restart" {
			t.Fatal("unexpected recovery", other)
		}
	}
	p := &s.hub.persistent
	p.mu.Lock()
	job := p.live[filepath.Join(c.dir, d.ID+".json")]
	p.mu.Unlock()
	if job != nil {
		<-s.hub.Queue().Done(job.run)
	}
}

func TestPersistentRequiredCheckRespectsAccess(t *testing.T) {
	const check = "node --test"
	var call llm.ToolCall
	call.Function.Name, call.Function.Arguments = "bash", `{"command":"node --test"}`
	dir := t.TempDir()
	for _, tc := range []struct {
		mode, access, rule, want string
	}{
		{agent.ModeCode, config.AccessAsk, "", "ask"},
		{agent.ModeCode, config.AccessEdits, "", "allow"},
		{agent.ModeAutonomous, config.AccessAsk, "", "allow"},
		{agent.ModeCode, config.AccessAsk, "deny", "deny"},
		{agent.ModeCode, config.AccessEdits, "deny", "deny"},
		{agent.ModeAutonomous, config.AccessEdits, "deny", "deny"},
	} {
		cfg := &config.Config{}
		cfg.Permissions.Access = tc.access
		if tc.rule != "" {
			cfg.Permissions.Tools = map[string]string{"bash": tc.rule}
		}
		pol := agent.PolicyFromConfig(cfg, dir)
		if got := persistentDecision(pol, tc.mode, check, call); got != tc.want {
			t.Errorf("%s/%s/%s: %s, want %s", tc.mode, tc.access, tc.rule, got, tc.want)
		}
	}
}
