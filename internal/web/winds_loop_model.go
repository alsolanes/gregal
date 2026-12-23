package web

import (
	"context"
	"regexp"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Hold only openings that could claim a completed action. Other replies
// still stream and can be retracted if the provider drops mid-sentence.
var windClaimOpening = regexp.MustCompile(`(?i)^(?:fet|llest|ja|he|hecho|listo|done|fixed|implemented|i)(?:[^\pL]|$)`)
var windCompleteWord = regexp.MustCompile(`^\pL+[^\pL]`)

// windLoopModel owns the provider-facing part of a single Vents or Plan loop.
// The loop retains the original history for evidence checks and persistence.
type windLoopModel struct {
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
	fact       bool
	retried    bool
	// inboxRetried: ja se li ha demanat un cop que miri la bústia.
	inboxRetried                bool
	work, workRetried, holdWork bool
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
	text, calls, err := m.propose(attempt, history)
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

func (m *windLoopModel) propose(ctx context.Context, history []llm.Message) (string, []llm.ToolCall, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	evidence := agent.StepEvidence(ctx, history)
	m.siteEdit.observe(evidence)
	m.holdWork = m.work && !windActionEvidence(evidence)
	var lookup *windLookup
	if m.fact {
		lookup = lookupFor(evidence)
	}
	text, calls, err := m.request(ctx, history, false, lookup)
	if lookup != nil && err == nil && len(calls) == 0 {
		text, calls, err = m.verifyLookup(ctx, history, lookup, text)
	}
	if err == nil && len(calls) == 0 {
		text, calls, err = m.verifySiteEdit(ctx, history, text)
	}
	if err == nil && len(calls) == 0 && m.server.inboxConnected() && inboxUnchecked(evidence) && inboxInvented(text) {
		text, calls, err = m.verifyInbox(ctx, history, text)
	}
	if err == nil && len(calls) == 0 && m.holdWork && windClaimsWork(text) {
		if !m.workRetried && ctx.Err() == nil {
			m.workRetried = true
			m.events.activity("refocusing", "")
			note := "[TASK MODE] No successful action is recorded for this turn. Check the actual state first. Perform only the requested and permitted work, verify the result, and report it briefly. Do not repeat side effects or infer approval. If blocked explain the specific obstacle without claiming success."
			retry := append(history[:len(history):len(history)], llm.Message{Role: "user", Content: note})
			text, calls, err = m.request(ctx, retry, false, nil)
		}
		if err == nil && len(calls) == 0 && windClaimsWork(text) {
			text = m.server.windMissingAction()
		}
	}
	snapProjectesCalls(calls)
	return text, calls, err
}

func (m *windLoopModel) verifyLookup(ctx context.Context, history []llm.Message, lookup *windLookup, text string) (string, []llm.ToolCall, error) {
	var calls []llm.ToolCall
	var err error
	issue := lookup.issue(text)
	if issue != "" && !m.retried && !lookup.blocked && (!lookup.done() || issue != agent.NoWebEvidence) && ctx.Err() == nil {
		m.retried = true
		lookup.retry = issue
		m.events.activity("refocusing", "")
		text, calls, err = m.request(ctx, history, false, lookup)
		issue = lookup.issue(text)
	}
	if err == nil && len(calls) == 0 {
		if issue != "" {
			text = lookup.unverified(ctx, m.server, issue)
		}
		m.events.emit("token", text)
	}
	return text, calls, err
}

func (m *windLoopModel) verifySiteEdit(ctx context.Context, history []llm.Message, text string) (string, []llm.ToolCall, error) {
	gap := m.siteEdit.missing("")
	if gap == "" || !unconfirmedSiteClaim(text) {
		return text, nil, nil
	}
	var calls []llm.ToolCall
	var err error
	// Give the model one chance to take the missing step. Never replay
	// an action, grant permission or feed the unsupported claim back.
	if !m.siteEdit.retried && ctx.Err() == nil {
		m.siteEdit.retried = true
		m.events.activity("refocusing", "")
		note := "[TASK MODE] " + gap + " Continue only within the latest instructions and permissions. If already correct, explain the evidence without claiming an edit. If blocked, say what remains, starting with BLOCKED:."
		retry := append(history[:len(history):len(history)], llm.Message{Role: "user", Content: note})
		text, calls, err = m.request(ctx, retry, false, nil)
	}
	if err == nil && len(calls) == 0 && unconfirmedSiteClaim(text) {
		text = m.server.siteEditPending(gap)
	}
	return text, calls, err
}

func (m *windLoopModel) verifyInbox(ctx context.Context, history []llm.Message, text string) (string, []llm.ToolCall, error) {
	var calls []llm.ToolCall
	var err error
	// Una oportunitat de mirar-ho de debò; el que havia escrit no es
	// torna a ensenyar al model.
	if !m.inboxRetried && ctx.Err() == nil {
		m.inboxRetried = true
		// Avoid keeping a claim about unread mail as narration.
		m.events.emit("refocus", "")
		m.events.activity("refocusing", "")
		retry := append(history[:len(history):len(history)], llm.Message{Role: "user", Content: inboxCheckNote})
		text, calls, err = m.request(ctx, retry, false, nil)
	}
	if err == nil && len(calls) == 0 && inboxInvented(text) {
		m.events.emit("refocus", "")
		text = m.server.tr("No he mirat el correu ni el calendari en aquest torn, i no et vull dir res que no hagi llegit. Torna-m'ho a demanar i ho miro.",
			"I have not read your mail or calendar in this turn, and I won't tell you anything I haven't read. Ask me again and I will check.")
	}
	return text, calls, err
}

// A final response never advertises tools or schedules another tool batch.
func (m *windLoopModel) finalize(ctx context.Context, history []llm.Message) (string, error) {
	evidence := agent.StepEvidence(ctx, history)
	m.siteEdit.observe(evidence)
	m.holdWork = m.work && !windActionEvidence(evidence)
	text, _, err := m.request(ctx, history, true, nil)
	if err == nil && m.holdWork && windClaimsWork(text) {
		text = m.server.windMissingAction()
	}
	if gap := m.siteEdit.missing(""); gap != "" && err == nil && unconfirmedSiteClaim(text) {
		text = m.server.siteEditPending(gap)
	}
	return text, err
}

func (m *windLoopModel) request(ctx context.Context, history []llm.Message, final bool, lookup *windLookup) (string, []llm.ToolCall, error) {
	if m.outOfSteps != nil && m.outOfSteps() {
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
	ctx, budget := m.draftContext(ctx, history, final, lookup != nil)
	messages, sheet := windMetricEvidence(agent.PrepareModelMessages(p.BaseURL, role.Model, history))
	primary, fallback := s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role)
	var specs []llm.ToolSpec
	if !final {
		specs = m.specs()
		if ctx.Value(publicPhotoKey{}) == true {
			var web []llm.ToolSpec
			for _, tool := range specs {
				if sharedWebTool(tool.Name) || tool.Name == "question" {
					web = append(web, tool)
				}
			}
			specs = web
		}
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
		hold := m.siteEdit.missing("") != "" || lookup != nil
		screen := m.holdWork && !hold
		var opening strings.Builder
		shown := false
		onToken = func(token string) {
			if screen {
				opening.WriteString(token)
				start := strings.TrimLeft(opening.String(), " \t\r\n*_✅")
				if !windCompleteWord.MatchString(start) && opening.Len() < 96 {
					return
				}
				screen = false
				hold = windClaimOpening.MatchString(start) || !windCompleteWord.MatchString(start)
				token = opening.String()
			}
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
	if !final && windClosingOffer(text, calls, agent.StepEvidence(ctx, history)) {
		calls = nil
	}
	if final || len(calls) == 0 {
		text = agent.CheckModelAnswer(ctx, s.client, s.cfg, p.BaseURL, role.Model, m.workspace, agent.StepEvidence(ctx, history), text, onToken)
	}
	return text, calls, nil
}

func (m *windLoopModel) draftContext(ctx context.Context, history []llm.Message, final, direct bool) (context.Context, int) {
	budget := 0
	if !final && m.events.send != nil {
		budget = agent.QwenDraftBudget(ctx, m.provider.BaseURL, m.role, history)
	}
	ctx = m.events.startModel(ctx)
	if direct || m.pace.take(budget, history) {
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

// A model sometimes returns the full result together with "anything else?".
// In that case the result is the final answer. Never answer a question on
// the user's behalf, drop another call, or suppress a decision about the work.
func windClosingOffer(text string, calls []llm.ToolCall, history []llm.Message) bool {
	if len(calls) != 1 || calls[0].Function.Name != "question" || len(strings.TrimSpace(text)) < 60 {
		return false
	}
	q, options, err := tools.ParseQuestion(calls[0].Function.Arguments)
	if err != nil {
		return false
	}
	normalize := func(s string) string {
		return strings.Trim(strings.ToLower(strings.Join(strings.Fields(s), " ")), " .!?¿")
	}
	switch normalize(q) {
	case "vols que hi faci alguna cosa més", "vols que faci alguna cosa més", "et cal res més",
		"necessites alguna cosa més", "vols res més", "vols alguna cosa més", "alguna cosa més",
		"anything else", "would you like anything else", "is there anything else i can do",
		"quieres que haga algo más", "algo más", "necesitas algo más":
	default:
		return false
	}
	finished := false
	for _, o := range options {
		switch normalize(o.Label) {
		case "acabat", "ja està", "res més", "no, gràcies", "no cal res més", "no", "done",
			"nothing else", "no thanks", "no, thanks", "nada más", "no, gracias", "listo":
			finished = true
		}
	}
	if !finished {
		return false
	}
	for i := len(history) - 1; i >= 0; i-- {
		switch history[i].Role {
		case "user":
			return false
		case "tool":
			s := strings.TrimSpace(history[i].Content)
			return s != "" && !strings.HasPrefix(s, "ERROR") && !strings.HasPrefix(s, "NOT RUN")
		}
	}
	return false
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
