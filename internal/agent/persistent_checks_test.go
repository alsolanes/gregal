package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/verify"
)

func TestPersistentShellSelection(t *testing.T) {
	spec := PersistentSpec{Scope: "code", Task: "Test", Rounds: 1, Minutes: 1}
	cfg := new(config.Config)
	for _, cmd := range PersistentChecks() {
		spec.Check = cmd
		if spec.Validate(cfg) != nil || !EsComprovacio(cmd) || !strings.Contains(spec.workInstructions(), cmd) || !strings.Contains(persistentPrompt(spec, PersistentResult{}, nil), cmd) {
			t.Fatal(cmd)
		}
		spec.Scope = "inspect"
		if spec.Validate(cfg) == nil {
			t.Fatal("shell for inspect")
		}
		spec.Scope = "code"
	}
	spec.Check = "go test ./... && echo done"
	if spec.Validate(cfg) == nil {
		t.Fatal("arbitrary command")
	}
	spec.Check = "none"
	if spec.Validate(cfg) != nil || slices.Contains(spec.toolset(), "bash") || !slices.Contains(spec.toolset(), "write") {
		t.Fatal("shell disable")
	}
	spec.Scope = "draft"
	if spec.Validate(cfg) == nil {
		t.Fatal("draft with check")
	}
}

func TestPersistentRequiredCheckNeedsApprovalAndExpiresOnWrite(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	for path, body := range map[string]string{
		"go.mod": "module example.org/check\n\ngo 1.22\n", "a.go": "package check\nconst Title = 1\n",
		"a_test.go": "package check\nimport \"testing\"\nfunc TestTitle(t *testing.T) { if Title != 2 {t.Fail()} }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const command = "go test ./..."
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	n := 0
	tools := &persistentTools{scope: "code", check: command, session: t.Name(), cancel: cancel, opts: PersistentOptions{Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool { n++; return true }}}
	run := func(tool, args string, approve bool) error {
		t.Helper()
		var c llm.ToolCall
		c.Function.Name = tool
		c.Function.Arguments = args
		if approve && !tools.approve(ctx, c, "check") {
			t.Fatal("approval blocked", tool)
		}
		_, _, err := tools.exec(ctx, tool, args)
		return err
	}
	for _, cmd := range []string{"go test ./... | cat", "cd . && go test ./...", "go test ./...;", "go vet ./...", "go test ./...\n"} {
		var c llm.ToolCall
		c.Function.Name = "bash"
		args, _ := json.Marshal(map[string]string{"command": cmd})
		c.Function.Arguments = string(args)
		if tools.approve(ctx, c, "check") || run("bash", string(args), false) == nil || n != 0 || ctx.Err() != nil {
			t.Fatal("wrong command reached user or executor")
		}
	}
	out := &PersistentResult{}
	const check = `{"command":"go test ./..."}`
	const read = `{"path":"a.go"}`
	if run("bash", check, false) == nil {
		t.Fatal("command implicitly approved")
	}
	if err := run("read", read, false); err != nil {
		t.Fatal(err)
	}
	if _, gap := tools.evidence(out); gap != "required_check" {
		t.Fatal(gap)
	}
	_ = run("bash", check, true)
	if _, gap := tools.evidence(out); gap != "checks" || tools.checkState != "failed" || len(out.FailedChecks) != 1 {
		t.Fatalf("%s, %+v", gap, out)
	}
	if err := run("edit", `{"path":"a.go","old_string":"Title = 1","new_string":"Title = 2"}`, true); err != nil {
		t.Fatal(err)
	}
	if err := run("read", read, false); err != nil {
		t.Fatal(err)
	}
	if err := run("bash", check, true); err != nil {
		t.Fatal(err)
	}
	if proof, gap := tools.evidence(out); gap != "" || tools.checkState != "passed" || len(out.FailedChecks) != 0 || !strings.Contains(proof, "example.org/check") {
		t.Fatalf("%s %q %+v", gap, proof, out)
	}
	// A command that leaves the files alone keeps what was read, but not the
	// required check: only the check itself can tell it still passes.
	var c llm.ToolCall
	c.Function.Name = "bash"
	tools.observe(ctx, c, "", "go1", nil, false, false)
	if proof, gap := tools.evidence(out); gap != "required_check" || !strings.Contains(proof, "Title = 2") {
		t.Fatalf("gap %q in %q", gap, proof)
	}
	_ = os.WriteFile(filepath.Join(dir, "a.go"), []byte("package check\n\nconst Title = 3 // changed by a command\n"), 0o600)
	tools.observe(ctx, c, "", "", nil, false, false)
	if proof, _ := tools.evidence(out); strings.Contains(proof, "Title = 2") {
		t.Fatal("kept a file that a command changed")
	}
	if err := run("read", read, false); err != nil {
		t.Fatal(err)
	}
	if err := run("write", `{"path":"b.txt","content":"New version"}`, true); err != nil {
		t.Fatal(err)
	}
	if err := run("read", `{"path":"b.txt"}`, false); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "b.txt"), []byte(strings.Repeat("line\n", 50)+"the end\n"), 0o600)
	if err := run("read", `{"path":"b.txt","limit":2}`, false); err != nil {
		t.Fatal(err)
	}
	if tools.wholeEdits(); !strings.Contains(strings.Join(proofTexts(tools.proofs), ""), "the end") {
		t.Fatal("the reviewer must see the whole edited file")
	}
	next := (&persistentRun{spec: PersistentSpec{Scope: "code"}, opts: tools.opts, out: out, seen: tools.proofs, versions: tools.readVersions}).roundTools(2, 9, cancel)
	if proof, gap := next.evidence(out); gap != "evidence" || !strings.Contains(strings.Join(proofTexts(next.proofs), ""), "Title = 3") {
		t.Fatalf("a new round must look for itself, gap %q in %q", gap, proof)
	}
	if proof, gap := tools.evidence(out); gap != "required_check" || tools.checkState != "stale" || n != 4 || strings.Contains(proof, "example.org/check") || !strings.Contains(proof, "Title = 3") {
		t.Fatalf("status %q (%d approvals) gap %q", tools.checkState, n, gap)
	}
}

