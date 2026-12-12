package web

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Create a new leaf under the directory displayed by the picker. Never adopt
// an existing project. Opening it as a workspace remains a separate action.
func (s *Server) handleNewFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		http.Error(w, "JSON required", http.StatusUnsupportedMediaType)
		return
	}
	var req struct{ Parent, Name string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&req) != nil || !filepath.IsAbs(req.Parent) {
		http.Error(w, "Invalid parent", http.StatusBadRequest)
		return
	}
	for _, part := range strings.Split(req.Name, "/") {
		if invalidFolderPart(part) {
			http.Error(w, "Invalid folder name", http.StatusBadRequest)
			return
		}
	}
	if s.guardPath(w, req.Parent) {
		return
	}
	parent, err := filepath.EvalSymlinks(req.Parent)
	if err != nil {
		http.Error(w, "Parent not found", http.StatusBadRequest)
		return
	}
	target := filepath.Join(parent, filepath.FromSlash(req.Name))
	if s.guardPath(w, parent) || s.guardPath(w, target) {
		return
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		http.Error(w, "Cannot open parent", http.StatusForbidden)
		return
	}
	defer func() { _ = root.Close() }()
	rel := filepath.FromSlash(req.Name)
	if dir := filepath.Dir(rel); dir != "." {
		err = root.MkdirAll(dir, 0750)
	}
	if err == nil {
		err = root.Mkdir(rel, 0750)
	}
	if errors.Is(err, os.ErrExist) {
		http.Error(w, "Folder already exists", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Cannot create folder", http.StatusForbidden)
		return
	}
	writeJSON(w, map[string]string{"path": target})
}

func invalidFolderPart(part string) bool {
	return part == "" ||
		strings.TrimSpace(part) != part ||
		strings.HasPrefix(part, ".") ||
		strings.HasPrefix(part, "$") ||
		strings.HasSuffix(part, ".") ||
		strings.ContainsAny(part, "\\:*?\"<>|\x00\r\n") ||
		!filepath.IsLocal(part) ||
		part == "node_modules" ||
		part == "__pycache__"
}
