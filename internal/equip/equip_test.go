package equip

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gregal/internal/config"
	"gregal/internal/crida"
	"gregal/internal/despesa"
	"gregal/internal/llm"
)

func tempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@example.invalid"},
		{"config", "core.autocrlf", "false"},
	} {
		if _, err := git(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hola\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := git(dir, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	if _, err := git(dir, "commit", "-q", "-m", "init"); err != nil {
		t.Fatal(err)
	}
	return dir
}

type fakeBrain struct {
	mu       sync.Mutex
	contract string
	judged   int
	reviews  int
}

func (b *fakeBrain) Ask(_ context.Context, system, user string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case strings.Contains(system, "write the contract"):
		return b.contract, nil
	case strings.Contains(system, "reviewing another role"):
		b.reviews++
		return `{"approved": true, "feedback": ""}`, nil
	case strings.Contains(system, "integrator"):
		b.judged++
		return `{"met":[1,2],"open":[]}`, nil
	default:
		return "OK", nil
	}
}

type fakeWorker struct {
	mu    sync.Mutex
	calls map[string]int
	work  func(lot Lot, dir string, n int, prompt string) string
}

func (w *fakeWorker) Work(_ context.Context, lot Lot, dir, prompt string) (WorkResult, error) {
	w.mu.Lock()
	if w.calls == nil {
		w.calls = map[string]int{}
	}
	w.calls[lot.Role]++
	n := w.calls[lot.Role]
	w.mu.Unlock()
	return WorkResult{Summary: w.work(lot, dir, n, prompt), CostUSD: 0.01}, nil
}

func write(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTeamRunsLotsOnBranchesAndIntegrates(t *testing.T) {
	repo := tempRepo(t)
	brain := &fakeBrain{contract: `{"criteria":["the api answers","the api is documented"],"checks":["git --version"],
	  "lots":[{"role":"backend","task":"write the api","zone":["api/"]},
	          {"role":"docs","task":"document the api","zone":["docs/"],"depends_on":["backend"]}]}`}
	var docsSawAPI, docsGotRequest bool
	worker := &fakeWorker{work: func(lot Lot, dir string, n int, prompt string) string {
		switch lot.Role {
		case "backend":
			write(t, dir, "api/api.go", "package api\n")
			if n == 1 {
				write(t, dir, "README.md", "trepitjat\n") // fora de zona: es desfà
				return "Wrote the api.\nREQUEST docs: document GET /hola"
			}
			if !strings.Contains(prompt, "outside your zone") {
				t.Errorf("backend second round must hear about the reverted file:\n%s", prompt)
			}
			return "Nothing else."
		default:
			_, err := os.Stat(filepath.Join(dir, "api", "api.go"))
			docsSawAPI = err == nil
			docsGotRequest = strings.Contains(prompt, "document GET /hola")
			write(t, dir, "docs/api.md", "# API\n")
			return "Documented."
		}
	}}
	ledger := despesa.Open(t.TempDir())
	r := &Runner{Brain: brain, Worker: worker, Opts: Options{Ledger: ledger, Budget: config.TeamBudget{DailyUSD: 5}}}
	st, err := r.Start(context.Background(), repo, "Una API documentada")
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Lots) != 2 || st.Lots[0].Branch != "gregal/eq-"+st.ID+"-backend" {
		t.Fatalf("lots = %+v", st.Lots)
	}
	if err := r.Run(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	if st.Status != StatusDone {
		t.Fatalf("status %s (%s); log %+v", st.Status, st.Why, st.Log)
	}
	if !docsSawAPI || !docsGotRequest {
		t.Fatalf("docs saw api=%v, got request=%v", docsSawAPI, docsGotRequest)
	}
	if worker.calls["backend"] != 2 || worker.calls["docs"] != 1 {
		t.Fatalf("calls = %v (a ready lot with nothing open must not work again)", worker.calls)
	}
	assertTeamBranches(t, repo, st)
	if _, _, spent, _ := ledger.Spent(st.ID, ""); spent < 0.029 {
		t.Fatalf("spent = %v", spent)
	}
	if brain.reviews == 0 {
		t.Fatal("cross review did not run")
	}
	assertTeamPersisted(t, repo, st)
}

// assertTeamBranches comprova que la branca de l'objectiu té les dues parts,
// el README intacte i commits amb tràiler, i que ni el checkout ni main
// s'han tocat.
func assertTeamBranches(t *testing.T, repo string, st *State) {
	t.Helper()
	// La branca de l'objectiu té les dues parts i el README intacte.
	for _, f := range []string{"api/api.go", "docs/api.md"} {
		if _, err := git(repo, "cat-file", "-e", st.Branch+":"+f); err != nil {
			t.Fatalf("%s missing from %s", f, st.Branch)
		}
	}
	if out, _ := git(repo, "show", st.Branch+":README.md"); strings.TrimSpace(out) != "hola" {
		t.Fatalf("README = %q: the out-of-zone edit must be reverted", out)
	}
	if out, _ := git(repo, "status", "--porcelain"); out != "" {
		t.Fatalf("the person's checkout must stay clean:\n%s", out)
	}
	// La branca principal no s'ha tocat.
	if _, err := git(repo, "cat-file", "-e", "main:api/api.go"); err == nil {
		t.Fatal("main must not change")
	}
	if log, _ := git(repo, "log", "-1", "--format=%B", st.Lots[0].Branch); !strings.Contains(log, AgentTrailer) {
		t.Fatalf("commit without trailer: %q", log)
	}
}

// assertTeamPersisted comprova que l'objectiu acabat es pot tornar a llegir.
func assertTeamPersisted(t *testing.T, repo string, st *State) {
	t.Helper()
	// Persistència.
	got, err := Load(repo, st.ID)
	if err != nil || got.Status != StatusDone || len(got.Lots) != 2 {
		t.Fatalf("load: %v %+v", err, got)
	}
	// The weekly upkeep keeps its own file in the same folder: it is not a goal.
	write(t, repo, ".gregal/equip/manteniment.json", `{"last":1}`)
	if list, _ := List(repo); len(list) != 1 {
		t.Fatalf("list = %d", len(list))
	}
}

func TestTeamWaitsForPersonAndResumes(t *testing.T) {
	repo := tempRepo(t)
	brain := &fakeBrain{contract: `{"criteria":["auth works","auth is documented"],"lots":[{"role":"seguretat","task":"auth","zone":["auth/"]}]}`}
	worker := &fakeWorker{work: func(lot Lot, dir string, n int, prompt string) string {
		write(t, dir, "auth/auth.go", "package auth\n")
		if n == 1 {
			return "Half done.\nASK: JWT o sessions? | JWT | Sessions"
		}
		if !strings.Contains(prompt, "Sessions") {
			t.Errorf("the decision must reach the lot:\n%s", prompt)
		}
		return "Done with sessions."
	}}
	calls := crida.Open(t.TempDir())
	r := &Runner{Brain: brain, Worker: worker, Opts: Options{Calls: calls, To: "anna"}}
	st, err := r.Start(context.Background(), repo, "auth")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	if st.Status != StatusWaiting || st.Lots[0].CallID == "" {
		t.Fatalf("status %s lot %+v", st.Status, st.Lots[0])
	}
	c, _ := calls.Get(st.Lots[0].CallID)
	if c.Kind != crida.KindDecision || len(c.Options) != 2 || c.To != "anna" {
		t.Fatalf("call = %+v", c)
	}
	if _, err := calls.Answer(c.ID, "anna", "Sessions", "revocables"); err != nil {
		t.Fatal(err)
	}
	st, _ = Load(repo, st.ID)
	if err := r.Run(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	if st.Status != StatusDone {
		t.Fatalf("status %s (%s)", st.Status, st.Why)
	}
}

func TestTeamStopsOnBudget(t *testing.T) {
	repo := tempRepo(t)
	brain := &fakeBrain{contract: `{"criteria":["x"],"lots":[{"role":"a","task":"x","zone":["a/"]}]}`}
	brain2 := &judgeNever{fakeBrain: brain}
	worker := &fakeWorker{work: func(lot Lot, dir string, n int, _ string) string {
		write(t, dir, "a/x.txt", strings.Repeat("x", n))
		return "did x"
	}}
	ledger := despesa.Open(t.TempDir())
	r := &Runner{Brain: brain2, Worker: worker, Opts: Options{Ledger: ledger, Budget: config.TeamBudget{PerGoalUSD: 0.015}}}
	st, err := r.Start(context.Background(), repo, "x")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(context.Background(), st); err != nil {
		t.Fatal(err)
	}
	if st.Status != StatusStopped || worker.calls["a"] != 2 {
		t.Fatalf("status %s (%s) calls %v", st.Status, st.Why, worker.calls)
	}
}

// judgeNever no dona mai l'objectiu per complert.
type judgeNever struct{ *fakeBrain }

func (b *judgeNever) Ask(ctx context.Context, system, user string) (string, error) {
	if strings.Contains(system, "integrator") {
		return `{"met":[],"open":[{"criterion":1,"role":"a","what":"more"}]}`, nil
	}
	return b.fakeBrain.Ask(ctx, system, user)
}

func TestContractNormalize(t *testing.T) {
	c, err := ParseContract("```json\n" + `{"criteria":["a"],"lots":[{"role":"Front End","task":"ui","zone":["web/"]},{"role":"api","task":"x","zone":["web/api/"]}]}` + "\n```")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Normalize(nil); err == nil || !strings.Contains(err.Error(), "trepitgen") {
		t.Fatalf("overlap must be refused: %v", err)
	}
	c, _ = ParseContract(`{"criteria":["a"],"lots":[{"role":"a","task":"x","zone":["a/"],"depends_on":["b"]},{"role":"b","task":"y","zone":["b/"],"depends_on":["a"]}]}`)
	if err := c.Normalize(nil); err == nil {
		t.Fatal("cycle must be refused")
	}
	c, _ = ParseContract(`{"criteria":["a"],"lots":[{"role":"seguretat","task":"x"}]}`)
	if err := c.Normalize([]RoleSpec{{Name: "seguretat", Zone: []string{"auth/"}, Prompt: "Be paranoid."}}); err != nil {
		t.Fatal(err)
	}
	if c.Lots[0].Zone[0] != "auth/" || c.Lots[0].Prompt != "Be paranoid." {
		t.Fatalf("lot = %+v", c.Lots[0])
	}
	if !InZone("docs/a.md", []string{"docs/*.md"}) || InZone("docs/x/a.md", []string{"docs/*.md"}) || !InZone("web/a/b.go", []string{"web/**"}) {
		t.Fatal("InZone")
	}
	if _, _, ok := zonesOverlap([]string{"docs/*.md"}, []string{"docs/*.txt"}); ok {
		t.Fatal("docs/*.md and docs/*.txt do not overlap")
	}
}

func TestLeadConversationSurvivesRounds(t *testing.T) {
	repo := tempRepo(t)
	dir := worktreePath(repo, "eq-x-docs")
	if err := ensureWorktree(repo, dir, "gregal/eq-x-docs", "HEAD"); err != nil {
		t.Fatal(err)
	}
	var msgs []llm.Message
	for i := 0; i < 80; i++ {
		msgs = append(msgs, llm.Message{Role: "user", Content: "q"}, llm.Message{Role: "assistant", Content: "a"})
	}
	msgs = append(msgs, llm.Message{Role: "tool", ToolCallID: "t1", Content: "r"})
	saveConvo(dir, msgs)
	got := loadConvo(dir)
	if len(got) == 0 || len(got) > maxPriorMsgs || got[0].Role != "user" {
		t.Fatalf("got %d messages, first %+v", len(got), got[0])
	}
	if out, _ := git(dir, "status", "--porcelain"); out != "" {
		t.Fatalf("the conversation must live outside the worktree:\n%s", out)
	}
}
