package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/knowledge"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

func learningShelf(t *testing.T, s *Server, id string) *windShelf {
	t.Helper()
	b, err := s.readShelf(id, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func learningFixture(t *testing.T) (*Server, string, shelfNote) {
	t.Helper()
	s, id, _ := shelfTestServer(t, "")
	err := s.saveWindSkill(id, skills.Skill{Nom: "receipts-test", Descripcio: "rebuts", Cos: "Private procedure"})
	if err != nil {
		t.Fatal(err)
	}
	return s, id, learningShelf(t, s, id).Notes[0]
}

func TestSkillDraftConsentAndExpiry(t *testing.T) {
	s, id, _ := learningFixture(t)
	now := time.Now()
	if _, ok := s.reserveDraft(id, now); ok {
		t.Fatal("draft without consent")
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "skill-auto-on"}, now); err != nil {
		t.Fatal(err)
	}
	generation, ok := s.reserveDraft(id, now)
	if !ok {
		t.Fatal("no reservation")
	}
	if _, ok = s.reserveDraft(id, now); ok {
		t.Fatal("unbounded requests")
	}
	example := skillDraft{"invoice-test", "invoices", "Verify local totals"}
	s.keepDraft(id, generation, example, now)
	s.keepDraft(id, generation, example, now)
	s.keepDraft(id, generation, skillDraft{"private", "demo", "user@example.org"}, now)
	b := learningShelf(t, s, id)
	if len(b.Learning.Drafts) != 1 || len(b.Notes) != 1 || strings.Contains(s.windSkillsSystem(id), "invoice-test") {
		t.Fatal("provisional draft leaked, duplicated or unsafe", b.Learning)
	}
	b.pruneLearning(now.AddDate(0, 0, 31))
	if len(b.Learning.Drafts) != 0 {
		t.Fatal("old proposal")
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "skill-auto-off"}, now); err != nil {
		t.Fatal(err)
	}
	s.keepDraft(id, generation, skillDraft{"later", "late", "delayed"}, now)
	if len(learningShelf(t, s, id).Learning.Drafts) != 1 {
		t.Fatal("draft written after disabling")
	}
}

func skillCheckHistory(result string) []llm.Message {
	var hist []llm.Message
	add := func(id, name, args, output string) {
		c := llm.ToolCall{ID: id}
		c.Function.Name = name
		c.Function.Arguments = args
		hist = append(hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, llm.Message{Role: "tool", ToolCallID: id, Name: name, Content: output})
	}
	add("1", "skill", agendaJSON(map[string]string{"name": "receipts-test"}), "procedure")
	add("2", "bash", agendaJSON(map[string]string{"command": "go test ./..."}), result)
	return hist
}
func TestLearningRevisionEvidence(t *testing.T) {
	s, id, n := learningFixture(t)
	w := newWindWork()
	out, _, err := agent.LlegeixSkillFitxer("", "receipts-test", "", s.windSkillsDir(id))
	if err != nil {
		t.Fatal(err)
	}
	w.add("skill", "", out, nil, "")
	w.add("skill", "", out, nil, "")
	s.recordSkillUses(id, w, true, "done", nil)
	s.recordSkillUses(id, w, true, "done", skillCheckHistory("ok  demo 0.1s"))
	s.recordSkillUses(id, w, false, "blocked", skillCheckHistory("ERROR: exit status 1"))
	q := learningShelf(t, s, id).Learning.Quality[n.ID]
	if q.Uses != 3 || q.Passed != 1 || q.Failed != 1 || q.Verified == 0 {
		t.Fatalf("quality %+v", q)
	}
	now := time.Now()
	if err := s.applyShelfRequest(shelfRequest{Wind: id, ID: n.ID, Action: "edit", Text: "Better procedure"}, now); err != nil {
		t.Fatal(err)
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: id, ID: n.ID, Action: "skill-good"}, now); err == nil {
		t.Fatal("stale rating accepted")
	}
	b := learningShelf(t, s, id)
	if b.Learning.Quality[n.ID].Corrections != 1 || b.Learning.Quality[b.Notes[0].ID].Uses != 0 {
		t.Fatal("lost revision boundary")
	}
}

