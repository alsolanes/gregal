package web

import (
	"context"
	"encoding/json"
	"gregal/internal/agent"
	"gregal/internal/llm"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImportAda(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	h := testHubWithUsers(t)
	s := h.SessionFor(&User{Name: "carla"}, "one")
	other := h.SessionFor(&User{Name: "other"}, "two")
	batch := skillBatch{Create: "Ada", Items: []skillCard{{Body: "---\nname: ada-example\ndescription: A procedure\n---\nPrivate content"}}}
	plan, err := s.importSkills(batch)
	if err != nil || plan.Count != 1 {
		t.Fatal(plan, err)
	}
	if _, ok := s.winds.ByID("ada"); ok {
		t.Fatal("preview created wind")
	}
	batch.Confirm = true
	p, err := s.importSkills(batch)
	if err != nil || p.Wind != "ada" {
		t.Fatal(p, err)
	}
	w, ok := s.winds.ByID("ada")
	if !ok {
		t.Fatal("missing wind")
	}
	if !strings.Contains(windChatSystemPrompt(s, w, "Què fa el Bibliotecari?", nil), "servei intern de revisió") {
		t.Fatal("missing guide")
	}
	if _, ok := other.winds.ByID("ada"); ok || strings.Contains(other.windSkillsSystem("ada"), "ada-example") {
		t.Fatal("cross-account leak")
	}
	out, _, err := agent.LlegeixSkillFitxer("", "ada-example", "", s.windSkillsDir("ada"))
	if err != nil || !strings.Contains(out, "Private content") {
		t.Fatal(out, err)
	}
	checkSkillConflicts(t, s, other, batch)
}
func checkSkillConflicts(t *testing.T, s, other *Server, batch skillBatch) {
	batch.Create = ""
	batch.Winds = []string{"ada"}
	p, err := s.importSkills(batch)
	if err != nil || len(p.Skipped) != 1 {
		t.Fatal(p, err)
	}
	batch.Items[0].Body += " changed"
	p, err = s.importSkills(batch)
	if err != nil || len(p.Changed) != 1 || p.Count != 0 {
		t.Fatal(p, err)
	}
	batch.Winds = []string{"../other"}
	if _, err = s.importSkills(batch); err == nil {
		t.Fatal("invalid destination")
	}
	batch.Winds = nil
	batch.Shared = true
	batch.Items[0].Body = strings.ReplaceAll(batch.Items[0].Body, "ada-example", "shared-example")
	if _, err = s.importSkills(batch); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.windSkillsSystem("ada"), "shared-example") || strings.Contains(other.windSkillsSystem("ada"), "shared-example") {
		t.Fatal("shared skills scope")
	}
	batch.Items[0].Body = strings.ReplaceAll(batch.Items[0].Body, "shared-example", "../unsafe")
	if _, err = s.importSkills(batch); err == nil {
		t.Fatal("invalid name")
	}
}
func TestSkillSuggestionsAreReadOnly(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- A")
	hist := windHistory(s, id)
	m := llm.Message{Role: "user", Content: "Com faig la mateixa operació cada dia?"}
	hist.mu.Lock()
	hist.messages = []llm.Message{m, m, {Role: "user", Content: "On trobo el teletransport de Gregal?"}}
	hist.mu.Unlock()
	plan, err := s.importSkills(skillBatch{Winds: []string{id}, Confirm: true, Items: []skillCard{
		{Body: "---\nname: original\ndescription: a\n---\nProcedure"},
		{Body: "---\nname: another\ndescription: b\n---\nProcedure"}}})
	if err != nil || plan.Count != 2 {
		t.Fatal(plan, err)
	}
	suggestions := s.skillSuggestions(id)
	if len(suggestions.Duplicates) != 1 || len(suggestions.Repeated) != 1 || len(suggestions.Gaps) != 1 {
		t.Fatal(suggestions)
	}
	b, err := s.readShelf(id, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range b.Notes {
		if n.Card != nil {
			if err := s.applyVerdict(id, n, shelfVerdict{ID: n.ID, Kind: "obsolete", Confidence: 100}, nil, time.Now()); err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(s.windSkills(id)) != 2 {
		t.Fatal("automatic review removed a skill")
	}
}

func TestServerProfileOffer(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	// A name no random hex ID can contain: t.TempDir() ends in "002".
	home := filepath.Join(t.TempDir(), "private-home")
	dir := filepath.Join(home, "skills", "example")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "SKILL.md")
	raw := "---\nname: example\ndescription: example\n---\nPrivate skill"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "SOUL.md"), []byte("Private voice"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GREGAL_AGENT_PROFILES", agendaJSON(map[string]any{"carla": map[string]string{"Hermes · Ada": home}}))
	hub := testHubWithUsers(t)
	s := hub.SessionFor(&User{Name: "carla"}, "one")
	other := hub.SessionFor(&User{Name: "Carla"}, "two")
	api := func(s *Server, path string, body any) *httptest.ResponseRecorder {
		method := "GET"
		if body != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, "/api/winds/import-skills"+path, strings.NewReader(agendaJSON(body)))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handleSkillImport(w, r)
		return w
	}
	offer := checkProfilePreview(t, s, other, api, home)
	var data struct{ Offers []profileOffer }
	dismiss := skillBatch{Source: offer.ID, Revision: offer.Revision, Dismiss: true}
	if api(s, "", dismiss).Code != 200 || strings.Contains(api(s, "?offers=1", nil).Body.String(), "Ada") {
		t.Fatal("dismissal not durable")
	}
	if err := os.WriteFile(path, []byte(raw+" changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if api(s, "", dismiss).Code != 409 {
		t.Fatal("stale dismissal")
	}
	response := api(s, "?offers=1", nil)
	if json.Unmarshal(response.Body.Bytes(), &data) != nil || len(data.Offers) != 1 {
		t.Fatal(response.Body.String())
	}
	req := skillBatch{Source: offer.ID, Revision: data.Offers[0].Revision, Create: "Ada", Persona: "Edited voice", Confirm: true, Items: []skillCard{{Body: raw + " changed"}}}
	if got := api(s, "", req); got.Code != 200 {
		t.Fatal(got.Body.String())
	}
	w, ok := s.winds.ByID("ada")
	if !ok || w.Persona != "Edited voice" || strings.Contains(api(s, "?offers=1", nil).Body.String(), "Ada") {
		t.Fatal("creation or acknowledgement failed")
	}
}
func TestSkillDraftReview(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- A")
	old := agendaModel
	t.Cleanup(func() { agendaModel = old })
	calls := 0
	agendaModel = func(_ *Server, _ context.Context, prompt string) (string, error) {
		calls++
		if !strings.Contains(prompt, "check the result") {
			t.Fatal(prompt)
		}
		return agendaJSON(skillDraft{"New method", "When testing", "Steps here"}), nil
	}
	ask := func(key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/winds/skill-draft", strings.NewReader(agendaJSON(map[string]string{"Wind": id, "Brief": "check the result", "ID": key})))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.handleSkillDraft(w, r)
		return w
	}
	initial := len(s.windSkills(id))
	if w := ask(""); w.Code != 200 || !strings.Contains(w.Body.String(), "new-method") || len(s.windSkills(id)) != initial {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, err := s.importSkills(skillBatch{Winds: []string{id}, Confirm: true, Items: []skillCard{{Body: "---\nname: original\ndescription: task\n---\nExisting procedure"}}}); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(id, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range b.Notes {
		if n.Card == nil {
			continue
		}
		if n.Card.Nom != "original" {
			continue
		}
		if w := ask(n.ID); w.Code != 200 || !strings.Contains(w.Body.String(), "original") {
			t.Fatal(w.Code, w.Body.String())
		}
		if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "edit", ID: n.ID, Text: "New steps"}, time.Now()); err != nil {
			t.Fatal(err)
		}
		after, _ := s.readShelf(id, time.Now())
		if !revisionArchived(len(after.Archive), ask(n.ID).Code, calls) {
			t.Fatal("version or stale ID")
		}
		return
	}
	t.Fatal("missing skill")
}

func checkProfilePreview(t *testing.T, s, other *Server, api func(*Server, string, any) *httptest.ResponseRecorder, home string) profileOffer {
	response := api(s, "?offers=1", nil)

	var data struct{ Offers []profileOffer }
	if json.Unmarshal(response.Body.Bytes(), &data) != nil || len(data.Offers) != 1 || strings.Contains(response.Body.String(), "Private") || strings.Contains(response.Body.String(), filepath.Base(home)) {
		t.Fatal(response.Body.String())
	}
	offer := data.Offers[0]
	if offer.Name != "Ada" || offer.Count != 1 {
		t.Fatal(offer)
	}
	if api(other, "?source="+offer.ID, nil).Code != 404 || strings.Contains(api(other, "?offers=1", nil).Body.String(), "Ada") {
		t.Fatal("cross-account leak")
	}
	if !strings.Contains(api(s, "?source="+offer.ID, nil).Body.String(), "Private voice") {
		t.Fatal("missing persona")
	}
	return offer
}

func revisionArchived(count, status, calls int) bool { return count > 0 && status == 409 && calls == 2 }
