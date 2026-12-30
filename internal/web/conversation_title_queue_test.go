package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

func checkTitleLanguage(t *testing.T, prompt []llm.Message, lang string) {
	t.Helper()
	if len(prompt) != 2 || !strings.HasSuffix(prompt[0].Content, config.LanguageDirective(lang)) {
		t.Error("missing profile language hint")
	}
}

func TestTitleQueueIsolatesModelScopesAndDrainsWhileBusy(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	wind := makeTestWind(t, s, "Ponent")
	waitBackground()
	s.cfg.Language = "ca"
	s.modelOverride = map[string]string{windsModelScope: "p/wind-choice", "code": "p/other-tab"}
	dir := s.sessDir()
	windKey := "company-" + wind.ID + "-s1"
	save := func(name, q string) {
		_, err := session.SaveSession(dir, session.Session{Name: name, Role: "code", ModelOverrides: map[string]string{"code": "p/saved-code", windsModelScope: "p/gone"}, Convo: []llm.Message{
			{Role: "user", Content: q}, {Role: "assistant", Content: "D'acord."},
		}})
		if err != nil {
			t.Fatal(err)
		}
	}
	save(windKey, "Com faries el menú?")
	save("task-a", "Pots fer una agenda?")
	started, release := make(chan struct{}), make(chan struct{})
	old := petChatter
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		waitBackground()
		petChatter = old
	})
	calls := 0
	petChatter = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, r config.Role, prompt []llm.Message) (string, error) {
		checkTitleLanguage(t, prompt, "ca")
		calls++
		switch calls {
		case 1:
			if r.Model != "wind-choice" {
				t.Error("wrong wind model", r.Model)
			}
			close(started)
			<-release
			return "", errors.New("temporary error")
		case 2:
			if r.Model != "saved-code" {
				t.Error("wrong code model", r.Model)
			}
			return "Agenda setmanal", nil
		}
		return "Menú de diumenge", nil
	}
	list := func() string {
		rec := httptest.NewRecorder()
		s.handleWindSessions(rec, httptest.NewRequest(http.MethodGet, "/api/winds/sessions?wind="+wind.ID, nil))
		return rec.Body.String()
	}
	list()
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("opening a wind did not start a title")
	}
	s.nameAfterReply("task-a", 2)
	s.nameAfterReply("task-a", 2)
	close(release)
	waitBackground()
	if got := s.conversationTitles()["task-a"]; got != "Agenda setmanal" || calls != 2 {
		t.Fatal(got, calls)
	}
	list()
	waitBackground()
	if calls != 2 {
		t.Fatal("no retry cooldown")
	}
	key := filepath.Join(dir, windKey)
	naming.Lock()
	naming.tried[key] = titleAttempt{msgs: 2, retry: time.Now().Add(-time.Second)}
	naming.Unlock()
	list()
	waitBackground()
	if got := list(); !strings.Contains(got, "Menú de diumenge") || calls != 3 {
		t.Fatal(got, calls)
	}
}

