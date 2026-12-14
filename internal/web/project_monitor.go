package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/session"
)

const monitorFile = ".project-monitor"

var monitorMu sync.Mutex

type projectMonitor struct {
	Checked  int64  `json:"checked"`
	Failures int    `json:"failures"`
	Issue    string `json:"issue"`
}

type monitors map[string]projectMonitor

func readMonitors(dir string) (monitors, error) {
	data, err := os.ReadFile(filepath.Join(dir, monitorFile))
	if errors.Is(err, os.ErrNotExist) {
		return monitors{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m monitors
	if json.Unmarshal(data, &m) != nil || m == nil {
		return nil, errors.New("invalid monitor state")
	}
	return m, nil
}

func saveMonitors(dir string, m monitors) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, monitorFile), b)
}

func (s *Server) handleProjectMonitor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	var req struct {
		Project string
		Enabled *bool
	}
	switch r.Method {
	case "POST":
		if !decodeSmall(w, r, &req) {
			return
		}
		if req.Enabled == nil || !validThreadProject(req.Project) {
			http.Error(w, "invalid monitor", 400)
			return
		}
		if *req.Enabled && !s.canMonitor(req.Project) {
			http.NotFound(w, r)
			return
		}
	case "GET":
	default:
		w.WriteHeader(405)
		return
	}
	m, err := configureMonitor(s.sessDir(), req.Project, req.Enabled)
	if err != nil {
		http.Error(w, "monitor unavailable", 500)
		return
	}
	diagnoses := map[string]projectDiagnosis{}
	for k, state := range m {
		if state.Failures >= 2 {
			diagnoses[k] = s.diagnoseProject(k, state)
		}
	}
	writeJSON(w, map[string]any{"monitors": m, "diagnoses": diagnoses})
}

func configureMonitor(dir, key string, enabled *bool) (monitors, error) {
	monitorMu.Lock()
	defer monitorMu.Unlock()
	m, err := readMonitors(dir)
	if err != nil || enabled == nil {
		return m, err
	}
	if !*enabled {
		delete(m, key)
	} else if _, ok := m[key]; !ok {
		m[key] = projectMonitor{}
	}
	return m, saveMonitors(dir, m)
}

func (s *Server) canMonitor(key string) bool {
	kind, id, _ := strings.Cut(key, ":")
	switch kind {
	case "named":
		site := getWeb(id)
		return site != nil && site.Owner == s.remindOwner() && site.Current > 0
	case "app":
		_, _, ok := s.monitoredApp(id)
		return ok
	}
	return false
}

func (s *Server) monitoredApp(id string) (string, string, bool) {
	appsMgr.boot()
	appsMgr.mu.Lock()
	defer appsMgr.mu.Unlock()
	run := appsMgr.apps[id]
	if run == nil || run.rec.Owner != s.usuari() {
		return "", "", false
	}
	if !run.rec.Want {
		return run.rec.Name, "paused", true
	}
	return run.rec.Name, appsMgr.statusLocked(run), true
}

