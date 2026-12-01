package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// La barra lateral posa cada conversa en un sol lloc: el projecte (el repo
// principal si és un worktree) o la llista general si no és de cap.
func TestProjectDirOf(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	repo := filepath.Join(home, "codi", "botiga")
	wt := filepath.Join(repo, ".gregal", "worktrees", "nou-carret")
	cases := map[string]string{
		"":                       "",
		"   ":                    "",
		repo:                     repo,
		wt:                       repo,
		filepath.Join(wt, "sub"): repo,
		home:                     "",
		filepath.Dir(home):       "",
		filepath.VolumeName(home) + string(filepath.Separator): "",
	}
	for in, want := range cases {
		if got := projectDirOf(in); got != want {
			t.Errorf("projectDirOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func sidebarRows(t *testing.T, h *Hub) []map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	h.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
	if w.Code != 200 {
		t.Fatalf("/api/sessions: %d %s", w.Code, w.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
		t.Fatalf("%v: %s", err, w.Body.String())
	}
	return rows
}

// saveTurn dona nom a la conversa abans de desar: session.NewName només
// distingeix mil·lisegons i aquí se'n desen tres de seguida.
func saveTurn(t *testing.T, s *Server, name, cwd, text string) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.convoFile = name
	s.cwd = cwd
	s.convo = append(s.convo, llm.Message{Role: "user", Content: text})
	s.autosaveLocked()
	if s.convoFile == "" {
		t.Fatal("autosave did not name the conversation")
	}
	return s.convoFile
}

// Una sessió oberta des d'una conversa en recorda la mare: /api/sessions
// la retorna a «parent» i el projecte surt calculat a «project_dir», buit
// (però present) per a les converses generals.
func TestSessionsListParentAndProjectDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	repo := filepath.Join(home, "botiga")
	wt := filepath.Join(repo, ".gregal", "worktrees", "proves")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	s := hubTestServer(t)
	h := s.Hub()
	mother := saveTurn(t, s, "mare", repo, "Afegir carret")

	w := httptest.NewRecorder()
	h.handleOpenSession(w, httptest.NewRequest("POST", "/api/sessions/open",
		strings.NewReader(`{"id":"filla","parent":"`+mother+`"}`)))
	if w.Code != 200 {
		t.Fatalf("open: %d %s", w.Code, w.Body.String())
	}
	child := saveTurn(t, h.Session("filla"), "filla", wt, "Proves del carret")
	general := saveTurn(t, h.Session("general"), "general", home, "Recepta de canelons")

	byName := map[string]map[string]any{}
	for _, row := range sidebarRows(t, h) {
		byName[row["name"].(string)] = row
	}
	if got := byName[child]["parent"]; got != mother {
		t.Fatalf("child parent = %v, want %q", got, mother)
	}
	if got := byName[child]["project_dir"]; got != repo {
		t.Fatalf("worktree child project_dir = %v, want the main repo %q", got, repo)
	}
	if _, has := byName[mother]["parent"]; has {
		t.Fatalf("top-level conversation should not carry parent: %v", byName[mother])
	}
	if got := byName[mother]["project_dir"]; got != repo {
		t.Fatalf("mother project_dir = %v, want %q", got, repo)
	}
	got, has := byName[general]["project_dir"]
	if !has || got != "" {
		t.Fatalf("general conversation project_dir = %v (present %v), want an empty field", got, has)
	}
}

func TestOpenSessionRejectsBadParent(t *testing.T) {
	h := hubTestServer(t).Hub()
	w := httptest.NewRecorder()
	h.handleOpenSession(w, httptest.NewRequest("POST", "/api/sessions/open",
		strings.NewReader(`{"id":"x","parent":"../fora"}`)))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("open with a path as parent: %d, want 400", w.Code)
	}
}

// Reprendre una conversa filla manté la mare als desats següents; una
// conversa nova a la mateixa pestanya ja no és filla de ningú.
func TestResumeKeepsParentAndNewClearsIt(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", dir)
	s := hubTestServer(t)
	if _, err := session.SaveSession(s.sessDir(), session.Session{
		Name: "filla", Parent: "mare", Convo: []llm.Message{{Role: "user", Content: "hola"}},
	}); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handleResume(w, httptest.NewRequest("POST", "/api/resume", strings.NewReader(`{"name":"filla"}`)))
	if w.Code != 200 {
		t.Fatalf("resume: %d %s", w.Code, w.Body.String())
	}
	s.mu.Lock()
	s.convo = append(s.convo, llm.Message{Role: "assistant", Content: "d'acord"})
	s.autosaveLocked()
	s.mu.Unlock()
	saved, err := session.Load(s.sessDir(), "filla")
	if err != nil {
		t.Fatal(err)
	}
	if saved.Parent != "mare" {
		t.Fatalf("parent after resume+save = %q, want mare", saved.Parent)
	}
	w = httptest.NewRecorder()
	s.handleNew(w, httptest.NewRequest("POST", "/api/new", nil))
	s.mu.Lock()
	parent := s.parentConvo
	s.mu.Unlock()
	if parent != "" {
		t.Fatalf("parent after /api/new = %q, want empty", parent)
	}
}
