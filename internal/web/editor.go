package web

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Editor operations stay in the current project. Preview also supports
// uploads and external files, so do not use its resolver here.
func (s *Server) editablePathLocked(name string) (string, bool) {
	if s.gated || !filepath.IsAbs(s.cwd) || len(name) > 2048 || !utf8.ValidString(name) || name == "" || name != strings.TrimSpace(name) || strings.ContainsAny(name, "\\:\r\n\x00") || strings.HasPrefix(name, "~") || !filepath.IsLocal(name) || filepath.ToSlash(filepath.Clean(name)) != name {
		return "", false
	}
	for _, part := range strings.Split(name, "/") {
		lower := strings.ToLower(part)
		if lower == ".env" || (strings.HasPrefix(lower, ".env.") && lower != ".env.example" && lower != ".env.sample") || lower == ".git" || part == "." || strings.TrimRight(part, ". ") != part {
			return "", false
		}
	}
	abs := filepath.Join(s.cwd, filepath.FromSlash(name))
	if !s.user.Allowed(abs) || !pathWithinReal(s.cwd, abs) || rejectSymlinkPath(s.cwd, name) != nil || tools.ClasseSecret(abs, s.cwd) != tools.SecretCap {
		return "", false
	}
	policy := s.policy
	if policy == nil {
		policy = agent.PolicyFromConfig(s.cfg, s.cwd)
	}
	args, _ := json.Marshal(map[string]string{"path": name})
	for _, action := range []string{"write", "edit"} {
		if result, _ := policy.Decide(agent.ModeCode, action, string(args)); result == "deny" {
			return "", false
		}
	}
	return abs, true
}

// Bind the revision to its original path too. Identical files in different
// loaded workspaces must not accept one another's stale save buttons.
func editorRevision(abs string, b []byte) string {
	h := sha256.New()
	_, _ = io.WriteString(h, abs)
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Server) editorRevisionFor(name, abs string, raw []byte) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	target, ok := s.editablePathLocked(name)
	if !ok || target != abs {
		return ""
	}
	info, err := os.Lstat(abs)
	if err != nil || !editableRegular(info) {
		return ""
	}
	return editorRevision(abs, raw)
}

func editableRegular(info os.FileInfo) bool {
	return info.Mode().IsRegular() && info.Mode()&0222 != 0 && info.Size() <= maxFileBytes
}

var errEditConflict = errors.New("changed")
var errEditReadOnly = errors.New("read only")

// Serialize saves even if the same file is open in another Gregal session.
// Hashing into independent locks keeps unrelated workspaces responsive.
var editLocks [64]sync.Mutex

