package web

import (
	"fmt"
	"image"
	"regexp"
	"strconv"
	"strings"
)

// These are descriptions of explicit commands, never authorization to
// capture, read an image, change settings or act on another device.
var (
	wmSize       = regexp.MustCompile("^" + adbCommand + `shell wm size ([1-9]\d{1,4})x([1-9]\d{1,4})$`)
	wmDensity    = regexp.MustCompile("^" + adbCommand + `shell wm density ([1-9]\d{1,3})$`)
	wmReset      = regexp.MustCompile("^" + adbCommand + `shell wm (?:size|density) reset$`)
	adbForceStop = regexp.MustCompile("^" + adbCommand + `shell am force-stop ([\w.]+)$`)
)

// Explain the requested size at the first screenshot, not the restored
// desktop of the emulator at the end of the command. Do not infer the
// density from a PNG or reuse settings across separate commands.
func androidLayoutHint(command string) string {
	if !strings.Contains(command, " shell wm size ") || !strings.Contains(command, " shell wm density ") {
		return ""
	}
	steps := strings.Split(command, "&&")
	if !sameDevice(steps) {
		return ""
	}
	var width, height, dpi int
	for _, raw := range steps {
		step := strings.TrimSpace(raw)
		switch {
		case wmSize.MatchString(step):
			m := wmSize.FindStringSubmatch(step)
			width, _ = strconv.Atoi(m[1])
			height, _ = strconv.Atoi(m[2])
		case wmDensity.MatchString(step):
			dpi, _ = strconv.Atoi(wmDensity.FindStringSubmatch(step)[1])
		case wmReset.MatchString(step):
			width, height, dpi = 0, 0, 0
		case adbFrame.MatchString(step):
			return displayHint(width, height, dpi)
		case adbWait.MatchString(step), adbDeviceSize.MatchString(step), appStart.MatchString(step), adbForceStop.MatchString(step), captureGesture(step):
		default:
			return ""
		}
	}
	return ""
}

func displayHint(width, height, dpi int) string {
	if width == 0 || height == 0 || dpi == 0 {
		return ""
	}
	w, h := (width*160+dpi/2)/dpi, (height*160+dpi/2)/dpi
	note := fmt.Sprintf("Requested display at first capture: %d×%d px at %d dpi ≈ %d×%d dp before system bars. Verify actual size and layout separately.", width, height, dpi, w, h)
	if min(w, h) > 320 || max(w, h) > 640 {
		note += " This does not cover 320×640 dp. Use a project preview or an authorized disposable test device for that size."
	}
	return "\n[" + note + "]"
}

// Keep full-resolution touch coordinates separate from the model's view.
func devicePreview(src image.Image) (data, scale string) {
	data, view := fitJPEG(src, 90, 384<<10, 1600, 1440)
	size := src.Bounds().Size()
	if data != "" && view != size {
		scale = fmt.Sprintf("Capture %d×%d px, preview %d×%d px. Map touch points proportionally to the current device size.", size.X, size.Y, view.X, view.Y)
	}
	return data, scale
}
