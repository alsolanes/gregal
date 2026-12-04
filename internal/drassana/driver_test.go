package drassana

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/backlog"
)

// --- dobles ---

type fakeGit struct {
	base      map[string]string // branca → sha a origin
	heads     map[string]string // dir → HEAD
	dirty     map[string][]string
	committed map[string][]string
	pushed    []string
	ensured   []string
	removed   []string
	branches  map[string]bool // branques locals: com a git, sobreviuen al worktree
	n         int
}

func newFakeGit() *fakeGit {
	return &fakeGit{base: map[string]string{"main": "m0"}, heads: map[string]string{}, dirty: map[string][]string{}, committed: map[string][]string{}}
}

func (g *fakeGit) EnsureBase(_ context.Context, _, base, from string) error {
	g.ensured = append(g.ensured, from+"->"+base)
	if _, ok := g.base[base]; !ok {
		g.base[base] = g.base[from]
	}
	return nil
}
func (g *fakeGit) Fetch(_ context.Context, _, base string) (string, error) {
	sha, ok := g.base[base]
	if !ok {
		return "", fmt.Errorf("no origin/%s", base)
	}
	return sha, nil
}
func (g *fakeGit) Worktree(_ context.Context, root, name, sha string, detached bool) (string, string, error) {
	dir := filepath.Join(root, "wt", name)
	if _, ok := g.heads[dir]; !ok && !detached {
		if g.branches == nil {
			g.branches = map[string]bool{}
		}
		if g.branches["gregal/"+name] {
			return "", "", fmt.Errorf("la branca gregal/%s ja existeix", name)
		}
		g.branches["gregal/"+name] = true
	}
	if _, ok := g.heads[dir]; !ok || detached {
		g.heads[dir] = sha
	}
	if detached {
		return dir, "", nil
	}
	return dir, "gregal/" + name, nil
}
func (g *fakeGit) RemoveWorktree(_ context.Context, root, name string) error {
	g.removed = append(g.removed, name)
	delete(g.heads, filepath.Join(root, "wt", name))
	return nil
}
func (g *fakeGit) Diff(_ context.Context, dir, _ string) (DiffInfo, error) {
	files := append(append([]string{}, g.committed[dir]...), g.dirty[dir]...)
	return DiffInfo{Files: files, Added: 10 * len(files)}, nil
}
func (g *fakeGit) CommitAll(_ context.Context, dir, _ string) (bool, error) {
	if len(g.dirty[dir]) == 0 {
		return false, nil
	}
	g.committed[dir] = append(g.committed[dir], g.dirty[dir]...)
	g.dirty[dir] = nil
	g.n++
	g.heads[dir] = fmt.Sprintf("c%d", g.n)
	return true, nil
}
func (g *fakeGit) Head(_ context.Context, dir string) (string, error) { return g.heads[dir], nil }
func (g *fakeGit) Push(_ context.Context, _, branch string) error {
	g.pushed = append(g.pushed, branch)
	return nil
}
func (g *fakeGit) MergeBase(_ context.Context, dir, base string) (bool, string, error) {
	g.dirty[dir] = append(g.dirty[dir], "merge")
	return true, g.base[base], nil
}

type fakePR struct {
	PR
	base, branch string
}

type fakeGH struct {
	git      *fakeGit
	issues   map[int]*Issue
	nextNum  int
	prs      map[int]*fakePR
	checks   map[int][][]CICheck // seqüència de respostes per PR
	merged   map[int]string
	comments map[int][]string
	closed   map[int]bool
	headFor  func(pr *fakePR) string
	// checkedHeads és el cap de la PR (el darrer que PR ha vist) a cada
	// lectura de la CI.
	checkedHeads []string
}

func newFakeGH(g *fakeGit) *fakeGH {
	return &fakeGH{git: g, issues: map[int]*Issue{}, nextNum: 1, prs: map[int]*fakePR{}, checks: map[int][][]CICheck{},
		merged: map[int]string{}, comments: map[int][]string{}, closed: map[int]bool{}}
}

