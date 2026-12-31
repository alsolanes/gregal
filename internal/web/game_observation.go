package web

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Hints are for the next decision only. Never copy source into a system
// prompt, count an example as a test or infer the game's actual cadence.
type gameObservation struct {
	clock, gesture bool
	next           string
}

// Recognize a narrow, common expression: a positive constant rate times
// elapsed seconds, immediately converted to whole units. A remainder
// added before the conversion is deliberately outside this pattern.
const secondsRate = `(?:elapsed_?(?:seconds|secs?)|delta_?(?:seconds|secs?)|dt_?(?:seconds|secs?))\s*\*\s*([1-9][0-9]{0,3})(?:\.0+)?[fLd]?`

var wholeUpdates = regexp.MustCompile(`(?i)(?:\(\s*` + secondsRate + `\s*\)\.to(?:Int|Long)\(\)|\b(?:math\.)?(?:floor|trunc|int)\(\s*` + secondsRate + `\s*\))`)

func clockExample(src string) string {
	if len(src) > 128<<10 || !strings.Contains(src, "*") {
		return ""
	}
	for line := range strings.SplitSeq(src, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.ContainsAny(line, "\x60\"'") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "//") {
			continue
		}
		line, _, _ = strings.Cut(line, "//")
		line, _, _ = strings.Cut(line, "#")
		m := wholeUpdates.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		rate, err := strconv.Atoi(m[1] + m[2])
		if err != nil {
			continue
		}
		for _, hz := range []int{4, 10, 60} {
			pieces := 10 * hz * (rate / hz)
			if pieces != 10*rate {
				return fmt.Sprintf("\n[Clock arithmetic example only. With %d units per second and no remainder, truncating each of %d updates of 1/%d second gives %d units in total. Converting 10 seconds once gives %d. Check the real state transition over equal durations in many short steps vs one long step. If time is lost, accumulate the fraction or derive elapsed time from a stable origin. Check save and resume. This is not a test result.]", rate, 10*hz, hz, pieces, 10*rate)
			}
		}
	}
	return ""
}

// Consider only code already supplied to the model by authorized tools.
func (c *codeReview) playObservation(o agent.Execucio, a reviewArgs, exit string) {
	if !c.gameScene() {
		return
	}
	switch o.Call.Function.Name {
	case "bash":
		if exit == "0" && o.DeviceInput && !o.DeviceCapture && adbInput.MatchString(strings.TrimSpace(a.Command)) {
			c.play.tapped()
		}
	case "write", "edit", "patch":
		if o.Outcome().HasResult() {
			c.play.timing(a)
		}
	case "read":
		if o.Outcome().HasResult() {
			c.play.timing(reviewArgs{Path: a.Path, Content: o.Sortida})
		}
	}
}

func (g *gameObservation) timing(a reviewArgs) {
	if g.clock {
		return
	}
	switch strings.ToLower(filepath.Ext(a.Path)) {
	case ".kt", ".kts", ".cs", ".swift", ".ts", ".js", ".tsx", ".jsx", ".py", ".gd", ".dart":
	default:
		return
	}
	hint := clockExample(a.Content)
	if hint == "" {
		hint = clockExample(a.NewString)
	}
	for _, change := range a.Edits {
		if hint != "" {
			break
		}
		hint = clockExample(change.New)
	}
	if hint != "" {
		g.clock = true
		g.next += hint
	}
}

func (g *gameObservation) tapped() {
	if g.gesture {
		return
	}
	g.gesture = true
	g.next += "\n[The command records an input, not a visible result. A separate model step can miss a short action. For the next permitted gameplay gesture on a test emulator, request the frames in that same shell call. Pattern only: adb -s SERIAL exec-out screencap -p > before.png && adb -s SERIAL shell input tap X Y && sleep 0.6 && adb -s SERIAL exec-out screencap -p > during.png. Use the actual authorized serial, measured coordinates on the object, a delay within the action and fresh project filenames. Follow capture, read and write permissions. Never repeat a consequential action to get evidence.]"
}

func (g *gameObservation) remind(h []llm.Message) {
	if last := len(h) - 1; last >= 0 && g.next != "" && h[last].Role == "tool" {
		h[last].Content += g.next
		g.next = ""
	}
}
