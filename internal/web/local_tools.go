package web

import (
	"strings"

	"gregal/internal/llm"
)

// Keep file operations, search, testing and delegation available on the first
// step. Only defer built-ins. Connectors are always taken from the live gate.
func codeCoreTool(name string) bool {
	switch name {
	case "read", "write", "edit", "patch", "grep", "glob", "symbols", "bash",
		"bash_background", "bash_output", "bash_kill", "read_image", "web_search",
		"web_fetch", "question", "secret", "todowrite", "todoread", "delegate",
		"skill", "image", "browser", "preview", loadToolName:
		return true
	}
	return strings.HasPrefix(name, "mcp")
}

// Keep all schemas and permission checks. Shorten catalogue descriptions only
// for local models, keeping the tool prefix stable during the turn.
func localToolMenu(base string, specs []llm.ToolSpec) []llm.ToolSpec {
	if !llm.IsLocalBase(base) {
		return specs
	}
	keep := map[string]bool{"image": true, "tunnel": true, "publish": true, "write": true, "edit": true, "patch": true, "app": true, "wind": true, "delegate": true, "bash": true, "question": true, "secret": true, "load_tool": true}

	out := append([]llm.ToolSpec(nil), specs...)
	for i, t := range out {
		if len(t.Description) > 420 && !keep[t.Name] && !strings.HasPrefix(t.Name, "mcp") {
			if n := strings.Index(t.Description, ". "); n > 24 && n < 380 {
				out[i].Description = t.Description[:n+1]
			}
		}
	}
	return out
}
