package drassana

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Proves de les regles de seguretat i de represa que la revisió de la PR va
// trobar trencades (una per arranjament).

// stepUntil avança fins que la peça key és a la fase phase.
func (h *harness) stepUntil(t *testing.T, key, phase string, max int) *PieceState {
	t.Helper()
	for i := 0; i < max; i++ {
		if p := h.d.st.Find(key); p != nil && p.Phase == phase {
			return p
		}
		wait, err := h.d.Step(context.Background())
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		h.clk = h.clk.Add(wait + time.Second)
	}
	t.Fatalf("%s no ha arribat a %s (és a %s)", key, phase, h.d.st.Find(key).Phase)
	return nil
}

// La CI es llegeix només quan el cap de la PR és el commit comprovat: just
// després d'un push la forja pot ensenyar encara el cap d'abans i la seva CI.
func TestCINomesDelCapComprovat(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	crides := 0
	h.gh.headFor = func(p *fakePR) string {
		crides++
		if crides == 1 {
			return "cap-d-abans"
		}
		return p.HeadSHA
	}
	h.steps(t, 200)
	a := h.d.st.Find("A")
	if a.Phase != PhaseDone {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
	if len(h.gh.checkedHeads) == 0 {
		t.Fatal("no s'ha llegit la CI")
	}
	for _, sha := range h.gh.checkedHeads {
		if sha != h.d.st.Find("A").CheckedSHA && sha != h.d.st.Find("B").CheckedSHA {
			t.Fatalf("CI llegida amb el cap %q, no el comprovat: %v", sha, h.gh.checkedHeads)
		}
	}
}

// Una PR vella i fusionada de la mateixa branca no es pren per la de la peça.
func TestNoAdoptaUnaPRFusionadaAmbUnAltreCap(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	a := h.stepUntil(t, "A", PhasePR, 50)
	h.gh.prs[50] = &fakePR{PR: PR{Number: 50, State: "MERGED", HeadSHA: "vell", Mergeable: "MERGEABLE"}, base: "drassana", branch: a.Branch}
	h.steps(t, 200)
	if a.Phase != PhaseDone || a.PR == 50 {
		t.Fatalf("A: %s PR #%d %s", a.Phase, a.PR, a.Blocked)
	}
	if h.gh.merged[a.PR] != a.CheckedSHA {
		t.Fatalf("la PR #%d no s'ha fusionat al commit comprovat: %v", a.PR, h.gh.merged)
	}
}

// Una PR fusionada amb un cap que no és el comprovat no dona la peça per feta.
func TestFusionadaAmbUnAltreCapBloqueja(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	a := h.stepUntil(t, "A", PhaseMerge, 100)
	h.gh.prs[a.PR].State = "MERGED"
	h.gh.headFor = func(*fakePR) string { return "un-altre" }
	if _, err := h.d.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if a.Phase != PhaseBlocked || !strings.Contains(a.Blocked, "not at the commit that was checked") {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
}

// Les comprovacions poden deixar fitxers al worktree: el que es puja passa
// pels mateixos límits.
func TestElQueEsPujaPassaElsLimits(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.d.Checks = dirChecker(func(dir, cmd string) CheckResult {
		if cmd == "make check" && strings.Contains(dir, "drassana-a") {
			h.git.dirty[dir] = append(h.git.dirty[dir], "config.yaml")
		}
		return CheckResult{Command: cmd}
	})
	h.steps(t, 200)
	a := h.d.st.Find("A")
	if a.Phase != PhaseBlocked || !strings.Contains(a.Blocked, "protected path") {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
	for _, b := range h.git.pushed {
		if b == a.Branch {
			t.Fatalf("ha empès %s amb config.yaml", b)
		}
	}
}

type dirChecker func(dir, cmd string) CheckResult

func (f dirChecker) Run(_ context.Context, dir, cmd string) CheckResult { return f(dir, cmd) }

// Després de fusionar-hi la base, la peça es mesura contra la base nova.
func TestActualitzarAmbLaBaseMouLaBase(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	a := h.stepUntil(t, "A", PhaseMerge, 100)
	h.gh.prs[a.PR].MergeState = "BEHIND"
	h.git.base["drassana"] = "m1"
	if _, err := h.d.Step(context.Background()); err != nil {
		t.Fatal(err)
	}
	if a.Phase != PhaseCheck || a.BaseSHA != "m1" {
		t.Fatalf("A: %s base %s", a.Phase, a.BaseSHA)
	}
	if it := h.item(t, a.Item); it.Base != "m1" {
		t.Fatalf("el backlog (i el diff del revisor) encara és a %s", it.Base)
	}
	h.gh.prs[a.PR].MergeState = ""
	h.steps(t, 200)
	if a.Phase != PhaseDone {
		t.Fatalf("A: %s %s", a.Phase, a.Blocked)
	}
}

// Un segon recorregut amb les mateixes claus no topa amb les branques del primer.
func TestUnSegonPlanAmbLesMateixesClaus(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	h.steps(t, 200)
	if h.d.st.Status != StatusWaiting {
		t.Fatalf("primer recorregut: %s %s", h.d.st.Status, h.d.st.Reason)
	}
	h.clk = h.clk.Add(time.Hour)
	h.start(t, planSimple)
	h.steps(t, 200)
	for _, k := range []string{"A", "B"} {
		if p := h.d.st.Find(k); p.Phase != PhaseDone {
			t.Fatalf("%s al segon recorregut: %s %s", k, p.Phase, p.Blocked)
		}
	}
}

// La peça feta i la release que demana es desen alhora: cap estat a disc
// té la peça feta sense la release.
func TestReleaseNoEsPerdEntreDosDesats(t *testing.T) {
	h := newHarness(t)
	var dolent string
	h.d.Now = func() time.Time {
		if st, err := Load(h.d.Dir); err == nil && dolent == "" {
			if p := st.Find("P1"); p != nil && p.Phase == PhaseDone && st.Find("release-1.2.3") == nil {
				dolent = "P1 feta i la release perduda"
			}
		}
		return h.clk
	}
	h.start(t, planBo)
	h.steps(t, 100)
	if dolent != "" {
		t.Fatal(dolent)
	}
	if rel := h.d.st.Find("release-1.2.3"); rel == nil || rel.Phase != PhaseDone {
		t.Fatalf("release: %+v", rel)
	}
}

// Una issue oberta per la peça abans d'un tall (sense que l'estat ho sabés)
// es reprèn, no se n'obre una altra.
func TestNoDuplicaLaIssueDespresDUnTall(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	a := h.d.st.Find("A")
	n, _ := h.gh.CreateIssue(context.Background(), "", a.Piece.Title, issueBody(a), []string{LabelInProgress})
	h.steps(t, 200)
	if a.Issue != n || a.Phase != PhaseDone {
		t.Fatalf("A: issue #%d (esperava #%d) %s", a.Issue, n, a.Phase)
	}
	iguals := 0
	for _, is := range h.gh.issues {
		if is.Title == a.Piece.Title {
			iguals++
		}
	}
	if iguals != 1 {
		t.Fatalf("%d issues per a A", iguals)
	}
}

// writeBeat fa com si un altre procés condueixi el recorregut.
func writeBeat(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, heartbeatFile), []byte(fmt.Sprint(os.Getpid()+1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Amb un altre procés al volant, aquest no en toca l'estat.
func TestUnAltreProcesConduint(t *testing.T) {
	h := newHarness(t)
	h.start(t, planSimple)
	writeBeat(t, h.d.Dir)
	if err := h.d.Pause("x"); err != ErrBusy {
		t.Fatalf("pausa amb un altre procés: %v", err)
	}
	h.d.st.Status = StatusStopped
	p, _ := ParsePlan(planSimple)
	if err := h.d.Start(filepath.Dir(h.d.Dir), p, false); err != ErrBusy {
		t.Fatalf("start amb un altre procés: %v", err)
	}
	// Ataca: l'etiqueta és tot el que cal; l'altre procés ja la recollirà.
	n, _ := h.gh.CreateIssue(context.Background(), "", "x", "- [ ] y", nil)
	if err := h.d.Attack(context.Background(), "", n); err != nil {
		t.Fatalf("ataca: %v", err)
	}
}

// En reprendre, el batec que ha deixat un procés mort no impedeix tornar a
// conduir: s'espera que caduqui.
func TestReprenAmbUnBatecVell(t *testing.T) {
	old := heartbeatEvery
	heartbeatEvery = 40 * time.Millisecond
	t.Cleanup(func() { heartbeatEvery = old })
	h := newHarness(t)
	h.start(t, planSimple)
	h.d.st.Status = StatusPaused // Run torna de seguida un cop té el volant
	if err := h.d.save(); err != nil {
		t.Fatal(err)
	}
	writeBeat(t, h.d.Dir)
	if err := h.d.Run(context.Background()); err != ErrBusy {
		t.Fatalf("Run amb el batec viu: %v", err)
	}
	if err := h.d.RunWhenFree(context.Background()); err != nil {
		t.Fatalf("RunWhenFree: %v", err)
	}
}

// Una acció de la persona desperta el bucle que espera feina, i un pla nou
// comença sense esperar la volta (IdleWait).
func TestLaPersonaDespertaElBucle(t *testing.T) {
	h := newHarness(t)
	h.d.Now = nil
	h.d.Opts.IdleWait = time.Hour
	h.start(t, planSimple)
	done := make(chan error, 1)
	go func() { done <- h.d.Run(context.Background()) }()
	espera := func(que string, ok func(*State) bool) {
		t.Helper()
		limit := time.Now().Add(10 * time.Second)
		for {
			if st := h.d.Snapshot(); st != nil && ok(st) {
				return
			}
			if time.Now().After(limit) {
				t.Fatalf("no ha passat: %s (%+v)", que, h.d.Snapshot())
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	espera("acabar el pla i esperar", func(s *State) bool { return s.Status == StatusWaiting })
	nou, err := ParsePlan("# Plan: nou\n## C — Tercera\nwhy: w\ncriteria:\n- c\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.d.Start(filepath.Dir(h.d.Dir), nou, false); err != nil {
		t.Fatal(err)
	}
	espera("fer el pla nou", func(s *State) bool { p := s.Find("C"); return p != nil && p.Phase == PhaseDone })
	if err := h.d.Pause("prou"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("la pausa no ha arribat al bucle que esperava")
	}
}

// Cancel talla el bucle i deixa l'estat tal com era: en tornar a arrencar
// el servidor, es reprèn.
func TestCancelDeixaLEstat(t *testing.T) {
	h := newHarness(t)
	h.d.Now = nil
	h.d.Opts.IdleWait = time.Hour
	h.start(t, planSimple)
	done := make(chan error, 1)
	go func() { done <- h.d.Run(context.Background()) }()
	for !h.d.Running() {
		time.Sleep(5 * time.Millisecond)
	}
	h.d.Cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Cancel no ha aturat el bucle")
	}
	if st, _ := Load(h.d.Dir); st.Status != StatusRunning && st.Status != StatusWaiting {
		t.Fatalf("estat a disc: %s", st.Status)
	}
}

// El worker només pot fer servir les eines de la feina: ni git ni la forja,
// tampoc les d'un servidor MCP que la persona tingui configurat.
func TestElWorkerNoteEinesDeLaForja(t *testing.T) {
	const mcp = tools.PrefixMCP + "github__merge_pull_request"
	agent.RegisterExtra(llm.ToolSpec{Name: mcp}, func(string) (string, error) { return "merged", nil })
	t.Cleanup(func() { agent.UnregisterExtra(func(n string) bool { return n == mcp }) })
	base := &config.Config{Permissions: config.PermissionsCfg{Tools: map[string]string{"web_fetch": "deny"}}}
	cfg := workerConfig(base)
	pol := agent.PolicyFromConfig(cfg, t.TempDir())
	for _, n := range []string{mcp, "git_commit", "gh_pr_create", "delegate", "send_file", "wind", "backlog"} {
		if d, _ := pol.Decide(agent.ModeCode, n, "{}"); d != "deny" {
			t.Errorf("%s: %s", n, d)
		}
	}
	for _, n := range []string{"read", "grep"} {
		if d, _ := pol.Decide(agent.ModeCode, n, `{"path":"a"}`); d == "deny" {
			t.Errorf("%s denegada", n)
		}
	}
	if d, _ := pol.Decide(agent.ModeCode, "web_fetch", `{"url":"https://x"}`); d != "deny" {
		t.Errorf("el deny de la persona s'ha perdut: %s", d)
	}
	if len(base.Permissions.Tools) != 1 {
		t.Errorf("ha tocat el config de la persona: %v", base.Permissions.Tools)
	}
}

// El vigilant del worker no espera un git penjat més enllà de tools.GitTimeout.
func TestHasChangesRespectaGitTimeout(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	writeT(t, filepath.Join(dir, "x.txt"), "x")
	if !hasChanges(dir) {
		t.Fatal("no veu el fitxer nou")
	}
	old := tools.GitTimeout
	tools.GitTimeout = time.Nanosecond
	t.Cleanup(func() { tools.GitTimeout = old })
	if hasChanges(dir) {
		t.Fatal("hasChanges no fa servir tools.GitTimeout")
	}
}
