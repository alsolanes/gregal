package web

import (
	"regexp"
	"strings"
)

var (
	emulatorSerial = regexp.MustCompile(` -s emulator-\d+ $`)
	appStart       = regexp.MustCompile("^" + adbCommand + `shell am start (?:-W )?-n ([\w.]+)/[\w.]+(?:\s*>\s*/dev/null)?$`)
	listingAPK     = regexp.MustCompile(`^ls -lh? [\w./-]+\.apk$`)
)

// Observe a restart explicitly issued by the model on the same named
// emulator and package. Never run a command here. Only a matched pair
// of captures can be attached without a separate subsequent read.
func reloadPaths(command string) (before, after string) {
	parts := strings.Split(command, "&&")
	if !sameDevice(parts) {
		return "", ""
	}
	var steps []string
	for _, part := range parts {
		step := strings.TrimSpace(part)
		if !adbWait.MatchString(step) && !adbDeviceSize.MatchString(step) {
			steps = append(steps, step)
		}
	}
	if len(steps) < 3 || !emulatorSerial.MatchString(adbPrefix.FindString(steps[0])) {
		return "", ""
	}
	if m := adbFrame.FindStringSubmatch(steps[0]); len(m) == 2 {
		before, steps = m[1], steps[1:]
	} else if steps[0] == adbPrefix.FindString(steps[0])+"shell input keyevent KEYCODE_HOME" {
		// A background/restore check is only eligible for explicit read_image.
		steps = steps[1:]
	}
	after = reloadedFrame(steps)
	if after == "" || after == before {
		return "", ""
	}
	return before, after
}

func reloadedFrame(steps []string) string {
	if len(steps) < 3 || len(steps) > 4 {
		return ""
	}
	stop := adbForceStop.FindStringSubmatch(steps[0])
	start := appStart.FindStringSubmatch(steps[1])
	frame := adbFrame.FindStringSubmatch(steps[2])
	if len(stop) != 2 || len(start) != 2 || start[1] != stop[1] || len(frame) != 2 {
		return ""
	}
	if len(steps) == 4 && !inspectShot(steps[3], frame[1]) && !listingAPK.MatchString(steps[3]) {
		return ""
	}
	return frame[1]
}

const reloadPrompt = "Compare the first view immediately before restart with the second after launch. Check visible values, position and any pending action. Report exactly what persisted or changed. A launch alone does not establish save fidelity."

// Some runs collect motion, the settled state and a restart in one request.
// Split at the stop and require each half to match its normal strict grammar.
func gestureAndRestart(command string) []string {
	steps := strings.Split(command, "&&")
	if !sameDevice(steps) || !captureGesture(strings.TrimSpace(steps[0])) {
		return nil
	}
	for i, s := range steps {
		if !adbForceStop.MatchString(strings.TrimSpace(s)) {
			continue
		}
		paths, before := playtestPaths(strings.Join(steps[:i], "&&"))
		_, after := reloadPaths(strings.Join(steps[i:], "&&"))
		if !before && len(paths) > 0 && after != "" {
			return append(paths, after)
		}
		break
	}
	return nil
}
