package web

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func profileIndexFixture(t *testing.T, n int) (*Server, skillSource) {
	t.Helper()
	home := filepath.Join(t.TempDir(), "private-home")
	t.Setenv("GREGAL_AGENT_PROFILES", "")
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	hermesFixture(t, home, "Ada")
	s, _, _ := shelfTestServer(t, "")
	s.user = &User{Name: "owner", Home: home, Roots: []string{home}}
	src := s.skillSources(httptest.NewRequest("GET", "/", nil))[0]
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("skill-%03d", i)
		dir := filepath.Join(src.home, "skills", "dept", "events", name)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		body := "---\ndescription: When opening accounts\n---\nPrivate procedure"
		if n > 5 {
			body += strings.Repeat("x", 220<<10)
		}
		if i == n-1 {
			body += " últim acord · $HERMES_HOME"
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return s, src
}

func profileRequest(t *testing.T, s *Server, code int, suffix string, data, out any) string {
	t.Helper()
	method, body := "GET", ""
	if data != nil {
		method, body = "POST", agendaJSON(data)
	}
	r := httptest.NewRequest(method, "/api/winds/import-skills"+suffix, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.handleSkillImport(w, r)
	raw := w.Body.String()
	if w.Code != code {
		t.Fatalf("got %d, want %d: %.160s", w.Code, code, raw)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	return raw
}

func indexOfProfile(t *testing.T, s *Server, src skillSource, n int) []skillCard {
	t.Helper()
	var result struct {
		Items    []skillCard
		Revision string
	}
	raw := profileRequest(t, s, 200, "?index=1&source="+src.ID, nil, &result)
	if len(result.Items) != n || strings.Contains(raw, "Private procedure") || strings.Contains(raw, "private-home") || strings.Contains(raw, "Body") || result.Revision != src.offer().Revision {
		t.Fatalf("invalid index len=%d %.150s", len(result.Items), raw)
	}
	for _, c := range result.Items {
		if c.Size == 0 || c.Ref == "" || c.Category != "dept/events" || c.Description != "When opening accounts" {
			t.Fatalf("invalid metadata %+v", c)
		}
	}
	return result.Items
}

func TestProfileIndexBeyondLegacyLimit(t *testing.T) {
	s, src := profileIndexFixture(t, 42)
	cards := indexOfProfile(t, s, src, 42)
	if len(src.cards()) >= len(cards) {
		t.Fatal("fixture too small")
	}
	last := cards[len(cards)-1]
	revision := src.offer().Revision
	profileRequest(t, s, 413, "", skillBatch{Create: "Big", Source: src.ID, Revision: revision, Items: cards}, nil)
	in := profileInspection{Source: src.ID, Revision: revision, Query: "ULTIM ACORD"}
	var hits struct {
		Matches []string
		Next    int
	}
	raw := profileRequest(t, s, 200, "?inspect=1", in, &hits)
	if len(hits.Matches) != 0 || hits.Next <= 0 || strings.Contains(raw, "Private procedure") {
		t.Fatal(raw)
	}
	in.Cursor = hits.Next
	profileRequest(t, s, 200, "?inspect=1", in, &hits)
	if hits.Next != 0 || len(hits.Matches) != 1 || hits.Matches[0] != last.Ref {
		t.Fatal(hits)
	}
	exerciseProfilePreview(t, s, src, last, revision)
}

func exerciseProfilePreview(t *testing.T, s *Server, src skillSource, last skillCard, revision string) {
	t.Helper()
	var opened struct {
		Body, Digest  string
		ProviderTools bool
	}
	profileRequest(t, s, 200, "?inspect=1", profileInspection{Source: src.ID, Revision: revision, Ref: last.Ref}, &opened)
	if opened.Digest == "" || !strings.Contains(opened.Body, "últim acord") || !opened.ProviderTools {
		t.Fatal("missing review")
	}
	chosen := skillCard{Name: last.Name, Ref: last.Ref, Digest: opened.Digest}
	req := skillBatch{Create: "Chosen", Source: src.ID, Revision: revision, Items: []skillCard{chosen}}
	var plan skillPlan
	raw := profileRequest(t, s, 200, "", req, &plan)
	if strings.Contains(raw, "Private procedure") || plan.Count != 1 || plan.Review == "" || len(plan.ExternalTools) != 1 || plan.ExternalTools[0] != chosen.Name {
		t.Fatal(raw)
	}
	if _, ok := s.winds.ByID(plan.Wind); ok {
		t.Fatal("created during preview")
	}
	req.Confirm = true
	profileRequest(t, s, 409, "", req, nil)
	req.Review = plan.Review
	profileRequest(t, s, 200, "", req, &plan)
	dir := s.windSkillsDir(plan.Wind)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != last.Name+".md" {
		t.Fatal(entries, err)
	}
	rawSkill, err := os.ReadFile(filepath.Join(dir, last.Name+".md"))
	if err != nil || !strings.Contains(string(rawSkill), "últim acord") {
		t.Fatal("wrong content")
	}
	profileRequest(t, s, 409, "", req, nil)
}

func TestProfileIndexRejectsSubstitutions(t *testing.T) {
	s, src := profileIndexFixture(t, 2)
	cards := indexOfProfile(t, s, src, 2)
	revision := src.offer().Revision
	in := profileInspection{Source: src.ID, Revision: revision, Ref: "../SOUL.md"}
	profileRequest(t, s, 409, "?inspect=1", in, nil)
	in.Ref = cards[0].Ref
	in.Query = "conflict"
	profileRequest(t, s, 400, "?inspect=1", in, nil)
	in.Source, in.Query = "other", ""
	profileRequest(t, s, 404, "?inspect=1", in, nil)
	for _, c := range []skillCard{
		{Ref: cards[0].Ref, Name: cards[1].Name},
		{Ref: cards[0].Ref, Name: cards[0].Name, Body: "replacement"},
		{Ref: cards[0].Ref, Name: cards[0].Name, Digest: "changed"},
		{Ref: "../../SOUL.md", Name: cards[0].Name},
	} {
		profileRequest(t, s, 409, "", skillBatch{Create: "Bad", Source: src.ID, Revision: revision, Items: []skillCard{c}}, nil)
	}
	in.Source, in.Revision = src.ID, "stale"
	profileRequest(t, s, 409, "?inspect=1", in, nil)
	if _, ok := s.winds.ByID("bad"); ok {
		t.Fatal("created without consent")
	}
}
