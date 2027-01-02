package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestPruningPreservesOutcomeStates(t *testing.T) {
	long := strings.Repeat("private-output ", MaskMinChars)
	for _, tc := range []struct {
		name, args, prefix, want string
	}{
		{"edit", `{}`, "ERROR: ", toolFailed},
		{"read", `{}`, "ERROR: ", toolFailed},
		{"mcp_example", `{}`, "ERROR: ", toolFailed},
		{"bash", `{"command":"echo hello"}`, "ERROR: ", toolFailed},
		{"read", `{}`, "NOT EXECUTED: ", notRun},
		{"write", `{}`, "", noResult},
		{"read", `{}`, "", noResult},
	} {
		t.Run(tc.name+"/"+tc.want+"/"+tc.prefix, func(t *testing.T) {
			call := cridaProva("same", tc.name, tc.args)
			h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{call}}, ToolMsg(call, tc.prefix+long)}
			original := append([]llm.Message(nil), h...)
			got, n := pruneToolOutputs(h, 0)
			if n != 1 || !reflect.DeepEqual(h, original) {
				t.Fatalf("pruned %d; original changed: %v", n, !reflect.DeepEqual(h, original))
			}
			recall := tc.name == "read" && tc.prefix == ""
			if strings.Contains(got[1].Content, "private-output") || strings.Contains(got[1].Content, "call the tool again") != recall || !jaPodada(got[1].Content) {
				t.Fatal("unexpected output retention or recovery guidance")
			}
			out := ToolOutcomes(got)
			if len(out) != 1 || out[0].state != tc.want {
				t.Fatalf("outcomes %v, want %s", out, tc.want)
			}
			again, n := pruneToolOutputs(got, 0)
			if n != 0 || !reflect.DeepEqual(got, again) {
				t.Fatalf("pruning not idempotent: %d", n)
			}
		})
	}
}

func TestPruningPairsReusedIDsByBatch(t *testing.T) {
	first := cridaProva("same", "edit", `{}`)
	second := cridaProva("same", "read", `{}`)
	h := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{first}}, ToolMsg(first, "ERROR: "+strings.Repeat("x", MaskMinChars)),
		{Role: "assistant", ToolCalls: []llm.ToolCall{second}}, ToolMsg(second, strings.Repeat("y", MaskMinChars+1)),
	}
	got, _ := pruneToolOutputs(h, 0)
	out := ToolOutcomes(got)
	if len(out) != 2 || !out[0].Failed() || out[1].state != noResult || out[0].Batch == out[1].Batch {
		t.Fatalf("incorrect batch outcomes: %v", out)
	}
}

func TestPruningKeepsRealReadFailureAcrossRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "item.txt")
	a, _ := json.Marshal(map[string]string{"path": path})
	c := cridaProva("same", "read", string(a))
	_, _, err := Exec("read", string(a))
	if err == nil {
		t.Fatal("missing file should fail")
	}
	h := []llm.Message{{Role: "user", Content: "Check the item"}, {Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, "ERROR: "+err.Error()+"\n"+strings.Repeat("diagnostic text\n", 2048))}
	if err := os.WriteFile(path, []byte("new content"), 0600); err != nil {
		t.Fatal(err)
	}
	out, _, err := Exec("read", string(a))
	if err != nil || !strings.Contains(out, "new content") {
		t.Fatal("retry failed", err)
	}
	write := cridaProva("write", "write", string(a))
	h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{write}}, ToolMsg(write, "saved"),
		llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, out))
	code, n := PruneToolOutputsUntil(h, func(h []llm.Message) bool { return !NeedsCompact(llm.EstimateTokens(h), 4096) })
	wind := (&Loop{Finestra: 4096}).podaPreventiva(h)
	if n != 1 || !reflect.DeepEqual(code, wind) || !reflect.DeepEqual(h[3:], wind[3:]) {
		t.Fatal("unexpected pruning boundary")
	}
	outcomes := ToolOutcomes(wind)
	if !outcomes[0].Failed() || !outcomes[len(outcomes)-1].HasResult() || strings.Contains(wind[2].Content, path) {
		t.Fatal("lost failure, retry or redaction")
	}
}

func TestPruningPreservesProcessLink(t *testing.T) {
	start := "engegat en segon pla amb id p7 (go test ./...). "
	detached := "[Still running after 12s (busy), so it was moved to the background as p7: it keeps running and nothing was lost.]"
	log := strings.Repeat("private output\n", 90)
	fail := "[p7] ACABAT (codi -1) · go test ./... · 90 línies\n"
	ok := "[p7] ACABAT (codi 0) · go test ./... · 90 línies\n"
	for _, tc := range []struct {
		name, tool, first, poll, want string
		waiting                       bool
	}{
		{"immediate", "bash_background", fail + log, "", toolFailed, false},
		{"waited", "bash_background", start, "(waited 2s: finished)\n" + fail + log, toolFailed, false},
		{"zero with failure", "bash_background", start, ok + log + "--- FAIL: TestWrong\nFAIL", toolFailed, false},
		{"reused process", "bash_background", start, strings.Replace(fail, "go test ./...", "go build", 1) + log, noResult, true},
		{"detached", "bash", log + detached, fail + log, toolFailed, false},
		{"waiting", "bash", log + detached, "", noResult, true},
		{"hidden success", "bash_background", start + log, ok + log, noResult, false},
		{"visible success", "bash", log + detached, ok + "ok", returned, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := cridaProva("same", tc.tool, `{"command":"go test ./..."}`)
			h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, tc.first)}
			if tc.poll != "" {
				p := cridaProva("same", "bash_output", `{"id":"p7"}`)
				h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{p}}, ToolMsg(p, tc.poll))
			}
			before := ToolOutcomes(h)[0]
			got, n := pruneToolOutputs(h, 0)
			after := ToolOutcomes(got)[0]
			if n == 0 || after.state != tc.want || after.AwaitingProcess() != tc.waiting || before.Failed() != after.Failed() || before.AwaitingProcess() != after.AwaitingProcess() {
				t.Fatalf("before %+v after %+v", before, after)
			}
			for _, m := range got {
				if strings.Contains(m.Content, "private output") {
					t.Fatal("retained process output")
				}
			}
			if _, n := pruneToolOutputs(got, 0); n != 0 {
				t.Fatal("second prune changed state")
			}
		})
	}
}
