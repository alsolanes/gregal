package web

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"gregal/internal/agent"
	"gregal/internal/tools"
)

// Per private coding turn. Keep a small number of visibly different previews,
// separate from the model's full-size images. Never store arbitrary file reads
// or full desktop captures in durable events.
const maxVisualPreview = 128 << 10

type visualProgress struct {
	frames                          []visualSample
	latest                          []latePreview
	assets                          int
	adbPath, workspace              string
	adbFile                         os.FileInfo
	batchStart, lastLive, lastShown time.Time
	localModel                      bool
}

type visualSample struct {
	w, h int
	rgb  [12 * 12 * 3]byte
}

// Accept only a direct command, or a chain whose every step had to
// succeed. Ignore shell variables, redirection to other files, and programs
// that merely print a command. Prefer screenshot target android.
const adbCommand = `(?:adb|/[\w./-]+/adb)(?: -s [\w.:-]+)? `

var adbPrefix = regexp.MustCompile("^" + adbCommand)
var adbStaged = regexp.MustCompile("^" + adbCommand + `shell screencap -p (/(?:sdcard|data/local/tmp)/[\w-]+\.png)$`)
var adbPull = regexp.MustCompile("^" + adbCommand + `pull (/[\w/-]+\.png) ([\w./-]+\.png)$`)
var adbInput = regexp.MustCompile(`^` + adbCommand + `shell input (?:tap \d+ \d+|swipe \d+ \d+ \d+ \d+(?: \d+)?|keyevent [\w]+|text [\w.%-]+)$`)
var adbFrame = regexp.MustCompile(`^` + adbCommand + `exec-out screencap -p\s*>\s*["']?([\w./-]+\.png)["']?$`)
var adbDeviceSize = regexp.MustCompile(`^` + adbCommand + `shell wm (?:size|density)$`)
var adbWait = regexp.MustCompile(`^sleep \d+(?:\.\d+)?$`)

func sameDevice(steps []string) bool {
	var device string
	for _, step := range steps {
		prefix := adbPrefix.FindString(strings.TrimSpace(step))
		if prefix == "" {
			continue
		}
		if device != "" && device != prefix {
			return false
		}
		device = prefix
	}
	return true
}

// Only an immediate pull of the exact staged device screenshot can
// associate a local file with this capture.
func pullTarget(step, staged string) string {
	m := adbPull.FindStringSubmatch(step)
	if len(m) == 3 && m[1] == staged {
		return m[2]
	}
	return ""
}

// A listing may confirm the output filename, never provide the name itself.
func inspectShot(step, path string) bool {
	return path != "" && (step == "file "+path || step == "ls -l "+path || step == "ls -lh "+path)
}

func adbCheck(command string) (input bool, path string) {
	steps := strings.Split(command, "&&")
	if !sameDevice(steps) {
		return false, ""
	}
	var staged string
	for _, step := range steps {
		step = strings.TrimSpace(step)
		if staged != "" {
			path, staged = pullTarget(step, staged), ""
			if path == "" {
				return false, ""
			}
			continue
		}
		switch {
		case path == "" && adbStaged.MatchString(step):
			staged = adbStaged.FindStringSubmatch(step)[1]
		case adbInput.MatchString(step):
			if path != "" {
				return false, "" // the screenshot predates the action
			}
			// Navigation keys and typing do not establish gameplay. A new
			// navigation action also invalidates a preceding tap in this chain.
			input = captureGesture(step)
		case adbWait.MatchString(step), adbDeviceSize.MatchString(step):
		case inspectShot(step, path):
		default:
			m := adbFrame.FindStringSubmatch(step)
			if len(m) != 2 || path != "" {
				return false, ""
			}
			path = m[1]
		}
	}
	if staged != "" {
		return false, ""
	}
	return input, path
}

