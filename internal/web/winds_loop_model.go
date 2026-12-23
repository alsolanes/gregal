package web

import (
	"context"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// windLoopModel owns the provider-facing part of a single Vents or Plan loop.
// The loop retains the original history for evidence checks and persistence.
type windLoopModel struct {
	server       *Server
	provider     config.Provider
	role         config.Role
	workspace    string
	specs        func() []llm.ToolSpec
	events       *windLoopEvents
	steer        *windSteerBox
	trace        windTraceEmitter
	times        *loopTemps
	outOfSteps   func() bool
	pace         windDraftPace
	siteEdit     *windSiteEdit
	checkSources bool
	retried      bool
	work         bool
}

// A local model that has just abandoned a long speculative draft was
// restarting the same reasoning for each tool in a routine sequence.
// Keep the next few steps direct. A new request, a failed tool or any
// deliberate effort choice immediately restores the normal policy.
type windDraftPace struct{ direct int }

func (p *windDraftPace) refocused() { p.direct = 3 }

func (p *windDraftPace) take(budget int, h []llm.Message) bool {
	if budget <= 0 || len(h) == 0 || h[len(h)-1].Role != "tool" {
		p.direct = 0
	}
	if p.direct == 0 {
		return false
	}
	p.direct--
	return true
}

func (m *windLoopModel) step(ctx context.Context, history []llm.Message) (string, []llm.ToolCall, error) {
	attempt, finish := m.steer.interruptible(ctx)
	text, calls, err := m.answer(attempt, history, false)
	if finish() {
		m.events.emit("refocus", "")
		m.events.activity("refocusing", "")
		return "", nil, agent.ErrStepInterrupted
	}
	if err == nil {
		m.siteEdit.issuing(calls)
		m.events.tools(calls)
	}
	return text, calls, err
}

// Both the normal reply and the tool-free closing summary use the same
// evidence. One correction per turn, never a chain of independent retries.
func (m *windLoopModel) answer(ctx context.Context, history []llm.Message, final bool) (string, []llm.ToolCall, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	evidence := agent.StepEvidence(ctx, history)
	m.siteEdit.observe(evidence)
	gap := m.siteEdit.missing("")
	inbox := inboxUnchecked(evidence) && m.server.inboxConnected()
	noAction := m.work && !windActionEvidence(evidence)
	var lookup *windLookup
	if m.checkSources {
		lookup = lookupFor(evidence)
	}
	hold := lookup != nil || gap != "" || inbox || noAction
	text, calls, err := m.request(ctx, history, final, lookup, hold)
	if !final && err != nil && ctx.Err() == nil && m.times.passos == 1 && motiuPassatger(err.Error()) {
		text, calls, err = m.request(ctx, history, false, lookup, hold)
	}
	for hold && err == nil && len(calls) == 0 {
		var note, fallback string
		switch {
		case gap != "" && unconfirmedSiteClaim(text):
			note = "[TASK MODE] " + gap + " Stay within the requested scope. If blocked, explain what remains."
			fallback = m.server.siteEditPending(gap)
		case inbox && inboxInvented(text):
			note = inboxCheckNote
			fallback = m.server.tr("No he pogut comprovar el correu o el calendari.", "I could not check the inbox or calendar.")
		case noAction && windClaimsWork(text):
			note = "[TASK MODE] No successful action is recorded. Check the actual state. Do only authorized work. Never repeat side effects. If blocked, explain why."
			fallback = m.server.windMissingAction()
		case lookup != nil:
			if issue := lookup.issue(text); issue != "" {
				lookup.retry = issue
				fallback = lookup.unverified(ctx, m.server, issue)
			}
		}
		if fallback == "" {
			break
		}
		if final || m.retried || ctx.Err() != nil || (lookup != nil && lookup.blocked) {
			text = fallback
			break
		}
		m.retried = true
		m.events.activity("refocusing", "")
		retry := history
		if note != "" {
			retry = append(history[:len(history):len(history)], llm.Message{Role: "user", Content: note})
		}
		text, calls, err = m.request(ctx, retry, false, lookup, true)
	}
	if hold && err == nil && len(calls) == 0 {
		m.events.emit("token", text)
	}
	snapProjectesCalls(calls)
	return text, calls, err
}

func (m *windLoopModel) finalize(ctx context.Context, history []llm.Message) (string, error) {
	text, _, err := m.answer(ctx, history, true)
	return text, err
}

func (m *windLoopModel) request(ctx context.Context, history []llm.Message, final bool, lookup *windLookup, hold bool) (string, []llm.ToolCall, error) {
	if !final && m.outOfSteps != nil && m.outOfSteps() {
		return "", nil, agent.ErrStepBudget
	}
	timeout := 15 * time.Minute
	if final {
		timeout = agent.TimeoutDecisio
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	defer func() { m.times.addModel(time.Since(start)) }()

	s, p, role := m.server, m.provider, m.role
	ctx, budget := m.draftContext(ctx, history, final)
	messages, sheet := windMetricEvidence(agent.PrepareModelMessages(p.BaseURL, role.Model, history))
	primary, fallback := s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role)
	var specs []llm.ToolSpec
	if !final {
		specs = m.specs()
		if lookup != nil {
			messages, specs = lookup.prepare(messages, specs)
		}
	}

	var text string
	var calls []llm.ToolCall
	var err error
	messages = applyReplyLanguage(ctx, messages)
	var onToken func(string)
	switch {
	case m.events.send != nil:
		// Do not flash a speculative "published" answer in the UI when a
		// change or check is still missing. Tool progress remains live.
		shown := false
		onToken = func(token string) {
			if !hold {
				shown = shown || token != ""
				m.events.emit("token", token)
			}
		}
		stream := onToken
		rows := windMetricStream{sheet: sheet, send: onToken}
		if sheet != nil {
			stream = rows.write
		}
		onReason, flush := m.trace.thinking()
		request := func(attempt context.Context) (string, []llm.ToolCall, error) {
			answer, tools, _, requestErr := s.client.ChatStreamWithToolsFO(attempt, primary, fallback, messages,
				role.Temperature, role.MaxTokens, specs, stream, onReason, nil)
			return answer, tools, requestErr
		}
		text, calls, err = windDraftRequest(ctx, budget, request, func() {
			m.pace.refocused()
			m.events.activity("refocusing", "")
		})
		if err == nil {
			rows.flush(false)
		} else if shown && ctx.Err() != context.Canceled {
			// Loop owns the retry budget. Retract even when the provider
			// returns empty text with the error after streaming tokens.
			m.events.emit("refocus", "")
		}
		flush()
	case final:
		text, _, err = s.client.ChatFO(ctx, primary, fallback, messages, role.Temperature, role.MaxTokens, nil)
	default:
		text, calls, _, err = s.client.ChatWithToolsFO(ctx, primary, fallback, messages,
			role.Temperature, role.MaxTokens, specs, nil)
	}
	text = cleanWindMetrics(sheet, text)
	if lookup != nil {
		return agent.CiteSearchResult(lookup.turn, text), lookup.distinct(calls, specs), err
	}
	if err != nil {
		return text, calls, err
	}
	if final || len(calls) == 0 {
		text = agent.CheckModelAnswer(ctx, s.client, s.cfg, p.BaseURL, role.Model, m.workspace, agent.StepEvidence(ctx, history), text, onToken)
	}
	return text, calls, nil
}

func (m *windLoopModel) draftContext(ctx context.Context, history []llm.Message, final bool) (context.Context, int) {
	budget := 0
	if !final && m.events.send != nil {
		budget = agent.QwenDraftBudget(ctx, m.provider.BaseURL, m.role, history)
	}
	ctx = m.events.startModel(ctx)
	if m.pace.take(budget, history) {
		return llm.WithAutoThink(ctx, "no"), 0
	}
	return agent.QwenContext(ctx, m.provider.BaseURL, m.role, history, final), budget
}

func cleanWindMetrics(sheet *windMetrics, text string) string {
	if sheet == nil || !strings.Contains(text, "%") {
		return text
	}
	var clean strings.Builder
	rows := windMetricStream{sheet: sheet, send: func(s string) { clean.WriteString(s) }}
	rows.write(text)
	rows.flush(false)
	return clean.String()
}

// Each provider call is read-only. Cancel only an unproductive draft,
// never a tool, a partial reply, or a request the user has stopped.
// Retry once with the same conversation, without auto reasoning.
func windDraftRequest(ctx context.Context, budget int, request func(context.Context) (string, []llm.ToolCall, error), refocus func()) (string, []llm.ToolCall, error) {
	if budget <= 0 {
		return request(ctx)
	}
	attempt, cancel := context.WithCancel(ctx)
	defer cancel()
	exhausted, productive := false, false
	attempt = llm.WithStreamProgress(attempt, func(kind string, n int) {
		switch kind {
		case llm.ProgressText, llm.ProgressTool:
			productive = true
		case llm.ProgressReasoning:
			if productive || exhausted {
				return
			}
			budget -= n
			if budget <= 0 {
				exhausted = true
				cancel()
			}
		}
	})
	text, calls, err := request(attempt)
	if ctx.Err() != nil {
		return "", nil, ctx.Err()
	}
	if !exhausted || productive || text != "" || len(calls) > 0 {
		return text, calls, err
	}
	refocus()
	return request(llm.WithThink(ctx, "no"))
}
