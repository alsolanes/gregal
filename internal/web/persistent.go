package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/privatefile"
	"gregal/internal/runs"
)

// Persistent tasks belong to a profile, not to the browser or the lifetime
// of one SSE connection. Drafts may opt into one bounded recovery after restart.
type persistentJobs struct {
	scanned sync.Map // profile directories checked on first connection
	mu      sync.Mutex
	live    map[string]*persistentJob // keyed by profile path AND task ID
}

type persistentJob struct {
	record   persistentRecord
	run      int64
	pending  *persistentApproval
	reply    chan bool
	stop     string
	timeout  bool
	activity []agent.PersistentActivity
}

// The desktop clock can return the same value for several consecutive
// edits. Give each visible change a distinct stamp, including updates from
// parallel tools, so an unchanged ETag cannot conceal an edit.
func persistentStamp(now, previous time.Time) time.Time {
	if !now.After(previous) {
		return previous.Add(time.Nanosecond)
	}
	return now
}

// Keep a small immutable snapshot for API readers even after releasing
// the jobs mutex. Completion replaces a running tool with the same ID.
func (j *persistentJob) noteActivity(a agent.PersistentActivity) {
	const capacity = 18
	if len(j.activity) > 0 {
		a.At = persistentStamp(a.At, j.activity[len(j.activity)-1].At)
	}
	next := make([]agent.PersistentActivity, 0, capacity+1)
	for _, item := range j.activity {
		if a.Sequence != 0 && item.Round == a.Round && item.Sequence == a.Sequence {
			continue
		}
		next = append(next, item)
	}
	next = append(next, a)
	j.activity = next[max(0, len(next)-capacity):]
}

type persistentApproval struct {
	Token  string `json:"token"`
	Tool   string `json:"tool"`
	Args   string `json:"args"`
	Reason string `json:"reason"`
}

type persistentModel struct {
	Name       string `json:"name"`
	Target     string `json:"target"`
	Local      bool   `json:"local"`
	Allowed    bool   `json:"allowed"`
	Catalog    bool   `json:"catalog,omitempty"`
	Selectable bool   `json:"selectable"`
}

type persistentRecord struct {
	AutoRecover bool `json:"autoRecover,omitempty"`
	hardStop    time.Time
	Wind        string                 `json:"wind,omitempty"`
	WindName    string                 `json:"windName,omitempty"`
	WindCreated string                 `json:"windCreated,omitempty"`
	ID          string                 `json:"id"`
	Workspace   string                 `json:"workspace,omitempty"`
	Worker      persistentModel        `json:"worker"`
	Reviewer    persistentModel        `json:"reviewer"`
	Spec        agent.PersistentSpec   `json:"spec"`
	Result      agent.PersistentResult `json:"result"`
	Notes       []string               `json:"notes,omitempty"`
	Updated     time.Time              `json:"updated"`
	Started     time.Time              `json:"started"`
	Expires     time.Time              `json:"expires"`
	First       int                    `json:"first"`
	Phase       string                 `json:"phase,omitempty"`
	Round       int                    `json:"round,omitempty"`
	Step        int                    `json:"step,omitempty"`
	Tools       []string               `json:"tools,omitempty"`
}

type persistentDetail struct {
	persistentRecord
	Approval *persistentApproval        `json:"approval,omitempty"` // never written
	Activity []agent.PersistentActivity `json:"activity,omitempty"` // live only
}

type persistentSummary struct {
	ID       string    `json:"id"`
	Task     string    `json:"task"`
	Scope    string    `json:"scope"`
	Status   string    `json:"status"`
	Phase    string    `json:"phase,omitempty"`
	Updated  time.Time `json:"updated"`
	Approval bool      `json:"approval,omitempty"`
}

type persistentRenewal struct {
	Check    *string `json:"check,omitempty"`
	Minutes  int     `json:"minutes"`
	Rounds   int     `json:"rounds"`
	Reviewer bool    `json:"reviewer"`
}

type persistentRequest struct {
	AutoRecover   bool `json:"autoRecover,omitempty"`
	recovering    bool
	Wind          string               `json:"wind,omitempty"`
	Renew         *persistentRenewal   `json:"renew,omitempty"`
	Action        string               `json:"action"`
	ID            string               `json:"id"`
	Spec          agent.PersistentSpec `json:"spec"`
	Target        string               `json:"target"`
	ReviewTarget  string               `json:"reviewTarget"`
	LocalWorker   bool                 `json:"localWorker,omitempty"`
	LocalReviewer bool                 `json:"localReviewer,omitempty"`
	Workspace     string               `json:"workspace"`
	Note          string               `json:"note"`
	Token         string               `json:"token"`
	Approve       *bool                `json:"approve"`
}