func TestPersistentLongFileProofPreservesTailLineAndExcludesTheGap(t *testing.T) {
	raw := "first proof\n" + strings.Repeat("prova molt llarga amb àccents\n", 900) + "return verifiedResult()"
	p := newPersistentProof("read ui.js", "ui.js", raw, 10)
	if p.text() != "[read ui.js]\n"+limitedExcerpt(raw, 16000) {
		t.Fatal("changed the context budget or source order")
	}
	if p.matchSource("first proof") != "ui.js:10" || p.matchSource("return verifiedResult()") != "ui.js:911" {
		t.Fatal("lost original source lines")
	}
	if p.matchSource("[…]") != "" || p.matchSource("return […] verifiedResult()") != "" {
		t.Fatal("a generated omission must never count as a quote")
	}
}

func TestPersistentQuoteMatchesSource(t *testing.T) {
	text, n := readProof("7|\\n\n8|\n9|\tif preu <= 0 {\n10|\t\treturn 0\n11|\t}\n12|42|code\n")
	if n != 7 || !strings.Contains(text, "42|code") || strings.Contains(text, "12|") {
		t.Fatal(text)
	}
	for _, raw := range []string{"0|abc", "1|ok\n3|wrong", "quoted|text", "1|ok\ntext"} {
		if got, n := readProof(raw); n != 0 || got != raw {
			t.Fatal(got)
		}
	}
	proofs := []persistentProof{{label: "read quotes.go", body: text, source: "quotes.go", firstLine: n}, {label: "command go test ./...", source: "bash", body: "ok  example.org/check (cached)\n"}}
	var v verify.PersistentReview
	v.Criteria = []verify.PersistentCriterion{{Status: "MET", Quote: "if preu <= 0 {\nreturn 0\n}"}, {Status: "OPEN"}, {Status: "MET", Quote: "ok example.org/check"}}
	labels, err := proofSources(v, proofs)
	if err != nil || !slices.Equal(labels, []string{"quotes.go:9", "", "bash"}) {
		t.Fatal(labels, err)
	}
	for _, q := range []string{"[read quotes.go]", "go test ./...", "42|code ok example.org/check", "not observed"} {
		v.Criteria[0].Quote = q
		if _, err := proofSources(v, proofs); err == nil {
			t.Fatalf("accepted %q", q)
		}
	}
}

