package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"gregal/internal/llm"
)

// This is an effort setting on a private turn, never a permission level.
// No session-global state: queued requests and other tabs keep their own mode.
type followKey struct{}
type followTurn struct {
	until   time.Time
	checked bool
}

func withFollow(ctx context.Context, minutes int) (context.Context, context.CancelFunc) {
	limit := min(7*24*60, max(1, minutes))
	ctx, cancel := context.WithTimeout(ctx, time.Duration(limit)*time.Minute)
	deadline, _ := ctx.Deadline()
	return context.WithValue(ctx, followKey{}, deadline), cancel
}

func followFor(ctx context.Context) *followTurn {
	until, ok := ctx.Value(followKey{}).(time.Time)
	if !ok {
		return nil
	}
	return &followTurn{until: until}
}

// The progress reminder is only in the provider request, never in the saved
// transcript, the evidence being verified or another conversation.
func (f *followTurn) prompt(h []llm.Message) []llm.Message {
	if f == nil || len(h) == 0 {
		return h
	}
	return addFollowRule(h, fmt.Sprintf("Persistent turn. Follow the current request in this thread through execution and verification. Use available skills and tools as appropriate. If blocked try a different safe approach. Verify against actual results before finishing. Respect pauses, scope and permissions. For access questions, give the existing link and how to open it. For private web previews use the original in-app link or Webs. Do not republish or change visibility unless explicitly requested. Never repeat an external action whose outcome is uncertain. Stop when done, when input is needed or when there is no useful progress. Time remaining at most %d minutes. Do not spend it unnecessarily.", max(1, int(time.Until(f.until).Minutes())+1)))
}

func addFollowRule(h []llm.Message, rule string) []llm.Message {
	out := slices.Clone(h)
	if len(out) > 0 && out[0].Role == "system" {
		out[0].Content += "\n\n" + rule
		return out
	}
	return append([]llm.Message{{Role: "system", Content: rule}}, out...)
}

// One bounded second look by the selected model, with the original tool
// results. No persisted synthetic turn, automatic approval or provider change.
func (f *followTurn) check(h []llm.Message, answer string, calls []llm.ToolCall, err error) ([]llm.Message, bool) {
	if f == nil || f.checked || err != nil || len(calls) > 0 || time.Until(f.until) < 30*time.Second {
		return nil, false
	}
	text := strings.TrimSpace(answer)
	if text == "" || strings.HasSuffix(text, "?") || strings.HasPrefix(text, "BLOCKED:") || strings.Contains(text, "```choices") {
		return nil, false
	}
	f.checked = true
	return append(slices.Clone(h), llm.Message{Role: "assistant", Content: clipRunes(text, 3000)}, llm.Message{Role: "user", Content: "Final self-check of this draft against my original request and actual results. If a necessary step remains, take it with the existing permissions. Do not replay actions already attempted. Otherwise return the complete verified answer directly in the language and format originally requested. If blocked, explain what is missing."}), true
}

func (f *followTurn) pending() bool { return f != nil && !f.checked }

var errFollowReplay = errors.New("persistent: repeated tool call during verification")

// Never dispatch an identical request from the extra review, even if the
// provider reordered the JSON keys or generated a fresh tool-call ID.
func repeatsFollowCall(history []llm.Message, calls []llm.ToolCall) bool {
	if len(calls) == 0 {
		return false
	}
	for i := len(history) - 1; i >= 0; i-- {
		msg := history[i]
		if msg.Role == "user" {
			break
		}
		for _, prev := range msg.ToolCalls {
			for _, call := range calls {
				if prev.Function.Name != call.Function.Name {
					continue
				}
				a, b := prev.Function.Arguments, call.Function.Arguments
				var x, y any
				if a == b || json.Unmarshal([]byte(a), &x) == nil && json.Unmarshal([]byte(b), &y) == nil && reflect.DeepEqual(x, y) {
					return true
				}
			}
		}
	}
	return false
}
