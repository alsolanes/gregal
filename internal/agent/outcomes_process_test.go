package agent

import (
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestBackgroundCommandOutcome(t *testing.T) {
	launch := mkCall("same", "bash_background", `{"command":"go test ./..."}`)
	poll := mkCall("same", "bash_output", `{"id":"p7","wait":300}`)
	wrong := mkCall("same", "bash_output", `{"id":"p8"}`)
	edit := mkCall("same", "write", `{"path":"app.go"}`)
	start := "engegat en segon pla amb id p7 (go test ./...). Llegeix-ne la sortida amb bash_output."
	end := "[p7] ACABAT (codi 0) · go test ./... · 1 línies\nok"
	fail := "[p7] ACABAT (codi -1) · go test ./... · 0 línies"
	still := "(waited 1s: still running)\n[p7] EN MARXA · go test ./... · 5 línies\n" + end
	for _, tc := range []struct {
		name, reply string
		follow      llm.ToolCall
		result      string
		status      string
		waiting     bool
	}{
		{"immediate failure", fail, poll, end, toolFailed, false},
		{"immediate success", end, poll, fail, returned, false},
		{"waiting", start, poll, still, noResult, true},
		{"no poll", start, edit, end, noResult, true},
		{"same id different command", start, poll, strings.Replace(end, "go test ./...", "go build", 1), noResult, true},
		{"different poll argument", start, wrong, end, noResult, true},
		{"different header", start, poll, strings.Replace(end, "p7", "p8", 1), noResult, true},
		{"error doing poll", start, poll, "ERROR: timed out", noResult, true},
		{"masked failure", start, poll, end + "\n--- FAIL: TestWrong\nFAIL", toolFailed, false},
		{"exit status", start, poll, "(waited 1s: the process finished)\n" + fail, toolFailed, false},
		{"complete", start, poll, end, returned, false},
		{"blocked", "TOOL DENIED", poll, end, notRun, false},
		{"empty", "", poll, end, noResult, false},
		{"arbitrary text", "OK", poll, end, noResult, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := []llm.Message{
				{Role: "assistant", ToolCalls: []llm.ToolCall{launch}}, ToolMsg(launch, tc.reply),
				ToolMsg(launch, end), // A second reply with the same ID cannot confirm a launch.
				{Role: "assistant", ToolCalls: []llm.ToolCall{tc.follow}}, ToolMsg(tc.follow, tc.result),
			}
			items := ToolOutcomes(h)
			if len(items) != 2 || !items[0].IsCheck() || items[0].state != tc.status || items[0].AwaitingProcess() != tc.waiting || items[1].IsCheck() {
				t.Fatalf("%+v", items)
			}
		})
	}
}

func TestDetachedCommandKeepsItsLaunchBatch(t *testing.T) {
	launch := mkCall("check", "bash", `{"command":"cd cli\ngo test ./..."}`)
	poll := mkCall("read", "bash_output", `{"id":"p11"}`)
	edit := mkCall("change", "write", `{"path":"app.go"}`)
	command := "cd cli\ngo test ./..."
	h := []llm.Message{
		{Role: "assistant", ToolCalls: []llm.ToolCall{launch}},
		ToolMsg(launch, "ok first\n[Still running after 18s (no output for 16 seconds), so it was moved to the background as p11: it keeps running and nothing was lost.]"),
		{Role: "assistant", ToolCalls: []llm.ToolCall{poll}},
		ToolMsg(poll, fmt.Sprintf("[p11] EN MARXA · %s · 2 línies\nok", command)),
		{Role: "assistant", ToolCalls: []llm.ToolCall{edit}}, ToolMsg(edit, "done"),
		{Role: "assistant", ToolCalls: []llm.ToolCall{poll}},
		ToolMsg(poll, fmt.Sprintf("(waited 3s: the process finished)\n[p11] ACABAT (codi 0) · %s · 3 línies\nok", command)),
	}
	if o := ToolOutcomes(h[:4]); !o[0].AwaitingProcess() || o[1].HasResult() {
		t.Fatalf("while still running: %+v", o)
	}
	items := ToolOutcomes(h)
	if !items[0].HasResult() || !items[0].IsCheck() || items[0].AwaitingProcess() || items[3].IsCheck() {
		t.Fatalf("after exit: %+v", items)
	}
	if _, _, editBatch, checkBatch, _, _ := summarizeOutcomes(h); editBatch <= checkBatch || checkBatch != 0 {
		t.Fatalf("credited after an edit, check=%d, edit=%d", checkBatch, editBatch)
	}
}