const persistentLimit = 40

var persistentID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func newPersistentID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func persistentDescriptor(c *config.Config, r config.Role) persistentModel {
	p := c.Providers[r.Provider]
	target := sha256.Sum256([]byte(strings.Join([]string{r.Provider, p.Type, p.BaseURL, r.Model}, "\x00")))
	local := llm.IsLocalBase(p.BaseURL)
	if p.Local != nil {
		local = *p.Local
	}
	return persistentModel{Name: r.Provider + " / " + r.Model, Local: local, Target: hex.EncodeToString(target[:]), Selectable: r.LongRunsAllowed(), Allowed: c.LongRunsAllowed(r.Provider, r.Model) && r.LongRunsAllowed() && r.Model != "" && r.Model != "off" && p.BaseURL != ""}
}

type persistentContext struct {
	draftWind      agent.DraftWind
	dir, workspace string
	cfg            config.Config
	roles          map[string]config.Role
	models         map[string]persistentModel
	gated          bool
	mode           string // the permission level chosen for this session
}

func (s *Server) persistentContext() persistentContext {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer bloquejaConfig(s.cfg)()
	_, code := s.roleRefFor("code")
	_, draft := s.windRoleRef()
	if draft.Model == "" {
		_, draft = s.roleRefFor("chat")
	}
	cfg := s.cfg.For(code)
	c := persistentContext{cfg: *cfg, workspace: filepath.Clean(s.cwd), gated: s.gated, mode: s.currentActMode(),
		roles:  map[string]config.Role{"code": code, "inspect": code, "draft": draft, "reviewer": cfg.Roles[cfg.AutonomousConfig().ReviewerRole]},
		models: make(map[string]persistentModel)}
	// Freeze the model map before releasing the configuration lock. In a
	// long job, later settings edits must not change its provider or key.
	c.cfg.Providers = maps.Clone(s.cfg.Providers)
	c.cfg.Roles = maps.Clone(cfg.Roles)
	if base := s.windStateDir(); base != "" {
		c.dir = filepath.Join(base, "persistent")
	}
	for k, r := range c.roles {
		c.models[k] = persistentDescriptor(&c.cfg, r)
	}
	return c
}

func persistentActive(status string) bool {
	return status == "queued" || status == "running" || status == "stopping"
}

func persistentSave(path string, r persistentRecord) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if fi, err := os.Lstat(path); err == nil && !fi.Mode().IsRegular() {
		return os.ErrInvalid
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if len(b) > 2<<20 {
		return os.ErrInvalid
	}
	return privatefile.Write(path, b)
}

func (p *persistentJobs) load(path string) (persistentDetail, error) {
	if j := p.live[path]; j != nil {
		return persistentDetail{persistentRecord: j.record, Approval: j.pending, Activity: j.activity}, nil
	}
	var detail persistentDetail
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
		return detail, os.ErrNotExist
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &detail.persistentRecord) != nil || detail.ID+".json" != filepath.Base(path) {
		return detail, os.ErrNotExist
	}
	if detail.Result.Status != "running" {
		detail.AutoRecover = false
	}
	if persistentActive(detail.Result.Status) {
		detail.Result.Status, detail.Result.Reason, detail.Phase = "paused", "restart", ""
	}
	return detail, nil
}

func (p *persistentJobs) list(dir string, user *User, liveOnly bool) ([]persistentSummary, error) {
	result := []persistentSummary{}
	paths := make(map[string]bool)
	if !liveOnly {
		files, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		for _, f := range files {
			if strings.HasSuffix(f.Name(), ".json") && persistentID.MatchString(strings.TrimSuffix(f.Name(), ".json")) {
				paths[filepath.Join(dir, f.Name())] = true
			}
		}
	}
	for path := range p.live {
		if filepath.Dir(path) == dir {
			paths[path] = true
		}
	}
	for path := range paths {
		d, err := p.load(path)
		if err != nil || d.Workspace != "" && !user.Allowed(d.Workspace) {
			continue
		}
		result = append(result, d.summary())
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Approval != result[j].Approval {
			return result[i].Approval
		}
		if persistentActive(result[i].Status) != persistentActive(result[j].Status) {
			return persistentActive(result[i].Status)
		}
		return result[i].Updated.After(result[j].Updated)
	})
	return result, nil
}

