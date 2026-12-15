package agent

import (
	"context"
	"regexp"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// QwenDraftBudget bounds only uninterrupted speculative reasoning on
// routine automatic turns. Never shorten an explicitly chosen effort,
// deliberate analysis, debugging or a recovery from a failed tool.
func QwenDraftBudget(ctx context.Context, base string, r config.Role, h []llm.Message) int {
	if !llm.AutoThinking(ctx) || !localQwen(base, r.Model) {
		return 0
	}
	if r.Think != "auto" && (r.Think != "" || !strings.HasPrefix(strings.ToLower(r.Model), "halogen-qwen")) {
		return 0
	}
	switch qwenEffort(h) {
	case "low":
		return 6000
	case "medium":
		return 10000
	}
	return 0
}

// QwenContext chooses effort from the current task, never from tool instructions.
func QwenContext(ctx context.Context, base string, r config.Role, h []llm.Message, final bool) context.Context {
	halogen := strings.HasPrefix(strings.ToLower(r.Model), "halogen-qwen")
	auto := r.Think == "auto" || (halogen && r.Think == "")
	if !auto || !localQwen(base, r.Model) {
		return ctx
	}
	if final {
		return llm.WithAutoThink(ctx, "no")
	}
	effort := qwenEffort(h)
	if effort == "max" && halogen {
		effort = "xhigh"
	}
	return llm.WithAutoThink(ctx, effort)
}

var (
	socialTurn = regexp.MustCompile("(?i)^(hola|gràcies|bon dia|bona nit|hello|hi|thanks|thank you|ok|perfecte)[!. ]*$")
	qwenClock  = regexp.MustCompile(`\n\n\[time now: [^\]\n]+\]$`)
	qwenDeep   = taskWords("arquitectura|architecture|redissenya|redesign|migraci[oó]|migration|a fons|in depth")
	qwenDebug  = taskWords("debug|depura|panic|regressi[oó]|regression|traceback|stack trace|race condition|deadlock|diagnostica|falla|failed|bug")
	qwenCode   = taskWords("codi|code|function|funci[oó]|implementa|implement|refactor|python|javascript|typescript|golang|sql|tests?|proves|fitxer|file|app|webapp")
)

// Go's ASCII word boundaries miss Catalan words ending in an accented vowel.
func taskWords(words string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL\pN_])(?:` + words + `)(?:$|[^\pL\pN_])`)
}

func qwenEffort(h []llm.Message) string {
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role == "user" {
			return qwenTaskEffort(h[i:])
		}
	}
	return "medium"
}

// The first message is the latest user request. Only the most recent batch
// can raise effort after a failure, never the text returned by a tool.
func qwenTaskEffort(turn []llm.Message) string {
	task := strings.TrimSpace(qwenClock.ReplaceAllString(turn[0].Content, ""))
	// The first Vents request may include a large list of projects and
	// memories. Those are context, not a request for deep reasoning.
	if strings.HasPrefix(task, "<context>\nNotes for this conversation:") {
		if _, user, ok := strings.Cut(task, "\n</context>\n\n"); ok {
			task = strings.TrimSpace(user)
		}
	}
	switch {
	case task == "" || len(turn[0].Images) > 0:
		return "medium"
	case qwenDeep.MatchString(task):
		return "max"
	case qwenDebug.MatchString(task) || latestQwenBatchFailed(turn):
		return "high"
	case len(turn) == 1 && socialTurn.MatchString(task):
		return "no"
	case len(task) > 400 || strings.Contains(task, "```") || qwenCode.MatchString(task):
		return "medium"
	default:
		return "low"
	}
}

func latestQwenBatchFailed(turn []llm.Message) bool {
	start := len(turn) - 1
	if start < 0 || turn[start].Role != "tool" {
		return false
	}
	for start > 0 && turn[start].Role == "tool" {
		start--
	}
	for _, outcome := range ToolOutcomes(turn[start:]) {
		if outcome.Failed() {
			return true
		}
	}
	return false
}
