package ownership

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/crida"
)

func fixedChat(reply string, seen *string) Chat {
	return func(_ context.Context, system, user string) (string, error) {
		if seen != nil {
			*seen = user
		}
		return reply, nil
	}
}

const decideArgs = `{"question":"On desem les sessions?","context":"Calen revocacions.","options":[{"label":"JWT","tradeoff":"sense estat, no es pot revocar"},{"label":"Sessions a Postgres","tradeoff":"revocables, una consulta més"}],"recommended":"2","files":["internal/auth/session.go"]}`

func TestParseDecisionAndMatchAnswer(t *testing.T) {
	d, err := ParseDecision(decideArgs)
	if err != nil {
		t.Fatal(err)
	}
	if d.Recommended != "Sessions a Postgres" || len(d.Options) != 2 || d.Options[0].Tradeoff == "" || d.Files[0] != "internal/auth/session.go" {
		t.Fatalf("decision = %+v", d)
	}
	if _, err := ParseDecision(`{"question":"x","options":[{"label":"només una"}]}`); err == nil {
		t.Fatal("a decision needs at least two options")
	}
	cases := []struct{ in, chosen, reason string }{
		{"JWT", "JWT", ""},
		{"2: perquè cal revocar", "Sessions a Postgres", "perquè cal revocar"},
		{"sessions a postgres — les robades s'han de poder tancar", "Sessions a Postgres", "les robades s'han de poder tancar"},
		{"opció 1, és més simple", "JWT", "és més simple"},
	}
	for _, c := range cases {
		chosen, reason, ok := d.MatchAnswer(c.in)
		if !ok || chosen != c.chosen || reason != c.reason {
			t.Errorf("MatchAnswer(%q) = %q %q %v", c.in, chosen, reason, ok)
		}
	}
	if _, _, ok := d.MatchAnswer("cap de les dues"); ok {
		t.Error("an answer that names no option must not match")
	}
}

func TestWriteAndListADR(t *testing.T) {
	root := t.TempDir()
	d, _ := ParseDecision(decideArgs)
	d.Chosen, d.Reason, d.By = "Sessions a Postgres", "cal poder tancar sessions robades", "Aleix"
	p1, err := WriteADR(root, d)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := WriteADR(root, d)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) != "0001-on-desem-les-sessions.md" || !strings.HasPrefix(filepath.Base(p2), "0002-") {
		t.Fatalf("paths %s %s", p1, p2)
	}
	adrs, err := ListADRs(root)
	if err != nil || len(adrs) != 2 {
		t.Fatalf("list %v %v", adrs, err)
	}
	a := adrs[0]
	if a.Chosen != "Sessions a Postgres" || a.Reason != "cal poder tancar sessions robades" || a.By != "Aleix" || a.Provisional || len(a.Files) != 1 {
		t.Fatalf("adr = %+v", a)
	}
}

func TestProvisionalRaisesCallAndSyncs(t *testing.T) {
	root, data := t.TempDir(), t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", data)
	d, _ := ParseDecision(decideArgs)
	path, id, err := Provisional(root, data, d)
	if err != nil || id == "" {
		t.Fatal(err, id)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), "provisional: pendent de "+id) || !strings.Contains(string(raw), "- Triada: Sessions a Postgres") {
		t.Fatalf("adr:\n%s", raw)
	}
	store := crida.Open(data)
	c, err := store.Get(id)
	if err != nil || c.Kind != crida.KindDecision || len(c.Options) != 2 {
		t.Fatalf("call %+v %v", c, err)
	}
	if n := SyncProvisional(root, data); n != 0 {
		t.Fatalf("an open call must not resolve the ADR (%d)", n)
	}
	if _, err := store.Answer(id, "aleix", "JWT", "no tenim Postgres"); err != nil {
		t.Fatal(err)
	}
	if n := SyncProvisional(root, data); n != 1 {
		t.Fatalf("synced %d", n)
	}
	adrs, _ := ListADRs(root)
	if adrs[0].Provisional || adrs[0].Chosen != "JWT" || adrs[0].Reason != "no tenim Postgres" || adrs[0].By != "aleix" {
		t.Fatalf("after sync %+v", adrs[0])
	}
}

const sampleDiff = `diff --git a/app/queue.go b/app/queue.go
--- a/app/queue.go
+++ b/app/queue.go
@@ -1,3 +1,5 @@
+// cua per absorbir pics
+var q = make(chan Job, 100)
`

func TestExplainDiffParsesAndFilters(t *testing.T) {
	reply := "Aquí les notes:\n```json\n[{\"file\":\"b/app/queue.go\",\"line\":\"1\",\"why\":\"Una cua amb buffer absorbeix pics sense bloquejar.\",\"concept\":\"backpressure\"},{\"file\":\"inventat.go\",\"line\":3,\"why\":\"x\"},{\"file\":\"app/queue.go\",\"why\":\"\"}]\n```"
	var seen string
	notes, err := ExplainDiff(context.Background(), fixedChat(reply, &seen), sampleDiff)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].File != "app/queue.go" || notes[0].Line != 1 || notes[0].Concept != "backpressure" {
		t.Fatalf("notes = %+v", notes)
	}
	if !strings.Contains(seen, "make(chan Job") {
		t.Fatal("the model must see the diff")
	}
	if n, err := ExplainDiff(context.Background(), fixedChat("", nil), ""); err != nil || n != nil {
		t.Fatal("an empty diff needs no model call")
	}
	if _, err := ExplainDiff(context.Background(), fixedChat("no json", nil), sampleDiff); err == nil {
		t.Fatal("unreadable output must fail")
	}
	// Un objecte que embolcalla la llista també val.
	notes, err = ExplainDiff(context.Background(), fixedChat(`{"notes":[{"file":"app/queue.go","line":2,"why":"w"}]}`, nil), sampleDiff)
	if err != nil || len(notes) != 1 {
		t.Fatalf("wrapped: %v %v", notes, err)
	}
}