func (d persistentDetail) summary() persistentSummary {
	task := strings.Join(strings.Fields(d.Spec.Task), " ")
	if r := []rune(task); len(r) > 110 {
		task = string(r[:109]) + "…"
	}
	return persistentSummary{d.ID, task, d.Spec.Scope, d.Result.Status, d.Phase, d.Updated, d.Approval != nil}
}

// A required check can run arbitrary project code. With "ask before
// changes" the user must confirm it even if the shell recognises its name
// as a test command. Keep explicit denials and other access levels intact.
func persistentDecision(policy *agent.Policy, mode, check string, call llm.ToolCall) string {
	name := call.Function.Name
	d, _ := policy.Decide(mode, name, call.Function.Arguments)
	if d == "allow" && name == "bash" && check != "" && check != "none" && policy.AskEdits && mode != agent.ModeAutonomous {
		return "ask"
	}
	return d
}

func (p *persistentJobs) approve(ctx context.Context, j *persistentJob, c llm.ToolCall, why string, timeout time.Duration) bool {
	p.mu.Lock()
	if j.stop != "" || ctx.Err() != nil || j.pending != nil {
		p.mu.Unlock()
		return false
	}
	reply := make(chan bool, 1)
	j.reply = reply
	j.pending = &persistentApproval{newPersistentID(), c.Function.Name, c.Function.Arguments, why}
	j.record.Phase = "approval"
	p.mu.Unlock()
	var alarm <-chan time.Time
	if timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		alarm = timer.C
	}
	timedOut, approved := false, false
	select {
	case <-ctx.Done():
	case <-alarm:
		timedOut = true
	case approved = <-reply:
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	j.pending, j.reply, j.timeout = nil, nil, timedOut
	j.record.Phase = "work"
	return approved && ctx.Err() == nil && j.stop == ""
}

// Called under p.mu. The executor acquires the same mutex on entry. This
// makes the queue ID and queued checkpoint visible before any first action.
func (p *persistentJobs) start(q *runs.Queue, path string, c persistentContext, rec persistentRecord) error {
	rec.Result.Status, rec.Result.Reason = "queued", ""
	rec.Phase, rec.Step, rec.Round, rec.Tools = "queued", 0, rec.Result.Rounds+1, nil
	rec.First = rec.Round
	rec.Updated = persistentStamp(time.Now().UTC(), rec.Updated)
	rec.Started, rec.Expires = time.Time{}, time.Time{}
	if err := persistentSave(path, rec); err != nil {
		return err
	}
	j := &persistentJob{record: rec}
	if p.live == nil {
		p.live = make(map[string]*persistentJob)
	}
	p.live[path] = j
	policy := agent.PolicyFromConfig(&c.cfg, rec.Workspace)
	exec := func(ctx context.Context, run runs.Run) error {
		p.mu.Lock()
		if j.stop != "" || ctx.Err() != nil {
			p.mu.Unlock()
			return runs.ErrCancelled
		}
		j.record.Result.Status = "running"
		j.record.Started = time.Now().UTC()
		j.record.Expires = j.record.Started.Add(time.Duration(rec.Spec.Minutes) * time.Minute)
		if !rec.hardStop.IsZero() {
			j.record.Expires = rec.hardStop
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, rec.hardStop)
			defer cancel()
		}
		j.record.Phase = "work"
		if rec.AutoRecover && persistentSave(path, j.record) != nil {
			j.record.AutoRecover = false
		}
		p.mu.Unlock()
		var lastNotes []string
		outcome := agent.RunPersistent(ctx, llm.New(), &c.cfg, rec.Spec, agent.PersistentOptions{
			DraftWind: c.draftWind, Seed: rec.Result, Dir: rec.Workspace, Worker: c.roles[rec.Spec.Scope], Reviewer: c.roles["reviewer"],
			Approve: func(ctx context.Context, call llm.ToolCall, why string) bool {
				switch persistentDecision(policy, c.mode, rec.Spec.Check, call) {
				case "allow":
					return ctx.Err() == nil
				case "ask":
					return p.approve(ctx, j, call, why, c.cfg.ApprovalTimeout())
				default:
					return false
				}
			},
			Notes: func() []string {
				p.mu.Lock()
				defer p.mu.Unlock()
				lastNotes = slices.Clone(j.record.Notes)
				return lastNotes
			},
			Activity: func(a agent.PersistentActivity) {
				p.mu.Lock()
				defer p.mu.Unlock()
				if j.stop == "" {
					j.noteActivity(a)
				}
			},
			Progress: func(phase string, n, step int, names []string) {
				p.mu.Lock()
				defer p.mu.Unlock()
				j.progress(phase, n, step, names)
			},
			Checkpoint: func(r agent.PersistentResult) error {
				p.mu.Lock()
				defer p.mu.Unlock()
				if j.stop != "" {
					return context.Canceled
				}
				j.record.Result = r
				j.record.Updated = persistentStamp(time.Now().UTC(), j.record.Updated)
				return persistentSave(path, j.record)
			},
		})
		p.mu.Lock()
		defer p.mu.Unlock()
		if j.timeout && outcome.Reason == "denied" {
			outcome.Status, outcome.Reason = "paused", "timeout"
		}
		if outcome.Status == "done" && !slices.Equal(lastNotes, j.record.Notes) {
			outcome.Status, outcome.Reason = "paused", "guidance"
		}
		j.record.Result = outcome
		p.finish(path, j)
		if ctx.Err() != nil {
			return runs.ErrCancelled
		}
		return nil
	}
	r, _, err := q.Submit(exec, runs.Run{Session: "persistent:" + rec.ID, Workspace: rec.Workspace, Priority: runs.PriorityBackground})
	if err != nil {
		delete(p.live, path)
		return err
	}
	j.run = r.ID
	go func() {
		<-q.Done(r.ID)
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.live[path] == j && persistentActive(j.record.Result.Status) {
			// The queue may have cancelled the task before it ever ran.
			j.record.Result.Status, j.record.Result.Reason = "paused", "interrupted"
			p.finish(path, j)
		}
	}()
	return nil
}

