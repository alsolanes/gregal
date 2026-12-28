package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

const closeCue = "Fer el tancament del mes"

func cuePost(t *testing.T, s *Server, wind, id, old, text string, status int) *windShelf {
	t.Helper()
	wire, _ := json.Marshal(map[string]string{"wind": wind, "action": "skill-cue", "id": id, "text": text, "previous": old})
	rr := httptest.NewRecorder()
	s.handleShelf(rr, httptest.NewRequest(http.MethodPost, "/api/winds/shelf", bytes.NewReader(wire)))
	if rr.Code != status {
		t.Fatalf("HTTP %d, want %d: %.180s", rr.Code, status, rr.Body.String())
	}
	if status != 200 {
		return nil
	}
	var b windShelf
	if err := json.Unmarshal(rr.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	return &b
}

func TestWindSkillCueValidation(t *testing.T) {
	s, id, n := learningFixture(t)
	for _, text := range []string{"hola", "bla\nbla", "ah " + strings.Repeat("x", 95), "No obris la fitxa", "sk-" + strings.Repeat("1234567890", 4) + " close book"} {
		cuePost(t, s, id, n.ID, "", text, 409)
	}
	b := cuePost(t, s, id, n.ID, "", "  "+closeCue+"  ", 200)
	if len(b.Notes) != 1 || b.Notes[0].Cue != closeCue || b.Notes[0].ID != n.ID || b.Notes[0].Text != n.Text {
		t.Fatal("the phrase must not change the document")
	}
	cuePost(t, s, id, n.ID, "", "frase alternativa", 409)
	cuePost(t, s, id, "outdated", closeCue, "", 409)
	if err := s.saveWindSkill(id, skills.Skill{Nom: "travel", Descripcio: "travel", Cos: "another procedure"}); err != nil {
		t.Fatal(err)
	}
	for _, other := range learningShelf(t, s, id).Notes {
		if other.ID != n.ID {
			cuePost(t, s, id, other.ID, "", "FÉR EL TANCAMENT, del MES", 409)
		}
	}
	b = cuePost(t, s, id, n.ID, closeCue, "", 200)
	if len(b.Activity) == 0 || b.Activity[0].Action != "skill-cue" || len(s.relevantProcedures(id, "", closeCue)) != 0 {
		t.Fatal("removal failed")
	}
}

func TestWindCueRespectsRevisionAndPolicy(t *testing.T) {
	s, id, n := learningFixture(t)
	cuePost(t, s, id, n.ID, "", closeCue, 200)
	q := "Pots fer el tancament del mes, si us plau?"
	list := s.relevantProcedures(id, "", q)
	if len(list) != 1 || list[0].Nom != n.Card.Nom || list[0].Cue != closeCue {
		t.Fatalf("not selected %v", list)
	}
	ctx := s.withWindQuery(t.Context(), id, q)
	p := windLoopPermissions{scope: s.windLoopScope(), interactive: true, runner: &windLoopTools{server: s, events: &windLoopEvents{}}}
	start := []llm.Message{{Role: "user", Content: q}}
	prepare := func() []llm.Message { return p.prepareProcedures(ctx, start, nil, 8192, windTraceEmitter{}) }
	if h := prepare(); len(h) != 3 || !strings.Contains(h[2].Content, n.Text) || strings.Contains(h[2].Content, closeCue) {
		t.Fatal("not opened as reference only")
	}
	p.scope.policy.Tools = map[string]string{"skill": "ask"}
	if len(prepare()) != 1 {
		t.Fatal("skipped permission")
	}
	cuePost(t, s, id, n.ID, closeCue, "", 200)
	if _, ok := s.openProcedure(id, list[0]); ok {
		t.Fatal("opened after removal")
	}
	cuePost(t, s, id, n.ID, "", closeCue, 200)
	sk := *n.Card
	sk.Cos = "Other steps"
	if err := s.saveWindSkill(id, sk); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.openProcedure(id, list[0]); ok {
		t.Fatal("the phrase applied to a different revision")
	}
	cuePost(t, s, id, n.ID, closeCue, "", 409)
}

func TestWindCueIsPrivateToOneCopy(t *testing.T) {
	s, w := importedWind(t)
	var n shelfNote
	for _, item := range learningShelf(t, s, w.ID).Notes {
		if item.Card != nil && item.Card.Nom == "z-reconcile" {
			n = item
		}
	}
	cuePost(t, s, w.ID, n.ID, "", closeCue, 200)
	const other = "another-wind"
	if _, err := s.winds.SaveNew(companion.Wind{Name: "Another wind"}, other); err != nil {
		t.Fatal(err)
	}
	if err := s.applyShelfRequest(shelfRequest{Wind: w.ID, Action: "skill-copy", ID: n.ID, Text: other}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := s.relevantProcedures(other, "", closeCue); len(got) != 0 {
		t.Fatal("private cue copied", got)
	}
	second := learningShelf(t, s, other).Notes[0]
	cuePost(t, s, other, second.ID, "", closeCue, 200)
	cuePost(t, s, w.ID, n.ID, closeCue, "", 200)
	if got := s.relevantProcedures(other, "", closeCue); len(got) != 1 || got[0].Nom != n.Card.Nom {
		t.Fatal("cross-wind mutation", got)
	}
}
