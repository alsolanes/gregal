package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"gregal/internal/llm"
)

// A long visual turn can exceed its context from code it has already
// written. Shorten only the model's view, in blocks, at the same threshold
// as normal compaction. The original transcript and approvals stay intact.
type shortWrite struct {
	original llm.ToolCall
	args     string
}

// Providers can reuse a call ID, even in a later failed attempt.
type writeView map[int]shortWrite

func (t *Torn) fitWrittenCode(h []llm.Message, budget int) bool {
	if !t.o.LocalVisual || t.o.Workspace == "" {
		return false
	}
	turn := turnMessages(h)
	cut := oldWriteCut(turn)
	if cut == 0 {
		return false
	}
	shrunk := make(writeView)
	for index, item := range ToolOutcomes(turn[:cut]) {
		c := item.Call
		if !item.HasResult() || c.ID == "" || c.Function.Name != "write" || len(c.Function.Arguments) < 3072 {
			continue
		}
		if args := shortWriteArgs(t.o.Workspace, c); args != "" {
			shrunk[index] = shortWrite{c, args}
		}
	}
	if len(shrunk) == 0 || NeedsCompact(t.estima(shrunk.view(h)), budget) {
		return false
	}
	if t.oldWrites == nil {
		t.oldWrites = make(writeView)
	}
	for index, entry := range shrunk {
		t.oldWrites[index] = entry
	}
	return true
}

func shortWriteArgs(workspace string, c llm.ToolCall) string {
	var args map[string]any
	if json.Unmarshal([]byte(c.Function.Arguments), &args) != nil {
		return ""
	}
	path, _ := args["path"].(string)
	content, _ := args["content"].(string)
	if len(content) < 3072 || !InsideProject(workspace, path) {
		return ""
	}
	file := path
	if !filepath.IsAbs(file) {
		file = filepath.Join(workspace, file)
	}
	if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	args["content"] = fmt.Sprintf("[Earlier write body omitted (%d bytes). Read the current file before editing.]", len(content))
	raw, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	return string(raw)
}

func oldWriteCut(h []llm.Message) int {
	keep := KeepRecentToolOutputs
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role != "tool" {
			continue
		}
		keep--
		if keep == 0 {
			return SafeCut(h, len(h)-i)
		}
	}
	return 0
}

func (v writeView) view(h []llm.Message) []llm.Message {
	if len(v) == 0 {
		return h
	}
	turn := turnMessages(h)
	start := len(h) - len(turn)
	end := start + oldWriteCut(turn)
	out, index := h, 0
	for i := start; i < end; i++ {
		if h[i].Role != "assistant" {
			continue
		}
		changed := false
		for j, c := range h[i].ToolCalls {
			entry, ok := v[index]
			index++
			if ok && entry.original == c {
				if &out[0] == &h[0] {
					out = slices.Clone(h)
				}
				if !changed {
					out[i].ToolCalls = slices.Clone(h[i].ToolCalls)
					changed = true
				}
				out[i].ToolCalls[j].Function.Arguments = entry.args
			}
		}
	}
	return out
}