func (j *persistentJob) progress(phase string, n, step int, names []string) {
	if j.stop != "" {
		return
	}
	if phase == "review" || phase == "summarize" || (phase == "work" && step == 0) {
		j.noteActivity(agent.PersistentActivity{Kind: phase, Round: n, At: time.Now().UTC()})
	}
	j.record.Phase, j.record.Round, j.record.Step = phase, n, step
	j.record.Tools = nil
	for _, name := range names {
		switch name {
		case "read", "grep", "glob", "symbols", "write", "edit", "patch", "bash":
			if !slices.Contains(j.record.Tools, name) {
				j.record.Tools = append(j.record.Tools, name)
			}
		}
	}
}

func (p *persistentJobs) finish(path string, j *persistentJob) {
	if j.stop != "" {
		j.record.Result.Status, j.record.Result.Reason = j.stop, j.stop
	}
	j.record.Phase, j.record.Tools = "", nil
	j.record.Updated = persistentStamp(time.Now().UTC(), j.record.Updated)
	j.pending, j.reply, j.activity = nil, nil, nil
	if persistentSave(path, j.record) != nil {
		// Keep the latest answer retrievable in memory on a full disk.
		j.record.Result.Status, j.record.Result.Reason = "error", "storage"
		return
	}
	delete(p.live, path)
}

// A waiting task can carry a large draft or approval. Poll a small stamp
// instead of transferring the same material for the entire lease.
func (d persistentDetail) etag() string {
	token := ""
	if d.Approval != nil {
		token = d.Approval.Token
	}
	var activity time.Time
	if len(d.Activity) > 0 {
		activity = d.Activity[len(d.Activity)-1].At
	}
	b, _ := json.Marshal([]any{d.ID, d.Updated, len(d.Notes), d.Result.Rounds, d.Result.Status, d.Result.Reason, d.Phase, d.Round, d.Step, d.Tools, activity, token})
	sum := sha256.Sum256(b)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func (s *Server) handlePersistent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	c := s.persistentContext()
	if c.dir == "" {
		http.Error(w, "storage", http.StatusServiceUnavailable)
		return
	}
	p := &s.Hub().persistent
	switch r.Method {
	case http.MethodGet:
		s.readPersistent(w, r, p, c)
	case http.MethodPost:
		s.changePersistent(w, r, p, c)
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
	}
}

