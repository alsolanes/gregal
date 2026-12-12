package web

import (
	"gregal/internal/llm"
	"strings"
)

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
