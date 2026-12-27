package web

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalSkillSources(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "HERMES_HOME", "CODEX_HOME"} {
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

func hermesFixture(t *testing.T, root, profile string) {
	t.Helper()
	dir := filepath.Join(root, ".hermes", "profiles", profile)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SOUL.md"), []byte("Private voice"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestHermesAutomaticAccountDiscovery(t *testing.T) {
	// t.TempDir ends in "001", which a hexadecimal ID can contain by chance.
	home := filepath.Join(t.TempDir(), "owner-home")
	other := t.TempDir()
	hermesFixture(t, home, "Ada")
	hermesFixture(t, other, "Private")
	t.Setenv("HERMES_HOME", filepath.Join(other, ".hermes"))
	t.Setenv("GREGAL_AGENT_PROFILES", "")
	s := &Server{user: &User{Name: "owner", Home: home, Roots: []string{home}}}
	r := httptest.NewRequest("GET", "https://example.test/api/winds/import-skills", nil)
	w := httptest.NewRecorder()
	s.handleSkillImport(w, r)
	var data struct{ Sources []profileOffer }
	if json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Sources) != 1 || data.Sources[0].Name != "Ada" || !data.Sources[0].Hermes {
		t.Fatal(w.Body)
	}
	if strings.Contains(w.Body.String(), "Private") || strings.Contains(w.Body.String(), filepath.Base(home)) {
		t.Fatal("discovery disclosed data")
	}
	s.user = &User{Name: "other", Roots: []string{other}}
	w = httptest.NewRecorder()
	s.handleSkillImport(w, httptest.NewRequest("GET", "/api/winds/import-skills?source="+data.Sources[0].ID, nil))
	if w.Code != 404 {
		t.Fatal("another user opened profile")
	}
}

func TestHermesPairedClient(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "HERMES_HOME"} {
		t.Setenv(key, home)
	}
	hermesFixture(t, home, "Ada")
	s := &Server{user: &User{Name: "local", Tothom: true, Admin: true}}
	r := httptest.NewRequest("GET", "https://example.test/api/winds/import-skills", nil)
	if len(s.skillSources(r)) != 0 {
		t.Fatal("unauthenticated remote discovery")
	}
	s.Token = "test-only"
	if src := s.skillSources(r); len(src) != 1 || src[0].Name != "Ada" {
		t.Fatal(src)
	}
}

func TestHermesImportPersonaOnly(t *testing.T) {
	home := t.TempDir()
	hermesFixture(t, home, "Ada")
	s, _, _ := shelfTestServer(t, "")
	s.user = &User{Name: "owner", Home: home, Roots: []string{home}}
	t.Setenv("GREGAL_AGENT_PROFILES", "")
	src := s.skillSources(httptest.NewRequest("GET", "/", nil))[0]
	offer := src.offer()
	req := skillBatch{Source: src.ID, Revision: offer.Revision, Create: "Ada", Persona: src.persona()}
	post := func() int {
		r := httptest.NewRequest("POST", "/api/winds/import-skills", strings.NewReader(agendaJSON(req)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handleSkillImport(w, r)
		return w.Code
	}
	if post() != 200 {
		t.Fatal("preview")
	}
	if _, ok := s.winds.ByID("ada"); ok {
		t.Fatal("preview created a wind")
	}
	req.Confirm = true
	if post() != 200 {
		t.Fatal("import")
	}
	if wind, ok := s.winds.ByID("ada"); !ok || wind.Persona != "Private voice" {
		t.Fatal("persona missing")
	}
	if len(s.profileOffers([]skillSource{src})) != 0 {
		t.Fatal("notice after import")
	}
}
