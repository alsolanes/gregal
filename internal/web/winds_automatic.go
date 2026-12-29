package web

import (
	"strings"

	"gregal/internal/companion"
	"gregal/internal/jobs"
	"gregal/internal/llm"
)

func automaticKind(source string) string {
	switch source {
	case "job", avuiPrepSource, "remind", "heartbeat", "responsabilitat", curiositySource, localSourceName:
		return "auto-" + source
	}
	return ""
}

// Older chat files did not store the origin. Only use matching notice IDs
// from this account and thread, never the wording or order of replies.
func restoreAutomaticKinds(thread string, messages []llm.Message, notices []windNovetat) {
	kinds := make(map[string]string)
	for _, n := range notices {
		if n.MessageID != "" && n.Session == thread && isWindSessionOf(n.Wind, thread) {
			if k := automaticKind(n.Source); k != "" {
				kinds[n.MessageID] = k
			}
		}
	}
	for i, m := range messages {
		if m.Role == "assistant" && m.Kind == "" {
			messages[i].Kind = kinds[m.ID]
		}
	}
}

// Compare full outputs, never truncated notification previews. A scheduled
// status report is allowed to repeat. This only applies to change-only jobs.
func (s *Server) repeatedWindAlert(job jobs.Job, out string) bool {
	if job.ID == "" {
		return false
	}
	notices := visibleNovetats(s, loadNovetats(s))
	for i := len(notices) - 1; i >= 0; i-- {
		n := notices[i]
		if n.Source != "job" || n.Wind != job.Wind || n.Job != job.ID {
			continue
		}
		if n.MessageID == "" || !isWindSessionOf(job.Wind, n.Session) {
			return false
		}
		h := windHistoryFor(s, n.Session)
		h.mu.Lock()
		defer h.mu.Unlock()
		for _, m := range h.messages {
			if m.ID == n.MessageID && m.Role == "assistant" {
				return strings.TrimSpace(m.Content) == out
			}
		}
		return false
	}
	return false
}

func conciseNotice(raw string) string {
	if companion.EmptyWindNote(raw) || jobOutputSilent(raw) {
		return ""
	}
	text := strings.TrimSpace(raw)
	if strings.Contains(text, "```") || strings.Contains(text, "~~~") {
		return text
	}
	lines := strings.Split(text, "\n")
	kept := lines[:0]
	prev := ""
	for _, line := range lines {
		current := strings.TrimSpace(line)
		if current == prev && len(current) >= 12 && !strings.Contains(current, "|") {
			continue
		}
		kept = append(kept, line)
		prev = current
	}
	return strings.Join(kept, "\n")
}
