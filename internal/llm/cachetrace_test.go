package llm

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"
)

func TestCacheTraceNamesTheToolsThatChanged(t *testing.T) {
	tb := []byte(`[{"type":"function","function":{"name":"read"}},{"type":"function","function":{"name":"browser"}}]`)
	names := toolNames(tb)
	if len(names) != 2 || names[1] != "browser" {
		t.Fatalf("names = %v", names)
	}
	if got := namesDiff([]string{"read", "app"}, names); got != "+browser -app" {
		t.Fatalf("diff = %q", got)
	}
	if got := namesDiff(names, names); got != "same names, new schema or order" {
		t.Fatalf("diff = %q", got)
	}
}

func TestCacheTraceIgnoresSideCallsBetweenSteps(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	on := cacheTrace.on
	cacheTrace.on = true
	defer func() { cacheTrace.on = on }()
	raw := func(s ...string) []json.RawMessage {
		out := make([]json.RawMessage, len(s))
		for i, x := range s {
			out[i] = json.RawMessage(`{"role":"user","content":"` + x + `"}`)
		}
		return out
	}
	eines := []any{map[string]any{"type": "function", "function": map[string]any{"name": "bash"}}}
	const m = "trace-side-model"
	traceCachePrefix(m, raw("sys", "fes una web"), eines)
	traceCachePrefix(m, raw("sys", "fes una web", "pas 1"), eines)
	traceCachePrefix(m, raw("lliçons", "resumeix"), nil)
	buf.Reset()
	traceCachePrefix(m, raw("sys", "fes una web", "pas 1", "pas 2"), eines)
	if got := buf.String(); !strings.Contains(got, "append-only") || strings.Contains(got, "TOOLS CHANGED") {
		t.Fatalf("traça = %q", got)
	}
	buf.Reset()
	traceCachePrefix(m, raw("sys", "fes una web", "canviat"), eines)
	if got := buf.String(); !strings.Contains(got, "REWROTE msg 2") {
		t.Fatalf("traça = %q", got)
	}
}

func TestCacheTraceListsTheStepCalls(t *testing.T) {
	msgs := []json.RawMessage{
		json.RawMessage(`{"role":"assistant","content":"","tool_calls":[{"id":"1","type":"function","function":{"name":"write","arguments":"{\"path\": \"a.md\",\n \"content\": \"x\"}"}},{"id":"2","type":"function","function":{"name":"bash","arguments":"{\"command\":\"ls\"}"}}]}`),
		json.RawMessage(`{"role":"tool","tool_call_id":"1","content":"ok"}`),
	}
	got := traceStepCalls(msgs)
	if got != `write {"path": "a.md", "content": "x"} | bash {"command":"ls"}` {
		t.Fatalf("calls: %s", got)
	}
}