func storeProjectText(cwd, abs, expected string, content []byte, create bool) error {
	dir, base := filepath.Split(abs)
	h := sha256.Sum256([]byte(strings.ToLower(abs)))
	lock := &editLocks[int(h[0])%len(editLocks)]
	lock.Lock()
	defer lock.Unlock()
	workspace, err := os.OpenRoot(cwd)
	if err != nil {
		return err
	}
	defer func() { _ = workspace.Close() }()
	rel, err := filepath.Rel(cwd, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return errEditReadOnly
	}
	root, err := workspace.OpenRoot(rel)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(base)
	if create {
		if expected != projectDraftID(abs) || err == nil {
			return errEditConflict
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else {
		if err != nil {
			return err
		}
		if !editableRegular(info) {
			return errEditReadOnly
		}
	}
	check := func() error {
		if create {
			return nil
		}
		current, err := root.Lstat(base)
		if err != nil || !editableRegular(current) || !os.SameFile(info, current) || current.Mode() != info.Mode() {
			return errEditConflict
		}
		f, err := root.Open(base)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		if fi, e := f.Stat(); e != nil || !os.SameFile(fi, info) {
			return errEditConflict
		}
		before, e := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
		if e != nil {
			return e
		}
		if len(before) > maxFileBytes || !utf8.Valid(before) || bytes.IndexByte(before, 0) >= 0 {
			return errEditReadOnly
		}
		if expected != editorRevision(abs, before) {
			return errEditConflict
		}
		return nil
	}
	if err = check(); err != nil {
		return err
	}
	if !create && expected == editorRevision(abs, content) {
		return nil
	}
	tmp := ".gregal-edit-" + rand.Text()
	f, err := root.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if tmp != "" {
			_ = root.Remove(tmp)
		}
	}()
	if _, err = f.Write(content); err == nil && !create {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if create {
		// Publish only the fully flushed contents. Link is exclusive even
		// when another application creates the destination concurrently.
		// Never fall back to a rename that could replace its file.
		err = root.Link(tmp, base)
		if errors.Is(err, os.ErrExist) {
			return errEditConflict
		}
		return err
	}
	// Re-check the file after the potentially expensive write + sync.
	if err = check(); err != nil {
		return err
	}
	if err = root.Rename(tmp, base); err != nil {
		return err
	}
	tmp = ""
	return nil
}

// The preflight does not create a file or reserve its name. Bind it to the
// workspace and destination separately from an existing empty file revision.
func projectDraftID(abs string) string { return editorRevision("new\x00"+abs, nil) }

func (s *Server) handleProjectDraft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	s.mu.Lock()
	abs, ok := s.editablePathLocked(r.URL.Query().Get("path"))
	s.mu.Unlock()
	if !ok {
		http.Error(w, "readonly", http.StatusForbidden)
		return
	}
	if _, err := os.Lstat(abs); err == nil {
		http.Error(w, "exists", http.StatusConflict)
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "readonly", http.StatusForbidden)
		return
	}
	dir, err := os.Stat(filepath.Dir(abs))
	if err != nil || !dir.IsDir() {
		http.Error(w, "directory", 404)
		return
	}
	writeJSON(w, map[string]string{"draft": projectDraftID(abs)})
}

func (s *Server) handleProjectEdit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPut {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	create := r.Header.Get("X-Gregal-Confirm") == "create"
	if kind != "text/plain" || (!create && r.Header.Get("X-Gregal-Confirm") != "save") {
		http.Error(w, "confirmation", 400)
		return
	}
	match := r.Header.Get("If-Match")
	var expected string
	if create {
		expected = r.Header.Get("X-Gregal-Draft")
		if r.URL.Query().Get("editor") != "1" || r.Header.Get("If-None-Match") != "*" || match != "" || len(expected) != 64 {
			http.Error(w, "draft", http.StatusPreconditionRequired)
			return
		}
	} else if len(match) != 66 || match[0] != '"' || match[len(match)-1] != '"' || r.Header.Get("If-None-Match") != "" {
		http.Error(w, "revision", http.StatusPreconditionRequired)
		return
	} else {
		expected = match[1:65]
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFileBytes))
	if err != nil {
		http.Error(w, "oversize", http.StatusRequestEntityTooLarge)
		return
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		http.Error(w, "binary", 400)
		return
	}
	s.mu.Lock()
	cwd := s.cwd
	abs, ok := s.editablePathLocked(r.URL.Query().Get("path"))
	s.mu.Unlock()
	if !ok {
		http.Error(w, "readonly", http.StatusForbidden)
		return
	}
	if err = storeProjectText(cwd, abs, expected, raw, create); err != nil {
		switch {
		case errors.Is(err, errEditConflict), errors.Is(err, os.ErrNotExist):
			http.Error(w, "changed", http.StatusPreconditionFailed)
		case errors.Is(err, errEditReadOnly), errors.Is(err, os.ErrPermission):
			http.Error(w, "readonly", http.StatusForbidden)
		default:
			http.Error(w, "save", 500)
		}
		return
	}
	writeJSON(w, map[string]any{"revision": editorRevision(abs, raw), "size": len(raw)})
}
