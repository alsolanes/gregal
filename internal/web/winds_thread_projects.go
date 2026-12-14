package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gregal/internal/session"
)

// Metadata only. Project IDs never grant access to a folder, site or session.
var threadProjectsMu sync.Mutex

func validThreadProject(key string) bool {
	kind, id, ok := strings.Cut(key, ":")
	if !ok || strings.TrimSpace(id) == "" || len(key) > 1024 || strings.ContainsAny(key, "\r\n\x00") {
		return false
	}
	switch kind {
	case "named", "site", "app", "tunnel", "folder":
		return true
	}
	return false
}

func (s *Server) threadProjectsPath() string {
	return filepath.Join(s.sessDir(), ".wind-project-links")
}

func (s *Server) readThreadProjects() (map[string]string, error) {
	links := map[string]string{}
	b, err := os.ReadFile(s.threadProjectsPath())
	if errors.Is(err, os.ErrNotExist) {
		return links, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &links); err != nil || links == nil {
		return nil, errors.New("invalid project links")
	}
	return links, nil
}

func (s *Server) setThreadProject(name, project string) error {
	return s.writeThreadProject(name, project, false)
}

func (s *Server) writeThreadProject(name, project string, onlyEmpty bool) error {
	threadProjectsMu.Lock()
	defer threadProjectsMu.Unlock()
	links, err := s.readThreadProjects()
	if err != nil {
		return err
	}
	if onlyEmpty && links[name] != "" {
		return nil
	}
	if project == "" {
		if _, ok := links[name]; !ok {
			return nil
		}
		delete(links, name)
	} else {
		links[name] = project
	}
	data, err := json.Marshal(links)
	if err != nil {
		return err
	}
	return writeFileAtomic(s.threadProjectsPath(), data)
}

func (s *Server) linkWindThread(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Wind, Name string
		Project    *string
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if req.Project == nil || (*req.Project != "" && !validThreadProject(*req.Project)) || !isWindSessionOf(req.Wind, req.Name) {
		http.Error(w, "invalid thread or project", 400)
		return
	}
	if _, ok := s.winds.ByID(req.Wind); !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := session.Load(s.sessDir(), req.Name); err != nil {
		http.NotFound(w, r)
		return
	}
	if err := s.setThreadProject(req.Name, *req.Project); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
