package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/tools"
)

func TestReviewedGitSelection(t *testing.T) {
	s, dir := fileTestServer(t)
	git := func(args ...string) string {
		t.Helper()
		out, err := tools.GitText(dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("vell àgil.go", "package vell\n")
	write("delete.md", "remove\n")
	gitInit(t, dir)
	git("config", "user.name", "tester")
	git("config", "user.email", "test@localhost")
	write("a.go", "package seleccionat\n")
	write("sub/b.txt", "private staged draft\n")
	git("add", "sub/b.txt")
	git("mv", "vell àgil.go", "vent àgil.go")
	git("rm", "delete.md")
	write("new [1].md", "selected draft\n")
	write(".env", "personal data\n")
	paths, revisions := reviewGitPrompt(t, s, dir)
	submit := func(fn http.HandlerFunc, p []string, rev map[string]string, status int) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"kind": "commit", "message": "selected only", "paths": p, "revisions": rev})
		w := httptest.NewRecorder()
		fn(w, httptest.NewRequest("POST", "/", bytes.NewReader(b)))
		if w.Code != status {
			t.Fatalf("got %d, want %d: %s", w.Code, status, w.Body.String())
		}
	}
	before := git("write-tree")
	for _, fn := range []http.HandlerFunc{s.handleGitCommit, s.handleGitSuggest} {
		submit(fn, []string{}, nil, 400)
		submit(fn, paths, map[string]string{}, 400)
		submit(fn, []string{"a.go", "a.go"}, map[string]string{"a.go": revisions["a.go"], "x": "x"}, 409)
	}
	write("a.go", "package edited_after_review\n")
	submit(s.handleGitCommit, paths, revisions, 409)
	submit(s.handleGitSuggest, paths, revisions, 409)
	if git("write-tree") != before {
		t.Fatal("stale request changed the index")
	}
	for _, f := range mustStructuredChanges(t, dir) {
		if f.Path == "a.go" {
			revisions[f.Path] = diffRevision(dir, f)
		}
	}
	write(".env", "unselected newer data")
	submit(s.handleGitCommit, paths, revisions, 200)
	if git("log", "-1", "--format=%s") != "selected only" || git("diff", "--cached", "--name-only") != "sub/b.txt" {
		t.Fatalf("unrelated staged work lost: %s", git("status", "--short"))
	}
	if got := git("status", "--short"); !strings.Contains(got, "?? .env") || strings.Contains(got, ".go") || strings.Contains(got, ".md") {
		t.Fatalf("wrong selection: %q", got)
	}
}

func mustStructuredChanges(t *testing.T, dir string) []tools.DiffFile {
	t.Helper()
	files, err := tools.GitDiffStructured(dir)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func reviewGitPrompt(t *testing.T, s *Server, dir string) ([]string, map[string]string) {
	t.Helper()
	view := httptest.NewRecorder()
	s.handleDiff(view, httptest.NewRequest("GET", "/api/diff", nil))
	var doc struct{ Files []tools.DiffFile }
	if err := json.Unmarshal(view.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	paths := []string{"a.go", "new [1].md", "vent àgil.go", "delete.md"}
	revisions := map[string]string{}
	for _, f := range doc.Files {
		for _, p := range paths {
			if p == f.Path {
				revisions[p] = f.Revision
			}
		}
	}
	if len(revisions) != len(paths) {
		t.Fatalf("missing file: %+v", doc.Files)
	}
	selected, ok := s.reviewedFiles(httptest.NewRecorder(), dir, paths, revisions)
	if !ok {
		t.Fatal("valid selection rejected")
	}
	prompt := selectionDiff(selected)
	for _, forbidden := range []string{"private staged draft", "sub/b.txt", ".env", "personal data"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("unselected data %q reached prompt", forbidden)
		}
	}
	for _, want := range []string{"package seleccionat", "selected draft", "vell àgil.go", "vent àgil.go", "delete.md"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("missing %q: %s", want, prompt)
		}
	}
	return paths, revisions
}
