package web

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type projectDiagnosis struct {
	Cause      string `json:"cause"`
	Action     string `json:"action,omitempty"`
	Version    int    `json:"version,omitempty"`
	Current    int    `json:"current,omitempty"`
	Visibility string `json:"visibility,omitempty"`
	Generation int    `json:"generation,omitempty"`
}

func (s *Server) diagnoseProject(key string, m projectMonitor) projectDiagnosis {
	d := projectDiagnosis{Cause: m.Issue}
	kind, id, _ := strings.Cut(key, ":")
	if kind == "app" {
		return appsMgr.diagnoseRun(s.usuari(), id, d)
	}
	site := getWeb(id)
	if site == nil || site.Owner != s.remindOwner() {
		return d
	}
	d.Current, d.Visibility = site.Current, site.Visibility
	if m.Issue == "deployment" && site.LastCheck != nil && site.LastCheck.Version != site.Current {
		d.Cause = "candidate"
	}
	if m.Issue != "missing" || !s.canPublish() {
		return d
	}
	for i := len(site.History) - 1; i >= 0; i-- {
		n := site.History[i]
		v := site.version(n)
		if n == site.Current || v == nil || v.Check == nil || !v.Check.OK {
			continue
		}
		if f, err := os.Stat(filepath.Join(webVersionDir(id, n), "index.html")); err == nil && f.Mode().IsRegular() {
			d.Action, d.Version = "restore", n
			break
		}
	}
	return d
}

func (m *appManager) diagnoseRun(owner, id string, d projectDiagnosis) projectDiagnosis {
	m.boot()
	m.mu.Lock()
	defer m.mu.Unlock()
	run := m.apps[id]
	if run == nil || run.rec.Owner != owner || !run.rec.Want {
		return d
	}
	if f, err := os.Stat(run.rec.Dir); err != nil || !f.IsDir() {
		d.Cause = "directory"
		return d
	}
	switch m.statusLocked(run) {
	case "crashed", "stopped":
		d.Cause, d.Action, d.Generation = "crash", "restart", run.gen
	case "starting":
		d.Cause = "port"
	case "restarting":
		d.Cause = "retry"
	}
	return d
}

// Restart only a stopped, still wanted process. The phone cannot supply a command or directory.
func (m *appManager) repairRun(owner, id string, generation int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	run := m.apps[id]
	if run == nil || run.rec.Owner != owner || !run.rec.Want || run.gen != generation {
		return false
	}
	status := m.statusLocked(run)
	if status != "crashed" && status != "stopped" {
		return false
	}
	if err := m.launchLocked(run); err != nil {
		return false
	}
	run.crashes = nil
	run.lastExit = ""
	m.saveLocked()
	return true
}

var errRepairChanged = errors.New("project changed")

func (s *Server) repairSite(id string, d projectDiagnosis) bool {
	if !s.canPublish() {
		return false
	}
	before := getWeb(id)
	if before == nil || before.Owner != s.remindOwner() || before.Current != d.Current || before.Visibility != d.Visibility {
		return false
	}
	chk := s.webCheckVersion(id, d.Version, d.Visibility, "")
	if !chk.OK {
		return false
	}
	result, err := updateWeb(id, func(_ map[string]*webSite, w *webSite) (*webSite, error) {
		if w == nil || w.Owner != before.Owner || !w.Updated.Equal(before.Updated) || w.version(d.Version) == nil {
			return nil, errRepairChanged
		}
		if _, err := os.Stat(filepath.Join(webVersionDir(id, w.Current), "index.html")); !os.IsNotExist(err) {
			return nil, errRepairChanged
		}
		w.Current = d.Version
		w.History = append(w.History, d.Version)
		w.LastCheck = chk
		w.version(d.Version).Check = chk
		return w, nil
	})
	if err != nil {
		return false
	}
	s.emitWeb(result)
	return true
}

var repairs sync.Map

func (s *Server) handleProjectRepair(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	var req struct {
		Project   string
		Checked   int64
		Diagnosis projectDiagnosis
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	key := req.Project
	lock := s.sessDir() + "\x00" + key
	if _, busy := repairs.LoadOrStore(lock, true); busy {
		w.WriteHeader(409)
		return
	}
	defer repairs.Delete(lock)
	states, err := configureMonitor(s.sessDir(), "", nil)
	old := states[key]
	if err != nil || old.Failures < 2 || old.Checked != req.Checked || req.Diagnosis.Action == "" || s.diagnoseProject(key, old) != req.Diagnosis {
		http.Error(w, "refresh project status", 409)
		return
	}
	_, issue, exists := s.projectIssue(r.Context(), key)
	if !exists || issue != old.Issue {
		http.Error(w, "status changed", 409)
		return
	}
	id := strings.SplitN(key, ":", 2)[1]
	if !s.runProjectRepair(id, req.Diagnosis) {
		http.Error(w, "repair not applied", 409)
		return
	}
	name, issue, exists := s.projectIssue(r.Context(), key)
	if commitObservation(s.sessDir(), key, old, issue, exists, time.Now().Unix()) {
		recordNovetat(s, s.callWind("gregal"), "project:"+key, name+" · "+s.projectAlert(issue))
	}
	writeJSON(w, map[string]any{"verified": exists && (issue == "" || issue == "local"), "issue": issue})
}

func (s *Server) runProjectRepair(id string, d projectDiagnosis) bool {
	switch d.Action {
	case "restore":
		return s.repairSite(id, d)
	case "restart":
		if !appsMgr.repairRun(s.usuari(), id, d.Generation) {
			return false
		}
		appsMgr.mu.Lock()
		run := appsMgr.apps[id]
		appsMgr.mu.Unlock()
		if run != nil {
			appsMgr.waitReady(run, 8*time.Second)
		}
		return true
	}
	return false
}
