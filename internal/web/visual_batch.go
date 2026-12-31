package web

import (
	"context"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// A model step can ask for several slow images. Publish each completed
// preview in order, at an existing serial boundary. Keep adjacent reads
// together for normal parallel execution and deduplication. Never invoke
// the UI callback from a tool goroutine.
func runProjectBatch(ctx context.Context, calls []llm.ToolCall, live bool, run func(int, llm.ToolCall) agent.Execucio, finish func(int, *agent.Execucio)) []agent.Execucio {
	out := make([]agent.Execucio, 0, len(calls))
	for i, call := range calls {
		if i+1 < len(calls) && (!live || !previewBoundary(call.Function.Name)) {
			continue
		}
		if ctx.Err() != nil {
			return nil
		}
		start := len(out)
		part := agent.RunExecutions(calls[start:i+1], func(j int, c llm.ToolCall) agent.Execucio {
			return run(start+j, c)
		})
		out = append(out, part...)
		for j := start; j < len(out); j++ {
			if ctx.Err() != nil {
				return nil
			}
			finish(j, &out[j])
		}
	}
	return out
}

func previewBoundary(name string) bool {
	switch name {
	case "local_art", "screenshot", "browser":
		return !agent.ParallelSafe(name)
	}
	return false
}
