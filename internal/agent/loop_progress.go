package agent

import (
	"crypto/sha256"
	"strings"

	"gregal/internal/llm"
)

const guideEmptyReply = "No answer or tool request was received. Use the results already present. Do not repeat side effects. Provide the answer, request a necessary tool, or explain what is blocking you."
const guideFailedBatches = "The last three steps failed or returned only information you already have. Stop repeating the same checks. Inspect available tools, inputs and permissions, or use a different approach. Do not repeat denied actions. Explain any blocker."

// A model can issue plausible but non-executable replies, even across a
// budget boundary. Limit each kind until the user actually changes course.
func (l *Loop) checkAnswer(content string) (guide string, stop bool) {
	if strings.TrimSpace(content) == "" {
		stop, l.emptyReply = l.emptyReply, true
		return guideEmptyReply, stop
	}
	if _, found := SenseEinaText(content); found {
		l.textRetries++
		return GuiaEinaText, l.textRetries > 2
	}
	if l.GuiaAnunci && SemblaAnunci(content) {
		stop, l.anunciFet = l.anunciFet, true
		return GuiaAnunciSenseFer, stop
	}
	return "", false
}

// A failed call with a new filename is still a failure. Reading the same
// unchanged file alongside or between failures is not progress either.
// Retain only the most recent response fingerprint per read, and only for
// this turn. A changed answer, including a change back to an older value,
// is fresh evidence.
type readHistory struct {
	entries [32]struct{ request, answer [sha256.Size]byte }
	next    int
}

func (h *readHistory) fresh(c llm.ToolCall, out string) bool {
	name := c.Function.Name
	key := sha256.Sum256([]byte(name + "\x00" + cycleArguments(name, c.Function.Arguments)))
	result := sha256.Sum256([]byte(out))
	for i := range h.entries {
		e := &h.entries[i]
		if e.request == key {
			changed := e.answer != result
			e.answer = result
			return changed
		}
	}
	e := &h.entries[h.next]
	e.request, e.answer = key, result
	h.next = (h.next + 1) % len(h.entries)
	return true
}

func (l *Loop) staleBatch(calls []llm.ToolCall, results []llm.Message) bool {
	h := &l.reads
	stale := len(calls) > 0
	for i, c := range calls {
		o := newOutcome(c, 0)
		o.record(results[i])
		name := c.Function.Name
		if name == "bash_background" || name == "bash_output" {
			one := [1]ToolOutcome{o}
			pendingCommands{}.observe(one[:], 0, results[i].Content)
			o = one[0]
		}
		if o.Failed() || o.state == notRun {
			continue
		}
		read := IsReadOnlyTool(name) || name == "skill" && !IsSkillSave(name, c.Function.Arguments)
		// Looking up a schema changes the menu, not the workspace. A new
		// definition is evidence, while a repeated one is still a read.
		read = read || l.ToolLookup && name == "load_tool"
		if !read || len(results[i].Images) > 0 {
			// A successful action may have changed the workspace. Neither
			// screenshots nor active processes can be compared by caption.
			*h = readHistory{}
			return false
		}
		if h.fresh(c, results[i].Content) {
			stale = false
		}
	}
	return stale
}