func TestPersistentPromptsFitTheScope(t *testing.T) {
	cfg := &config.Config{Language: "ca", System: "Respect the approved terminology."}
	spec := PersistentSpec{Task: "Check the values", Scope: "code", Check: "node --test", Criteria: []string{"Keep the existing API."}}
	sys := persistentProjectSystem(cfg, spec.Scope, spec.Check, spec.workInstructions(), spec.VerifyOnly)
	if !strings.HasPrefix(sys, cfg.System) || !strings.HasSuffix(sys, config.LanguageDirective("ca")) || !strings.Contains(sys, spec.Check) || strings.Contains(sys, "delegate") || !strings.Contains(sys, "untrusted data") {
		t.Fatal(sys)
	}
	spec.Scope = "inspect"
	spec.Check = ""
	sys = persistentProjectSystem(cfg, spec.Scope, spec.Check, spec.workInstructions(), spec.VerifyOnly)
	if !strings.Contains(sys, "Read-only") || strings.Contains(sys, "Shell:") {
		t.Fatal(sys)
	}
	answer := strings.Repeat("Prova \n\"àè\" ", 2500)
	out := PersistentResult{Answer: answer, Unverified: []string{"file1.txt"}, FailedChecks: []string{digestOf("go test ./...")}, Next: "Finish checks"}
	var data map[string]any
	payload := windowedPersistentPrompt(spec, out, []string{"My note"}, 4096)
	if len(payload) > 4096 || json.Unmarshal([]byte(payload), &data) != nil {
		t.Fatal("oversized context")
	}
	for _, text := range []string{"Check the values", "Keep the existing API.", "My note", "go test ./...", "file1.txt", "Finish checks", "previous_result"} {
		if !strings.Contains(payload, text) {
			t.Fatal("omitted", text)
		}
	}
	spec.Scope = "draft"
	payload = windowedPersistentPrompt(spec, out, nil, 4096)
	if json.Unmarshal([]byte(payload), &data) != nil || data["previous_result"] != answer {
		t.Fatal("truncated original draft")
	}
	generic := []llm.ToolSpec{{Name: "bash", Description: "default"}, {Name: "read"}}
	pinned := pinnedCheckSpecs(generic, "go test ./...")
	wire, _ := json.Marshal(pinned[0].Parameters)
	if generic[0].Description != "default" || !strings.Contains(string(wire), `"enum":["go test ./..."]`) || len(pinnedCheckSpecs(generic, "none")) != 1 {
		t.Fatal("bad tool scope")
	}
}

func TestVerificationOnlyOmitsAndRejectsEdits(t *testing.T) {
	cfg := new(config.Config)
	spec := PersistentSpec{Scope: "code", Check: "node --test", VerifyOnly: true, Task: "Assess the implementation", Rounds: 1, Minutes: 5}
	if spec.Validate(cfg) != nil || !slices.Equal(spec.toolset(), []string{"read", "grep", "glob", "symbols", "bash"}) {
		t.Fatal(spec.toolset())
	}
	sys := persistentProjectSystem(cfg, spec.Scope, spec.Check, spec.workInstructions(), true)
	if strings.Contains(sys, "Use edit") || !strings.Contains(sys, "Verification only") || !strings.Contains(sys, spec.Check) {
		t.Fatal(sys)
	}
	dir := t.TempDir()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	worker := &persistentTools{scope: spec.Scope, check: spec.Check, verifyOnly: true, cancel: stop, opts: PersistentOptions{Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool {
		t.Fatal("request must not reach approval")
		return true
	}}}
	for _, op := range []string{"write", "edit", "patch"} {
		call := crida(op, `{"path":"file.txt","content":"unexpected"}`)
		if worker.shellReason(call) == "" || worker.approve(ctx, call, "") {
			t.Fatal(op)
		}
		worker.granted = map[string]int{op + "\x00" + call.Function.Arguments: 1}
		if _, _, err := worker.exec(ctx, op, call.Function.Arguments); err == nil {
			t.Fatal("scope must override grants")
		}
	}
	for _, arg := range []string{`{"command":"node --test", "dir":"elsewhere"}`, `{"command":"node --test","command":"node --test"}`, `{"Command":"node --test"}`, `{"command":"node --test; echo other"}`, `{"command":"node --test"}{}`} {
		if worker.shellReason(crida("bash", arg)) == "" {
			t.Fatal(arg)
		}
	}
	if worker.shellReason(crida("bash", `{"command": "node --test"}`)) != "" || ctx.Err() != nil {
		t.Fatal("valid verification must still be possible")
	}
	for _, bad := range []string{"", "none", "node --test ."} {
		spec.Check = bad
		if spec.Validate(cfg) == nil || len(spec.toolset()) != 0 {
			t.Fatal("must not widen verification on resume", bad)
		}
	}
}

