package agent

import (
	"encoding/json"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

// Track only processes launched in this history. A tool call ID belongs to one
// batch, a process ID to the launch and its subsequent bash_output calls.
type pendingCommands map[string]int

var (
	startedProc  = regexp.MustCompile(`^engegat en segon pla amb id (p[0-9]+) \(`)
	detachedProc = regexp.MustCompile(`\[Still running after [0-9]+s \([^\n]*?\), so it was moved to the background as (p[0-9]+): it keeps running`)
	procHeader   = regexp.MustCompile(`^\[(p[0-9]+)\] (?:EN MARXA|ACABAT \(codi (-?[0-9]+)\)) · `)
	procLines    = regexp.MustCompile(`^ · [0-9]+ línies(?:\r?\n|$)`)
)

func newOutcome(c llm.ToolCall, batch int) ToolOutcome {
	name := c.Function.Name
	return ToolOutcome{Call: c, Batch: batch, state: noResult, check: (name == "bash" || name == "bash_background") && esComprovacioCrida(c)}
}

// Read Proc.Describe before any stdout. A terminal result belongs to the
// original launch, even if a later edit or skill read preceded the poll.
func (pending pendingCommands) observe(all []ToolOutcome, i int, out string) (header string) {
	o := &all[i]
	if o.state == notRun {
		return
	}
	out = strings.TrimSpace(out)
	switch o.Call.Function.Name {
	case "bash":
		if o.state != noResult {
			return
		}
		pos := strings.LastIndex(out, "[Still running after ")
		if pos < 0 {
			return
		}
		if m := detachedProc.FindStringSubmatch(out[pos:]); m != nil {
			header = m[0]
			o.process = m[1]
			pending[o.process] = i
		}
		return
	case "bash_background":
		if m := startedProc.FindStringSubmatch(out); m != nil {
			header = m[0] + "…)"
			o.process, o.state = m[1], noResult
			pending[o.process] = i
			return
		}
		// A window capture is not a test result.
		if o.state == returned && o.check {
			o.state = noResult
		}
		return pending.complete(o, o, i, out)
	case "bash_output":
		return pending.poll(all, o, out)
	}
	return
}

func (pending pendingCommands) poll(all []ToolOutcome, o *ToolOutcome, out string) (header string) {
	var args struct{ ID string }
	if json.Unmarshal([]byte(o.Call.Function.Arguments), &args) != nil || args.ID == "" {
		return
	}
	if strings.HasPrefix(out, "(waited ") || strings.HasPrefix(out, "(wait interrupted after ") {
		_, out, _ = strings.Cut(out, "\n")
	}
	m := procHeader.FindStringSubmatch(out)
	if m == nil {
		return
	}
	if args.ID != m[1] {
		o.state = noResult
		return
	}
	idx, ok := pending[args.ID]
	if !ok {
		// Reports outside the current history can fail but cannot
		// retroactively prove that this turn ran a test.
		if m[2] == "" {
			o.state = noResult
		} else if m[2] != "0" {
			o.state = toolFailed
		}
		return
	}
	return pending.complete(&all[idx], o, idx, out)
}

func (pending pendingCommands) complete(launch, o *ToolOutcome, i int, out string) (header string) {
	m := procHeader.FindStringSubmatch(out)
	if m == nil {
		return
	}
	// Process IDs may be reused across a restart. Validate the command as
	// well, including multi-line arguments and the full status delimiter.
	var args struct{ Command string }
	_ = json.Unmarshal([]byte(launch.Call.Function.Arguments), &args)
	after, ok := strings.CutPrefix(out[len(m[0]):], args.Command)
	if !ok || args.Command == "" {
		o.state = noResult
		return
	}
	lines := procLines.FindString(after)
	if lines == "" {
		o.state = noResult
		return
	}
	// Only retain a status header after matching the full launch command.
	header = strings.TrimRight(out[:len(out)-len(after)+len(lines)], "\r\n")
	if m[2] == "" {
		o.state = noResult
		launch.process = m[1]
		pending[m[1]] = i
		return
	}
	delete(pending, m[1])
	launch.process = ""
	o.state = returned
	body := after[len(lines):]
	if m[2] != "0" || body == maskedToolFailure || (launch.check && SemblaFracas(body)) {
		o.state = toolFailed
	} else if body == maskedAction || launch.check && emptyTestRun(launch.Call, body) {
		o.state = noResult
	}
	launch.state = o.state
	trimmed := strings.TrimSpace(body)
	launch.quiet = trimmed == "" || trimmed == "(sense sortida)"
	launch.emptySuite = launch.check && emptySuiteSummary(body)
	return
}