// A slow reader must never hold the jobs lock, even on an error path.
func (s *Server) readPersistent(w http.ResponseWriter, r *http.Request, p *persistentJobs, c persistentContext) {
	id := r.URL.Query().Get("id")
	if id != "" {
		if !persistentID.MatchString(id) {
			http.Error(w, "id", http.StatusBadRequest)
			return
		}
		p.mu.Lock()
		d, err := p.load(filepath.Join(c.dir, id+".json"))
		p.mu.Unlock()
		if err != nil || d.Workspace != "" && !s.user.Allowed(d.Workspace) {
			http.Error(w, "missing", http.StatusNotFound)
			return
		}
		tag := d.etag()
		w.Header().Set("ETag", tag)
		if r.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeJSON(w, d)
		return
	}
	if r.URL.Query().Get("local") == "1" {
		options, failed := s.persistentLocalModels(c, false)
		list := make([]persistentModel, 0, len(options))
		for _, v := range options {
			list = append(list, v.model)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
		writeJSON(w, map[string]any{"models": list, "offline": failed})
		return
	}
	active := r.URL.Query().Get("active") == "1"
	p.mu.Lock()
	tasks, err := p.list(c.dir, s.user, active)
	p.mu.Unlock()
	if err != nil {
		http.Error(w, "storage", http.StatusInternalServerError)
		return
	}
	if active {
		writeJSON(w, map[string]any{"tasks": tasks})
		return
	}
	limits := c.cfg.AutonomousConfig()
	ws := c.workspace
	if !filepath.IsAbs(ws) || !s.user.Allowed(ws) {
		ws = ""
	}
	writeJSON(w, map[string]any{"tasks": tasks, "workspace": ws, "models": c.models, "windDrafts": true, "draftRecovery": limits.MaxCostUSD <= 0, "hasLocal": c.hasLocalProvider(), "gated": c.gated, "maxMinutes": min(1440, limits.MaxMinutes), "maxRounds": agent.MaxPersistentRounds, "maxSteps": limits.MaxToolSteps, "maxCost": limits.MaxCostUSD, "checks": agent.PersistentChecks(), "verify_only": true})
}

type persistentProblem struct {
	status int
	code   string
}

func (s *Server) changePersistent(w http.ResponseWriter, r *http.Request, p *persistentJobs, c persistentContext) {
	var req persistentRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 80<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF || req.Action == "" {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	var choices map[string]persistentChoice
	if (req.Action == "start" || req.Action == "resume") && (req.LocalWorker || req.LocalReviewer) {
		// Verify the advertised chat model outside the jobs lock, then
		// recheck current local designation and target on the fresh config.
		choices, _ = s.persistentLocalModels(c, true)
		fresh := s.persistentContext()
		if fresh.dir != c.dir {
			http.Error(w, "workspace", http.StatusConflict)
			return
		}
		c = fresh
	}
	q := s.Hub().Queue()
	d, problem := s.applyPersistent(p, q, c, req, choices)
	if problem != nil {
		http.Error(w, problem.code, problem.status)
		return
	}
	if req.Action == "delete" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, d)
}

func (s *Server) applyPersistent(p *persistentJobs, q *runs.Queue, c persistentContext, req persistentRequest, choices map[string]persistentChoice) (persistentDetail, *persistentProblem) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var d persistentDetail
	if req.Action == "start" && req.ID == "" {
		tasks, err := p.list(c.dir, s.user, false)
		if err != nil {
			return d, &persistentProblem{http.StatusInternalServerError, "storage"}
		}
		if len(tasks) >= persistentLimit {
			return d, &persistentProblem{http.StatusConflict, "full"}
		}
		req.ID = newPersistentID()
	} else if req.Action == "start" || !persistentID.MatchString(req.ID) {
		return d, &persistentProblem{http.StatusBadRequest, "id"}
	}
	path := filepath.Join(c.dir, req.ID+".json")
	if req.Action != "start" {
		var err error
		d, err = p.load(path)
		if err != nil || d.Workspace != "" && !s.user.Allowed(d.Workspace) {
			return d, &persistentProblem{http.StatusNotFound, "missing"}
		}
	}
	j := p.live[path]
	active := j != nil && persistentActive(j.record.Result.Status)
	switch req.Action {
	case "start", "resume":
		if req.recovering {
			if active || !d.recoveryBudget(time.Now(), c.cfg.AutonomousConfig().MaxCostUSD) {
				return d, &persistentProblem{http.StatusConflict, "changed"}
			}
			remainingSteps := c.cfg.AutonomousConfig().MaxToolSteps - d.Result.Steps - 1
			if remainingSteps <= 0 {
				return d, &persistentProblem{http.StatusConflict, "changed"}
			}
			d.Spec.Rounds = min(d.Spec.Rounds, remainingSteps)
			req.Target, req.ReviewTarget = d.Worker.Target, d.Reviewer.Target
		}
		d.AutoRecover = req.Action == "start" && req.AutoRecover && req.Spec.Scope == "draft" && !req.LocalWorker && !req.LocalReviewer && c.cfg.AutonomousConfig().MaxCostUSD <= 0
		if problem := s.preparePersistent(&d, req, &c, choices, active); problem != nil {
			return d, problem
		}
		if problem := s.bindDraftWind(&d, req, &c); problem != nil {
			return d, problem
		}
		if err := p.start(q, path, c, d.persistentRecord); err != nil {
			return d, &persistentProblem{http.StatusInternalServerError, "storage"}
		}
		return persistentDetail{persistentRecord: p.live[path].record}, nil
	default:
		problem := p.controlPersistent(q, path, req, &d, j, active)
		return d, problem
	}
}