func TestLearningReviewAndCopy(t *testing.T) {
	s, id, n := learningFixture(t)
	now := time.Now()
	run := func(action, key, text string) error {
		return s.applyShelfRequest(shelfRequest{Wind: id, ID: key, Action: action, Text: text}, now)
	}
	for _, a := range []string{"skill-bad", "skill-bad", "skill-report"} {
		if err := run(a, n.ID, ""); err != nil {
			t.Fatal(err)
		}
	}
	if learningShelf(t, s, id).Learning.Advice[n.ID] != "study" {
		t.Fatal("no recommendation")
	}
	if run("skill-copy", n.ID, "../someone") == nil {
		t.Fatal("invalid destination")
	}
	dest := "another-wind"
	if _, err := s.winds.SaveNew(companion.Wind{Name: "Another wind"}, dest); err != nil {
		t.Fatal(err)
	}
	if err := run("skill-copy", n.ID, dest); err != nil {
		t.Fatal(err)
	}
	if len(s.windSkills(dest)) != 1 || run("skill-copy", n.ID, dest) == nil {
		t.Fatal("copy collision")
	}
	if len(learningShelf(t, s, dest).Learning.Quality) != 0 {
		t.Fatal("shared ratings")
	}
}

func TestLearningDuplicates(t *testing.T) {
	s, id, n := learningFixture(t)
	sk := *n.Card
	sk.Nom = "second-test"
	if err := s.saveWindSkill(id, sk); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := s.expireShelf(id, time.Date(now.Year(), now.Month(), now.Day(), 3, 0, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	b := learningShelf(t, s, id)
	if len(b.Notes) != 2 || b.Learning.Advice[b.Notes[1].ID] != "duplicate" {
		t.Fatal("nightly review", b.Learning)
	}
	q := shelfRequest{Wind: id, ID: b.Notes[1].ID, Action: "skill-consolidate"}
	if err := s.applyShelfRequest(q, now); err != nil {
		t.Fatal(err)
	}
	b = learningShelf(t, s, id)
	if len(b.Archive) != 1 || len(b.Notes) != 1 {
		t.Fatal("missing recovery copy")
	}
}

func TestLearningSemanticConsent(t *testing.T) {
	s, id, n := learningFixture(t)
	old := knowledge.Current()
	defer knowledge.Configure(old)
	received := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Input []string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		received <- strings.Join(body.Input, " ")
		_, _ = w.Write([]byte(agendaJSON(map[string]any{"data": []any{map[string]any{"index": 0, "embedding": []int{1, 0}}, map[string]any{"index": 1, "embedding": []int{1, 0}}}})))
	}))
	defer srv.Close()
	knowledge.Configure(knowledge.Settings{Embed: knowledge.EmbedCfg{Model: "test", BaseURL: srv.URL}})
	ctx := agent.WithSkillsDirs(context.Background(), s.windSkillsDir(id))
	search := func() string {
		out, _ := s.searchWindSkills(ctx, "", agendaJSON(map[string]string{"action": "search", "name": "voucherzzz"}), agent.SkillsDirsOf(ctx))
		return out
	}
	if strings.Contains(search(), n.Card.Nom) || len(received) != 0 {
		t.Fatal("unsolicited embedding")
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "skill-semantic-on"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if out := search(); !strings.Contains(out, n.Card.Nom) || len(received) != 1 {
		t.Fatal("no semantic match", out)
	}
	if body := <-received; strings.Contains(body, "Private") || !strings.Contains(body, "rebuts") {
		t.Fatal(body)
	}
}

func TestLearningLibrarianVerdict(t *testing.T) {
	s, id, _ := learningFixture(t)
	now := time.Now()
	if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "skill-auto-on"}, now); err != nil {
		t.Fatal(err)
	}
	gen, ok := s.reserveDraft(id, now)
	if !ok {
		t.Fatal("no reservation")
	}
	verdict := "{}"
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		if strings.HasPrefix(p, "Review a proposed") {
			return verdict, nil
		}
		return agendaJSON(skillDraft{"draft-example", "new task", "Check result"}), nil
	}
	s.prepareSkillDraft(id, gen, "Filtered brief")
	if len(learningShelf(t, s, id).Learning.Drafts) != 0 {
		t.Fatal("ambiguous review")
	}
	verdict = agendaJSON(map[string]bool{"Keep": true})
	s.prepareSkillDraft(id, gen, "Filtered brief")
	b := learningShelf(t, s, id)
	if len(b.Learning.Drafts) != 1 || len(b.Notes) != 1 {
		t.Fatal("reviewed procedure must stay provisional")
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: id, Action: "skill-dismiss", ID: b.Learning.Drafts[0].ID}, now); err != nil {
		t.Fatal(err)
	}
	if len(learningShelf(t, s, id).Learning.Drafts) != 0 {
		t.Fatal("dismiss failed")
	}
}