func (h *fakeGH) EnsureLabels(context.Context, string) error { return nil }
func (h *fakeGH) Issues(_ context.Context, _, label string) ([]Issue, error) {
	var out []Issue
	for i := 1; i < h.nextNum; i++ {
		is, ok := h.issues[i]
		if !ok || h.closed[i] {
			continue
		}
		for _, l := range is.Labels {
			if l == label {
				out = append(out, *is)
			}
		}
	}
	return out, nil
}
func (h *fakeGH) CreateIssue(_ context.Context, _, title, body string, labels []string) (int, error) {
	n := h.nextNum
	h.nextNum++
	h.issues[n] = &Issue{Number: n, Title: title, Body: body, Labels: append([]string{}, labels...)}
	return n, nil
}
func (h *fakeGH) Label(_ context.Context, _ string, n int, add, remove []string) error {
	is := h.issues[n]
	if is == nil {
		return fmt.Errorf("no issue %d", n)
	}
	var keep []string
	for _, l := range is.Labels {
		drop := false
		for _, r := range remove {
			drop = drop || r == l
		}
		if !drop {
			keep = append(keep, l)
		}
	}
	is.Labels = append(keep, add...)
	return nil
}
func (h *fakeGH) Comment(_ context.Context, _ string, n int, body string) error {
	h.comments[n] = append(h.comments[n], body)
	return nil
}
func (h *fakeGH) CloseIssue(_ context.Context, _ string, n int, c string) error {
	h.closed[n] = true
	return h.Comment(context.Background(), "", n, c)
}
func (h *fakeGH) FindPR(_ context.Context, _, branch string) (PR, bool, error) {
	for _, p := range h.prs {
		if p.branch == branch {
			return p.PR, true, nil
		}
	}
	return PR{}, false, nil
}
func (h *fakeGH) CreatePR(_ context.Context, root, branch, base, title, _ string) (PR, error) {
	n := 100 + len(h.prs)
	p := &fakePR{PR: PR{Number: n, URL: fmt.Sprintf("https://x/pull/%d", n), State: "OPEN", Mergeable: "MERGEABLE"}, base: base, branch: branch}
	h.prs[n] = p
	return p.PR, nil
}
func (h *fakeGH) PR(_ context.Context, _ string, n int) (PR, error) {
	p := h.prs[n]
	// El cap de la PR és el darrer commit empès de la seva branca.
	for dir, sha := range h.git.heads {
		if strings.HasSuffix(filepath.ToSlash(dir), "/"+strings.TrimPrefix(p.branch, "gregal/")) {
			p.HeadSHA = sha
		}
	}
	if h.headFor != nil {
		p.HeadSHA = h.headFor(p)
	}
	return p.PR, nil
}
func (h *fakeGH) Checks(_ context.Context, _ string, n int) ([]CICheck, error) {
	h.checkedHeads = append(h.checkedHeads, h.prs[n].HeadSHA)
	seq := h.checks[n]
	if len(seq) == 0 {
		return []CICheck{{Name: "build", Bucket: "pass"}}, nil
	}
	r := seq[0]
	h.checks[n] = seq[1:]
	return r, nil
}
func (h *fakeGH) FailedLogs(context.Context, string, []CICheck) string { return "FAIL TestX" }
func (h *fakeGH) Merge(_ context.Context, _ string, n int, method string, admin bool, sha string) error {
	p := h.prs[n]
	if p.HeadSHA != sha {
		return fmt.Errorf("head mismatch")
	}
	h.merged[n] = sha
	p.State = "MERGED"
	h.git.base[p.base] = "merged-" + sha
	return nil
}

type fakeWorker struct {
	git   *fakeGit
	calls []string
	reply func(task string) (files []string, answer string)
}

func (w *fakeWorker) Work(_ context.Context, dir, task string) (WorkResult, error) {
	w.calls = append(w.calls, task)
	files, ans := []string{"a.go"}, "done"
	if w.reply != nil {
		files, ans = w.reply(task)
	}
	w.git.dirty[dir] = append(w.git.dirty[dir], files...)
	return WorkResult{Answer: ans, Steps: 3}, nil
}

type fakeReviewer struct {
	verdicts []string // met | not_met
	calls    int
}

func (r *fakeReviewer) Review(_ context.Context, root string, item int, _ []CheckResult) (backlog.Item, error) {
	st, err := backlog.Open(root)
	if err != nil {
		return backlog.Item{}, err
	}
	v := "met"
	if r.calls < len(r.verdicts) {
		v = r.verdicts[r.calls]
	}
	r.calls++
	it, _ := st.Get(item)
	rv := backlog.Review{Status: v, Summary: "falta el test"}
	for _, c := range it.Criteria {
		s := "MET"
		if v != "met" {
			s = "NOT MET"
		}
		rv.Criteria = append(rv.Criteria, backlog.ReviewCriterion{Text: c.Text, Status: s, Evidence: "vist al diff"})
	}
	return st.SetReview(item, rv, "reviewer")
}

