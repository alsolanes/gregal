package web

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"unicode/utf8"
)

type projectMemory struct {
	Notes    string `json:"notes"`
	Revision int64  `json:"revision"`
}

var projectMemoryMu sync.Mutex

// Account-local storage. Only the digest of a project key is used on disk.
func (s *Server) handleProjectMemory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Project  string
		Notes    *string
		Revision *int64
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if !validThreadProject(req.Project) || (req.Notes != nil && (req.Revision == nil || utf8.RuneCountInString(*req.Notes) > 2000)) {
		http.Error(w, "invalid project memory", 400)
		return
	}
	file := filepath.Join(s.sessDir(), fmt.Sprintf(".project-%x", sha256.Sum256([]byte(req.Project))))
	result, code := updateProjectMemory(file, req.Notes, req.Revision)
	if code != 200 {
		http.Error(w, http.StatusText(code), code)
		return
	}
	writeJSON(w, result)
}

func updateProjectMemory(file string, notes *string, revision *int64) (projectMemory, int) {
	projectMemoryMu.Lock()
	defer projectMemoryMu.Unlock()
	var m projectMemory
	data, err := os.ReadFile(file)
	if err == nil {
		if json.Unmarshal(data, &m) != nil {
			return m, 500
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return m, 500
	}
	if notes == nil {
		return m, 200
	}
	if revision == nil || m.Revision != *revision {
		return m, 409
	}
	m.Notes = *notes
	m.Revision++
	data, err = json.Marshal(m)
	if err != nil || os.MkdirAll(filepath.Dir(file), 0700) != nil || writeFileAtomic(file, data) != nil {
		return m, 500
	}
	return m, 200
}