// Probe only the configured published address. Never accept a URL or credentials from the client.
func (s *Server) siteIssue(ctx context.Context, site *webSite) string {
	if site.Current == 0 {
		return "paused"
	}
	if f, err := os.Stat(filepath.Join(webVersionDir(site.Name, site.Current), "index.html")); err != nil || !f.Mode().IsRegular() {
		return "missing"
	}
	if site.LastCheck != nil && !site.LastCheck.OK {
		return "deployment"
	}
	if site.Visibility != webPublic {
		return "local"
	}
	address := s.webMainURL(site.Name, site.Visibility, "")
	if address == "" {
		return "local"
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
	if err != nil {
		return "address"
	}
	client := webCheckClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	defer client.CloseIdleConnections()
	res, err := client.Do(req)
	if err != nil {
		return "unreachable"
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return "http"
	}
	if res.Header.Get(webVersionHeader) != strconv.Itoa(site.Current) {
		return "version"
	}
	return ""
}

func (s *Server) projectIssue(ctx context.Context, key string) (string, string, bool) {
	kind, id, _ := strings.Cut(key, ":")
	if kind == "app" {
		name, state, ok := s.monitoredApp(id)
		switch state {
		case "running":
			return name, "", ok
		case "paused":
			return name, "paused", ok
		default:
			return name, "service", ok
		}
	}
	site := getWeb(id)
	if kind != "named" || site == nil || site.Owner != s.remindOwner() {
		return "", "", false
	}
	return id, s.siteIssue(ctx, site), true
}

func (m projectMonitor) observe(issue string, now int64) (projectMonitor, bool) {
	was := m.Failures >= 2
	m.Checked = now
	m.Issue = issue
	switch issue {
	case "paused":
		m.Failures = 0
		return m, false
	case "", "local":
		m.Failures = 0
	default:
		if m.Failures < 2 {
			m.Failures++
		}
	}
	return m, was != (m.Failures >= 2)
}

func commitObservation(dir, key string, old projectMonitor, issue string, exists bool, now int64) bool {
	monitorMu.Lock()
	defer monitorMu.Unlock()
	m, err := readMonitors(dir)
	if err != nil {
		return false
	}
	if previous, ok := m[key]; !ok || previous != old {
		return false
	}
	next, notify := old.observe(issue, now)
	if exists {
		m[key] = next
	} else {
		delete(m, key)
	}
	return saveMonitors(dir, m) == nil && exists && notify
}

func (s *Server) projectAlert(issue string) string {
	switch issue {
	case "":
		return s.tr("Torna a respondre.", "Responding again.")
	case "local":
		return s.tr("La comprovació local torna a passar.", "Local check passed again.")
	case "service":
		return s.tr("El servei no respon. Revisa els registres i el port abans de reiniciar.", "Service unavailable. Check logs and port before restarting.")
	case "deployment":
		return s.tr("Ha fallat la verificació del desplegament. Revisa la versió i els recursos.", "Deployment check failed. Review version and assets.")
	case "missing":
		return s.tr("Falta index.html. Revisa els fitxers de la versió activa.", "Missing index.html. Check the active version files.")
	case "version":
		return s.tr("No es pot confirmar la versió activa. Revisa la ruta i la memòria cau.", "Cannot verify the live version. Check routing and cache.")
	default:
		return s.tr("No es pot verificar l’adreça pública. Revisa el domini i el túnel.", "Cannot verify the public URL. Check the domain and tunnel.")
	}
}

func (s *Server) checkProjects(ctx context.Context, now time.Time) {
	m, err := configureMonitor(s.sessDir(), "", nil)
	if err != nil {
		return
	}
	for key, old := range m {
		if ctx.Err() != nil {
			return
		}
		if now.Unix()-old.Checked < 300 {
			continue
		}
		name, issue, exists := s.projectIssue(ctx, key)
		if ctx.Err() != nil {
			return
		}
		if commitObservation(s.sessDir(), key, old, issue, exists, now.Unix()) {
			recordNovetat(s, s.callWind("gregal"), "project:"+key, name+" · "+s.projectAlert(issue))
		}
	}
}

func (s *Server) monitorAccounts(ctx context.Context) {
	defer recoverGo("projectMonitor")
	now := time.Now()
	if s.users == nil || !s.users.Actiu() {
		s.checkProjects(ctx, now)
		return
	}
	for _, name := range s.users.Noms() {
		if ctx.Err() != nil {
			return
		}
		if _, err := os.Stat(filepath.Join(session.DirFor(name), monitorFile)); err == nil {
			s.Hub().SessionFor(s.users.Usuari(name), "project-monitor").checkProjects(ctx, now)
		}
	}
}

func (s *Server) monitorLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.monitorAccounts(ctx)
		}
	}
}
