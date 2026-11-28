package agent

import (
	"testing"

	"gregal/internal/llm"
)

func mkCallPar(id, name, args string) llm.ToolCall {
	c := llm.ToolCall{ID: id, Type: "function"}
	c.Function.Name = name
	c.Function.Arguments = args
	return c
}

// L'allowlist només admet lectura pura: fitxers, cerques i xarxa de només
// lectura (web_search/fetch, read_image, office_read, gh_issue/pr).
// bash/edit/write/patch/todowrite/office_edit/create, bash_* i delegate mai.
func TestAllReadOnlyCalls(t *testing.T) {
	ro := []llm.ToolCall{
		mkCallPar("1", "read", "{}"),
		mkCallPar("2", "grep", "{}"),
	}
	if !allReadOnlyCalls(ro) {
		t.Fatalf("read+grep han de ser tot read-only")
	}
	ro2 := []llm.ToolCall{
		mkCallPar("1", "glob", "{}"),
		mkCallPar("2", "todoread", "{}"),
	}
	if !allReadOnlyCalls(ro2) {
		t.Fatalf("glob+todoread han de ser tot read-only")
	}
	ro3 := []llm.ToolCall{
		mkCallPar("1", "web_search", "{}"),
		mkCallPar("2", "web_fetch", "{}"),
		mkCallPar("3", "read_image", "{}"),
		mkCallPar("4", "office_read", "{}"),
		mkCallPar("5", "gh_issue", "{}"),
		mkCallPar("6", "gh_pr", "{}"),
	}
	if !allReadOnlyCalls(ro3) {
		t.Fatalf("les eines read-only de xarxa han de qualificar per paral·lel")
	}
	for _, name := range []string{"bash", "edit", "write", "patch", "todowrite", "bash_background", "delegate", "question", "office_edit", "office_create"} {
		mix := []llm.ToolCall{
			mkCallPar("1", "read", "{}"),
			mkCallPar("2", name, "{}"),
		}
		if allReadOnlyCalls(mix) {
			t.Fatalf("read+%s no pot ser tot read-only", name)
		}
	}
	if allReadOnlyCalls(nil) {
		t.Fatalf("bloc buit no pot ser tot read-only")
	}
}
