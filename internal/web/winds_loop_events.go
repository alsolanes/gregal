package web

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// windLoopEvents serializes parallel tool events and numbers each model attempt.
// A nested loop gets its own counter and trace.
type windLoopEvents struct {
	send func(kind, text string)
	mu   sync.Mutex
	step atomic.Int32
}

// Only known native names belong in public activity. A consultation resolves
// its participants inside the tool and may finish without finding any.
func (e *windLoopEvents) startTool(ctx context.Context, name, args string, plan bool) (context.Context, func()) {
	turnLogFrom(ctx).progressed()
	label := "tool"
	if tools.EsNativa(name) && len(name) <= 64 {
		label = name
	}
	var once sync.Once
	announce := func(ids []string) {
		once.Do(func() { e.activity("tool", label, ids...) })
	}
	if name == "wind" && windIsMainCtx(ctx) {
		ctx = withWindAsking(ctx, announce)
	} else {
		announce(nil)
	}
	if plan {
		planProgressOf(ctx).add(label, planTarget(name, args))
	}
	return ctx, func() {
		announce(nil)
		e.activity("tool_done", label)
	}
}

func (e *windLoopEvents) emit(kind, text string) {
	if e.send == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.send(kind, text)
}

func (e *windLoopEvents) trace(enabled bool) windTraceEmitter {
	return windTraceEmitter{
		on:   enabled && e.send != nil,
		step: func() int { return int(e.step.Load()) },
		emit: e.emit,
	}
}

func (e *windLoopEvents) activity(phase, tool string, winds ...string) {
	e.progress(phase, tool, 0, winds...)
}

func (e *windLoopEvents) progress(phase, tool string, chars int, winds ...string) {
	if e.send == nil {
		return
	}
	b, _ := json.Marshal(windActivity{
		Phase: phase, Tool: tool, Step: int(e.step.Load()), Winds: winds, DraftChars: chars,
	})
	e.emit("activity", string(b))
}

func (e *windLoopEvents) tools(calls []llm.ToolCall) {
	if e.send == nil || len(calls) == 0 {
		return
	}
	names := make([]string, len(calls))
	for i, call := range calls {
		names[i] = call.Function.Name
	}
	e.emit("phase", strings.Join(names, ","))
}

func (e *windLoopEvents) startModel(ctx context.Context) context.Context {
	ctx = llm.WithBackgroundPriority(ctx)
	if e.send == nil {
		return ctx
	}
	e.step.Add(1)
	e.activity("model", "")
	last := ""
	var lastDelta time.Time
	preparing := ""
	draftChars := 0
	ctx = llm.WithToolText(ctx, func(name, _ string) {
		if name == "" || name == preparing {
			return
		}
		// Public status can identify a native tool, never its arguments.
		// It is still being prepared, not yet executed or approved.
		preparing, draftChars = "", 0
		if len(name) <= 64 && tools.EsNativa(name) {
			preparing = name
			last = ""
		}
	})
	ctx = llm.WithQueueNote(ctx, func(msg string) { e.emit("status", msg) })
	ctx = llm.WithRetryHook(ctx, func(_, _ int, _ time.Duration, _ error) {
		last = "retry"
		preparing, draftChars = "", 0
		e.activity(last, "")
	})
	return llm.WithStreamProgress(ctx, func(kind string, n int) {
		var phase string
		heartbeat := 10 * time.Second
		switch kind {
		case llm.ProgressTool:
			phase = "preparing_tool"
			switch preparing {
			case "write", "edit", "patch":
				draftChars += n
				heartbeat = 3 * time.Second
			}
		case llm.ProgressReasoning:
			phase = "thinking"
		case llm.ProgressText:
			phase = "responding"
		default:
			return
		}
		// Text already updates the UI. Only silent phases need a heartbeat.
		if phase == last && (phase == "responding" || time.Since(lastDelta) < heartbeat) {
			return
		}
		turnLogFrom(ctx).progressed()
		lastDelta, last = time.Now(), phase
		if phase == "preparing_tool" {
			e.progress(phase, preparing, draftChars)
		} else {
			preparing, draftChars = "", 0
			e.activity(phase, "")
		}
	})
}
