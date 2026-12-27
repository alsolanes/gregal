package agent

import (
	"context"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// A provider's most recent usage includes the model-specific tool templates
// and any reasoning it actually counted. This sample belongs to one turn.
// Never let a different model, thread or set of tools inherit that overhead.
type stepUsage struct {
	provider, model                              string
	step, messages, estimate, prompt, completion int
}

func (s stepUsage) next(history []llm.Message, estimate, step int, provider, model string) int {
	if s.prompt <= 0 || s.messages <= 0 || s.step+1 != step || s.provider != provider || s.model == "" || s.model != model ||
		len(history) <= s.messages || history[s.messages].Role != "assistant" {
		return 0
	}
	// A compacted/pruned prefix invalidates the delta. Do not retain old
	// messages here or count tool schemas a second time.
	replySize := llm.EstimateTokens(history[s.messages : s.messages+1])
	newMessages := history[s.messages+1:]
	observations := llm.EstimateTokens(newMessages)
	if estimate-replySize-observations != s.estimate {
		return 0
	}
	reply := max(s.completion, replySize)
	// Numbered code, arguments and punctuation can cost one token per
	// two characters. Include the tool envelopes and generation prefix.
	return s.prompt + reply + 2*observations + 16*len(newMessages)
}

func (t *Torn) nextPromptSize(hist []llm.Message, estimate, step int) int {
	if t.o.Rol == nil || t.lastStepUsage.prompt <= 0 {
		return 0
	}
	provider, model := t.o.Rol()
	return t.lastStepUsage.next(hist, estimate, step, provider, model)
}

func windowGuard(window int) int {
	return min(256, max(96, window/64))
}

// On a narrow context the normal 75% compaction threshold may erase the
// very lines the user asked the worker to check, even when the last measured
// request plus the new observations fit comfortably. Leave at least one
// eighth of the window (and at least 512 tokens) to finish an answer.
func (t *Torn) keepMeasuredHistory(h []llm.Message, window int) bool {
	if window <= 0 || window >= 8192 || t.lastStepUsage.prompt <= 0 {
		return false
	}
	n := t.nextPromptSize(h, llm.EstimateTokens(h), t.passos+1)
	return n > 0 && n+windowGuard(window)+max(512, window/8) <= window
}

// Reduce only the output reservation, never a user's prompt or an observed
// tool result. The estimate can be conservative, so the provider's actual
// room report takes precedence in llm.retryFit.
func stepOutputLimit(cfg *config.Config, r config.Role, predicted int) int {
	if predicted <= 0 || r.MaxTokens <= 0 || cfg == nil {
		return r.MaxTokens
	}
	window, source := WindowSource(cfg, r)
	if window <= 0 || source == "defecte" {
		return r.MaxTokens
	}
	guard := windowGuard(window)
	return min(r.MaxTokens, max(192, window-predicted-guard))
}

// maxReasoningRoom és el màxim que es demana per pas: prou per pensar una
// feina gran i escriure-la, i dins del que accepten els models habituals.
const maxReasoningRoom = 65536

// WithReasoningRoom deixa que un pas que raona faci servir la finestra que el
// prompt no ocupa. Un model local en queda fora: a la seva velocitat, el
// límit del rol és el que evita una espera de molts minuts.
func WithReasoningRoom(ctx context.Context, cfg *config.Config, p config.Provider, r config.Role, h []llm.Message) context.Context {
	if cfg == nil || r.MaxTokens <= 0 || llm.IsLocalBase(p.BaseURL) {
		return ctx
	}
	window, source := WindowSource(cfg, r)
	if source == "defecte" {
		return ctx
	}
	// Un vuitè de marge: l'estimació no compta els esquemes de les eines.
	return llm.WithReasoningRoom(ctx, min(maxReasoningRoom, window-window/8-EstimaCalibrat(r.Model, h)))
}
