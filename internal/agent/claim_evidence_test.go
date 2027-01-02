package agent

import (
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/config"

	"gregal/internal/llm"
)

func TestSuiteClaimEvidence(t *testing.T) {
	test := cridaProva("same", "bash", `{"command":"go test ./a"}`)
	other := cridaProva("same", "bash", `{"command":"go test ./b"}`)
	build := cridaProva("same", "bash", `{"command":"go build ./..."}`)
	lint := cridaProva("same", "bash", `{"command":"golangci-lint run"}`)
	edit := cridaProva("same", "edit", `{"path":"a.go"}`)
	masked := cridaProva("same", "bash", `{"command":"go test ./a || true"}`)
	pytest := cridaProva("same", "bash", `{"command":"pytest -q"}`)
	wrapped := cridaProva("same", "bash", `{"command":"cd src && go test ./..."}`)
	const green = "ok  \texample.org/a\t0.1s\n"
	type step struct {
		call llm.ToolCall
		out  string
	}
	for _, tc := range []struct {
		name  string
		steps []step
		warn  bool
	}{
		{"build output", []step{{build, "build completed successfully"}}, true},
		{"lint output", []step{{lint, "lint completed successfully"}}, true},
		{"empty then other", []step{{test, "? pkg/a [no test files]"}, {other, "ok  pkg/b 0.1s"}}, true},
		{"skipped all", []step{{pytest, "s  [100%]\n1 skipped in 0.02s"}}, true},
		{"some skipped", []step{{pytest, "1 passed, 1 skipped in 0.02s"}}, false},
		{"wrapped empty", []step{{wrapped, "? pkg/a [no test files]"}}, true},
		{"wrapped real", []step{{wrapped, "? pkg/a [no test files]\n" + green}}, false},
		{"denied then other", []step{{test, "TOOL DENIED: not approved"}, {other, green}}, true},
		{"failed then other", []step{{test, "FAIL\tpkg/a\t0.1s"}, {other, green}}, true},
		{"masked then other", []step{{masked, "ok  pkg/a 0.1s"}, {other, green}}, true},
		{"edit after test", []step{{test, green}, {edit, "edited a.go"}}, true},
		{"pending then other", []step{{test, "[Still running after 1s, process ID: p1]"}, {other, green}}, true},
		{"pruned then other", []step{{test, maskedAction}, {other, green}}, true},
		{"different after edit", []step{{test, green}, {edit, "saved"}, {other, green}}, true},
		{"real test", []step{{test, green}}, false},
		{"retry failure", []step{{test, "FAIL\tpkg/a\t0.1s"}, {test, green}}, false},
		{"retry edit", []step{{test, green}, {edit, "edited a.go"}, {test, green}}, false},
		{"quiet build", []step{{test, green}, {build, ""}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var turn []llm.Message
			for _, s := range tc.steps {
				turn = append(turn, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{s.call}}, ToolMsg(s.call, s.out))
			}
			for _, claim := range []struct {
				text string
				warn bool
			}{
				{"All tests passed.", tc.warn},
				{"Not all tests passed.", false},
			} {
				warned := false
				checkTestClaim(turn, claim.text, func(_, _ string) { warned = true })
				if warned != claim.warn {
					t.Errorf("%q: warning = %v, want %v", claim.text, warned, claim.warn)
				}
			}
		})
	}
}

func TestSuiteClaimStreamingAcrossProfiles(t *testing.T) {
	for _, tc := range []struct {
		cmd  string
		warn bool
	}{
		{"go build ./...", true},
		{"npm run lint", true},
		{"npm run test:unit", false},
		{"python -m compileall .", true},
		{"uv run pytest -q", false},
		{"cd src && go test ./...", false},
		{"go test ./... | tail", true},
		{"go test ./a && (go test ./b || true)", true},
		{"go test -list .", true},
		{"timeout 60 go test -c -x", true},
		{"cargo test --no-run", true},
		{"pytest --collect-only", true},
		{"pytest -c pytest.ini", false},
		{"echo 'foo; go test ./... ;'", true},
	} {
		a, _ := json.Marshal(map[string]string{"command": tc.cmd})
		c := cridaProva("check", "bash", string(a))
		h := []llm.Message{{Role: "user", Content: "Check project"}, {Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, "ok")}
		for _, model := range []string{"hy4-flash", "deepseek-flash", "other"} {
			const answer = "All tests passed."
			var stream strings.Builder
			got := CheckModelAnswer(t.Context(), nil, &config.Config{}, "https://proxy.invalid", model, "", h, answer, func(delta string) { stream.WriteString(delta) })
			if got != answer+stream.String() || (got != answer) != tc.warn {
				t.Errorf("%s %q: %q", model, tc.cmd, got)
			}
		}
	}
}

func skippedTool(c llm.ToolCall, reason string) llm.Message {
	return ToolMsg(c, "TOOL DENIED: "+reason)
}

func TestSuiteClaimRequiresLaterRetry(t *testing.T) {
	a := cridaProva("one", "bash", `{"command":"go test ./a"}`)
	b := cridaProva("two", "bash", a.Function.Arguments)
	h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{a, b}}, skippedTool(a, "denied"), ToolMsg(b, "ok pkg/a 0.1s")}
	if testsConfirmed(ToolOutcomes(h)) {
		t.Fatal("same batch cleared skipped test")
	}
	h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{a}}, ToolMsg(a, "ok pkg/a 0.1s"))
	if !testsConfirmed(ToolOutcomes(h)) {
		t.Fatal("later retry ignored")
	}
}

func TestSuiteClaimBackgroundOutput(t *testing.T) {
	launch := cridaProva("launch", "bash_background", `{"command":"go test ./a"}`)
	poll := cridaProva("poll", "bash_output", `{"id":"p7"}`)
	for _, body := range []string{"", "(sense sortida)", "ok pkg/a 0.1s"} {
		h := []llm.Message{
			{Role: "assistant", ToolCalls: []llm.ToolCall{launch}}, ToolMsg(launch, "engegat en segon pla amb id p7 (go test ./a)"),
			{Role: "assistant", ToolCalls: []llm.ToolCall{poll}}, ToolMsg(poll, "[p7] ACABAT (codi 0) · go test ./a · 1 línies\n"+body),
		}
		if testsConfirmed(ToolOutcomes(h)) != strings.HasPrefix(body, "ok ") {
			t.Errorf("misclassified background result %q", body)
		}
	}
}
