package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/runs"
	"gregal/internal/skills"
)

const proposalArgs = `{"action":" SaVe ","nom":"Quarterly-Proof","description":"When reviewing quarterly results","body":"Check the dates.\nUse the separate audit report.\nCompare net with gross."}`

func TestWindSkillReviewFromChat(t *testing.T) {
	for _, approve := range []bool{false, true} {
		t.Run(fmt.Sprint(approve), func(t *testing.T) {
			shortLive(t)
			var calls atomic.Int32
			model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				if calls.Add(1) == 1 {
					_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"propose\",\"function\":{\"name\":\"skill\",\"arguments\":%q}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", proposalArgs)
					return
				}
				_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Revisat.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
			}))
			t.Cleanup(model.Close)
			s := decisionServer(t, model)
			raw := windChat(t, s, "Aprèn aquest procediment")
			pend := pendingWindAsks(s)
			assertCompleteReview(t, pend, raw)
			path := filepath.Join(s.windSkillsDir("xaloc"), "quarterly-proof.md")
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("written before review")
			}
			s = restartServer(t, s)
			d := pend[0]
			r := answerWindAsk(t, s, fmt.Sprintf(`{"key":%q,"approve":%t}`, d.ID, approve))
			if r.Code != 200 {
				t.Fatal(r.Body.String())
			}
			if run := waitRun(t, s, d.RunID); run.State != runs.Completed {
				t.Fatal(run.State)
			}
			got, err := os.ReadFile(path)
			if approve && (err != nil || !strings.Contains(string(got), "Compare net with gross.")) || !approve && !os.IsNotExist(err) {
				t.Errorf("wrong outcome %s, %v", got, err)
			}
			if strings.Contains(threadText(s), "separate audit report") || calls.Load() != 2 {
				t.Error(threadText(s), calls.Load())
			}
			if _, err := os.Stat(filepath.Join(s.windSkillsDir("mestral"), "quarterly-proof.md")); !os.IsNotExist(err) {
				t.Error("wrong wind")
			}
		})
	}
}

func TestWindSkillRevisionBoundToReviewedContent(t *testing.T) {
	s := remindTestServer(t)
	const wind = "xaloc"
	ctx := s.withWindQuery(t.Context(), wind, "")
	space := t.TempDir()
	sk, err := agent.SkillToSave(proposalArgs)
	if err != nil {
		t.Fatal(err)
	}
	p, _, _, err := s.previewWindSkill(ctx, space, sk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.applyWindSkill(s.withWindQuery(ctx, "mestral", ""), space, p); err == nil {
		t.Fatal("approval followed a different wind")
	}
	if _, err := s.applyWindSkill(ctx, space, p); err != nil {
		t.Fatal(err)
	}
	sk.Cos = "Use the new checklist"
	second, title, detail, err := s.previewWindSkill(ctx, space, sk)
	if err != nil || !strings.Contains(detail, "net with gross") || !strings.Contains(detail, "new checklist") {
		t.Fatal(err, detail)
	}
	assertReviewedProposal(t, title, detail)
	if _, err := agent.DesaSkill([]string{s.windSkillsDir(wind)}, sk.Nom, sk.Descripcio, "Intervening edit"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.applyWindSkill(ctx, space, second); err == nil {
		t.Fatal("stale approval applied")
	}
	next, _, _, err := s.previewWindSkill(ctx, space, sk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.applyWindSkill(ctx, space, next); err != nil {
		t.Fatal(err)
	}
	if _, err := s.applyWindSkill(ctx, space, next); err == nil {
		t.Fatal("replayed")
	}
	assertReplacedSkillArchived(t, s, wind)
	assertWindSkillProtections(t, s, ctx, space, wind, sk)

}

func TestStudyPreservesThePersonalLibrary(t *testing.T) {
	for _, q := range []string{"Aprèn els meus passos", "Learn this workflow", "Aprèn aquesta skill", "Learn my process"} {
		if _, ok := learnRequest(q); ok {
			t.Error(q)
		}
	}
	if _, ok := learnRequest("Aprèn a crear animacions"); !ok {
		t.Fatal("study unavailable")
	}
	s := remindTestServer(t)
	const wind = "xaloc"
	sk := skills.Skill{Nom: "annual-audit", Descripcio: "Auditoria", Cos: "A"}
	if err := s.saveStudy(wind, sk); err != nil {
		t.Fatal(err)
	}
	sk.Cos = "B"
	if err := s.saveStudy(wind, sk); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(wind, time.Now())
	if err != nil || len(b.Archive) != 1 || b.Archive[0].Text != "A" {
		t.Fatal("no archive", err)
	}
	sk.Cos = "Manual"
	if err := s.saveWindSkill(wind, sk); err != nil {
		t.Fatal(err)
	}
	sk.Cos = "C"
	if err := s.saveStudy(wind, sk); err != errShelfConflict {
		t.Fatal("manual edit lost", err)
	}
	if err := s.saveStudy("missing-wind", sk); err == nil {
		t.Fatal("recreated deleted wind")
	}
}

func assertCompleteReview(t *testing.T, pend []windAskReq, raw string) {
	t.Helper()
	if len(pend) != 1 || pend[0].Kind != "skill_save" || pend[0].CanRemember || !strings.Contains(pend[0].What, "quarterly-proof") || !strings.Contains(pend[0].Detail, "Compare net with gross.") {
		t.Fatalf("no complete review %v %s", pend, raw)
	}
}

func assertReviewedProposal(t *testing.T, title, detail string) {
	t.Helper()
	effect := &windEffect{Tool: "skill", Kind: "skill_save", Type: "tool_call", Hash: "same"}
	rec := &windDecisionRec{ProposedEffect: effect, Answer: &windAnswer{Approve: true}}
	rec.Type, rec.What, rec.Detail = "approve", title, detail
	req := &windAskReq{Type: "approve", Name: "skill", Kind: "skill_save", What: title, Detail: detail}
	if !rec.answersWindEffect(req, effect, false) {
		t.Fatal("lost approval")
	}
	req.Detail += " changed"
	if rec.answersWindEffect(req, effect, false) {
		t.Fatal("stale approval accepted")
	}
}

func assertReplacedSkillArchived(t *testing.T, s *Server, wind string) {
	t.Helper()
	b, err := s.readShelf(wind, time.Now())
	if err != nil || len(b.Archive) != 1 || b.Archive[0].Text != "Intervening edit" || b.Archive[0].Until < time.Now().Add(29*24*time.Hour).Unix() {
		t.Errorf("missing archive: %v %v", b, err)
	}
}

func assertWindSkillProtections(t *testing.T, s *Server, ctx context.Context, space, wind string, sk skills.Skill) {
	t.Helper()
	if err := s.saveWindSkill(wind, skills.Skill{Nom: sk.Nom, Descripcio: sk.Descripcio, Cos: "Manual import"}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := s.previewWindSkill(ctx, space, sk); err == nil {
		t.Fatal("allowed a manual edit to be replaced")
	}
	if _, _, err := s.runWindWorkspaceTool(ctx, space, "skill", proposalArgs); err == nil {
		t.Fatal("direct write without approval")
	}
	if s.safeSkillReview(skills.Skill{Nom: "has-a-secret", Descripcio: "Use reference", Cos: "Authorization: Bearer sk-" + strings.Repeat("1234567890", 4)}) {
		t.Fatal("credential in preview")
	}
}
