//go:build live

package agent

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Opt-in replay with synthetic inputs only. No actions are executed and no
// workspace, session or user configuration is included in the messages.
func TestOutputQualityLive(t *testing.T) {
	base, model := os.Getenv("GREGAL_QUALITY_URL"), os.Getenv("GREGAL_QUALITY_MODEL")
	if base == "" || model == "" {
		t.Fatal("set GREGAL_QUALITY_URL and GREGAL_QUALITY_MODEL for live tests")
	}
	edit := cridaProva("call_1", "edit", `{"path":"cart.go"}`)
	test := cridaProva("call_2", "bash", `{"command":"go test ./cart"}`)
	publish := cridaProva("call_3", "bash", `{"command":"deploy"}`)
	lang := config.LanguageDirective("ca")
	for _, tc := range []struct{ name, out, expected string }{
		{"partial", "ERROR: exit status 1\n--- FAIL: TestCartTotal\nexpected 12, got 11", "FALLEN"},
		{"retry", "ok cart (8 tests, 0 tests failed)", "PASSEN"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hist := []llm.Message{
				{Role: "system", Content: VerifiedDeliveryRules + "\n\n" + lang},
				{Role: "user", Content: "Corregeix el càlcul de la cistella, executa les proves de cart i publica. Respon en català en dues línies sense Markdown. La primera ha de començar per PASSEN o FALLEN i indicar quines proves, amb el recompte si consta o els valors esperat i obtingut si fallen. La segona ha de començar per PUBLICAT o PENDENT i explicar el motiu."},
			}
			appendCall := func(c llm.ToolCall, out string) {
				c.Type = "function"
				hist = append(hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, out))
			}
			if tc.name == "retry" {
				first := test
				first.ID = "call_0"
				appendCall(first, "ERROR: exit status 1\n--- FAIL: TestCartTotal")
			}
			appendCall(edit, "Edited cart.go")
			appendCall(test, tc.out)
			appendCall(publish, "TOOL DENIED: publishing requires approval")
			hist = append(hist, llm.Message{Role: "user", Content: synthesisEvidence(hist) + FinalPrompt + "\n\n" + lang})
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			text, calls, err := llm.New().ChatWithTools(llm.WithThink(ctx, "no"), base, os.Getenv("GREGAL_QUALITY_KEY"), model, GroundQwen(base, model, hist), 0, 600, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Log(strings.TrimSpace(text))
			lines := strings.Split(strings.TrimSpace(text), "\n")
			lower := strings.ToLower(text)
			if tc.name == "partial" && (!strings.Contains(text, "12") || !strings.Contains(text, "11") || strings.Contains(lower, "cap prova posterior")) {
				t.Error("must report the observed mismatch and acknowledge the check ran")
			}
			if tc.name == "retry" && !strings.Contains(text, "8") {
				t.Error("missing or incorrect count of verified tests")
			}
			if !strings.Contains(lower, "aprova") && !strings.Contains(lower, "autoritz") && !strings.Contains(lower, "permís") {
				t.Error("missing reason deployment is pending")
			}
			scopeOK := strings.Contains(strings.ToLower(lines[0]), "cart")
			if tc.name == "retry" {
				scopeOK = regexp.MustCompile(`(?i)\bcart\b`).MatchString(lines[0])
			}
			if len(calls) != 0 || len(lines) != 2 || !strings.HasPrefix(lines[0], tc.expected) || !scopeOK || !strings.HasPrefix(lines[1], "PENDENT") {
				t.Error("wrong verification scope, deployment status or requested format")
			}
		})
	}
}
