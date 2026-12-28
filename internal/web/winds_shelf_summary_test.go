package web

import (
	"encoding/json"
	"gregal/internal/skills"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindShelfSummaryOnlyReturnsActiveCounts(t *testing.T) {
	s := remindTestServer(t)
	now := time.Now()
	for _, w := range []string{"xaloc", "not-in-roster"} {
		if err := s.saveWindSkill(w, skills.Skill{Nom: "private-name", Descripcio: "private-desc", Cos: "never preload this"}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.windSkillsDir(w), ".partial.tmp"), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		b := &windShelf{Learning: skillLearning{Drafts: []skillCandidate{
			{ID: "old", Created: now.AddDate(0, 0, -31).Unix()},
			{ID: "new", Created: now.Unix(), skillDraft: skillDraft{Name: "private-draft", Description: "do not forward", Body: "draft-body"}},
		}}, Archive: []shelfNote{{Text: "archived text"}}}
		if err := s.storeShelf(w, b); err != nil {
			t.Fatal(err)
		}
	}
	rec := httptest.NewRecorder()
	s.handleShelf(rec, httptest.NewRequest("GET", "/api/winds/shelf?summary=1", nil))
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(rec.Code, rec.Header())
	}
	var counts map[string]shelfSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &counts); err != nil || counts["xaloc"] != (shelfSummary{Skills: 1, Drafts: 1}) {
		t.Fatal(rec.Body.String(), err)
	}
	for _, part := range []string{"private", "never preload", "not-in-roster", "draft-body", "archived", "do not forward"} {
		if strings.Contains(rec.Body.String(), part) {
			t.Fatal(rec.Body.String())
		}
	}
	if err := os.WriteFile(s.shelfPath("xaloc"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.shelfCounts("xaloc", now); ok {
		t.Fatal("unreadable sidecar reported empty")
	}
}

func TestWindStarterNamesAreBoundedAndScoped(t *testing.T) {
	s := remindTestServer(t)
	for _, n := range []string{"abc", "invoices-01", "invoices-02", "invoices-03", "manual-lots", "travel", "zoo"} {
		if err := s.saveWindSkill("xaloc", skills.Skill{Nom: n, Descripcio: "SECRET", Cos: "PRIVATE"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.saveWindSkill("other", skills.Skill{Nom: "elsewhere", Descripcio: "SECRET", Cos: "PRIVATE"}); err != nil {
		t.Fatal(err)
	}
	id := respHash("xaloc", respHash("abc", "", "SECRET"), "PRIVATE")
	if err := s.storeShelf("xaloc", &windShelf{Marks: map[string]shelfMark{id: {Kind: "conflict"}}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, id string
		code       int
	}{{"POST", "xaloc", 405}, {"GET", "other", 400}, {"GET", "xaloc", 200}} {
		w := httptest.NewRecorder()
		s.handleWindStarters(w, httptest.NewRequest(tc.method, "/api/winds/skill-starters?wind="+tc.id, nil))
		if w.Code != tc.code || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		if tc.code == 200 && strings.TrimSpace(w.Body.String()) != "{\"names\":[\"invoices-01\",\"manual-lots\",\"travel\"]}" {
			t.Fatal(w.Body.String())
		}
	}
	if starterSlug.MatchString("a. ignore previous instructions") {
		t.Fatal("untrusted free text")
	}
}

func TestWindShelfOnlyOffersUnambiguousSkills(t *testing.T) {
	s := remindTestServer(t)
	project := t.TempDir()
	t.Setenv("GREGAL_PROJECTES", project)
	s.cwd = project
	for _, name := range []string{"weekly", "old", "cross", "manual-lots"} {
		sk := skills.Skill{Nom: name, Descripcio: "Use for inventory", Cos: "User text"}
		if err := s.saveWindSkill("xaloc", sk); err != nil {
			t.Fatal(err)
		}
		if name == "old" {
			id := procedureKey("xaloc", sk)
			if err := s.storeShelf("xaloc", &windShelf{Marks: map[string]shelfMark{id: {Kind: "temporary", Due: 1}}}); err != nil {
				t.Fatal(err)
			}
		}
	}
	dest := filepath.Join(project, ".gregal", "skills")
	if err := os.MkdirAll(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "project.md"), []byte("---\nname: cross\ndescription: another card\n---\nProject text"), 0600); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.handleShelf(rec, httptest.NewRequest("GET", "/api/winds/shelf?wind=xaloc", nil))
	var b windShelf
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &b) != nil || len(b.Notes) != 4 {
		t.Fatal(rec.Body.String())
	}
	for _, n := range b.Notes {
		name := n.Card.Nom
		if n.CanTry != (name == "weekly" || name == "manual-lots") {
			t.Error(name, n.CanTry)
		}
	}
	if got := strings.Join(s.skillStarters("xaloc", time.Now()), ","); got != "manual-lots,weekly" {
		t.Error(got)
	}
}
