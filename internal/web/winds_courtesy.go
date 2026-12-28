package web

import (
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Leave the actual conversation with the wind, including its tone. A pure
// greeting does not warrant a separate title, memory scan or referral. An
// answer like "yes" may confirm a task, so use the in-conversation rules.
func windCourtesy(text string) bool {
	if len(text) > 120 || strings.ContainsAny(text, "\r\n") {
		return false
	}
	clauses := strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(",.!?;…", r) })
	any := false
	for _, part := range clauses {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if _, ok := agent.SmallTalkFor(part, "", true, false); !ok {
			return false
		}
		any = true
	}
	return any
}

func lastWindCourtesy(messages []llm.Message) bool {
	for i := len(messages) - 1; i >= 0; i-- {
		m := messages[i]
		if m.Role == "user" && m.Kind == "" {
			return len(m.Images) == 0 && windCourtesy(m.Content)
		}
	}
	return false
}