type fakeChecker struct {
	git   *fakeGit
	fails map[string]int // comanda → quantes vegades fallarà
	runs  []string
}

func (c *fakeChecker) Run(_ context.Context, dir, cmd string) CheckResult {
	c.runs = append(c.runs, cmd)
	if strings.HasPrefix(cmd, "bump ") {
		c.git.dirty[dir] = append(c.git.dirty[dir], "VERSION")
	}
	if c.fails[cmd] > 0 {
		c.fails[cmd]--
		return CheckResult{Command: cmd, Code: 1, Output: "--- FAIL: TestX"}
	}
	return CheckResult{Command: cmd, Code: 0, Output: "ok"}
}

type fakeScout struct{ out string }

func (s *fakeScout) Propose(context.Context, string, string) (string, error) { return s.out, nil }

type harness struct {
	d   *Driver
	git *fakeGit
	gh  *fakeGH
	w   *fakeWorker
	rv  *fakeReviewer
	ck  *fakeChecker
	clk time.Time
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(backlog.RepoDir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	g := newFakeGit()
	h := &harness{git: g, gh: newFakeGH(g), w: &fakeWorker{git: g}, rv: &fakeReviewer{}, ck: &fakeChecker{git: g, fails: map[string]int{}},
		clk: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)}
	h.d = &Driver{
		Dir: filepath.Join(root, "state"),
		Opts: Options{Checks: []string{"make check"}, Issues: true, ReleaseBump: "bump {version} {title}",
			CINoneGrace: time.Minute}.WithDefaults(),
		Git: g, GH: h.gh, Worker: h.w, Reviewer: h.rv, Checks: h.ck,
		Now: func() time.Time { return h.clk },
	}
	t.Cleanup(func() { backlog.OnInReview = nil })
	return h
}

func (h *harness) start(t *testing.T, plan string) {
	t.Helper()
	p, err := ParsePlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(h.d.Dir)
	if err := h.d.Start(root, p, false); err != nil {
		t.Fatal(err)
	}
}

// steps avança fins que el recorregut deixa de córrer (o max passos).
func (h *harness) steps(t *testing.T, max int) {
	t.Helper()
	for i := 0; i < max; i++ {
		if h.d.st.Status != StatusRunning {
			return
		}
		wait, err := h.d.Step(context.Background())
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		h.clk = h.clk.Add(wait + time.Second)
	}
	t.Fatalf("no s'ha aturat en %d passos (estat %s, peça %+v)", max, h.d.st.Status, h.d.st.Cur())
}

