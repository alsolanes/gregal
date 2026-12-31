package web

import (
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"regexp"
	"slices"
	"strings"

	"gregal/internal/tools"
)

var androidAction = regexp.MustCompile(`(?:\badb|\$ADB)(?: -s [\w.:-]+)? (?:shell )?(input (?:tap|swipe|keyevent|text)|am (?:start|force-stop)|monkey|exec-out screencap|screencap|uiautomator dump)\b`)

type reviewArgs struct {
	Path, Content, Command, Target string
	Action, Cutout                 string
	Chrome                         bool
	Width                          int
	Steps                          []struct{ Action string }
	NewString                      string `json:"new_string"`
	Edits                          []struct{ New string }
}

func (a reviewArgs) changeExcerpt() string {
	excerpt := a.Content + a.NewString
	if len(a.Edits) > 0 {
		excerpt = a.Edits[0].New
	}
	if excerpt == "" {
		return ""
	}
	return "\nChange excerpt: " + reviewExcerpt(excerpt, 540)
}

// Recognize direct shell edits too. These are a reason to look again,
// never proof that the requested change was effective.
var shellVisualWrite = regexp.MustCompile(`(?im)(?:^|\n|&&|;)[ \t]*(?:(?:cat|echo|printf)[^\n;]*?>{1,2}|tee|sed[ \t]+-i[^\n;]*)[ \t]*["']?[^\n;<>]*?\.(?:html?|s?css|tsx?|jsx?|kt|java|swift|dart|vue|svelte|gd|cs)\b`)

func (a reviewArgs) deviceShot(name, kind string) bool {
	return name == "read_image" && kind == "android" || name == "screenshot" && a.Target == "android"
}

func (a reviewArgs) uiCheck(name, kind string) bool {
	return name == "browser" || name == "screenshot" || a.deviceShot(name, kind)
}

// Check both bounds. Flat screenshots may be tiny but have many pixels.
func retryFrame(frame string) string {
	if encoded, ok := strings.CutPrefix(frame, "data:image/jpeg;base64,"); ok && len(frame) <= maxVisualPreview {
		cfg, err := jpeg.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded)))
		if err == nil && max(cfg.Width, cfg.Height) <= 900 {
			return frame
		}
	}
	if src, ok := decodeVisual(frame); ok {
		if thumb := visualJPEG(src); thumb != "" {
			return thumb
		}
	}
	return frame
}

// Preserve the first device view as a comparison point for the latest
// action and reload. Commands describe order, never proof of a UI effect.
type deviceFrames struct{ first, source, timed, timedSource string }

func (d *deviceFrames) note(frame string, activity []string, bound bool) string {
	label := "android device capture"
	if len(activity) > 0 {
		label += " after " + activity[len(activity)-1]
	}
	if d.first == "" && frame != "" {
		d.first, d.source = frame, label
	}
	// A tap and screenshot from one validated command can be the only
	// view of a short animation before the actor returns to idle.
	if bound && frame != "" && frame != d.first && (strings.Contains(label, "input tap") || strings.Contains(label, "input swipe") || strings.Contains(label, "input 1 of 2")) {
		d.timed, d.timedSource = frame, label
	}
	return label
}

func (d deviceFrames) comparison(images, sources []string) ([]string, []string) {
	if d.first == "" || len(images) != 2 || len(sources) != 2 || slices.Contains(images, d.first) {
		return images, sources
	}
	for _, s := range sources {
		if !strings.HasPrefix(s, "android device capture") {
			return images, sources
		}
	}
	// Preserve readable digits without multiple full-size PNGs in a single
	// review request. The model doing the work still gets the normal captures.
	views, labels := []string{d.first}, []string{"first " + d.source}
	if d.timed != "" && !slices.Contains(images, d.timed) {
		views, labels = append(views, d.timed), append(labels, d.timedSource)
	}
	views, labels = append(views, images...), append(labels, sources...)
	for i, frame := range views {
		if len(frame) > maxVisualPreview {
			if img, ok := decodeVisual(frame); ok {
				if thumb := visualJPEG(img); thumb != "" {
					views[i] = thumb
				}
			}
		}
	}
	return views, labels
}

func (d *deviceFrames) sequence(frames, activity []string, before bool, split int) []string {
	labels := make([]string, len(frames))
	timed := 0
	for i, image := range frames {
		if split > 0 && split < len(frames) {
			action := "input 1 of 2"
			if i >= split {
				action = "input 2 of 2"
			}
			labels[i] = d.note(image, []string{action}, i == 0)
			continue
		}
		if i == 0 && before {
			// A matched baseline takes precedence over an unrelated older view.
			labels[i] = "android device capture before input"
			*d = deviceFrames{first: image, source: labels[i]}
			timed = 1
			continue
		}
		labels[i] = d.note(image, activity, i == timed)
	}
	return labels
}

// Preserve the page tool's order. A mobile screenshot often has more
// image pixels than a desktop capture because it is rendered at 2x.
func (c *codeReview) observeScreens(name, kind string, a reviewArgs, images []string) {
	if len(images) == 0 {
		return
	}
	source := strings.TrimSpace(name + " " + clipRunes(a.Path, 160))
	if a.deviceShot(name, kind) {
		source = c.device.note(images[0], c.activity, name == "read_image")
	}
	if name == "screenshot" && a.Target == "page" {
		widths := tools.PageShotWidths
		if a.Width > 0 {
			widths = []int{a.Width}
		}
		if len(widths) == len(images) {
			for i, width := range widths {
				label := source
				if width >= 240 && width <= 2560 {
					label = fmt.Sprintf("%s · viewport %d CSS px", source, width)
				}
				c.observeImages(images[i:i+1], label, true)
			}
			return
		}
	}
	c.observeImages(images, source, name != "read_image" || kind == "android")
}
