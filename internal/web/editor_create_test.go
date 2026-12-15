package web

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectEditorNewFile(t *testing.T) {
	s, root := fileTestServer(t)
	draft := func(name string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		s.handleFile(w, httptest.NewRequest("GET", "/api/file?editor=1&draft=1&path="+url.QueryEscape(name), nil))
		if w.Code != status {
			t.Fatalf("draft %q: %d %s", name, w.Code, w.Body.String())
		}
		var data struct{ Draft string }
		if status == 200 && (json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Draft) != 64) {
			t.Fatalf("no draft %s", w.Body.String())
		}
		return data.Draft
	}
	create := func(name, token, value string, exclusive bool) int {
		r := httptest.NewRequest("PUT", "/api/file?editor=1&path="+url.QueryEscape(name), strings.NewReader(value))
		r.Header.Set("Content-Type", "text/plain")
		r.Header.Set("X-Gregal-Confirm", "create")
		if exclusive {
			r.Header.Set("If-None-Match", "*")
		}
		r.Header.Set("X-Gregal-Draft", token)
		w := httptest.NewRecorder()
		s.handleFile(w, r)
		return w.Code
	}
	for _, name := range []string{"../new.md", ".git/config", "sub/../new.md", ".env", "x:stream", "./new.txt"} {
		draft(name, 403)
	}
	draft("sub/b.txt", 409)
	draft("missing/new.md", 404)
	name := "sub/port-àgil.md"
	token := draft(name, 200)
	if create(name, token, "", false) != 428 || create("other.txt", token, "", true) != 412 {
		t.Fatal("missing precondition")
	}
	if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Fatal("created before approval")
	}
	s.policy.Tools = map[string]string{"write": "deny"}
	if create(name, token, "", true) != 403 {
		t.Fatal("changed policy")
	}
	s.policy.Tools = nil
	codes := make(chan int, 2)
	for _, value := range []string{"hola", "ok"} {
		go func() { codes <- create(name, token, value, true) }()
	}
	a, b := <-codes, <-codes
	if (a != 200 || b != 412) && (a != 412 || b != 200) {
		t.Fatalf("new file conflict %d %d", a, b)
	}
	if create(name, token, "third", true) != 412 {
		t.Fatal("overwritten")
	}
	raw, err := os.ReadFile(filepath.Join(root, name))
	if err != nil || string(raw) != "hola" && string(raw) != "ok" {
		t.Fatalf("wrong contents %q %v", raw, err)
	}
	if editPut(s, name, editVersion(t, s, name), "actualitzat", true) != 200 {
		t.Fatal("could not edit")
	}
	if list, _ := os.ReadDir(filepath.Join(root, "sub")); len(list) != 2 {
		t.Fatal("leftover temporary file")
	}
	other := draft("empty.txt", 200)
	if create("empty.txt", other, "", true) != 200 {
		t.Fatal("empty file")
	}
	if err := os.Symlink(filepath.Join(root, "sub"), filepath.Join(root, "shortcut")); err == nil {
		draft("shortcut/name.md", 403)
	}
}
