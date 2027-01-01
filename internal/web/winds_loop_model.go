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
	follow     *followTurn
	server     *Server
	provider   config.Provider
	role       config.Role
	workspace  string
	specs      func() []llm.ToolSpec
	events     *windLoopEvents
	steer      *windSteerBox
	trace      windTraceEmitter
	times      *loopTemps
	outOfSteps func() bool
	pace       windDraftPace
	siteEdit   *windSiteEdit
	retried    bool
	work       bool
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
	request := m.follow.prompt(history)
	hold := m.follow.pending()
	text, calls, err := m.answer(attempt, request, false)
	if review, ok := m.follow.check(request, text, calls, err); ok && attempt.Err() == nil && !m.retried {
		m.events.activity("refocusing", "")
		text, calls, err = m.answer(agent.WithStepEvidence(attempt, history), review, false)
		if repeatsFollowCall(request, calls) {
			text, calls, err = "", nil, errFollowReplay
		}
	} else if hold && err == nil && text != "" && attempt.Err() == nil && (!m.work || !outstandingWindTests(agent.ToolOutcomes(agent.StepEvidence(attempt, history)))) {
		m.events.emit("token", text)
	}
	if finish() {
		m.events.emit("refocus", "")
		m.events.activity("refocusing", "")
		return "", nil, agent.ErrStepInterrupted
	}
	if err == nil {
		m.events.tools(calls)
	}
	return text, calls, err
}

// Evidence applies to one proposed answer. Retries reuse it because no
// new tool results can arrive until we return control to the agent loop.
type windEvidence struct {
	news                          bool
	sources                       []llm.Message
	inbox, noAction, pendingTests bool
}

func (m *windLoopModel) evidence(ctx context.Context, history []llm.Message) windEvidence {
	h := agent.StepEvidence(ctx, history)
	m.siteEdit.observe(h)
	e := windEvidence{
		inbox:        inboxUnchecked(h) && m.server.inboxConnected(),
		noAction:     m.work && !windActionEvidence(h),
		pendingTests: m.work && outstandingWindTests(agent.ToolOutcomes(h)),
	}
	if !m.work {
		e.sources, e.news = windNewsTurn(h)
	}
	return e
}

func (e windEvidence) hold() bool {
	return e.news || e.inbox || e.noAction || e.pendingTests
}

func (e windEvidence) check(server *Server, text string) (note, fallback string) {
	switch {
	case e.news && !currentNewsVerified(e.sources, text, madridTime(time.Now())):
		note = windNewsCheck
		fallback = server.tr("No he pogut verificar cap novetat d’avui o d’ahir amb les fonts disponibles.", "I couldn’t verify any news from today or yesterday with the available sources.")
	case e.inbox && inboxInvented(text):
		note = inboxCheckNote
		fallback = server.tr("No he pogut comprovar el correu o el calendari.", "I could not check the inbox or calendar.")
	case e.noAction && !e.pendingTests && windClaimsWork(text):
		note = "[TASK MODE] No successful action is recorded. Check the actual state. Do only authorized work. Never repeat side effects. If blocked, explain why."
		fallback = server.windMissingAction()
	}
	return note, fallback
}

func (m *windLoopModel) retryFirst(ctx context.Context, err error) bool {
	return err != nil && ctx.Err() == nil && m.times.passos == 1 && motiuPassatger(err.Error())
}

// One correction per turn. Tool calls return to Loop for authorization.
func (m *windLoopModel) answer(ctx context.Context, history []llm.Message, final bool) (string, []llm.ToolCall, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	e := m.evidence(ctx, history)
	text, calls, err := m.request(ctx, history, final, e)
	if !final && m.retryFirst(ctx, err) {
		text, calls, err = m.request(ctx, history, false, e)
	}
	for err == nil && len(calls) == 0 && e.hold() {
		note, fallback := e.check(m.server, text)
		if fallback == "" || final || m.retried || ctx.Err() != nil {
			if fallback != "" {
				text = fallback
			}
			// A failed check may still trigger a repair leg. Never stream a
			// speculative completion before that decision is made.
			if !e.pendingTests && !m.follow.pending() {
				m.events.emit("token", text)
			}
			break
		}
		m.retried = true
		m.events.activity("refocusing", "")
		history = append(history[:len(history):len(history)], llm.Message{Role: "user", Content: note})
		text, calls, err = m.request(ctx, history, false, e)
	}
	snapProjectesCalls(calls)
	return text, calls, err
}

func (m *windLoopModel) finalize(ctx context.Context, history []llm.Message) (string, error) {
	text, _, err := m.answer(ctx, history, true)
	return text, err
}

func (m *windLoopModel) request(ctx context.Context, history []llm.Message, final bool, e windEvidence) (string, []llm.ToolCall, error) {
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
	ctx = directChatThink(ctx, role.Model, !final && m.times.passos == 0)
	ctx = agent.WithReasoningRoom(ctx, s.cfg, p, role, history)
	messages, sheet := windMetricEvidence(agent.PrepareModelMessages(p.BaseURL, role.Model, history))
	primary, fallback := s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role)
	var specs []llm.ToolSpec
	if !final {
		specs = m.specs()
	}

	var text string
	var calls []llm.ToolCall
	var err error
	if menu, ok := ctx.Value(windChatMenuKey{}).(windChatMenu); ok {
		messages = chatReference(messages, menu.reference, menu.recall)
	}
	messages = applyReplyLanguage(ctx, messages)
	var onToken func(string)
	switch {
	case m.events.send != nil:
		text, calls, onToken, err = m.stream(ctx, messages, specs, sheet, budget, e.hold() || m.follow.pending())
	case final:
		text, _, err = s.client.ChatFO(ctx, primary, fallback, messages, role.Temperature, role.MaxTokens, nil)
	default:
		text, calls, _, err = s.client.ChatWithToolsFO(ctx, primary, fallback, messages,
			role.Temperature, role.MaxTokens, specs, nil)
	}
	text = cleanWindMetrics(sheet, text)
	if err != nil {
		return text, calls, err
	}
	windClockProgress(ctx)
	if final || len(calls) == 0 {
		text = agent.CheckModelAnswer(ctx, s.client, s.cfg, p.BaseURL, role.Model, m.workspace, agent.StepEvidence(ctx, history), text, onToken)
	}
	return text, calls, nil
}

func (m *windLoopModel) stream(ctx context.Context, messages []llm.Message, specs []llm.ToolSpec, sheet *windMetrics, budget int, hold bool) (text string, calls []llm.ToolCall, onToken func(string), err error) {
	s, role := m.server, m.role
	primary, fallback := s.cfg.PrimTarget(m.provider, role), s.cfg.FallbackTarget(role)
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
	return text, calls, onToken, err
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
