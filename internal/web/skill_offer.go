package web

import (
	"regexp"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/transcript"
)

var unfinishedSkill = regexp.MustCompile("(?i)(blocked:|no he pogut|no s’ha pogut|no s'ha pogut|no puc|encara falta|pendent de|i couldn't|i could not|unable to|cannot complete|still failing|not completed)")

// The live reply may offer a draft. Never persist a second copy of the
// conversation or pass tool arguments, results or reasoning to the editor.
func (s *Server) skillOffer(msg, reply string, work *llm.MessageWork, hist []llm.Message) string {
	if work == nil || work.Total < 5 || work.Total != len(work.Steps) || strings.TrimSpace(msg) == "" || len(strings.TrimSpace(reply)) < 40 || unfinishedSkill.MatchString(reply) {
		return ""
	}
	steps := reusableSteps(work)
	if len(steps) == 0 || outstandingWindTests(agent.ToolOutcomes(hist)) {
		return ""
	}
	opts := s.redactOptions(true)
	return s.tr("Generalitza aquest procediment i explica com verificar-lo. Omet dades personals i secrets.", "Generalize this procedure and explain how to verify it. Omit personal data and secrets.") +
		"\n\n" + trimTrace(transcript.Redact(msg, opts), 1000) + "\n" + strings.Join(steps, " → ") + "\n" + trimTrace(transcript.Redact(reply, opts), 3000)
}

func reusableSteps(work *llm.MessageWork) []string {
	seen := map[string]bool{}
	failed := map[string]bool{}
	var steps []string
	recovered := false
	for _, step := range work.Steps {
		name := step.Tool
		if !offerTool(name) {
			return nil
		}
		if step.Failed {
			failed[name] = true
			continue
		}
		if failed[name] {
			recovered = true
			delete(failed, name)
		}
		seen[name] = true
		if len(steps) < 16 && (len(steps) == 0 || steps[len(steps)-1] != name) {
			steps = append(steps, name)
		}
	}
	if len(failed) > 0 || len(seen) < 2 || (!recovered && len(seen) < 3 && work.Total < 8) {
		return nil
	}
	return steps
}

func offerTool(name string) bool {
	return !windTraceSecret(name) && name != "skill" && name != "skills" && name != "" && len(name) <= 48
}
