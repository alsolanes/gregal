package web

import (
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func TestWindSuiteSeparatesSelectors(t *testing.T) {
	for _, tc := range []struct {
		failed, retry string
		resolved      bool
	}{
		{"cd app && npm test", "cd docs && npm test", false},
		{"cd app && npm test", "set -e\ncd app\ntimeout 300 npm test -- --silent > result.log", true},
		{"go test ./... -run=Billing", "go test ./... -run=Health", false},
		{"go test ./... -run=Billing", "go test ./... -v -run Billing", true},
		{"go test ./... -run 'A|B'", "go test ./... -run 'A|C'", false},
		{"go test ./... -run 'A|B'", "go test ./... -run=\"A|B\" | tee retry.log", true},
		{"go test ./...", "go test ./... -run=OneTinyCase", false},
		{"npm run test:smoke", "npm run test:unit", false},
		{"npm t", "npm t -- --silent", true},
		{"pytest -k 'invoice and tax'", "pytest -q -k 'invoice and shipping'", false},
		{"pytest -k 'invoice and tax'", "pytest -q -k \"invoice and tax\"", true},
		{"pytest -m=integration", "pytest -m=smoke", false},
		{"node --test --test-name-pattern=foo", "node --test --test-name-pattern=bar", false},
		{"node --test", "node --test", true},
		{"npx jest --testNamePattern=Cart", "npx jest --testNamePattern=Stock", false},
		{"cd android && ./gradlew :app:testDebugUnitTest --tests '*User*' --tests '*Shop*'", "cd android && ./gradlew :app:testDebugUnitTest --tests '*User*'", false},
		{"./gradlew :app:testDebugUnitTest --tests '*User*'", "./gradlew --no-daemon :app:testDebugUnitTest --tests=\"*User*\" --stacktrace", true},
		{"go test ./pkg && pytest tests", "go test ./pkg", false},
		{"go test ./pkg && pytest tests", "go test ./pkg && pytest -q tests", true},
	} {
		h := []llm.Message{}
		record := func(cmd, out string) {
			call := encTC("t", "bash", argsJSON(t, map[string]any{"command": cmd}))
			h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{call}}, agent.ToolMsg(call, out))
		}
		record(tc.failed, "ERROR: exit status 1")
		if !outstandingWindTests(agent.ToolOutcomes(h)) {
			t.Errorf("no failure recorded for %q", tc.failed)
		}
		record(tc.retry, "ok")
		if outstandingWindTests(agent.ToolOutcomes(h)) == tc.resolved {
			t.Errorf("%q after %q, want resolved=%v", tc.retry, tc.failed, tc.resolved)
		}
	}
}

func TestWindNonTestsDoNotCountAsProof(t *testing.T) {
	for _, cmd := range []string{"echo go test", "go build -o test ./...", "echo test && go build ./...", "node --check file.test.js", "go build ./... > test.log", "make build && echo pytest"} {
		call := encTC("t", "bash", argsJSON(t, map[string]any{"command": cmd}))
		h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{call}}, agent.ToolMsg(call, "ok")}
		if confirmedTest(agent.ToolOutcomes(h)[0]) {
			t.Errorf("%q verified a skill", cmd)
		}
	}
}
