package agent

import (
	"fmt"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

// A tool request alone proves nothing. Pair results within the same batch:
// providers may reuse call IDs in later steps, or return results out of order.
type ToolOutcome struct {
	Call       llm.ToolCall
	Batch      int
	state      string
	check      bool
	quiet      bool
	emptySuite bool
	paired     bool
	process    string
}

const (
	noResult   = "unconfirmed"
	notRun     = "not run"
	toolFailed = "failed"
	returned   = "result received"
)

func notExecuted(out string) bool {
	for _, prefix := range []string{"REPEATED TOOL CALL:", "INTERRUPTED:", "NOT EXECUTED", "NOT RUN", "TOOL NOT RUN:", "TOOL BLOCKED", "TOOL DENIED", "EINA BLOQUEJADA", "BLOCKED:", "DEFERRED:", "SKIPPED:", "CANCELLED:"} {
		if strings.HasPrefix(out, prefix) {
			return true
		}
	}
	return false
}

func (o ToolOutcome) HasResult() bool { return o.state == returned }
func (o ToolOutcome) Failed() bool    { return o.state == toolFailed }
func (o ToolOutcome) IsCheck() bool   { return o.check }

// AwaitingProcess reports a detached command with no matching exit yet.
func (o ToolOutcome) AwaitingProcess() bool { return o.process != "" }

func unfinishedCommand(out string) bool {
	return strings.Contains(out, "[Still running after ") || procesEnMarxa(out)
}

func turnOutcomes(hist []llm.Message) []ToolOutcome { return ToolOutcomes(turnMessages(hist)) }

func turnMessages(hist []llm.Message) []llm.Message {
	// A user message after a completed assistant reply starts a new exchange.
	// Budget reminders between tool calls also have role user.
	seenUser := false
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].Role == "user" {
			seenUser = true
		}
		if seenUser && hist[i].Role == "assistant" && len(hist[i].ToolCalls) == 0 {
			hist = hist[i+1:]
			break
		}
	}
	return hist
}

// ToolOutcomes pairs calls with their results in the supplied history.
// Missing results, masked output and running jobs cannot verify a change.
func ToolOutcomes(hist []llm.Message) []ToolOutcome {
	return toolOutcomes(hist, nil)
}

// Capture process links at the time of each result. A later poll updates
// the launch in place and would otherwise erase its original pending state.
func toolOutcomes(hist []llm.Message, processMasks map[int]string) []ToolOutcome {
	var outcomes []ToolOutcome
	pending := pendingCommands{}
	batch := 0
	for index, m := range hist {
		switch m.Role {
		case "assistant":
			batch = len(outcomes)
			for _, c := range m.ToolCalls {
				outcomes = append(outcomes, newOutcome(c, batch))
			}
		case "tool":
			for i := batch; i < len(outcomes); i++ {
				item := &outcomes[i]
				if item.paired || item.Call.ID != m.ToolCallID || (m.Name != "" && item.Call.Function.Name != m.Name) {
					continue
				}
				item.paired = true
				item.record(m)
				header := pending.observe(outcomes, i, m.Content)
				if processMasks != nil {
					if header != "" {
						note := maskedAction
						if item.Failed() {
							note = maskedToolFailure
						}
						processMasks[index] = header + "\n" + note
					} else if item.Failed() && item.Call.Function.Name == "bash_output" {
						processMasks[index] = maskedToolFailure
					}
				}
				break
			}
		}
	}
	return outcomes
}

// Keep evidence guidance independent of tool arguments and untrusted output.
func summarizeOutcomes(hist []llm.Message) (failed, unconfirmed, editBatch, checkBatch, failedBatch int, failedChecks map[string]int) {
	editBatch, checkBatch, failedBatch = -1, -1, -1
	failedChecks = make(map[string]int)
	for _, item := range turnOutcomes(hist) {
		switch item.state {
		case toolFailed:
			failed++
			if item.check {
				failedBatch = item.Batch
				failedChecks[checkCommand(item.Call)] = item.Batch
			}
		case noResult, notRun:
			unconfirmed++
		case returned:
			if item.check {
				checkBatch = item.Batch
				cmd := checkCommand(item.Call)
				if previous, ok := failedChecks[cmd]; ok && previous < item.Batch {
					delete(failedChecks, cmd)
				}
			}
			if item.Call.Function.Name == "edit" || item.Call.Function.Name == "write" || item.Call.Function.Name == "patch" {
				editBatch = item.Batch
			}
		}
	}
	return
}

