package agent

import (
	"strings"
	"testing"

	"gregal/internal/config"
)

func TestMemoryToolSaveAsksBeforeTouchingSimilar(t *testing.T) {
	cwd := t.TempDir()
	call := func(args string) string {
		t.Helper()
		out, err := memoryExec(cwd, args)
		if err != nil {
			t.Fatalf("%s: %v", args, err)
		}
		return out
	}
	out := call(`{"action":"save","type":"convencio","text":"Indent Go code with tabs via gofmt"}`)
	if !strings.HasPrefix(out, "Saved ") {
		t.Fatal(out)
	}
	id := strings.Fields(strings.TrimPrefix(out, "Saved "))[0]
	out = call(`{"action":"save","type":"convencio","text":"Indent Go code with spaces, not tabs"}`)
	if !strings.HasPrefix(out, "NOT SAVED") || !strings.Contains(out, id) {
		t.Fatalf("similar record not reported: %s", out)
	}
	if n := len(config.Notes(cwd, "")); n != 1 {
		t.Fatalf("nothing should have been saved, notes=%d", n)
	}
	out = call(`{"action":"update","id":"` + id + `","text":"Indent Go code with tabs (gofmt); YAML with spaces"}`)
	if !strings.Contains(out, "was: Indent Go code with tabs via gofmt") {
		t.Fatal(out)
	}
	out = call(`{"action":"save","text":"Indent Go code with spaces, not tabs","force":true}`)
	if !strings.HasPrefix(out, "Saved ") {
		t.Fatal(out)
	}
	if out := call(`{"action":"list","query":"yaml"}`); !strings.Contains(out, "1 notes") {
		t.Fatal(out)
	}
	if out := call(`{"action":"forget","id":"` + id + `"}`); !strings.HasPrefix(out, "Forgot") {
		t.Fatal(out)
	}
	if _, err := memoryExec(cwd, `{"action":"resolve","id":"nope","keep":"new"}`); err == nil {
		t.Fatal("resolving an unknown id must fail")
	}
}
