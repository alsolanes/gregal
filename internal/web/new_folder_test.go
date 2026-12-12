package web

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewFolder(t *testing.T) {
	base := t.TempDir()
	outside := t.TempDir()
	s := goalTestServer(t)
	s.user = &User{Roots: []string{base}}
	create := func(parent, name string, want int) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"parent": parent, "name": name})
		r := httptest.NewRequest("POST", "/api/dirs/create", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
		rec := httptest.NewRecorder()
		s.handleNewFolder(rec, r)
		if rec.Code != want {
			t.Fatalf("%q: got %d %s, want %d", name, rec.Code, rec.Body, want)
		}
	}
	create(base, "webs/Refugi del Montseny", 200)
	create(base, "webs/Refugi del Montseny", 409)
	create(base, "webs/botiga", 200)
	if st, err := os.Stat(filepath.Join(base, "webs", "botiga")); err != nil || !st.IsDir() {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "..", "/a", "a/../b", "a//b", "a\\b", "X:/a", ".git", "foo/ "} {
		create(base, bad, 400)
	}
	create(outside, "blocked", 403)
	if os.Symlink(outside, filepath.Join(base, "link")) == nil {
		create(base, "link/blocked", 403)
	}
	if _, err := os.Stat(filepath.Join(outside, "blocked")); !os.IsNotExist(err) {
		t.Fatal("unexpected external directory")
	}
}
