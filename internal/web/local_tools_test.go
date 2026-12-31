package web

import (
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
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

func TestVisualLocalMenuKeepsRelevantInstructions(t *testing.T) {
	original := []llm.ToolSpec{{Name: "browser", Description: strings.Repeat("long ", 200)}, {Name: "screenshot", Description: strings.Repeat("long ", 200)}}
	local := localToolMenu("http://127.0.0.1:8080/v1", original)
	for _, word := range []string{"batch", "target", "screenshot", "handoff", "secrets"} {
		if !strings.Contains(local[0].Description, word) {
			t.Error("missing", word)
		}
	}
	if !strings.Contains(local[1].Description, "android") || !strings.Contains(local[1].Description, "mobile and desktop") {
		t.Error("missing screenshot workflow")
	}
	if remote := localToolMenu("https://api.example.org", original); len(remote[0].Description) != 1000 || len(remote[1].Description) != 1000 {
		t.Fatal("remote menu changed")
	}
}

func TestVisualMenuOmitsDisabledToolsBeforeDeferral(t *testing.T) {
	pol := &agent.Policy{Tools: map[string]string{"image": "deny", "send_file": "deny", "browser": "deny", "bash": "deny", "screenshot": "deny"}}
	specs := []llm.ToolSpec{{Name: "read"}, {Name: "screenshot"}, {Name: "screenshot"}, {Name: "send_file"}, {Name: "browser"}, {Name: "bash_background"}}
	menu := codeMenuByPolicy(pol, visualTools(specs, &projectArt{}))
	if len(menu) != 2 || menu[0].Name != "read" || menu[1].Name != "read_image" || len(specs) != 6 || specs[1].Name != "screenshot" {
		t.Fatal(menu)
	}
	_, deferred := deferSpecs(codeMenuByPolicy(pol, specs), codeCoreTool)
	if len(deferred) != 0 {
		t.Fatal("blocked tool offered on demand")
	}
	pol.Rules = config.PermRules{"screenshot": {{Pattern: "*", Decision: "ask"}}}
	pol.Tools["image"] = "ask"
	count := map[string]int{}
	for _, s := range codeMenuByPolicy(pol, visualTools(specs, &projectArt{})) {
		count[s.Name]++
	}
	if count["screenshot"] != 1 || count["local_art"] != 1 {
		t.Fatal(count)
	}
	pol.Tools["write"] = "deny"
	if !disabledCodeTool(pol, "local_art") {
		t.Fatal("offered art with writing disabled")
	}
}

func TestVisualLocalCatalogueRetainsLookupAndPermissions(t *testing.T) {
	all := []llm.ToolSpec{
		{Name: "read"}, {Name: "screenshot"},
		{Name: "office_create", Description: "Creates a spreadsheet. " + strings.Repeat("More detail. ", 15)},
		{Name: "knowledge_search", Description: strings.Repeat("Search the collection. ", 6)},
		{Name: "send_file", Description: "Never offer a forbidden tool."},
	}
	pol := &agent.Policy{Tools: map[string]string{"send_file": "deny"}}
	core, extra := localCodeSpecs(all, true, false, pol)
	if len(core) != 3 || core[1].Name != "screenshot" || core[2].Name != loadToolName || len(extra) != 2 {
		t.Fatal(core, extra)
	}
	catalogue := core[2].Description
	if !strings.Contains(catalogue, "knowledge_search, office_create") || strings.Contains(catalogue, "send_file") || strings.Contains(catalogue, "More detail") {
		t.Fatal(catalogue)
	}
	loader := newWindToolLoader(extra)
	_ = loader.Load(`{"query":"spreadsheet"}`)
	got := loader.With(core)
	if len(got) != 4 || got[3].Name != "office_create" || got[3].Description != all[2].Description {
		t.Fatal(got)
	}
	if msg := loader.Load(`{"names":["send_file"]}`); !strings.Contains(msg, "unknown tool") || strings.Contains(msg, "available") {
		t.Error("forbidden tool got through lookup")
	}
	only, rest := localCodeSpecs(all[:2], true, false, nil)
	if len(rest) != 0 || only[1].Description != "" {
		t.Fatal("empty catalogue changed original")
	}
}

func TestVisualMenuWhenLoaderIsDisabled(t *testing.T) {
	all := []llm.ToolSpec{{Name: "read"}, {Name: "send_file"}, {Name: "office_create"}}
	pol := &agent.Policy{Tools: map[string]string{loadToolName: "deny", "send_file": "deny"}}
	core, extras := localCodeSpecs(all, false, true, pol)
	if len(core) != 2 || len(extras) != 0 || core[1].Name != "office_create" {
		t.Fatal(core, extras)
	}
}

func TestLocalModelCanReadDecisionExceptions(t *testing.T) {
	menu := localToolMenu("http://127.0.0.1:8080/v1", agent.SpecsForHist(agent.ModeCode, false, nil))
	for _, item := range menu {
		if item.Name == "decide" {
			if !strings.Contains(item.Description, "reversible") || !strings.Contains(item.Description, "delegated") {
				t.Error("decision guidance cut short")
			}
			return
		}
	}
	t.Fatal("missing decision tool")
}

func TestLocalModelBoundedMenu(t *testing.T) {
	names := []string{"read", "grep", "glob", "edit", "patch", "write", "bash", "mcp_live", "question", "secret", "skill", "bash_background", "browser", "web_fetch", "delegate", "screenshot"}
	all := make([]llm.ToolSpec, len(names))
	for i, name := range names {
		all[i] = llm.ToolSpec{Name: name, Description: "Full schema of " + name}
	}
	pol := &agent.Policy{Tools: map[string]string{"web_fetch": "deny"}}
	core, extra := localCodeSpecs(all, false, true, pol)
	if len(core) != 12 || len(extra) != 4 || core[len(core)-1].Name != loadToolName {
		t.Fatal(core, extra)
	}
	loader := newWindToolLoader(extra)
	_ = loader.With(core)
	for _, name := range names[:11] {
		if !strings.Contains(loader.Load(`{"name":"`+name+`"}`), "already available") {
			t.Error(name)
		}
	}
	msg := loader.Load(`{"names":["web_fetch","browser","delegate"]}`)
	if !strings.Contains(msg, "web_fetch: unknown") || !strings.Contains(msg, "Full schema of browser") || !strings.Contains(msg, "Full schema of delegate") {
		t.Error(msg)
	}
	if len(loader.With(core)) != len(core)+2 {
		t.Fatal("missing definitions")
	}
	wide, _ := localCodeSpecs(all, true, true, pol)
	if len(loader.With(wide)) != len(wide) {
		t.Fatal("duplicated tools")
	}
}

func TestLocalModelBoundedMenuRefresh(t *testing.T) {
	loader := newWindToolLoader(map[string]llm.ToolSpec{
		"browser": {Name: "browser"}, "denied": {Name: "denied"}, "doc": {Name: "doc", Description: "old"},
	})
	loader.Load(`{"names":["browser","denied","doc"]}`)
	loader.refreshCode(map[string]llm.ToolSpec{"doc": {Name: "doc", Description: "current"}})
	tools := loader.With([]llm.ToolSpec{{Name: "browser"}})
	if len(tools) != 2 || tools[1].Name != "doc" || tools[1].Description != "current" || loader.loaded["denied"] {
		t.Error(tools)
	}
	msg := loader.Load(`{"names":["browser","denied","doc"]}`)
	if !strings.Contains(msg, "already available") || !strings.Contains(msg, "denied: unknown") || !strings.Contains(msg, "current") {
		t.Error(msg)
	}
	loader.refreshCode(nil)
	if got := loader.With(nil); len(got) != 0 {
		t.Error(got)
	}
}
