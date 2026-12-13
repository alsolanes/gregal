package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestCheckEvidenceAvoidsFalseGreensAndReds(t *testing.T) {
	for _, cmd := range []string{"python -m http.server", "python3 -m pip install .", "npm run dev", "npm run start", "yarn run deploy", "bun run --"} {
		if EsComprovacio(cmd) {
			t.Errorf("not a check: %s", cmd)
		}
	}
	for _, cmd := range []string{"py -3 -m pytest", "python -m compileall .", "npm run test:unit", "pnpm run typecheck", "npm run build-prod", "yarn run lint"} {
		if !EsComprovacio(cmd) {
			t.Errorf("missing check: %s", cmd)
		}
	}
	for _, out := range []string{"100% tests passed, 0 tests failed out of 15", "Failed: 0, Passed: 12", "12 passed, 0 failed", "ok\nFailed: 0\n"} {
		if SemblaFracas(out) {
			t.Errorf("false failure %q", out)
		}
	}
	for _, out := range []string{"0 tests failed\nFAIL\tpkg", "Failed: 0\n2 failed, 4 passed", "FAILED test_math.py::test_sum", "FAIL\tpackage", "10 tests failed", "ERROR: exit 1\n0 tests failed"} {
		if !SemblaFracas(out) {
			t.Errorf("missed failure %q", out)
		}
	}
}

func TestInterruptedTurnEvidence(t *testing.T) {
	old := cridaProva("1", "web_search", `{"query":"old"}`)
	edit := cridaProva("1", "edit", `{"content":"PRIVATE"}`)
	check := cridaProva("2", "bash", `{"command":"go test ./..."}`)
	pending := cridaProva("3", "write", `{"content":"SECRET"}`)
	denied := cridaProva("4", "patch", "{}")
	hist := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{old}}, ToolMsg(old, "ok"),
		{Role: "assistant", Content: "Previous answer"},
		{Role: "user", Content: "fix the app"},
		{Role: "assistant", Content: "Going to check now", ToolCalls: []llm.ToolCall{edit, check, pending, denied}},
		ToolMsg(check, "--- FAIL: TestApp\nPRIVATE"), ToolMsg(edit, "done"), ToolMsg(denied, "TOOL DENIED: not approved"),
	}
	out := ResumDeFeina(hist, "proxy https://SECRET.example/?token=PRIVATE", "ca")
	for _, want := range []string{"edit · resultat rebut", "comprovació · error", "write · sense confirmar", "patch · sense executar"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	for _, bad := range []string{"Previous answer", "web_search", "Going to check", "PRIVATE", "SECRET", "https://"} {
		if strings.Contains(out, bad) {
			t.Errorf("leaked %q in %s", bad, out)
		}
	}
	if n := SuccessfulEdits(hist); n != 1 {
		t.Errorf("edits = %d", n)
	}
	if note := synthesisEvidence(hist); !strings.Contains(note, "last file edit") || strings.Contains(note, "PRIVATE") {
		t.Fatal(note)
	}
	hist = append(hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{check}}, ToolMsg(check, "0 tests failed"))
	if note := synthesisEvidence(hist); strings.Contains(note, "last file edit") {
		t.Fatal(note)
	}
}

func TestDeferredChangesDoNotCountAsEdits(t *testing.T) {
	c := cridaProva("1", "write", "{}")
	for _, out := range []string{"DEFERRED: wait", NotExecutedResult, "TOOL BLOCKED: policy", "ERROR: failed", ""} {
		hist := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, out)}
		if SuccessfulEdits(hist) != 0 || strings.Contains(synthesisEvidence(hist), "last file edit") {
			t.Errorf("counted %q", out)
		}
	}
}

func TestSynthesisSeparatesFailedFromMissingVerification(t *testing.T) {
	edit := cridaProva("1", "edit", "{}")
	check := cridaProva("2", "bash", `{"command":"go test ./cart"}`)
	hist := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{edit}}, ToolMsg(edit, "done"),
		{Role: "assistant", ToolCalls: []llm.ToolCall{check}}}
	if got := synthesisEvidence(hist); !strings.Contains(got, "No completed command") {
		t.Fatal(got)
	}
	hist = append(hist, ToolMsg(check, "ERROR: exit 1"))
	if got := synthesisEvidence(hist); !strings.Contains(got, "attempted, not skipped") || strings.Contains(got, "No completed command") {
		t.Fatal(got)
	}
	hist = append(hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{check}}, ToolMsg(check, "ok"))
	if got := synthesisEvidence(hist); !strings.Contains(got, "same check was rerun") {
		t.Fatal(got)
	}
}

func TestPassingBuildDoesNotEraseFailedTests(t *testing.T) {
	test := cridaProva("1", "bash", `{"command":"go test ./cart"}`)
	build := cridaProva("2", "bash", `{"command":"go build ./cart"}`)
	hist := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{test}}, ToolMsg(test, "ERROR: exit 1"),
		{Role: "assistant", ToolCalls: []llm.ToolCall{build}}, ToolMsg(build, "ok"),
	}
	if note := synthesisEvidence(hist); !strings.Contains(note, "different passing command") {
		t.Fatal(note)
	}
}