func (h *harness) item(t *testing.T, id int) backlog.Item {
	t.Helper()
	st, err := backlog.Open(h.d.st.Root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := st.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return it
}

// --- proves ---

func TestHappyPathAmbRelease(t *testing.T) {
	h := newHarness(t)
	h.start(t, planBo)
	h.steps(t, 100)

	st := h.d.st
	// Després de P1 ve la release, i després d'una release el recorregut para.
	if st.Status != StatusPaused || !strings.Contains(st.Reason, "release v1.2.3") {
		t.Fatalf("estat %s: %s", st.Status, st.Reason)
	}
	p1, rel, p2 := st.Find("P1"), st.Find("release-1.2.3"), st.Find("P2")
	if p1.Phase != PhaseDone || rel == nil || rel.Phase != PhaseDone || p2.Phase != PhaseQueued {
		t.Fatalf("fases: P1=%s release=%v P2=%s", p1.Phase, rel, p2.Phase)
	}
	if len(h.git.ensured) == 0 || h.git.ensured[0] != "main->drassana" {
		t.Fatalf("la branca d'integració no s'ha assegurat: %v", h.git.ensured)
	}
	comprovaPRsFusionades(t, h)
	if !h.gh.closed[p1.Issue] || !hasLabel(h.gh.issues[p1.Issue], LabelDone) {
		t.Fatalf("la issue de P1 no s'ha tancat com a feta: %+v", h.gh.issues[p1.Issue])
	}
	if it := h.item(t, p1.Item); it.Status != backlog.StatusDone {
		t.Fatalf("backlog de P1: %s", it.Status)
	}
	comprovaPushesPropis(t, h)
	comprovaRepresaP2(t, h, st, p2)
}

// comprovaPRsFusionades mira que totes les PR van a la branca d'integració i s'han fusionat.
func comprovaPRsFusionades(t *testing.T, h *harness) {
	t.Helper()
	for n, pr := range h.gh.prs {
		if pr.base != "drassana" {
			t.Fatalf("PR #%d cap a %s, no a la branca d'integració", n, pr.base)
		}
		if h.gh.merged[n] == "" {
			t.Fatalf("PR #%d no fusionada", n)
		}
	}
}

// comprovaPushesPropis mira que només s'empenyen branques del recorregut.
func comprovaPushesPropis(t *testing.T, h *harness) {
	t.Helper()
	for _, b := range h.git.pushed {
		if !strings.HasPrefix(b, "gregal/drassana-") {
			t.Fatalf("push d'una branca que no és seva: %s", b)
		}
	}
}

// comprovaRepresaP2: en reprendre, fa P2 (que depenia de P1) i queda esperant feina.
func comprovaRepresaP2(t *testing.T, h *harness, st *State, p2 *PieceState) {
	t.Helper()
	if err := h.d.Resume(); err != nil {
		t.Fatal(err)
	}
	h.steps(t, 100)
	if p2.Phase != PhaseDone || st.Status != StatusWaiting {
		t.Fatalf("P2=%s estat=%s %s", p2.Phase, st.Status, st.Reason)
	}
	if log := ReadLog(h.d.Dir, 0); len(log) < 10 {
		t.Fatalf("log massa curt: %d", len(log))
	}
	if raw, err := os.ReadFile(filepath.Join(h.d.Dir, "LOG.md")); err != nil || !strings.Contains(string(raw), "**P2**") {
		t.Fatalf("LOG.md: %v", err)
	}
}

func hasLabel(is *Issue, l string) bool {
	for _, x := range is.Labels {
		if x == l {
			return true
		}
	}
	return false
}

const planSimple = `# Plan: simple
## A — Primera
why: w
check: go test ./a
criteria:
- c1

## B — Segona
why: w
criteria:
- c2
`

func TestArreglaChecksRevisioICI(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.ck.fails["go test ./a"] = 1 // el primer check falla una vegada
	h.rv.verdicts = []string{"not_met", "met"}
	h.gh.checks[100] = [][]CICheck{
		{{Name: "build", Bucket: "pending"}},
		{{Name: "build", Bucket: "fail", Link: "https://github.com/o/r/actions/runs/9/job/1"}},
		{{Name: "build", Bucket: "pass"}},
	}
	h.steps(t, 200)
	a := h.d.st.Find("A")
	if a.Phase != PhaseDone {
		t.Fatalf("A: %s (%s)", a.Phase, a.Blocked)
	}
	var fixes []string
	for _, c := range h.w.calls {
		if strings.Contains(c, "Something fails now") {
			fixes = append(fixes, c)
		}
	}
	if len(fixes) != 3 {
		t.Fatalf("esperava 3 arreglos (check, revisió, CI), n'hi ha %d", len(fixes))
	}
	if !strings.Contains(fixes[0], "go test ./a") || !strings.Contains(fixes[1], "falta el test") || !strings.Contains(fixes[2], "FAIL TestX") {
		t.Fatalf("els arreglos no porten el que falla:\n%s", strings.Join(fixes, "\n----\n"))
	}
	if h.gh.merged[100] != a.CheckedSHA {
		t.Fatalf("fusionat %q però comprovat %q", h.gh.merged[100], a.CheckedSHA)
	}
}

func TestMaiNoFusionaSiAlguHiHaEmpes(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.gh.headFor = func(*fakePR) string { return "algu-altre" }
	h.steps(t, 200)
	a := h.d.st.Find("A")
	if a.Phase != PhaseBlocked || !strings.Contains(a.Blocked, "someone else pushed") {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
	if len(h.gh.merged) != 0 {
		t.Fatalf("ha fusionat: %v", h.gh.merged)
	}
}

func TestBloquejaISegueixAmbLaSeguent(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.w.reply = func(task string) ([]string, string) {
		if strings.Contains(task, "PIECE A") {
			return nil, "I looked around.\nBLOCKED: which of the two formats?"
		}
		return []string{"b.go"}, "done"
	}
	h.steps(t, 200)
	a, b := h.d.st.Find("A"), h.d.st.Find("B")
	if a.Phase != PhaseBlocked || !strings.Contains(a.Blocked, "which of the two formats?") {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
	if b.Phase != PhaseDone {
		t.Fatalf("B: %s %s", b.Phase, b.Blocked)
	}
	if h.d.st.Status != StatusWaiting || !strings.Contains(h.d.st.Reason, "needs you") {
		t.Fatalf("estat: %s %s", h.d.st.Status, h.d.st.Reason)
	}
	if is := h.gh.issues[a.Issue]; !hasLabel(is, LabelBlocked) || len(h.gh.comments[a.Issue]) == 0 {
		t.Fatalf("la issue de A no diu que està bloquejada: %+v", is)
	}
	if it := h.item(t, a.Item); it.Status != backlog.StatusBlocked {
		t.Fatalf("backlog de A: %s", it.Status)
	}

	// La persona respon: torna a la cua amb la nota a l'encàrrec.
	h.w.reply = nil
	if err := h.d.Answer("A", "the JSON one"); err != nil {
		t.Fatal(err)
	}
	h.steps(t, 200)
	if a.Phase != PhaseDone || !strings.Contains(h.w.calls[len(h.w.calls)-1], "the JSON one") {
		t.Fatalf("A després de respondre: %s", a.Phase)
	}
}

func TestTresBloquejosSeguitsParen(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple+"\n## C — Tercera\nwhy: w\ncriteria:\n- c\n")
	h.w.reply = func(string) ([]string, string) { return nil, "nothing" } // mai canvia res
	h.steps(t, 200)
	if h.d.st.Status != StatusPaused || !strings.Contains(h.d.st.Reason, "blocked in a row") {
		t.Fatalf("estat: %s %s", h.d.st.Status, h.d.st.Reason)
	}
	for _, k := range []string{"A", "B", "C"} {
		if p := h.d.st.Find(k); p.Phase != PhaseBlocked || p.Attempts["implement"] != MaxImplement+1 {
			t.Fatalf("%s: %s intents %v", k, p.Phase, p.Attempts)
		}
	}
}

func TestCampsProtegitsIMida(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.w.reply = func(task string) ([]string, string) {
		if strings.Contains(task, "PIECE A") {
			return []string{"config.yaml"}, "done"
		}
		return []string{".github/workflows/ci.yml"}, "done"
	}
	h.steps(t, 200)
	for _, k := range []string{"A", "B"} {
		if p := h.d.st.Find(k); p.Phase != PhaseBlocked || !strings.Contains(p.Blocked, "protected path") {
			t.Fatalf("%s: %s %s", k, p.Phase, p.Blocked)
		}
	}
}

func TestReprenDespresDUnReinici(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	for i := 0; i < 6; i++ { // a mig camí de A
		if _, err := h.d.Step(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	fase := h.d.st.Cur().Phase
	// Un procés nou carrega l'estat del disc i continua.
	d2 := Driver{Dir: h.d.Dir, Opts: h.d.Opts, Git: h.d.Git, GH: h.d.GH, Worker: h.d.Worker,
		Reviewer: h.d.Reviewer, Checks: h.d.Checks, Now: h.d.Now}
	if err := d2.Load(); err != nil {
		t.Fatal(err)
	}
	if d2.st.Cur() == nil || d2.st.Cur().Phase != fase {
		t.Fatalf("no ha reprès a %s", fase)
	}
	h.d = &d2
	h.steps(t, 200)
	if h.d.st.Find("A").Phase != PhaseDone || h.d.st.Find("B").Phase != PhaseDone {
		t.Fatal("no ha acabat després de reprendre")
	}
	if len(h.gh.prs) != 2 {
		t.Fatalf("PRs duplicades en reprendre: %d", len(h.gh.prs))
	}
}

func TestExploradorISincronitzacio(t *testing.T) {
	h := newHarness(t)
	h.d.Scout = &fakeScout{out: "## S1 — Nil a parse\nwhy: crash at x.go:3\ntype: bug\ncriteria:\n- TestNil passes\n\n## S2 — Primera\nwhy: dup\ncriteria:\n- c\n\n## S3 — Sense criteris\nwhy: w\n"}
	h.d.Opts.ScoutEnabled, h.d.Opts.ScoutPerDay = true, 5
	h.start(t, planSimple)
	// Una issue d'una persona amb l'etiqueta ready, i una sense criteris.
	_, _ = h.gh.CreateIssue(context.Background(), "", "Feta per una persona", "Cal fer X.\n- [ ] X fet", []string{LabelReady})
	_, _ = h.gh.CreateIssue(context.Background(), "", "Vaga", "Millora-ho.", []string{LabelReady})
	h.steps(t, 400)

	st := h.d.st
	var scout, humana *PieceState
	for _, p := range st.Pieces {
		switch p.Piece.Title {
		case "Nil a parse":
			scout = p
		case "Feta per una persona":
			humana = p
		}
	}
	if humana == nil || humana.Phase != PhaseDone {
		t.Fatalf("la issue de la persona no s'ha fet: %+v", humana)
	}
	if scout == nil || scout.Phase != PhaseDone || scout.Issue == 0 {
		t.Fatalf("la proposta de l'explorador no s'ha fet: %+v", scout)
	}
	if is := h.gh.issues[scout.Issue]; !strings.Contains(is.Body, "criteria:") {
		t.Fatalf("issue de l'explorador sense format: %q", is.Body)
	}
	if n := len(st.Pieces); n != 4 { // A, B, persona, S1 (S2 duplicada, S3 dolenta, «Vaga» refusada)
		t.Fatalf("peces: %d", n)
	}
	if !hasLabel(h.gh.issues[2], LabelBlocked) || len(h.gh.comments[2]) == 0 {
		t.Fatalf("la issue sense criteris no s'ha refusat: %+v", h.gh.issues[2])
	}
	if st.Scout.Count != 1 {
		t.Fatalf("explorador: %+v", st.Scout)
	}
}

func TestAssaigNoTocaElRemot(t *testing.T) {
	h := newHarness(t)
	p, _ := ParsePlan(planSimple)
	if err := h.d.Start(filepath.Dir(h.d.Dir), p, true); err != nil {
		t.Fatal(err)
	}
	h.steps(t, 200)
	if len(h.git.pushed) != 0 || len(h.gh.prs) != 0 || len(h.gh.issues) != 0 || len(h.git.ensured) != 0 {
		t.Fatalf("un assaig ha tocat el remot: push=%v prs=%d issues=%d", h.git.pushed, len(h.gh.prs), len(h.gh.issues))
	}
	if h.d.st.Find("A").Phase != PhaseDone || h.d.st.Base != "main" {
		t.Fatalf("assaig: %s base %s", h.d.st.Find("A").Phase, h.d.st.Base)
	}
}

func TestToleraElsVermellsConeguts(t *testing.T) {
	h := newHarness(t)
	h.d.Opts.Tolerate = []string{"TestVell"}
	h.ck.fails["make check"] = 100
	h.start(t, planSimple)
	h.d.Checks = checkerFunc(func(cmd string) CheckResult {
		if cmd == "make check" {
			return CheckResult{Command: cmd, Code: 1, Output: "--- FAIL: TestVell (0.1s)\nFAIL"}
		}
		return CheckResult{Command: cmd}
	})
	h.steps(t, 200)
	a := h.d.st.Find("A")
	if a.Phase != PhaseDone || len(a.Tolerated) != 1 {
		t.Fatalf("A: %s tolerats %v %s", a.Phase, a.Tolerated, a.Blocked)
	}
}

type checkerFunc func(string) CheckResult

func (f checkerFunc) Run(_ context.Context, _, cmd string) CheckResult { return f(cmd) }

func TestStartRefusaSiNHiHaUnDeViu(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	p, _ := ParsePlan(planSimple)
	if err := h.d.Start(filepath.Dir(h.d.Dir), p, false); err != ErrBusy {
		t.Fatalf("esperava ErrBusy, %v", err)
	}
}

func TestRunBatecIAturada(t *testing.T) {
	h := newHarness(t)
	h.d.Now = nil
	h.d.Opts.IdleWait = 50 * time.Millisecond
	h.start(t, planSimple)
	done := make(chan error, 1)
	go func() { done <- h.d.Run(context.Background()) }()
	deadline := time.Now().Add(20 * time.Second)
	for {
		st := h.d.Snapshot()
		if st != nil && st.Find("B").Phase == PhaseDone {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("el bucle no ha acabat les peces: %+v", st)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !Alive(h.d.Dir) {
		t.Fatal("sense batec mentre corre")
	}
	altre := &Driver{Dir: h.d.Dir, Git: h.git, GH: h.gh, Worker: h.w, Checks: h.ck}
	if err := altre.Run(context.Background()); err != ErrBusy {
		t.Fatalf("un segon conductor havia de ser refusat: %v", err)
	}
	if err := h.d.Stop("prova"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Stop no ha aturat el bucle")
	}
	if Alive(h.d.Dir) {
		t.Fatal("el batec queda després d'aturar")
	}
	if st, _ := Load(h.d.Dir); st.Status != StatusStopped {
		t.Fatalf("estat a disc: %s", st.Status)
	}
}