func TestQuestionsLeitner(t *testing.T) {
	root, qs := generateLeitnerQuestions(t)
	now := time.Now()
	var seen string
	g, err := AnswerQuestion(context.Background(), fixedChat(`{"correct":true,"feedback":"Bé: absorbeix pics."}`, &seen), root, qs[0].ID, "per absorbir pics de feina", now)
	if err != nil || !g.Correct || g.Box != 2 || !g.Due.After(now.Add(48*time.Hour)) {
		t.Fatalf("grade %+v %v", g, err)
	}
	if !strings.Contains(seen, "make(chan Job") {
		t.Fatal("grading must see the cited code")
	}
	g, _ = AnswerQuestion(context.Background(), fixedChat(`{"correct":false,"feedback":"No."}`, nil), root, qs[0].ID, "ni idea", now)
	if g.Correct || g.Box != 1 {
		t.Fatalf("a wrong answer goes back to box 1: %+v", g)
	}
	due, _ := DueQuestions(root, now)
	if len(due) != 2 {
		t.Fatalf("answered question must not be due now: %d", len(due))
	}
	if _, err := AnswerQuestion(context.Background(), fixedChat("{}", nil), root, "q-nope", "x", now); err != ErrNoQuestion {
		t.Fatalf("unknown id: %v", err)
	}
}

// generateLeitnerQuestions prepara un projecte amb tres preguntes noves a
// la capsa 1, i comprova que repetir-les no les duplica.
func generateLeitnerQuestions(t *testing.T) (string, []Question) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "app", "queue.go"), []byte("var q = make(chan Job, 100)\n"), 0o644)
	gen := `[{"text":"Per què una cua aquí?","kind":"why","file":"app/queue.go","expected":"absorbir pics"},{"text":"Què es trenca si la cua és de mida 0?","kind":"break","file":"app/queue.go"},{"text":"Què traurà el test?","kind":"predict"}]`
	qs, err := GenerateQuestions(context.Background(), fixedChat(gen, nil), root, sampleDiff)
	if err != nil || len(qs) != 3 {
		t.Fatalf("generate %v %v", qs, err)
	}
	if qs[0].Module != "app" || qs[0].Box != 1 {
		t.Fatalf("q0 %+v", qs[0])
	}
	// Repetir-les no les duplica.
	again, _ := GenerateQuestions(context.Background(), fixedChat(gen, nil), root, sampleDiff)
	if len(again) != 0 {
		t.Fatalf("duplicates %v", again)
	}
	due, _ := DueQuestions(root, time.Now())
	if len(due) != 3 {
		t.Fatalf("due %d", len(due))
	}
	return root, qs
}

func TestMapWithoutGit(t *testing.T) {
	root := t.TempDir()
	d, _ := ParseDecision(decideArgs)
	d.Chosen, d.Reason = "JWT", "simple"
	if _, err := WriteADR(root, d); err != nil {
		t.Fatal(err)
	}
	tm, err := mapCtx(context.Background(), root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if tm.Git || len(tm.Modules) != 1 || tm.Modules[0].Name != "internal" || len(tm.Modules[0].ADRs) != 1 {
		t.Fatalf("map %+v", tm)
	}
}

func TestMapBlameSplitsUserAndAgent(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+root, "XDG_CONFIG_HOME="+root)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("config", "user.email", "me@example.com")
	git("config", "user.name", "Me")
	git("config", "commit.gpgsign", "false")
	_ = os.MkdirAll(filepath.Join(root, "core"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "core", "a.go"), []byte("a\nb\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "meu")
	_ = os.WriteFile(filepath.Join(root, "core", "b.go"), []byte("c\nd\ne\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "de l'agent\n\nCo-Authored-By: Claude Opus <noreply@anthropic.com>")
	_ = os.WriteFile(filepath.Join(root, "core", "a.go"), []byte("a\nb\nnou\n"), 0o644)

	q := Question{ID: "q-1", Text: "x", Module: "core", Box: 2, Due: time.Now().Add(time.Hour), LastRight: time.Now()}
	if err := saveQuestions(root, []Question{q}); err != nil {
		t.Fatal(err)
	}
	tm, err := mapCtx(context.Background(), root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !tm.Git || len(tm.Modules) != 1 {
		t.Fatalf("map %+v", tm)
	}
	m := tm.Modules[0]
	if m.Lines != 6 || m.User != 2 || m.Agent != 3 || m.Uncommitted != 1 || m.AgentShare != 0.5 || m.LastDefended == nil || m.Questions != 1 {
		t.Fatalf("module %+v", m)
	}
}

func TestSlugAndValidRef(t *testing.T) {
	if s := Slug("Quina cua farem servir? (Redis o NATS)"); s != "quina-cua-farem-servir-redis-o-nats" {
		t.Fatalf("slug %q", s)
	}
	if Slug("Àrea d'informació") != "area-d-informacio" {
		t.Fatalf("slug accents %q", Slug("Àrea d'informació"))
	}
	for _, r := range []string{"main", "HEAD~3", "origin/main", "v1.2.0"} {
		if !ValidRef(r) {
			t.Errorf("%s must be valid", r)
		}
	}
	for _, r := range []string{"--output=/tmp/x", "a b", "main..dev", ""} {
		if ValidRef(r) {
			t.Errorf("%q must be refused", r)
		}
	}
}