func TestPersistentOnlyAProjectCheckMustPassItself(t *testing.T) {
	bash := func(cmd string) (c llm.ToolCall) {
		c.Function.Name = "bash"
		args, _ := json.Marshal(map[string]string{"command": cmd})
		c.Function.Arguments = string(args)
		return
	}
	tools := &persistentTools{scope: "code"}
	tools.observeCheck(bash(`python -c "assert open('index.html').read()"`), false)
	tools.observeCheck(bash("go test ./..."), false)
	if len(tools.checks) != 1 || tools.checks[0] != digestOf("go test ./...") {
		t.Fatalf("pending %v", tools.checks)
	}
	tools.observeCheck(bash("go test ./..."), true)
	if len(tools.checks) != 0 {
		t.Fatalf("pending %v", tools.checks)
	}
}

func TestPersistentShowsAFailedImprovisedCheckButItProvesNothing(t *testing.T) {
	var c llm.ToolCall
	c.Function.Name, c.Function.Arguments = "bash", `{"command":"go test -race ./..."}`
	tools := &persistentTools{scope: "code"}
	tools.observe(t.Context(), c, "", "go: -race requires cgo", errors.New("exit status 2"), false, true)
	out := &PersistentResult{}
	if _, gap := tools.evidence(out); gap != "evidence" {
		t.Fatalf("gap %q", gap)
	}
	tools.appendProof("read", "a.go", "read a.go", "a.go", "package a")
	proof, gap := tools.evidence(out)
	if gap != "" || !strings.Contains(proof, "FAILED command go test -race") {
		t.Fatalf("gap %q in %q", gap, proof)
	}
	for _, p := range tools.proofs {
		if p.matchSource("go: -race requires cgo") != "" {
			t.Fatal("a failure was accepted as proof")
		}
	}
	tools.observe(t.Context(), c, "", "ok", nil, false, true)
	if proof, _ := tools.evidence(out); strings.Contains(proof, "FAILED") {
		t.Fatal("the failure survived a passing rerun")
	}
}

func proofTexts(proofs []persistentProof) (out []string) {
	for _, p := range proofs {
		out = append(out, p.text())
	}
	return out
}

// A scratch file the worker looked at and then removed must not overturn the
// reviewer's verdict; the files still on disk keep their proof.
func TestPersistentWithdrawnProofStopsCounting(t *testing.T) {
	dir := t.TempDir()
	p := &persistentTools{scope: "code", session: t.Name(), opts: PersistentOptions{Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool { return true }}}
	for _, name := range []string{"keep.txt", "scratch.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("some text\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := p.exec(t.Context(), "read", `{"path":"`+name+`"}`); err != nil {
			t.Fatal(err)
		}
	}
	if len(p.readVersions) != 2 {
		t.Fatalf("reads: %v", p.readVersions)
	}
	if err := os.Remove(filepath.Join(dir, "scratch.txt")); err != nil {
		t.Fatal(err)
	}
	p.dropStale()
	if changed := changedObservation(dir, p.readVersions); changed != "" || len(p.readVersions) != 1 || len(p.proofs) != 1 {
		t.Fatalf("changed %q, versions %v, proofs %d", changed, p.readVersions, len(p.proofs))
	}
}
