package web

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func editPut(s *Server, path, rev, text string, confirm bool) int {
	r := httptest.NewRequest("PUT", "/api/file?path="+url.QueryEscape(path), strings.NewReader(text))
	r.Header.Set("Content-Type", "text/plain; charset=UTF-8")
	if rev != "" {
		r.Header.Set("If-Match", `"`+rev+`"`)
	}
	if confirm {
		r.Header.Set("X-Gregal-Confirm", "save")
	}
	w := httptest.NewRecorder()
	s.handleFile(w, r)
	return w.Code
}

func editVersion(t *testing.T, s *Server, path string) string {
	t.Helper()
	w := httptest.NewRecorder()
	s.handleFile(w, httptest.NewRequest("GET", "/api/file?editor=1&path="+url.QueryEscape(path), nil))
	var doc struct{ Revision string }
	if w.Code != 200 || json.NewDecoder(w.Body).Decode(&doc) != nil {
		t.Fatalf("open %s %d", path, w.Code)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cache")
	}
	return doc.Revision
}

func TestProjectEditorReviewAndConflict(t *testing.T) {
	s, folder := fileTestServer(t)
	name := "sub/b.txt"
	path := filepath.Join(folder, name)
	if err := os.Chmod(path, 0750); err != nil {
		t.Fatal(err)
	}
	rev := editVersion(t, s, name)
	if len(rev) != 64 {
		t.Fatal("revision missing")
	}
	var next = "\ufeffl'estació\r\ncatalà!\r\n"
	if editPut(s, name, rev, next, false) != 400 || editPut(s, name, "", next, true) != 428 {
		t.Fatal("confirmation and original revision required")
	}
	if editPut(s, name, rev, "\x00", true) != 400 || editPut(s, name, rev, "\xff", true) != 400 || editPut(s, name, rev, strings.Repeat("x", maxFileBytes+1), true) != 413 {
		t.Fatal("invalid contents")
	}
	if status := editPut(s, name, rev, next, true); status != 200 {
		t.Fatal(status)
	}
	if editPut(s, name, rev, "stale", true) != 412 {
		t.Fatal("accepted stale edit")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != next {
		t.Fatal(string(raw), err)
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0750 {
		t.Fatal("lost file mode", err)
	}
	rev = editVersion(t, s, name)
	if err := os.WriteFile(path, []byte("external"), 0644); err != nil {
		t.Fatal(err)
	}
	if editPut(s, name, rev, "", true) != 412 {
		t.Fatal("replaced external change")
	}
	if editPut(s, name, editVersion(t, s, name), "", true) != 200 {
		t.Fatal("explicit empty edit")
	}
	if names, _ := os.ReadDir(filepath.Dir(path)); len(names) != 1 {
		t.Fatalf("scratch files %v", names)
	}
}

func TestProjectEditorKeepsBoundaries(t *testing.T) {
	s, dir := fileTestServer(t)
	rev := editVersion(t, s, "a.go")
	for _, name := range []string{"../a.go", "./a.go", "sub/../a.go", "~/.test", ".git/config", "a.go:stream", filepath.Join(dir, "a.go"), "./", "sub/b.txt ", "a.go\n", "a.go\\sub", ""} {
		if status := editPut(s, name, rev, "", true); status != 403 {
			t.Fatalf("%q=%d", name, status)
		}
	}
	if editVersion(t, s, filepath.ToSlash(filepath.Join(dir, "a.go"))) != "" {
		t.Fatal("absolute editable")
	}
	if editPut(s, "another.go", rev, "hello", true) != 412 {
		t.Fatal("created missing file")
	}
	if err := os.Symlink(filepath.Join(dir, "a.go"), filepath.Join(dir, "link")); err == nil {
		if editVersion(t, s, "link") != "" || editPut(s, "link", rev, "", true) != 403 {
			t.Fatal("followed symlink")
		}
	}
	original := s.user
	s.user = &User{Roots: []string{t.TempDir()}}
	if editPut(s, "a.go", rev, "", true) != 403 {
		t.Fatal("other user")
	}
	s.user = original
	s.gated = true
	if editVersion(t, s, "a.go") != "" || editPut(s, "a.go", rev, "", true) != 403 {
		t.Fatal("rejected review")
	}
	s.gated = false
	s.policy.Tools = map[string]string{"edit": "deny"}
	if editVersion(t, s, "a.go") != "" || editPut(s, "a.go", rev, "", true) != 403 {
		t.Fatal("policy")
	}
	s.policy.Tools = nil
	alt := t.TempDir()
	if err := os.WriteFile(filepath.Join(alt, "a.go"), []byte("package a\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.setWorkspace(alt); err != nil {
		t.Fatal(err)
	}
	if editPut(s, "a.go", rev, "", true) != 412 {
		t.Fatal("followed workspace change")
	}
}

func TestProjectEditorTwoSessionsOneWinner(t *testing.T) {
	s, dir := fileTestServer(t)
	other := hubTestServer(t)
	if err := other.setWorkspace(dir); err != nil {
		t.Fatal(err)
	}
	tag := editVersion(t, s, "a.go")
	var codes [2]int
	var wg sync.WaitGroup
	for i, srv := range []*Server{s, other} {
		wg.Go(func() { codes[i] = editPut(srv, "a.go", tag, strings.Repeat(string(rune('a'+i)), 1024), true) })
	}
	wg.Wait()
	if codes != [2]int{200, 412} && codes != [2]int{412, 200} {
		t.Fatal(codes)
	}
}
