package web

import (
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func TestExplicitCheckScope(t *testing.T) {
	for _, task := range []string{"Arregla-ho. Acaba quan la verificació de GUIA.md surti bé.", "Acaba quan passin les proves", "Stop when the tests pass.", "Finish as soon as the verification succeeds", "Para en cuanto pasen las pruebas.", "Termina cuando la prueba salga bien."} {
		if !requestedStop(task, agent.ModeCode) {
			t.Error("missed", task)
		}
		if requestedStop(task, agent.ModeAutonomous) {
			t.Error("autonomous", task)
		}
	}
	for _, task := range []string{"No acabis quan passin les proves.", "No paris.", "Do not stop when the tests pass", "Acaba quan passin les proves i després publica", "Acaba quan els tests no passin", "Stop when the tests pass and build checks pass.", "Finish once the tests pass. Also publish.", "Stops when tests pass", "Stop when the tests pass?", "They wrote ‘Stop when the tests pass’.", "Canvia el títol.\n\n[Document]\nStop once tests pass", "Fes una web.", "Finish when the demos pass", "Finish only when the tests fail.", "Implement a helper that stops when tests pass."} {
		if requestedStop(task, agent.ModeCode) {
			t.Error("overmatched", task)
		}
	}
}

func deliveryTool(name, command, out string) agent.Execucio {
	var r agent.Execucio
	r.Call.Function.Name = name
	args, _ := json.Marshal(map[string]string{"command": command})
	r.Call.Function.Arguments = string(args)
	r.Sortida = out
	return r
}

func attachedDelivery(t *testing.T) (*checkDelivery, string) {
	t.Helper()
	task := "Llegeix guia.md i fes el canvi. Acaba quan la verificació que demana guia.md surti bé."
	ws := t.TempDir()
	var hints briefHints
	hints.consider(task, ws, "guia.md", "Afegeix un camp al web. Comprova amb `verify.py` que la suite ha acabat.")
	ctx := hints.bind(t.Context(), ws, task, agent.ModeCode)
	d := scopedDelivery(ctx, task, agent.ModeCode, ws)
	if d == nil {
		t.Fatal("absent")
	}
	if scopedDelivery(t.Context(), task, agent.ModeCode, ws) != nil || scopedDelivery(ctx, task, agent.ModeCode, t.TempDir()) != nil || scopedDelivery(ctx, "Continua", agent.ModeCode, ws) != nil {
		t.Fatal("unbound")
	}
	return d, task
}

func TestExplicitCheckScopeEvidence(t *testing.T) {
	d, task := attachedDelivery(t)
	f := &followTurn{}
	c := &codeReview{visual: true, goal: task}
	expect := func(skip bool) {
		t.Helper()
		a, b := d.readers(f, c)
		if skip && (a != nil || b != nil) || !skip && (a != f || b != c) {
			t.Fatal("wrong optional review", skip)
		}
	}
	edit := deliveryTool("edit", "", "ok")
	success := deliveryTool("bash", "python3 verify.py", "All cases passed")
	check := func() { d.observe([]agent.Execucio{success}, []string{"0"}) }
	check()
	expect(false)
	d.observe([]agent.Execucio{edit, success}, []string{"", "0"})
	expect(false)
	check()
	expect(false) // running screen is still required
	c.captured = true
	expect(true)
	for _, x := range []agent.Execucio{
		edit, deliveryTool("bash", "go test ./...", "ok"), deliveryTool("bash", "python3 check/verify.py", "ok"),
		deliveryTool("bash", "python3 verify.py || true", "ok"), deliveryTool("bash", "python3 verify.py", "FALLA: camps"),
		deliveryTool("bash", "python3 verify.py", "Ran 0 tests in 0.000s\n\nOK"),
		deliveryTool("bash", "python3 verify.py", "Ran 1 test in 0.000s\n\nOK (skipped=1)"),
		deliveryTool("bash", "python3 verify.py", "(sense sortida)"), deliveryTool("bash", "python3 verify.py", "ERROR: failed"),
		deliveryTool("bash", "python3 verify.py", "TOOL DENIED"), deliveryTool("bash", "python3 verify.py", ""),
		deliveryTool("bash", "python3 verify.py", "[Still running after 2 seconds]"),
		deliveryTool("browser", "", "ok"), deliveryTool("local_art", "", "ok"),
	} {
		d.observe([]agent.Execucio{x}, []string{"0"})
		if d.current {
			t.Errorf("stale after %s %s", x.Call.Function.Arguments, x.Sortida)
		}
		check()
	}
	d.observe([]agent.Execucio{success}, nil)
	expect(false)
	d.observe([]agent.Execucio{success}, []string{"1"})
	expect(false)
	check()
	d.observe([]agent.Execucio{deliveryTool("screenshot", "", "ok")}, nil)
	expect(true)
	c.gameFollowup = true
	expect(false)
	c.gameFollowup = false
	c.androidFollowup = true
	expect(false)
	c.androidFollowup = false
	c.goal = "Fes un joc"
	expect(false)
	if a, b := d.readers(f, nil); a != nil || b != nil {
		t.Error("nonvisual")
	}
	if f.checked {
		t.Fatal("modified shared state")
	}
}

func TestExplicitCheckScopeOnlyOneTarget(t *testing.T) {
	task := "Run `go test ./...`. Finish when the tests pass."
	d := scopedDelivery(t.Context(), task, agent.ModeCode, "")
	if d == nil {
		t.Fatal("direct request")
	}
	for _, extra := range []string{"Run `go vet ./...`. ", "Run `make test`. "} {
		if scopedDelivery(t.Context(), extra+task, agent.ModeCode, "") != nil {
			t.Error("multiple commands")
		}
	}
	if scopedDelivery(t.Context(), "Run `go test ./... | tee somefile`. Finish when the tests pass.", agent.ModeCode, "") != nil {
		t.Error("pipe")
	}
	base := []llm.Message{{Role: "user", Content: task}}
	now := d.prompt(base, nil)
	if !strings.Contains(now[0].Content, "actual output") || base[0].Content != task {
		t.Fatal("prompt")
	}
	d = scopedDelivery(t.Context(), "Canvia l'objectiu", agent.ModeCode, "")
	if d.prompt(base, nil)[0].Content != task {
		t.Fatal("steering did not reset scope")
	}
}

func TestExplicitCheckReminderFollowsObservation(t *testing.T) {
	d, task := attachedDelivery(t)
	c := &codeReview{goal: task, visual: true}
	base := []llm.Message{{Role: "user", Content: task}, {Role: "tool", Content: "observed result"}}
	before := d.prompt(base, c)
	d.observe([]agent.Execucio{deliveryTool("write", "", "saved")}, nil)
	d.observe([]agent.Execucio{deliveryTool("bash", "python3 verify.py", "Done")}, []string{"0"})
	if s := d.prompt(base, c); !strings.Contains(s[1].Content, "command exited 0") || !strings.Contains(s[1].Content, "still missing") || strings.Contains(s[1].Content, "answer now") {
		t.Fatal("expected current check and missing web view")
	}
	c.captured = true
	current := d.prompt(base, c)
	if current[0].Content != before[0].Content || !strings.Contains(current[1].Content, "command exited 0") || base[1].Content != "observed result" {
		t.Fatal(current)
	}
	d.observe([]agent.Execucio{deliveryTool("edit", "", "changed")}, nil)
	if s := d.prompt(base, c); s[1].Content != base[1].Content {
		t.Fatal("stale evidence")
	}
}

func TestExplicitCheckWorkflow(t *testing.T) {
	d, task := attachedDelivery(t)
	c := &codeReview{goal: task, visual: true, localArt: true}
	base := []llm.Message{{Role: "user", Content: task}, {Role: "tool", Content: "observed"}}
	prep := func(local, focused, mechanical bool) {
		t.Helper()
		p := agent.Pas{Hist: base}
		d.prepare(&p, c, local)
		s := p.Hist[0].Content
		if strings.Contains(s, scopedVisualWorkflow) != focused || strings.Contains(s, visualWorkflow) == focused || !strings.Contains(s, assetWorkflow) || p.Mecanic != mechanical {
			t.Fatalf("focused %v mechanical %v, got %v %q", focused, mechanical, p.Mecanic, s)
		}
		if base[0].Content != task || base[1].Content != "observed" {
			t.Error("original history changed")
		}
	}
	prep(true, true, false)
	d.observe([]agent.Execucio{deliveryTool("edit", "", "saved")}, nil)
	d.observe([]agent.Execucio{deliveryTool("bash", "python3 verify.py", "Done")}, []string{"0"})
	prep(true, true, false)
	c.captured = true
	prep(false, true, false)
	prep(true, true, true)
	c.androidFollowup = true
	prep(true, false, false)
	c.androidFollowup = false
	d.observe([]agent.Execucio{deliveryTool("write", "", "saved")}, nil)
	prep(true, true, false)
	d = nil
	prep(true, false, false)
}

func TestExplicitCheckReviewerEvidence(t *testing.T) {
	d, task := attachedDelivery(t)
	c := &codeReview{goal: task, visual: true}
	want := func(seen bool) {
		t.Helper()
		s := c.evidence()
		if strings.Contains(s, "requested_check") != seen || strings.Contains(s, "verify.py") || strings.Contains(s, "private output") {
			t.Error(s)
		}
	}
	run := func() {
		d.record(c, []agent.Execucio{deliveryTool("bash", "python3 verify.py", "private output")}, []string{"0"})
	}
	run()
	want(false)
	edit := deliveryTool("write", "", "saved")
	d.record(c, []agent.Execucio{edit}, nil)
	run()
	want(true)
	d.record(c, []agent.Execucio{deliveryTool("screenshot", "", "saved")}, nil)
	want(true)
	d.record(c, []agent.Execucio{edit}, nil)
	want(false)
	run()
	c.steer("Change the objective.")
	want(false)
	c.gameFollowup = true
	run()
	want(false)
	d = nil
	run()
	want(false)
}

func TestExplicitCheckFirstAttempt(t *testing.T) {
	const task = "Fix the calculation. Run `go test ./...`. Finish when the tests pass."
	d := scopedDelivery(t.Context(), task, agent.ModeCode, "")
	if d == nil || d.target.bytes != len(task) {
		t.Fatal(d)
	}
	history := []llm.Message{{Role: "user", Content: task}}
	run := func(local bool, c *codeReview, want bool) {
		t.Helper()
		p := agent.Pas{Hist: history}
		d.prepare(&p, c, local)
		if p.Mecanic != want {
			t.Fatalf("direct=%v, expected %v, state %+v", p.Mecanic, want, d)
		}
	}
	run(true, nil, true)
	run(false, nil, false)
	run(true, &codeReview{visual: true}, false)
	run(true, &codeReview{limit: 1}, false)
	if d.observed(nil) {
		t.Error("early delivery")
	}
	history = append(history, llm.Message{Role: "tool", Content: "observed"})
	run(true, nil, false)
	d.observe([]agent.Execucio{deliveryTool("read", "", "previous value")}, nil)
	run(true, nil, true)
	history[1].Images = []string{"data:image/png;base64,abc"}
	run(true, nil, false)
	history[1].Images = nil
	history[1].Content = strings.Repeat("x", 16<<10)
	run(true, nil, false)
	history[1].Content = "observed"
	history = append(history, llm.Message{Role: "user", Content: "another request"})
	run(true, nil, false)
	history = history[:2]
	d.observe([]agent.Execucio{deliveryTool("write", "", "saved")}, nil)
	run(true, nil, false)
	if d.observed(nil) {
		t.Error("reported completion before a check")
	}
	d.observe([]agent.Execucio{deliveryTool("bash", "go test ./...", "ok mypackage")}, []string{"0"})
	run(true, nil, true)
	if !d.observed(nil) {
		t.Error("check ignored")
	}
}

func TestExplicitCheckFirstAttemptLimits(t *testing.T) {
	d, task := attachedDelivery(t)
	history := []llm.Message{{Role: "user", Content: task}}
	if d.directAttempt(&agent.Pas{Hist: history, Passos: 4}, nil) {
		t.Error("large step count")
	}
	for _, r := range []agent.Execucio{
		deliveryTool("bash", "go test ./...", "FAIL"), deliveryTool("patch", "", "ERROR: no match"), deliveryTool("read", "", "ERROR: not found"),
		deliveryTool("read_image", "", "ok"), deliveryTool("unknown", "", "data"),
	} {
		fresh := *d
		fresh.observe([]agent.Execucio{r}, []string{"1"})
		p := agent.Pas{Hist: append(history, llm.Message{Role: "tool", Content: r.Sortida})}
		if fresh.directAttempt(&p, nil) {
			t.Error("did not return to normal effort", r.Call.Function.Name)
		}
	}
	var q checkTarget
	brief := strings.Repeat("x", 2050) + " `go test ./...` `go test ./...`"
	q.consider(brief)
	if q.bytes != len(brief) || q.multiple {
		t.Fatal(q)
	}
	d.target = q
	if d.directAttempt(&agent.Pas{Hist: history}, nil) {
		t.Error("large request")
	}
	var off *checkDelivery
	if off.directAttempt(&agent.Pas{Hist: history}, nil) {
		t.Error("absent request")
	}
}
