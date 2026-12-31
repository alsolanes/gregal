package agent

import (
	"fmt"
	"regexp"
	"strings"
)

// Only warn about uncomplicated increments of a declared Float clock,
// or a direct save in an update method. These are inspection prompts.
// We do not know the actual update rate or the storage implementation.
var (
	ktClockField = regexp.MustCompile(`\b(?:val|var)\s+((?i:(?:game|sim|clock|world|total|elapsed)(?:time)?(?:minutes|hours|seconds|millis|days|time)))\s*:\s*Float\b`)
	ktClockAdd   = regexp.MustCompile(`^\s*(?:this\.)?(` + ktNumberName + `)\s*(?:\+=|=\s*(?:` + ktNumberName + `\.)?(` + ktNumberName + `)\s*\+)\s*(?i:(?:delta|elapsed|step|dt|game|sim|tick|added)(?:minutes|seconds|millis|hours|days|time|ms)?)\s*[,;]?\s*$`)
	ktTick       = regexp.MustCompile(`(?m)\bfun\s+(?:tick|doFrame|onFrame|renderFrame|updateFrame|simulationStep|onDraw)\s*\([^()]*\)\s*(?::\s*Unit\s*)?\{\s*$`)
	ktSave       = regexp.MustCompile(`^\s*(?:(?:[a-zA-Z0-9_]*(?i:serializer|storage|store|persistence|repository|saver|prefs|progress))\s*\.\s*(?:save|persist|writeSnapshot)|saveGame|saveState|persistGame)\s*\(`)
	ktGuard      = regexp.MustCompile(`\b(?:if|for|when|while|else|try|return)\b|[{}]`)
	ktNoStep     = regexp.MustCompile(`^\s*if\s*\(\s*(?:dt|elapsed|delta)(?:Ms|Seconds|Millis)?\s*(?:<=|==|<)\s*0[Lf]?\s*\)\s*return\s*$`)
)

func kotlinLoopHint(raw []byte, changes []string) string {
	if len(raw) > 128<<10 || len(changes) == 0 {
		return ""
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !ktClockField.MatchString(src) && !ktTick.MatchString(src) {
		return ""
	}
	spans := changedFragments([]byte(src), changes, "")
	if len(spans) == 0 {
		return ""
	}
	clean := ktNumericCode(src)
	fields := map[string]bool{}
	for _, m := range ktClockField.FindAllStringSubmatch(clean, 32) {
		fields[m[1]] = true
	}
	return ktLoopNote(clean, spans, fields)
}

func ktLoopNote(code string, spans [][2]int, fields map[string]bool) string {
	inTick := false
	lineNo, end := 0, 0
	for line := range strings.SplitSeq(code, "\n") {
		start := end
		lineNo++
		end += len(line) + 1
		if ktTick.MatchString(line) {
			inTick = true
			continue
		}
		if inTick && ktGuard.MatchString(line) && !ktNoStep.MatchString(line) {
			inTick = false
		}
		trimmed := strings.TrimSpace(line)
		first := start + strings.Index(line, trimmed)
		if trimmed == "" || !withinEdit(spans, first, first+len(trimmed)) {
			continue
		}
		if inTick && ktSave.MatchString(line) {
			return fmt.Sprintf("Kotlin line %d: check the save called from the update loop. If this writes to disk each tick, checkpoint the timestamp, progress and balances together on transitions and lifecycle changes. Keep I/O off the drawing path. Verify an interrupted action resumes and applies its effects once.", lineNo)
		}
		m := ktClockAdd.FindStringSubmatch(line)
		if m != nil && fields[m[1]] && (m[2] == "" || m[1] == m[2]) {
			return fmt.Sprintf("Kotlin line %d: check repeated small increments of a Float clock. Example only: starting at 43200, adding 0.05f 12000 times advances by 609.375 instead of 600. Compare many ticks with one long update late in a session. Use integer elapsed units plus a saved remainder or derive progress from the original start and duration.", lineNo)
		}
	}
	return ""
}
