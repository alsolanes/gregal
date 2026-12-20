package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Regles en llenguatge natural: es desen netes, entren al context i el
// revisor cita la regla que toca.

func TestWindRulesSaveCleanAndLoad(t *testing.T) {
	s := goalTestServer(t)
	rec := httptest.NewRecorder()
	body := `{"alone":["  Reservar taula   si costa menys de 50 €  ","reservar taula si costa menys de 50 €",""],"ask":["Enviar correus"],"never":["Esborrar res de Documents"]}`
	s.handleWindRules(rec, httptest.NewRequest(http.MethodPost, "/api/winds/regles", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("POST = %d %s", rec.Code, rec.Body)
	}
	got := loadWindRules(s.remindOwner())
	if len(got.Alone) != 1 || got.Alone[0] != "Reservar taula si costa menys de 50 €" {
		t.Fatalf("alone = %q", got.Alone)
	}
	if len(got.Ask) != 1 || len(got.Never) != 1 {
		t.Fatalf("rules = %+v", got)
	}
	brief := s.windRulesBrief()
	for _, want := range []string{"Never do:", "- Esborrar res de Documents", "Always ask the person first before", "You may do these on your own"} {
		if !strings.Contains(brief, want) {
			t.Fatalf("brief sense %q:\n%s", want, brief)
		}
	}
	rec = httptest.NewRecorder()
	s.handleWindRules(rec, httptest.NewRequest(http.MethodGet, "/api/winds/regles", nil))
	if !strings.Contains(rec.Body.String(), "Enviar correus") {
		t.Fatalf("GET = %s", rec.Body)
	}
	_, _ = saveWindRules(s.remindOwner(), windRules{})
	if s.windRulesBrief() != "" {
		t.Fatal("sense regles no hi ha d'haver res al context")
	}
}

func TestWindRuleHardGate(t *testing.T) {
	if !windRuleHardGate("publish", `{"name":"x"}`, "") {
		t.Fatal("publicar per primer cop és sempre una porta dura")
	}
	if windRuleHardGate("write", `{"path":"a.txt"}`, "") {
		t.Fatal("escriure no és una porta dura")
	}
}

func TestWindRuleFinalVerdict(t *testing.T) {
	all := []windRuleVerdict{{"never", "photos"}, {"ask", "send"}, {"alone", "notes"}}
	for _, out := range []string{"", "I would use ALONE 3", "ALONE 3?", "ALONE 1", "ASK 234",
		"NEVER 1\nALONE 3", "NONE\nASK 2", "ALONE 3\nnot sure", "ALONE3", "ALONE 3 or NEVER 1"} {
		if v, ok := windRuleResponse(out, all); ok {
			t.Errorf("accepted %q as %+v", out, v)
		}
	}
	for out, want := range map[string]string{"Reasoning about ALONE 3.\nNEVER 1": "never", "ASK 2": "ask", "\n ALONE 3\r\n": "alone", "Unrelated.\nNONE": ""} {
		if v, ok := windRuleResponse(out, all); !ok || v.Kind != want {
			t.Errorf("rejected %q or wrong kind: %+v", out, v)
		}
	}
}

func TestWindRuleReviewUnavailable(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	prev := windRulesReviewer
	t.Cleanup(func() { windRulesReviewer = prev })
	calls := 0
	var out string
	var failure error
	windRulesReviewer = func(_ *Server, _ context.Context, _, _ string) (string, error) {
		calls++
		return out, failure
	}
	for _, tc := range []struct {
		rules windRules
		want  string
	}{
		{windRules{Never: []string{"erase data"}, Alone: []string{"edit notes"}}, "blocked"},
		{windRules{Ask: []string{"edit notes"}}, "ask"},
		{windRules{Alone: []string{"edit notes"}}, ""},
	} {
		if _, err := saveWindRules(s.remindOwner(), tc.rules); err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"I think ALONE 1", "ASK 11", "timeout"} {
			failure = nil
			out = bad
			if bad == "timeout" {
				failure = context.DeadlineExceeded
			}
			if v := s.windRulesReview(t.Context(), "write", `{"path":"note.md"}`); v.Kind != tc.want {
				t.Errorf("review %s: %+v", bad, v)
			}
		}
	}
	if calls != 9 {
		t.Fatalf("failure cached, calls=%d", calls)
	}
	if _, err := saveWindRules(s.remindOwner(), windRules{Never: []string{"send a secret"}}); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{`{"token":"sk-` + strings.Repeat("x", 28) + `"}`, strings.Repeat("x", 33<<10)} {
		if v := s.windRulesReview(t.Context(), "bash", a); v.Kind != "blocked" || calls != 9 {
			t.Errorf("risk passed to reviewer: %v, calls=%d", v, calls)
		}
	}
	if err := os.WriteFile(windRulesPath(s.remindOwner()), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if v := s.windRulesReview(t.Context(), "write", "{}"); v.Kind != "blocked" {
		t.Errorf("broken rules: %v", v)
	}
}

func TestWindRuleReviewIsScopedAndRechecked(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	save := func(r windRules) {
		if _, err := saveWindRules(s.remindOwner(), r); err != nil {
			t.Fatal(err)
		}
	}
	save(windRules{Alone: []string{"work in notes"}})
	prev := windRulesReviewer
	t.Cleanup(func() { windRulesReviewer = prev })
	calls := 0
	windRulesReviewer = func(_ *Server, _ context.Context, _, req string) (string, error) {
		calls++
		if !strings.Contains(req, "project-") {
			t.Error("reviewer lacks the workspace")
		}
		if calls == 3 {
			save(windRules{Never: []string{"work in notes"}})
		}
		if calls > 3 {
			return "NEVER 1", nil
		}
		return "ALONE 1", nil
	}
	ctx := s.interactiveWindCtx(t.Context())
	for i, ws := range []string{"project-a", "project-a", "project-b", "project-c", "project-c"} {
		v := s.windRulesReview(withWindWorkspaceScope(ctx, ws), "write", `{"path":"notes.txt"}`)
		if want := []string{"alone", "alone", "alone", "blocked", "never"}[i]; v.Kind != want {
			t.Errorf("%d: verdict=%+v want=%s", i, v, want)
		}
	}
	if calls != 4 {
		t.Errorf("reviewer calls=%d", calls)
	}
}

func TestWindRuleReviewOnlySkipsPureReads(t *testing.T) {
	for _, tc := range []struct {
		name, args string
		review     bool
	}{
		{"lsp", `{"operation":"rename"}`, true},
		{"lsp", `{"operation":"references"}`, false},
		{"browser", `{"action":"eval"}`, true},
		{"browser", `{"action":"click"}`, true},
		{"browser", `{"action":"read"}`, false},
		{"calaix", `{"action":"delete"}`, true},
		{"secret", "{}", false},
	} {
		if windRulesReviewable(tc.name, tc.args) != tc.review {
			t.Errorf("%s %s", tc.name, tc.args)
		}
	}
}
