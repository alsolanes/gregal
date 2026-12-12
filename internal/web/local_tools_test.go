package web

import (
	"gregal/internal/agent"
	"gregal/internal/llm"
	"strings"
	"testing"
)

func TestLocalCodeLookupOnlyExposesAllowedTools(t *testing.T) {
	all := []llm.ToolSpec{{Name: "read"}, {Name: "edit"}, {Name: "office_create"}, {Name: "image"}, {Name: "mcp_example"}}
	core, extra := deferSpecs(all, codeCoreTool)
	if len(extra) != 1 || extra["office_create"].Name == "" || len(core) != 5 || core[4].Name != loadToolName {
		t.Fatalf("core=%v extra=%v", core, extra)
	}
	loader := newWindToolLoader(extra)
	if !strings.Contains(loader.Load(`{"names":["missing"]}`), "unknown tool") || len(loader.With(core)) != len(core) {
		t.Fatal("unknown tool loaded")
	}
	loader.Load(`{"names":["office_create"]}`)
	loader.Load(`{"names":["office_create"]}`)
	if got := loader.With(core); len(got) != 6 || got[5].Name != "office_create" {
		t.Fatalf("loaded: %v", got)
	}
	pol := agent.DefaultPolicy()
	if d, _ := pol.For(loadToolName, "{}"); d != "deny" {
		t.Fatal("lookup enabled outside turn")
	}
	pol.ToolLookup = true
	if d, _ := pol.For(loadToolName, "{}"); d != "allow" {
		t.Fatal("catalogue unavailable")
	}
	pol.Tools = map[string]string{loadToolName: "deny", "office_create": "deny"}
	for name := range pol.Tools {
		if d, _ := pol.For(name, "{}"); d != "deny" {
			t.Fatal("policy ignored", name)
		}
	}
}
