package agent

import (
	"encoding/json"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

var changeUI = regexp.MustCompile(`(?i)\b(fes|posa|afegeix|mou|canvia|arregla|implementa|crea|move|add|fix|change|create|make|implement|haz|pon|cambia|añade)\b`)
var uiElement = regexp.MustCompile(`(?i)(\b(button|icon|screen|toolbar|sidebar|barra|pantalla|icona|icono|botón)\b|botó|al costat|next to|al lado|[+])`)

// FocusHint applies only to a short UI edit or an explicit handoff.
// The requesting client is a tie breaker, never a workspace permission.
func FocusHint(mode, task string, android bool) string {
	if mode != ModeCode && mode != ModeAutonomous {
		return ""
	}
	task, _, _ = strings.Cut(task, "\n\n[")
	task = strings.TrimSpace(task)
	if strings.HasPrefix(task, "Continua des del resum anterior") || strings.HasPrefix(task, "Resume from the previous summary") {
		return "Use the previous handoff. Check the named location against current files, then continue the pending work without repeating discovery."
	}
	if len(task) > 360 || !changeUI.MatchString(task) || !uiElement.MatchString(task) {
		return ""
	}
	hint := "Stay in the requested client. First match the literal feature name (including localized names) in filenames and symbols. Read its component and test together. Confirm the parent view and data match the request before editing. If several views match, prefer the existing control on the main screen over adding another in a sheet or menu unless requested. Stay in that feature. Once located, edit now. Preserve accessibility. Check new imports and verify the changed code and tests. If a check lacks SDK or dependencies, check the configured paths once, run available checks and report the gap. Do not search the host or retry unchanged builds."
	if android {
		hint = "This request comes from Android. If the target is unspecified and this repo includes Android, start there. " + hint
	}
	return hint
}

type discovery struct {
	enabled bool
	reads   int
	seen    map[string]string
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
		if (!strings.HasPrefix(cmd, "grep ") && !strings.HasPrefix(cmd, "rg ")) || strings.ContainsAny(cmd, ";&|\n\r<>$`") {
			return ""
		}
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
	for _, r := range res {
		key := inspection(r.Call)
		if key == "" {
			d.seen = nil
			d.reads = 0
			return ""
		}
		if r.Call.ID == "" || strings.HasPrefix(r.Sortida, "ERROR:") {
			continue
		}
		if d.seen == nil {
			d.seen = make(map[string]string)
		}
		d.seen[key] = r.Call.ID
		d.reads++
	}
	if d.reads >= 6 {
		d.reads = 0
		return "Stop broad discovery. Use the paths and symbols already found. If ready, edit now and verify. Otherwise identify the exact missing fact and make one targeted check."
	}
	return ""
}

// Do not suppress a call if compaction removed its result or the batch
// could change the workspace. Keep approval and policy decisions intact.
func (d *discovery) filter(hist []llm.Message, calls []llm.ToolCall, plans []CallPlan) {
	if len(d.seen) == 0 {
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
				plans[i] = CallPlan{Fixed: "REPEATED TOOL CALL: use the result already in context. Edit the located code or narrow the query to a missing detail.", Reason: "repetida"}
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