func checkUnreadableTitleIndex(t *testing.T, s *Server, initial session.Session) {
	t.Helper()
	for _, bad := range []string{"{", "null"} {
		if err := os.WriteFile(s.titlesPath(), []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if s.saveConversationTitle(initial, "Resum nou") == nil {
			t.Fatal("bad index replaced")
		}
		if b, _ := os.ReadFile(s.titlesPath()); string(b) != bad {
			t.Fatal("overwritten index")
		}
	}
}

func TestTitleIndexPreservesNewerChangesAndUnreadableData(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	const name = "seas"
	dir := s.sessDir()
	messages := []llm.Message{{Role: "user", Content: "Dibuixa un far"}, {Role: "assistant", Content: "D'acord."}}
	if _, err := session.Save(dir, name, "code", messages); err != nil {
		t.Fatal(err)
	}
	initial, err := session.Load(dir, name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(initial, "Fars de la costa"); err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(initial, "Un altre far"); err != nil {
		t.Fatal(err)
	}
	if s.conversationTitles()[name] != "Fars de la costa" {
		t.Fatal("overwritten")
	}
	checkUnreadableTitleIndex(t, s, initial)
	if err = os.WriteFile(s.titlesPath(), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = session.Save(dir, name, "code", append(messages, llm.Message{Role: "user", Content: "Correcció del nom"})); err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(initial, "Port Vell"); err != nil || len(s.conversationTitles()) != 0 {
		t.Fatal("outdated answer", err)
	}
	if err = session.Delete(dir, name); err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(initial, "Port Vell"); err != nil || len(s.conversationTitles()) != 0 {
		t.Fatal("deleted thread", err)
	}
}

func TestTitleExcerptLaterSubjectAndNoCapabilities(t *testing.T) {
	var msgs []llm.Message
	for range 6 {
		msgs = append(msgs, llm.Message{Role: "user", Content: "Hola"}, llm.Message{Role: "assistant", Content: "Bon dia!"})
	}
	msgs = append(msgs, llm.Message{Role: "tool", Content: "secret"}, llm.Message{Role: "user", Content: "Fes una carta de tardor\n\n[project map]\nsecret"}, llm.Message{Role: "assistant", Content: "**Menú del novembre**\n[web](/apps/secret/) https://example.test/p/secret/?t=secret"}, llm.Message{Role: "user", Content: "not answered"})
	excerpt := titleExcerpt(msgs)
	if strings.Contains(excerpt, "secret") || strings.Contains(excerpt, "not answered") || !strings.Contains(excerpt, "novembre") || strings.Count(excerpt, "user:") != 4 {
		t.Fatal(excerpt)
	}
	for _, out := range []string{"-", "Torna-hi", "Fes una carta de tardor", "Fes una carta de", "Dinar\nExplicació", "https://example.test/perill", "[Dinar a casa](/f/private)", "Un text tan llarg que perd el fil i no serveix de títol"} {
		if got := cleanTitle(out, msgs); got != "" {
			t.Errorf("%q became %q", out, got)
		}
	}
	if got := cleanTitle("«Menú de tardor.»", msgs); got != "Menú de tardor" {
		t.Fatal(got)
	}
}

func TestTitleRoleWithOnlyWindPreferences(t *testing.T) {
	s := goalTestServer(t)
	data := session.Session{Name: "code", Role: "code"}
	if err := json.Unmarshal([]byte(`{"model_overrides":{"vents":"p/winds"}}`), &data); err != nil {
		t.Fatal(err)
	}
	if _, r, ok := s.titleRole(data); !ok || r.Model == "winds" {
		t.Fatalf("incorrect role: %q", r.Model)
	}
}

func TestTitleClearAllowsACompletelyNewConversation(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	w := makeTestWind(t, s, "Ponent")
	waitBackground()
	name := "company-" + w.ID
	before := []llm.Message{{Role: "user", Content: "Fes una agenda"}, {Role: "assistant", Content: "Fet."}}
	if err := saveWindHistoryTo(s, w, name, before); err != nil {
		t.Fatal(err)
	}
	saved, err := session.Load(s.sessDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(saved, "Agenda mensual"); err != nil || s.conversationTitles()[name] != "Agenda mensual" {
		t.Fatal(err)
	}
	key := filepath.Join(s.sessDir(), name)
	naming.Lock()
	naming.tried[key] = titleAttempt{msgs: 2}
	naming.Unlock()
	if err = s.clearWindHistory(w, windHistoryFor(s, name)); err != nil {
		t.Fatal(err)
	}
	naming.Lock()
	_, tried := naming.tried[key]
	naming.Unlock()
	if tried || s.conversationTitles()[name] != "" {
		t.Fatal("old title remained")
	}
	after := []llm.Message{{Role: "user", Content: "Planifica un viatge"}, {Role: "assistant", Content: "D'acord."}}
	if err = saveWindHistoryTo(s, w, name, after); err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(saved, "Agenda antiga"); err != nil || s.conversationTitles()[name] != "" {
		t.Fatal("stale reply", err)
	}
	fresh, err := session.Load(s.sessDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(fresh, "Viatge de Nadal"); err != nil || s.conversationTitles()[name] != "Viatge de Nadal" {
		t.Fatal("new title", err)
	}
}

func TestTitleNeverReplacesCustomLabelOrNamesAnOpener(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	const name = "holiday"
	msgs := []llm.Message{{Role: "user", Content: "Torna-hi"}, {Role: "assistant", Content: "Què vols reprendre?"}}
	if got := cleanTitle("Nova sol·licitud de continuació", msgs); got != "" {
		t.Fatal(got)
	}
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: name, Title: "Escapada dels amics", Convo: msgs}); err != nil {
		t.Fatal(err)
	}
	saved, err := session.Load(s.sessDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(saved, "Nou viatge"); err != nil || s.conversationTitles()[name] != "" {
		t.Fatal(err)
	}
}

func TestTitleInLiveTabResumeAndExport(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	h := s.Hub()
	const name = "holiday"
	const summary = "Escapada dels amics"
	s.convo = []llm.Message{{Role: "user", Content: "Pots preparar una escapada?"}, {Role: "assistant", Content: "D’acord."}}
	s.convoFile = name
	s.autosave()
	saved, err := session.Load(s.sessDir(), name)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.saveConversationTitle(saved, summary); err != nil {
		t.Fatal(err)
	}
	tabs := h.listFor(s.user)
	if len(tabs) == 0 || tabs[0]["title"] != summary || tabs[0]["conversation_title"] != summary || s.savedTitle(saved) != summary {
		t.Fatal(tabs)
	}
	if live, _ := s.liveExport(); live.Title != summary {
		t.Fatal(live)
	}
	if export, _, err := s.savedExport(name); err != nil || export.Title != summary {
		t.Fatal(export, err)
	}
	s.title = "Personal tab"
	if tab := h.listFor(s.user)[0]; tab["title"] != s.title || tab["conversation_title"] != summary {
		t.Fatal(tab)
	}
}
