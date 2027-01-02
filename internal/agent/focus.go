package agent

import (
	"encoding/json"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

func codeWork(mode string) bool {
	return mode == ModeCode || mode == ModeAutonomous || mode == ModeDebug
}

func retryOnly(s string) bool {
	switch strings.Trim(strings.ToLower(strings.TrimSpace(SenseMapa(s))), ".!… ") {
	case "torna a intentar-ho", "torna-ho a intentar", "torna a provar-ho", "torna-ho a provar", "continua", "segueix", "retry", "try again", "continue", "inténtalo de nuevo", "vuelve a intentarlo", "continúa",
		"continua des del resum anterior", "resume from the previous summary",
		"continua des del resum anterior. comprova l’estat actual i acaba la feina pendent",
		"resume from the previous summary. verify the current state and finish the pending work":
		return true
	}
	return false
}

// CodeObjective is for routing and hints only. Never replay a previous action
// or use its permissions. A new user constraint ends the retry chain.
func CodeObjective(mode, task string, hist []llm.Message) string {
	if !codeWork(mode) || !retryOnly(task) {
		return task
	}
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].Role != "user" {
			continue
		}
		s := strings.TrimSpace(SenseMapa(hist[i].Content))
		if strings.HasPrefix(s, task+"\n\n["+resumeLead) {
			continue
		}
		if s != "" && !retryOnly(s) {
			return s
		}
	}
	return task
}

const resumeLead = "Resume the last concrete user request above. "

// Keep reusable guidance in the stable prefix. A prior user request
// belongs in the user turn only, never in the system prompt.
const projectGuide = "Follow repository conventions. Scope work by the request and actual dependencies. Preserve unrelated work. Check definitions, callers and tests together. Reproduce bugs locally where feasible. After changes, review the diff and batch relevant tests. Cover affected consumers and required checks. Report verification gaps."

func (t *Torn) startFocus() {
	if !codeWork(t.o.Mode) {
		return
	}
	t.focus.enabled = true
	// Read-only investigations may intentionally poll for changes. Preserve
	// the result-based cycle detector unless the user requested edits.
	objective := CodeObjective(t.o.Mode, t.o.Tasca, t.Hist)
	t.focus.allowRepeat = !scoutImplementar.MatchString(VisualTaskText(objective))
	if prompt := t.o.SysPrompt; prompt != nil {
		t.o.SysPrompt = func() string { return strings.TrimSpace(prompt() + "\n\n" + projectGuide) }
	}
	n := len(t.Hist)
	if n == 0 || t.Hist[n-1].Role != "user" || !retryOnly(t.o.Tasca) {
		return
	}
	lead := resumeLead + "Respect later constraints. Recheck prerequisites and current progress. Ask if the task is missing."
	if objective != t.o.Tasca && len(objective) <= 360 {
		q, _ := json.Marshal(objective)
		lead += " Original request: " + string(q) + "."
	}
	t.Hist[n-1].Content += "\n\n[" + lead + "]"
}

type discovery struct {
	allowRepeat bool
	enabled     bool
	reads       int
	stale       int
	last        *readHistory
	seen        map[string]string
}

var shellSpace = regexp.MustCompile(`[ \t]+`)
var simpleRead = regexp.MustCompile(`^(grep|rg|cat|head|tail)[ \t]+`)
var scanCommand = regexp.MustCompile(`(^|[;&|]\s*)(grep|rg|cat|head|tail|ls|find|sed|wc|git (log|status|show|diff|grep|ls-files))\s`)

// Compound commands count for guidance only. Never suppress their execution.
func scanning(c llm.ToolCall) bool {
	if c.Function.Name != "bash" {
		return false
	}
	var a struct{ Command string }
	return json.Unmarshal([]byte(c.Function.Arguments), &a) == nil && scanCommand.MatchString(strings.TrimSpace(a.Command))
}

func simpleInspection(cmd string) bool {
	return simpleRead.MatchString(cmd) && !strings.ContainsAny(cmd, ";&|\n\r<>$`\\") && !strings.Contains(cmd, "--pre")
}

func inspection(c llm.ToolCall) string {
	var args map[string]any
	if json.Unmarshal([]byte(c.Function.Arguments), &args) != nil || args == nil {
		return ""
	}
	switch c.Function.Name {
	case "read", "grep", "glob":
	case "bash":
		cmd, _ := args["command"].(string)
		cmd = strings.Trim(cmd, " \t")
		if !simpleInspection(cmd) {
			return ""
		}
		if !strings.ContainsAny(cmd, "'\"") {
			cmd = shellSpace.ReplaceAllString(cmd, " ")
		}
		args["command"] = cmd
	default:
		return ""
	}
	b, _ := json.Marshal(args)
	return c.Function.Name + string(b)
}

func (d *discovery) observe(res []Execucio) string {
	if !d.enabled {
		return ""
	}
	d.recordBatch(res)
	if d.stale >= 3 {
		d.stale = 0
		d.reads = 0
		return "Repeated searches have not advanced the task. Recheck the requested outcome. Use existing evidence, try a different hypothesis or explain the specific blocker."
	}
	if d.reads >= 10 {
		d.reads = 0
		return "Use the evidence gathered. Identify the next unresolved requirement and target only the checks needed for it."
	}
	return ""
}

