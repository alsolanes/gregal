package web

import (
	"regexp"
	"slices"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

type windLookupKey struct{}

const windResearchRule = "\nCheck uncertain, local or changing public facts unless browsing is prohibited. Use only public keywords. Prefer recent primary sources. Match the exact subject, period, measure and status. Distinguish conflicting data. Never report a forecast as a result."

var windFactPattern = regexp.MustCompile(`(?i)(^|[^\pL])(habitants?|habitantes|poblaci[óo]n?|population|how many people live|quanta gent viu|com (ha |han |va |van )?qued(at|ar)|com va el partit|resultats? (de|del|dels|d['’])|resultado del|c[oó]mo (ha )?qued[óo]|marcador|score of|who won|qui (ha |va )?guanya[rt]|classificaci[oó] actual|preu actual|current price|[úu]ltimes not[ií]cies|latest news|quin temps (fa|far[àa])|weather in|previsi[oó] del temps)([^\pL]|$)`)
var windSkipLookup = regexp.MustCompile(`(?i)(^|[^\pL])(no|sense|sin|without|offline|don't|do not|nom[eé]s|only|privat\pL*|meu|meva|nostr\pL*|my|tradueix|traduce|translate|resumeix|reescriu|inventa|imagina|simula|exemple|csv|excel|fitxer|document|taula|dades adjuntes)([^\pL]|$)`)

// A generic offer to look up the answer is not a request for missing
// details. Keep real clarifications, choices and permission checks intact.
func windSearchOffer(calls []llm.ToolCall) bool {
	if len(calls) != 1 || calls[0].Function.Name != "question" {
		return false
	}
	q, opts, err := tools.ParseQuestion(calls[0].Function.Arguments)
	if err != nil {
		return false
	}
	for _, o := range opts {
		switch strings.ToLower(strings.TrimSpace(o.Label)) {
		case "sí", "si", "yes", "no", "no, gràcies", "no thanks":
		default:
			return false
		}
	}
	switch strings.Trim(strings.ToLower(q), " ¿?!.") {
	case "vols que ho busqui", "vols que ho busqui a internet", "vols que ho cerqui", "quieres que lo busque", "should i look it up", "would you like me to search the web":
		return true
	}
	return false
}

func windPublicFact(msg string) bool {
	return len(msg) <= 320 && !strings.ContainsAny(msg, "@\n") && !windSkipLookup.MatchString(msg) &&
		windFactPattern.MatchString(msg) && !windAnalysisRequest.MatchString(msg) && !askedForImages(msg)
}

// A short question needs a search and, at most, one batch of follow-ups.
// Derive the budget from the transcript so retries and pruning cannot reset it.
type windLookup struct {
	turn    []llm.Message
	rounds  int
	seen    map[string]bool
	blocked bool
	retry   string
}

func lookupFor(h []llm.Message) *windLookup {
	l := &windLookup{seen: make(map[string]bool)}
	for i := len(h) - 1; i >= 0; i-- {
		m := h[i]
		switch m.Role {
		case "user":
			msg := m.Content
			if strings.HasPrefix(msg, windContextOpen) {
				_, msg, _ = strings.Cut(msg, windContextClose)
			}
			msg, _, _ = strings.Cut(msg, "\n\n[time now:")
			if !windPublicFact(msg) || len(m.Images) > 0 {
				return nil
			}
			l.turn = h[i+1:]
			return l
		case "assistant":
			for _, c := range m.ToolCalls {
				l.seen[agent.DoomSig(c.Function.Name, c.Function.Arguments)] = true
			}
			l.rounds++
		case "tool":
			if m.Name != "web_search" && m.Name != "web_fetch" {
				return nil
			}
			if strings.HasPrefix(m.Content, "TOOL BLOCKED") || strings.HasPrefix(m.Content, "NOT RUN") ||
				m.Name == "web_search" && strings.HasPrefix(m.Content, "ERROR:") {
				l.blocked = true
			}
		}
	}
	return nil
}

func (l *windLookup) done() bool { return l.blocked || l.rounds >= 2 }

func (l *windLookup) issue(answer string) string {
	if l.rounds == 0 {
		return "Call web_search now instead of offering to search."
	}
	return agent.WebAnswerIssue(l.turn, answer)
}

func (l *windLookup) prepare(messages []llm.Message, specs []llm.ToolSpec) ([]llm.Message, []llm.ToolSpec) {
	note := "Run web_search once with 8 results. Use the subject and requested fact in the original language, without guessing the answer, date or website. Clarify only missing essentials."
	if l.rounds > 0 {
		note = "Use the latest primary result showing the requested value. Reply briefly in the user's language. Keep teams and scores in source order. For statistics give the reference year and preserve the measure and provisional status. Never substitute another event or a prediction."
		if l.rounds == 1 {
			note += " Give only the requested value followed by the matching result number in brackets, e.g. [3]. The app supplies its URL."
		} else {
			note += " Cite [source](exact URL)."
		}
		if !l.done() {
			note += " If no result shows the value, try different search terms once or open two relevant results together."
		}
	}
	if l.retry != "" {
		note += " " + l.retry
		if l.rounds > 0 {
			note += " Use one matching result, omit unsupported details. If the value is missing, search with different words while tools are available."
		}
	}
	var available []llm.ToolSpec
	if !l.done() {
		for _, s := range specs {
			if s.Name == "web_search" || s.Name == "web_fetch" || (s.Name == "question" && l.rounds == 0 && l.retry == "") {
				available = append(available, s)
			}
		}
	}
	messages = append([]llm.Message(nil), messages...)
	last := &messages[len(messages)-1]
	if last.Role == "user" {
		last.Content += "\n\n" + note
	} else {
		messages = append(messages, llm.Message{Role: "user", Content: note, ExactOutput: last.ExactOutput, JSONFormat: last.JSONFormat})
	}
	return messages, available
}

// Keep tool ids paired with the results the loop will actually execute.
func (l *windLookup) distinct(calls []llm.ToolCall, available []llm.ToolSpec) []llm.ToolCall {
	keep := calls[:0]
	for _, c := range calls {
		name := c.Function.Name
		if !slices.ContainsFunc(available, func(s llm.ToolSpec) bool { return s.Name == name }) {
			continue
		}
		if name == "question" {
			if len(calls) == 1 && !windSearchOffer(calls) {
				return calls
			}
			continue
		}
		key := agent.DoomSig(name, c.Function.Arguments)
		if l.seen[key] {
			continue
		}
		l.seen[key] = true
		keep = append(keep, c)
		if l.rounds == 0 || len(keep) == 2 {
			break
		}
	}
	return keep
}
