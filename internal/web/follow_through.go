package web

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// This is an effort setting on a private turn, never a permission level.
// No session-global state: queued requests and other tabs keep their own mode.
type followKey struct{}
type followTurn struct {
	until         time.Time
	budgetMinutes int
	checked       bool
	attempts      map[[sha256.Size]byte]bool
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
	// Keep the system prefix stable for local inference during long turns.
	return &followTurn{until: until, budgetMinutes: max(1, int((time.Until(until)+time.Minute-1)/time.Minute))}
}

// The progress reminder is only in the provider request, never in the saved
// transcript, the evidence being verified or another conversation.
func (f *followTurn) prompt(h []llm.Message) []llm.Message {
	if f == nil || len(h) == 0 {
		return h
	}
	return addFollowRule(h, fmt.Sprintf("Persistent turn. Follow the current request in this thread through execution and verification. Use available skills and tools as appropriate. If blocked try a different safe approach. Verify against actual results before finishing. Respect pauses, scope and permissions. For access questions, give the existing link and how to open it. For private web previews use the original in-app link or Webs. Do not republish or change visibility unless explicitly requested. Never repeat an external action whose outcome is uncertain. Stop when done, when input is needed or when there is no useful progress. Initial time budget at most %d minutes, hard deadline %s. Finish once the requested work and checks are complete. Do not repeat equivalent checks without a change or an unresolved issue.", f.budgetMinutes, f.until.UTC().Format(time.RFC3339)))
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
	return append(slices.Clone(h), llm.Message{Role: "assistant", Content: clipRunes(text, 3000)}, llm.Message{Role: "user", Content: "Privately check my original request against the actual results. Take any still necessary steps with existing permissions. Do not replay actions already attempted. Otherwise give me the final answer in the language and format I requested. Start with the outcome. Omit commentary about this check or the previous response. State gaps and blockers clearly."}), true
}

func (f *followTurn) pending() bool { return f != nil && !f.checked }

var errFollowReplay = errors.New("persistent: repeated tool call during verification")

// Internal review prompts also use the user role. Only real input,
// including a correction received during execution, starts a new scope.
func turnUserText(m llm.Message) (string, bool) {
	if m.Role != "user" {
		return "", false
	}
	text := agent.TextInterjeccio(m.Content)
	return text, text != m.Content || !agent.EsGuiaInterna(m.Content)
}

// The model may only see a summary or an abbreviated earlier write by
// the time it checks its draft. Remember fingerprints, not arguments or
// outputs, for this check only. Real steering starts a new request.
func followSignature(c llm.ToolCall) [sha256.Size]byte {
	args := c.Function.Arguments
	var data any
	if json.Unmarshal([]byte(args), &data) == nil {
		if encoded, err := json.Marshal(data); err == nil {
			args = string(encoded)
		}
	}
	return sha256.Sum256([]byte(c.Function.Name + "\x00" + args))
}

func (f *followTurn) remember(calls []llm.ToolCall) {
	if !f.pending() || len(calls) == 0 {
		return
	}
	if f.attempts == nil {
		f.attempts = make(map[[sha256.Size]byte]bool)
	}
	for _, c := range calls {
		f.attempts[followSignature(c)] = true
	}
}

func (f *followTurn) repeated(h []llm.Message, calls []llm.ToolCall) bool {
	if f != nil && len(f.attempts) > 0 {
		for _, c := range calls {
			if f.attempts[followSignature(c)] {
				return true
			}
		}
	}
	return repeatsFollowCall(h, calls)
}

// Never dispatch an identical request from the extra review, even if the
// provider reordered the JSON keys or generated a fresh tool-call ID.
func repeatsFollowCall(history []llm.Message, calls []llm.ToolCall) bool {
	if len(calls) == 0 {
		return false
	}
	for i := len(history) - 1; i >= 0; i-- {
		msg := history[i]
		if _, human := turnUserText(msg); human {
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
