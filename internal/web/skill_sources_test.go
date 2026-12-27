package web

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalSkillSources(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "HERMES_HOME", "CODEX_HOME"} {
		t.Setenv(key, home)
	}
	dir := filepath.Join(home, "profiles", "ada", "skills", "category", "example")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: example\ndescription: demo\n---\nexample"), 0600); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "http://localhost/api/winds/import-skills", nil)
	s := &Server{}
	if len(s.skillSources(r)) != 0 {
		t.Fatal("remote discovery")
	}
	r.RemoteAddr = "127.0.0.1:3210"
	sources := s.skillSources(r)
	if len(sources) != 1 || !strings.Contains(sources[0].Label, "ada") || len(sources[0].cards()) != 1 {
		t.Fatal(sources)
	}
	s.user = &User{Name: "carla"}
	if len(s.skillSources(r)) != 0 {
		t.Fatal("server profiles leaked")
	}
}

func TestProfileOfferRevision(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "skills", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("example"), 0600); err != nil {
		t.Fatal(err)
	}
	src, ok := serverProfile("demo", home)
	if !ok {
		t.Fatal("profile")
	}
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _, _ := shelfTestServer(t, "- A")
	if err := s.dismissProfile(src, "stale"); err == nil {
		t.Fatal("accepted stale revision")
	}
	if err := s.dismissProfile(src, src.offer().Revision); err != nil {
		t.Fatal(err)
	}
	if len(s.profileOffers([]skillSource{src})) > 0 {
		t.Fatal("dismissal lost")
	}
}