func (s *Server) preparePersistent(d *persistentDetail, req persistentRequest, c *persistentContext, choices map[string]persistentChoice, active bool) *persistentProblem {
	if active || d.Result.Status == "done" || d.Result.Status == "stopped" {
		return &persistentProblem{http.StatusConflict, "changed"}
	}
	if c.gated {
		return &persistentProblem{http.StatusConflict, "setup"}
	}
	if req.Action == "start" {
		d.Spec, d.ID = req.Spec, req.ID
		d.Spec.Task = strings.TrimSpace(d.Spec.Task)
		if d.Spec.Scope != "draft" {
			d.Workspace = c.workspace
		}
	}
	if req.Renew != nil {
		if problem := req.renewSpec(d); problem != nil {
			return problem
		}
	}
	if err := d.Spec.Validate(&c.cfg); err != nil {
		return &persistentProblem{http.StatusBadRequest, err.Error()}
	}
	if d.Workspace != "" {
		if d.Workspace != req.Workspace || c.workspace != d.Workspace {
			return &persistentProblem{http.StatusConflict, "workspace"}
		}
		if _, status, _ := s.resolveWorkspace(d.Workspace); status != 0 {
			return &persistentProblem{status, "workspace"}
		}
	} else if d.Spec.Scope != "draft" {
		return &persistentProblem{http.StatusConflict, "workspace"}
	}
	return c.pickPersistentRoles(d, req, choices)
}

func (req persistentRequest) renewSpec(d *persistentDetail) *persistentProblem {
	if req.Action != "resume" {
		return &persistentProblem{http.StatusBadRequest, "invalid"}
	}
	if req.Renew.Check != nil && *req.Renew.Check != d.Spec.Check {
		if d.Spec.Scope != "code" || len(d.Result.FailedChecks) > 0 {
			return &persistentProblem{http.StatusConflict, "pending_check"}
		}
		d.Spec.Check = *req.Renew.Check
	}
	d.Spec.Minutes, d.Spec.Rounds, d.Spec.Reviewer = req.Renew.Minutes, req.Renew.Rounds, req.Renew.Reviewer
	return nil
}

func (c *persistentContext) pickPersistentRoles(d *persistentDetail, req persistentRequest, choices map[string]persistentChoice) *persistentProblem {
	if req.LocalWorker && !c.choose(d.Spec.Scope, req.Target, choices) {
		return &persistentProblem{http.StatusConflict, "local_changed"}
	}
	if req.LocalReviewer && (!d.Spec.Reviewer || !c.choose("reviewer", req.ReviewTarget, choices)) {
		return &persistentProblem{http.StatusConflict, "local_changed"}
	}
	d.Worker = c.models[d.Spec.Scope]
	d.Reviewer = d.Worker
	if d.Spec.Reviewer {
		d.Reviewer = c.models["reviewer"]
	}
	if !d.Worker.Allowed || !d.Reviewer.Allowed {
		return &persistentProblem{http.StatusConflict, "model"}
	}
	if d.Worker.Target != req.Target || d.Reviewer.Target != req.ReviewTarget {
		return &persistentProblem{http.StatusConflict, "model_changed"}
	}
	return nil
}