func synthesisEvidence(hist []llm.Message) string {
	failed, unconfirmed, editBatch, checkBatch, failedBatch, failedChecks := summarizeOutcomes(hist)
	edited := editBatch >= 0 && checkBatch <= editBatch
	if failed == 0 && unconfirmed == 0 && !edited {
		return ""
	}
	var b strings.Builder
	b.WriteString("Before answering, reconcile the tool results with the latest request. ")
	if failed+unconfirmed > 0 {
		fmt.Fprintf(&b, "%d calls showed failures and %d were not run or lack confirmation. Account for successful retries. Mention only unresolved issues that affect the user. ", failed, unconfirmed)
	}
	switch {
	case failedBatch > editBatch && failedBatch >= checkBatch:
		b.WriteString("A verification command ran and reported a failure. It was attempted, not skipped. State the failing check and the concrete discrepancy. ")
	case edited:
		b.WriteString("No completed command check is evident after the last file edit. Do not present earlier tests as verifying that edit. ")
	case checkBatch > failedBatch && failedBatch >= 0:
		if len(failedChecks) > 0 {
			b.WriteString("An earlier failing command was not rerun successfully. A different passing command cannot clear that failure. ")
		} else {
			b.WriteString("The same check was rerun without a detected failure. Report the latest result with the exact pass count if provided and the scope tested. Attribute totals to the package or suite, not a previously failing case. ")
		}
	}
	return b.String() + "Do not quote these internal counts.\n\n"
}

var simpleToolName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,48}$`)

func partialActivity(hist []llm.Message, ca bool) string {
	var entries []string
	counts := map[string]int{}
	for _, item := range turnOutcomes(hist) {
		name := item.Call.Function.Name
		if !simpleToolName.MatchString(name) {
			name = "tool"
		}
		if item.check {
			if ca {
				name = "comprovació"
			} else {
				name = "check"
			}
		}
		label := item.activityLabel(ca)
		entry := name + " · " + label
		if counts[entry] == 0 {
			entries = append(entries, entry)
		}
		counts[entry]++
	}
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	if ca {
		b.WriteString("\nActivitat del torn\n")
	} else {
		b.WriteString("\nTurn activity\n")
	}
	if len(entries) > 10 {
		fmt.Fprintf(&b, "- … (+%d)\n", len(entries)-10)
		entries = entries[len(entries)-10:]
	}
	for _, entry := range entries {
		fmt.Fprintf(&b, "- %s", entry)
		if counts[entry] > 1 {
			fmt.Fprintf(&b, " × %d", counts[entry])
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func (item *ToolOutcome) inconclusive(text string, images int) bool {
	return jaPodada(text) || ((text == "" || (text == "(sense sortida)" && !item.check)) && images == 0)
}

// Outcome classifies a completed call using the same rules as transcript review.
func (r Execucio) Outcome() ToolOutcome {
	item := newOutcome(r.Call, 0)
	item.record(llm.Message{Content: r.Sortida, Images: r.Imatges})
	return item
}

func (item *ToolOutcome) record(m llm.Message) {
	text := strings.TrimSpace(m.Content)
	item.quiet = text == "(sense sortida)"
	switch {
	case notExecuted(text):
		item.state = notRun
	case (item.Call.Function.Name == "bash" || item.Call.Function.Name == "bash_output") && unfinishedCommand(text):
		item.state = noResult
	case item.Call.Function.Name == "app" && strings.Contains(text, "did NOT come up"):
		item.state = toolFailed
	case strings.HasPrefix(text, "ERROR:") || (item.check && SemblaFracas(text)):
		item.state = toolFailed
	case (item.check && emptyTestRun(item.Call, text)) || item.inconclusive(text, len(m.Images)): // inconclusive
	default:
		item.state = returned
		item.emptySuite = item.check && emptySuiteSummary(text)
	}
}

func (item ToolOutcome) activityLabel(ca bool) string {
	if ca {
		switch item.state {
		case toolFailed:
			return "error"
		case notRun:
			return "sense executar"
		case noResult:
			return "sense confirmar"
		case returned:
			return "resultat rebut"
		}
	}
	return item.state
}