// Do not suppress a call if compaction removed its result or the batch
// could change the workspace. Keep approval and policy decisions intact.
func (d *discovery) filter(hist []llm.Message, calls []llm.ToolCall, plans []CallPlan) {
	if d.allowRepeat || len(d.seen) == 0 {
		return
	}
	for _, c := range calls {
		if inspection(c) == "" {
			d.seen = nil
			return
		}
	}
	for i, c := range calls {
		id := d.seen[inspection(c)]
		if id == "" || !reusablePlan(plans[i]) {
			continue
		}
		for j := len(hist) - 1; j >= 0 && j >= len(hist)-32; j-- {
			if hist[j].Role == "tool" && hist[j].ToolCallID == id && hist[j].Content != "" && !jaPodada(hist[j].Content) {
				plans[i] = CallPlan{Fixed: "REPEATED TOOL CALL: use the result already in context. Narrow the query if a detail is missing.", Reason: "repetida"}
				break
			}
		}
	}
}

func reusablePlan(plan CallPlan) bool {
	return plan.Fixed == "" && !plan.Ask && !plan.ForceAsk && !plan.Persona
}

// StopReason returns a stable code for incomplete turns only.
func (t *Torn) StopReason() string {
	if !t.esgotat {
		return ""
	}
	if t.stopReason == "" {
		return "steps"
	}
	return t.stopReason
}
func budgetStop(msg string) string {
	if strings.Contains(msg, "temps") {
		return "time"
	}
	if strings.Contains(msg, "eines") {
		return "tool_limit"
	}
	return "cost"
}

// Mask in batches to keep the cached prefix stable between reclamations.
// Only completed tool batches are eligible. No summarizer call is needed.
func (d *discovery) lighten(hist []llm.Message) []llm.Message {
	if !d.enabled {
		return hist
	}
	limit, keep := 96<<10, KeepRecentToolOutputs
	var searches map[string]bool
	eligible := func(i int) bool {
		m := hist[i]
		return discoveryOutput(m, searches[m.ToolCallID])
	}
	for i := len(hist) - 1; i >= 0; i-- {
		m := hist[i]
		if m.Role != "tool" {
			continue
		}
		keep--
		if keep >= 0 || len(m.Content) <= MaskMinChars || jaPodada(m.Content) {
			continue
		}
		if m.Name == "bash" && searches == nil {
			searches = shellSearches(hist)
		}
		if !eligible(i) {
			continue
		}
		limit -= len(m.Content)
		if limit <= 0 {
			out, _ := pruneToolOutputsIf(hist, KeepRecentToolOutputs, callsByResult(hist), eligible)
			return out
		}
	}
	return hist
}

func shellSearches(hist []llm.Message) map[string]bool {
	out := make(map[string]bool)
	for _, m := range hist {
		for _, c := range m.ToolCalls {
			if c.Function.Name == "bash" && bashSearch(c) && inspection(c) != "" {
				out[c.ID] = true
			}
		}
	}
	return out
}

func discoveryOutput(m llm.Message, search bool) bool {
	return (search || m.Name == "grep" || m.Name == "glob" || m.Name == "read") && len(m.Images) == 0 && !strings.HasPrefix(m.Content, "ERROR:") && !strings.Contains(m.Content, capExtern)
}

// Bound noisy searches at insertion time. Preserve explicit file reads,
// build diagnostics, external data markers and the original UI events.
func (d *discovery) output(r Execucio) string {
	s := r.Sortida
	if !d.enabled || len(s) < 8192 || strings.HasPrefix(s, "ERROR:") || strings.Contains(s, capExtern) {
		return s
	}
	switch r.Call.Function.Name {
	case "grep", "glob":
	case "bash":
		if key := inspection(r.Call); key == "" || !bashSearch(r.Call) {
			return s
		}
	default:
		return s
	}
	rs := []rune(s)
	if len(rs) <= 8192 {
		return s
	}
	return string(rs[:6144]) + "\n[Middle omitted. Narrow the search or read a specific range.]\n" + string(rs[len(rs)-2048:])
}

func bashSearch(c llm.ToolCall) bool {
	var a struct{ Command string }
	if json.Unmarshal([]byte(c.Function.Arguments), &a) != nil {
		return false
	}
	fields := strings.Fields(a.Command)
	return len(fields) > 0 && (fields[0] == "grep" || fields[0] == "rg")
}

// A batch makes progress if any inspection supplies new evidence. Distinct
// requests can legitimately produce identical text, and a file may revert.
func (d *discovery) recordBatch(res []Execucio) {
	if len(res) == 0 {
		return
	}
	fresh, freshRead, dirty := false, false, false
	for _, r := range res {
		key := inspection(r.Call)
		if r.Diff != "" || len(r.Imatges) > 0 || key == "" && !scanning(r.Call) {
			d.seen, d.last = nil, nil
			d.reads, d.stale = 0, 0
			return
		}
		if key == "" {
			dirty = true
			d.seen = nil
		}
		// An older result must not stand in for a newer observation that
		// was truncated, failed or cannot be matched back to the transcript.
		delete(d.seen, key)
		if !r.Outcome().HasResult() || r.CommandExit != nil && *r.CommandExit != 0 {
			continue
		}
		if d.last == nil {
			d.last = &readHistory{}
		}
		if d.last.fresh(r.Call, r.Sortida) {
			fresh = true
			freshRead = freshRead || r.Call.Function.Name == "read"
		}
		if dirty || r.Call.ID == "" || len(r.Sortida) > 8192 {
			continue
		}
		if d.seen == nil {
			d.seen = make(map[string]string)
		}
		d.seen[key] = r.Call.ID
	}
	if fresh {
		d.stale = 0
	} else {
		d.stale++
	}
	if freshRead {
		d.reads = 0
	} else {
		d.reads++
	}
}