func (v *visualProgress) projectPath(path string) string {
	if v.workspace == "" || !agent.InsideProject(v.workspace, path) {
		return ""
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(v.workspace, path)
}

type visualAction struct {
	Action  string
	Seconds float64
}

func (a visualAction) captures() bool {
	return a.Action == "screenshot" || (a.Action == "press" || a.Action == "key") && a.Seconds > 0
}

type visualArgs struct {
	Target, Path, Command string
	visualAction
	Steps []visualAction
}

func (v *visualProgress) add(ev map[string]string, r *agent.Execucio) {
	// Only the next result can consume the binding. No edit, unrelated
	// read or failed command can leave an old screenshot marker around.
	path, file := v.adbPath, v.adbFile
	v.adbPath, v.adbFile = "", nil
	name := r.Call.Function.Name
	edit := name == "write" || name == "edit" || name == "patch"
	if name != "bash" && (!r.Outcome().HasResult() || !edit && len(r.Imatges) == 0) {
		return
	}
	var a visualArgs
	if json.Unmarshal([]byte(r.Call.Function.Arguments), &a) != nil {
		return
	}
	if edit {
		if !strings.EqualFold(filepath.Base(a.Path), "README.md") {
			v.newRevision()
		}
		return
	}
	if name == "bash" {
		if ev["exit_code"] == "0" {
			v.observeCommand(r, a.Command)
		}
		return
	}
	v.observeVisual(ev, r, a, path, file)
}

func (v *visualProgress) observeCommand(r *agent.Execucio, command string) {
	if shellVisualWrite.MatchString(command) {
		v.newRevision()
	}
	v.bindDeviceShot(r, command)
	r.Sortida += androidLayoutHint(command)
	if v.localModel && strings.Contains(command, "screencap -p") && (strings.Contains(command, "adb -s $") || strings.Contains(command, `adb -s "$`)) {
		r.Sortida += "\n[No device preview inferred from a dynamic shell command. For later captures use the verified, literal serial of the authorized test emulator for each step. Never auto-select the first device. A separate permitted read_image can inspect the requested file.]"
	}
}

// A display name, never a path that a client can open or fetch.
var previewFile = regexp.MustCompile(`(?i)^[\pL\pN][\pL\pN_.·’' -]{0,75}\.png$`)

func (v *visualProgress) observeVisual(ev map[string]string, r *agent.Execucio, a visualArgs, path string, file os.FileInfo) {
	name := r.Call.Function.Name
	kind := a.source(name)
	if name == "read_image" && v.matchesDeviceShot(a.Path, path, file, r.Imatges) {
		kind = "android"
		r.DeviceCapture = true
	}
	if kind != "" {
		if v.localModel && kind == "android" {
			fitDeviceCapture(r)
		}
		v.appendPreviews(ev, kind, r.Imatges)
		if ev["visual_kind"] == "art" && name == "local_art" {
			if file := filepath.Base(a.Path); previewFile.MatchString(file) {
				ev["visual_asset"] = file
			}
		}
	}
}

func (v *visualProgress) bindDeviceShot(r *agent.Execucio, command string) {
	input, relative := adbCheck(command)
	if relative == "" && strings.Contains(command, "shell am force-stop ") {
		if frame, pkg := v.installedView(command); frame != "" && launched(r.Sortida, pkg) {
			relative = frame
		} else if before, after := reloadPaths(command); before == "" {
			relative = after
		}
	}
	r.DeviceInput = input
	if relative == "" {
		return
	}
	target := v.projectPath(relative)
	if info := v.freshShot(target); info != nil {
		v.adbPath, v.adbFile = target, info
	}
}

func (v *visualProgress) freshShot(target string) os.FileInfo {
	info, err := os.Lstat(target)
	if err == nil && info.Mode().IsRegular() && !info.ModTime().Before(v.batchStart.Add(-time.Second)) && info.Size() <= tools.MaxImageBytes {
		return info
	}
	return nil
}

func (v *visualProgress) matchesDeviceShot(read, path string, file os.FileInfo, images []string) bool {
	if file == nil || v.projectPath(read) != path || len(images) != 1 || !strings.HasPrefix(images[0], "data:image/png;base64,") {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && os.SameFile(file, info) && info.Size() == file.Size() && info.ModTime().Equal(file.ModTime())
}

func (a visualArgs) source(tool string) string {
	switch tool {
	case "screenshot":
		if a.Target == "android" || a.Target == "page" || a.Target == "window" {
			return a.Target
		}
	case "browser":
		if a.captures() || a.Action == "batch" && slices.ContainsFunc(a.Steps, visualAction.captures) {
			return "browser"
		}
	case "local_art":
		return "art"
	}
	return ""
}

// Show two viewports or the first and last state of an interaction.
// With one slot left prefer the result of the action.
func previewFrames(kind string, images []string, slots int) []string {
	if len(images) < 2 {
		return images
	}
	if kind == "android" {
		return images
	}
	if kind == "browser" && slots == 1 {
		return images[len(images)-1:]
	}
	if kind == "page" || kind == "browser" && slots > 1 {
		return []string{images[0], images[len(images)-1]}
	}
	return images[:1]
}

func (v *visualProgress) appendPreviews(ev map[string]string, kind string, images []string) {
	slots := v.liveSlots()
	if kind != "art" && (slots == 0 || v.pausePreviews()) {
		v.rememberLate(kind, images)
		return
	}
	if kind == "art" && v.assets >= gameArtAttempts {
		return
	}
	limit := len(v.frames) + slots
	selected := previewFrames(kind, images, slots)
	for i, data := range selected {
		if len(v.frames) >= limit && kind != "art" {
			v.rememberLate(kind, selected[i:])
			return
		}
		if ev["visual_second"] != "" {
			return
		}
		v.addFrame(ev, kind, data)
	}
}

func (v *visualProgress) addFrame(ev map[string]string, kind, data string) {
	src, ok := decodeVisual(data)
	if !ok {
		return
	}
	sample := sampleVisual(src)
	if kind != "art" && v.similar(sample) {
		return
	}
	preview := visualJPEG(src)
	if preview == "" {
		return
	}
	if kind == "art" {
		v.assets++
	} else {
		v.lastLive, v.lastShown, v.latest = v.batchStart, v.batchStart, nil
		v.frames = append(v.frames, sample)
	}
	if ev["visual"] == "" {
		ev["visual"] = preview
		ev["visual_kind"] = kind
	} else {
		ev["visual_second"] = preview
	}
}

func decodeVisual(data string) (image.Image, bool) {
	if len(data) > base64.StdEncoding.EncodedLen(tools.MaxImageBytes)+64 || !strings.HasPrefix(data, "data:image/") {
		return nil, false
	}
	head, encoded, ok := strings.Cut(data, ",")
	if !ok || !strings.HasSuffix(head, ";base64") {
		return nil, false
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false
	}
	src, err := projectRaster(raw)
	return src, err == nil
}

func sampleVisual(src image.Image) visualSample {
	b := src.Bounds()
	s := visualSample{w: b.Dx(), h: b.Dy()}
	dst := image.NewRGBA(image.Rect(0, 0, 12, 12))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	for i := 0; i < 144; i++ {
		copy(s.rgb[3*i:3*i+3], dst.Pix[4*i:4*i+3])
	}
	return s
}

func (v *visualProgress) similar(s visualSample) bool {
	return similarVisual(v.frames, s)
}

func similarVisual(samples []visualSample, s visualSample) bool {
	for _, old := range samples {
		if old.w != s.w || old.h != s.h {
			continue
		}
		// A changed price, status bar or character can be significant
		// even when most of the scene is stationary. Compare the largest
		// change in a downsampled block as well as the entire frame.
		diff, peak := 0, 0
		for i, x := range s.rgb {
			delta := max(int(x), int(old.rgb[i])) - min(int(x), int(old.rgb[i]))
			diff += delta
			peak = max(peak, delta)
		}
		if diff < 4*len(s.rgb) && peak < 12 {
			return true
		}
	}
	return false
}

// Large emulator PNGs can exceed the whole history budget in a single
// shot. Keep enough detail for a local model to compare two phone screens.
// This never alters the original file, user images or generic file reads.
func fitDeviceCapture(r *agent.Execucio) {
	if len(r.Imatges) != 1 || len(r.Imatges[0]) <= 512<<10 {
		return
	}
	src, ok := decodeVisual(r.Imatges[0])
	if !ok {
		return
	}
	if data, scale := devicePreview(src); data != "" {
		r.Imatges = []string{data}
		if scale != "" {
			r.Sortida += "\n[" + scale + "]"
		}
	}
}

func visualJPEG(src image.Image) string {
	data, _ := fitJPEG(src, 82, maxVisualPreview, 900, 560, 360)
	return data
}

func fitJPEG(src image.Image, quality, limit int, edges ...int) (string, image.Point) {
	b := src.Bounds()
	for _, edge := range edges {
		scale := max(b.Dx(), b.Dy(), edge)
		dst := image.NewRGBA(image.Rect(0, 0, max(1, b.Dx()*edge/scale), max(1, b.Dy()*edge/scale)))
		draw.Copy(dst, image.Point{}, image.White, dst.Bounds(), draw.Src, nil)
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
		var buf bytes.Buffer
		if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: quality}) != nil {
			return "", image.Point{}
		}
		if base64.StdEncoding.EncodedLen(buf.Len())+32 <= limit {
			return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), dst.Bounds().Size()
		}
	}
	return "", image.Point{}
}

// Bound decoded memory before allocating pixel buffers for any preview.
func projectRaster(raw []byte) (image.Image, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || !slices.Contains([]string{"png", "jpeg", "webp"}, format) || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 10000 || cfg.Height > 10000 || cfg.Width*cfg.Height > 16_000_000 {
		return nil, errors.New("invalid or oversized preview")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	return img, err
}