func (p *persistentJobs) controlPersistent(q *runs.Queue, path string, req persistentRequest, d *persistentDetail, j *persistentJob, active bool) *persistentProblem {
	switch req.Action {
	case "pause", "stop":
		if !active || j.stop != "" {
			return &persistentProblem{http.StatusConflict, "changed"}
		}
		if j.record.AutoRecover {
			rec := j.record
			rec.AutoRecover = false
			rec.Result.Status = "stopping"
			if persistentSave(path, rec) != nil {
				return &persistentProblem{http.StatusInternalServerError, "storage"}
			}
			j.record = rec
		}
		j.stop = "paused"
		if req.Action == "stop" {
			j.stop = "stopped"
		}
		j.pending = nil
		j.record.Result.Status = "stopping"
		q.Cancel(j.run)
		*d = persistentDetail{persistentRecord: j.record}
	case "answer":
		if !active || !j.canAnswer(req) {
			return &persistentProblem{http.StatusConflict, "changed"}
		}
		j.pending = nil
		j.reply <- *req.Approve
		d.Approval = nil
	case "note":
		return d.addPersistentNote(path, req.Note, j)
	case "delete":
		if active {
			return &persistentProblem{http.StatusConflict, "changed"}
		}
		if err := os.Remove(path); err != nil {
			return &persistentProblem{http.StatusInternalServerError, "storage"}
		}
		delete(p.live, path)
	default:
		return &persistentProblem{http.StatusBadRequest, "action"}
	}
	return nil
}

func (j *persistentJob) canAnswer(req persistentRequest) bool {
	return j.stop == "" && j.pending != nil && j.pending.Token == req.Token && req.Approve != nil
}

func (d *persistentDetail) addPersistentNote(path, raw string, j *persistentJob) *persistentProblem {
	note := strings.TrimSpace(raw)
	if note == "" || strings.ContainsRune(note, 0) || utf8.RuneCountInString(note) > 1000 {
		return &persistentProblem{http.StatusBadRequest, "note"}
	}
	if d.Result.Status == "done" || d.Result.Status == "stopped" || d.Result.Status == "stopping" {
		return &persistentProblem{http.StatusConflict, "changed"}
	}
	if len(d.Notes) >= 12 {
		return &persistentProblem{http.StatusConflict, "notes_full"}
	}
	d.Notes = append(slices.Clone(d.Notes), note)
	d.Updated = persistentStamp(time.Now().UTC(), d.Updated)
	if persistentSave(path, d.persistentRecord) != nil {
		return &persistentProblem{http.StatusInternalServerError, "storage"}
	}
	if j != nil {
		j.record = d.persistentRecord
	}
	return nil
}

// Charge even the interrupted round and retain the absolute deadline across
// queue delays. A cost lease cannot be reconstructed after process loss.
func (d *persistentDetail) recoveryBudget(now time.Time, capUSD float64) bool {
	if !d.AutoRecover || capUSD > 0 || d.Spec.Scope != "draft" || d.Workspace != "" || d.Result.Status != "paused" || d.Result.Reason != "restart" || d.First < 1 || d.Started.IsZero() || d.Started.After(now) || d.Expires.After(d.Started.Add(time.Duration(d.Spec.Minutes)*time.Minute)) {
		return false
	}
	minutes := int(d.Expires.Sub(now) / time.Minute)
	rounds := d.Spec.Rounds - max(1, d.Result.Rounds-d.First+2)
	if minutes < 1 || rounds < 1 {
		return false
	}
	d.Spec.Minutes, d.Spec.Rounds = minutes, rounds
	d.hardStop = d.Expires
	return true
}

func (s *Server) recoverDrafts() {
	if s.hub == nil {
		return
	}
	dir := s.windStateDir()
	if dir == "" {
		return
	}
	dir = filepath.Join(dir, "persistent")
	p := &s.hub.persistent
	if _, seen := p.scanned.LoadOrStore(dir, true); seen {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return
	}
	c := s.persistentContext()
	if c.dir != dir || c.gated {
		return
	}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !persistentID.MatchString(id) {
			continue
		}
		s.applyPersistent(p, s.hub.Queue(), c, persistentRequest{Action: "resume", ID: id, recovering: true}, nil)
	}
}
