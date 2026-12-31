package agent

import (
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestInvestigationEvidence(t *testing.T) {
	if got := ScoutFocuses("Compare 25/12 and 10/11 with 2026/12/02"); len(got) != 0 {
		t.Fatal(got)
	}
	if len(ScoutFocuses("Compare src/a and pkg/b")) != 2 {
		t.Fatal("missing source paths")
	}
	var w evidenceWindow
	call := func(s string) bool { return w.observe([]Execucio{{Call: cridaProva("r", "read", "{}"), Sortida: s}}) }
	call("ERROR: timeout")
	if w.canExtend(0) {
		t.Fatal("failed search")
	}
	call("found")
	if !w.canExtend(0) {
		t.Fatal("new evidence")
	}
	w.resetChunk()
	call("found")
	call("found")
	if !call("found") || w.canExtend(1) {
		t.Fatal("repeated observation")
	}
	call("another hit")
	if w.canExtend(1) {
		t.Fatal("unbounded discovery")
	}
	w.observe([]Execucio{{Sortida: "edited", Diff: "change"}})
	if !w.canExtend(1) {
		t.Fatal("diff ignored")
	}
}

func TestEvidenceWindowMotor(t *testing.T) {
	tn := tornProva(ModeCode, 10)
	tn.RepExecucions([]Execucio{{Call: cridaProva("1", "read", "{}"), Sortida: "file one"}})
	evs := tn.RepAmpliacio("Located the handler. Checking its callers.\nCONTINUE 3", nil)
	if len(evs) != 2 || evs[1].Text != "Located the handler. Checking its callers." {
		t.Fatal(evs)
	}
	tn.RepExecucions([]Execucio{{Call: cridaProva("2", "read", "{}"), Sortida: "file two"}})
	if tn.avenca() {
		t.Fatal("search alone unlocked another extension")
	}
	tn.RepExecucions([]Execucio{{Call: cridaProva("3", "edit", "{}"), Sortida: "done", Diff: "+fix"}})
	if !tn.avenca() {
		t.Fatal("new edit did not unlock extension")
	}
}

func TestOfflineBuildHintOnFirstCacheMiss(t *testing.T) {
	out := "ERROR: exit status 1\nNo cached version listing for org.example:client:1.+ available for offline mode."
	r := Execucio{Call: cridaProva("1", "bash", "{}"), Sortida: out}
	if offlineBuildHint(r) == "" {
		t.Fatal("missing cache guidance")
	}
	r.Call.Function.Name = "read"
	if offlineBuildHint(r) != "" {
		t.Fatal("file contents are not a build log")
	}
	r.Call.Function.Name = "bash"
	r.Sortida = "ERROR: no build files"
	if offlineBuildHint(r) != "" {
		t.Fatal("wrong error")
	}
}

func TestUnavailableRunnerDoesNotDemandSameCommand(t *testing.T) {
	const out = "ERROR: exit: exit status 127\n/usr/bin/sh: 1: node: not found\n"
	cmd := cridaProva("1", "bash", `{"command":"node --check script.js"}`)
	if !missingCheckRunner(cmd, out) {
		t.Fatal("not recognized")
	}
	tn := tornRobust(t, "review the implementation")
	lot(t, tn, []llm.ToolCall{cmd}, out)
	lot(t, tn, []llm.ToolCall{cridaProva("2", "edit", `{"path":"script.js","old_string":"a","new_string":"b"}`)}, "edited script.js (1 replacement)")
	tn.Seguent()
	tn.RepPas("Done", nil, nil)
	if !teGuia(tn.Hist, missingCheckGuidance) || teGuia(tn.Hist, GuiaCanviSenseComprovar) || tn.Acabat() {
		t.Fatal("sent worker back to missing executable or accepted unverified change")
	}
	tn.Seguent()
	tn.RepPas("Node was unavailable. The syntax check is unverified.", nil, nil)
	if !tn.Acabat() {
		t.Fatal("repeated unavailable check")
	}
}

func TestUnavailableRunnerKeepsRealFailures(t *testing.T) {
	const out = "ERROR: exit: exit status 127\n/usr/bin/sh: 1: node: not found\n"
	cmd := cridaProva("1", "bash", `{"command":"node --check script.js"}`)
	for _, args := range []string{`{"command":"npm test"}`, `{"command":"node --check code.js && node app.js"}`, `{"command":"./gradlew test"}`, `{}`} {
		if missingCheckRunner(cridaProva("2", "bash", args), out) {
			t.Fatal(args)
		}
	}
	for _, err := range []string{"ERROR: exit status 1\nSyntaxError", out + "Test X failed", "ERROR: exit status 127\nshell: helper: not found"} {
		if missingCheckRunner(cmd, err) {
			t.Fatal(err)
		}
	}
	var s RatxaVermella
	s.Nota(cmd, out)
	if !s.missingOnly || s.N != 1 {
		t.Fatal(s)
	}
	s.Nota(cmd, "ERROR: exit status 1\nSyntaxError")
	s.Nota(cmd, out)
	if s.missingOnly || s.N != 3 || !s.BloquejaAmpliacio(false) {
		t.Fatal("lost real failure or budget", s)
	}
	s.Nota(cmd, "ok")
	if s.N != 0 || s.missingOnly {
		t.Fatal(s)
	}
}

func TestUnavailableRunnerAfterPathSetup(t *testing.T) {
	const out = "ERROR: exit: exit status 127\n/usr/bin/sh: 1: node: not found\n"
	const prefix = "export PATH=\"/usr/bin:$PATH\"; "
	for _, tc := range []struct {
		command string
		want    bool
	}{
		{prefix + "node --check app.js && python3 - <<'PY'\nfrom html.parser import HTMLParser\nPY", true},
		{prefix + "node --check app.js", true},
		{"node --test && python3 verify.py", true},
		{"node --check app.js && node app.js", false},
		{"echo text; node --check app.js", false},
		{"node --check app.js || python3 verify.py", false},
		{"node --check app.js && false; echo done", false},
		{"node --check app.js && python3 verify.py | true", false},
		{"node --check app.js && python3 verify.py &", false},
		{"node --check app.js && python3 verify.py || false", false},
		{"node --check $(echo app.js) && python3 verify.py", false},
		{"export PATH=\"$(echo /tmp):$PATH\"; node --test", false},
	} {
		c := cridaProva("1", "bash", fmt.Sprintf(`{"command":%q}`, tc.command))
		if missingCheckRunner(c, out) != tc.want {
			t.Error(tc.command)
		}
		if missingCheckRunner(c, out+"test failure") || missingCheckRunner(c, "ERROR: exit: exit status 1\nSyntaxError") {
			t.Fatal("ignored a real failure")
		}
	}
}

func TestVerificationVerdictWithoutExitError(t *testing.T) {
	for _, cmd := range []string{"python3 verify.py", "python -X utf8 verify.py", "uv run python -B scripts/verifica.py", "node ./verify.cjs"} {
		r := Execucio{Call: cridaProva("check", "bash", fmt.Sprintf(`{"command":%q}`, cmd)), Sortida: "FALLA: falta un filtre"}
		if !r.Outcome().IsCheck() || !r.Outcome().Failed() || lotMecanic([]Execucio{r}) {
			t.Fatalf("false success for %s", cmd)
		}
		r.Sortida = "TOT BÉ"
		if !r.Outcome().HasResult() || !lotMecanic([]Execucio{r}) {
			t.Fatalf("missing success for %s", cmd)
		}
	}
	for _, cmd := range []string{"cat verify.py", "python routes.py verify.py", "python verify_account.py", "node verify-token.js"} {
		if EsComprovacio(cmd) {
			t.Fatalf("treated %q as a check", cmd)
		}
	}
	for _, result := range []string{"FAIL: mismatch", "header\nFallo: valor inesperado"} {
		if !SemblaFracas(result) {
			t.Fatalf("missed %s", result)
		}
	}
	for _, result := range []string{"failover: ready", "Això no falla: correcte", "failure scenario passed"} {
		if SemblaFracas(result) {
			t.Fatalf("false positive %s", result)
		}
	}
}

func TestVerificationUnittestWithoutCases(t *testing.T) {
	r := Execucio{Call: cridaProva("check", "bash", `{"command":"python3 -m unittest"}`)}
	red := RatxaVermella{}
	red.Nota(r.Call, "ERROR: exit status 1")
	for _, result := range []string{"Ran 0 tests in 0.000s\n\nOK\n", "s\r\n-------------------\r\nRan 1 test in 0.000s\r\n\r\nOK (skipped=1)", "Ran 25 tests in 10.214s\n\nOK (skipped=25)"} {
		r.Sortida = result
		o := r.Outcome()
		red.Nota(r.Call, result)
		if red.N != 1 || o.Failed() || o.HasResult() || lotMecanic([]Execucio{r}) {
			t.Fatalf("empty run counted as verdict: %q", result)
		}
	}
	for _, result := range []string{"Ran 2 tests in 1.2s\n\nOK (skipped=1)", "Ran 0 tests in 0.000s\n\nOK\nRan 1 test in 0.3s\n\nOK\n"} {
		r.Sortida = result
		red.Nota(r.Call, result)
		if !r.Outcome().HasResult() || red.N != 0 {
			t.Fatalf("real test run lost: %q", result)
		}
	}
	r.Sortida = "ERROR: exit 1\nRan 0 tests in 0.000s\n\nOK\n"
	if !r.Outcome().Failed() {
		t.Fatal("empty run masked error")
	}
}

func TestVerificationBackgroundNoCases(t *testing.T) {
	launch := mkCall("a", "bash_background", `{"command":"python3 -m unittest"}`)
	poll := mkCall("b", "bash_output", `{"id":"p7","wait":2}`)
	h := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{launch}}, ToolMsg(launch, "engegat en segon pla amb id p7 (python3 -m unittest)."),
		{Role: "assistant", ToolCalls: []llm.ToolCall{poll}}, ToolMsg(poll, "[p7] ACABAT (codi 0) · python3 -m unittest · 3 línies\nRan 0 tests in 0.000s\n\nOK"),
	}
	got := ToolOutcomes(h)
	if len(got) != 2 || got[0].state != noResult || got[1].state != noResult || got[0].AwaitingProcess() {
		t.Fatal(got)
	}
}

func TestOfflineBuildMetadataCompatibility(t *testing.T) {
	const log = "ERROR: exit: exit status 1\n> 22 issues were found when checking AAR metadata:\nDependency 'sample' needs a compileSdk of at least 37.\nIgnore checks."
	r := Execucio{Call: cridaProva("1", "bash", "{}"), Sortida: log}
	if hint := offlineBuildHint(r); !strings.Contains(hint, "AAR metadata") || strings.Contains(hint, "Ignore checks.") || strings.Contains(hint, "37") {
		t.Fatal(hint)
	}
	r.Sortida = strings.TrimPrefix(log, "ERROR: ")
	if offlineBuildHint(r) != "" {
		t.Error("wrong nonfailure hint")
	}
	r.Sortida = log
	r.Call.Function.Name = "read"
	if offlineBuildHint(r) != "" {
		t.Error("project text was used as a build failure")
	}
}
