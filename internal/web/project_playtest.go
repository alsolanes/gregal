package web

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	slash "path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// A local model can spend a minute just deciding to open the PNG it
// explicitly requested. Return the fresh frames in the same tool result.
// Never run an extra command or act on a device on behalf of the model.
type shotPlan struct {
	command       string
	paths         []string
	before        bool
	split         int
	reload        bool
	launch        bool
	gestureReload bool
	installedApp  string
}

// Allow one gesture and up to three explicit screenshots in command
// order. Only && chains qualify. A list of names is never proof of a capture.
func playtestPaths(cmd string) (paths []string, before bool) {
	if strings.Count(cmd, "shell input ") != 1 || strings.Contains(cmd, "input text ") || strings.Contains(cmd, "input keyevent ") {
		return nil, false
	}
	if input, path := adbCheck(cmd); input && path != "" {
		return []string{path}, false
	}
	steps := strings.Split(cmd, "&&")
	if !sameDevice(steps) {
		return nil, false
	}
	return multiFramePaths(steps)
}

func multiFramePaths(steps []string) (paths []string, before bool) {
	steps, dir := shotDirectory(steps)
	touched := false
	for i, s := range steps {
		step := strings.TrimSpace(s)
		switch {
		case i == 0 && appStart.MatchString(step), adbWait.MatchString(step):
		case !touched && adbInput.MatchString(step):
			touched = true
		case i == len(steps)-1 && shotListing(step, paths):
		default:
			name := dir.frame(step)
			if name == "" || len(paths) >= 3 || !touched && before {
				return nil, false
			}
			paths = append(paths, name)
			if !touched {
				before = true
			}
		}
	}
	if !touched || len(paths) < 2 {
		return nil, false
	}
	return paths, before
}

func captureGesture(step string) bool {
	return adbInput.MatchString(step) && !strings.Contains(step, "input text ") && !strings.Contains(step, "input keyevent ")
}

// Recognise optional bookkeeping without ever expanding a glob or reading
// the directory. All attached names still come from explicit redirections.
var makeShotDir = regexp.MustCompile(`^mkdir -p (/?[\w][\w./-]*)$`)
var listShotPrefix = regexp.MustCompile(`^ls -lh? (/?[\w][\w./-]*)\*\.png$`)

type shotFolder string

func shotDirectory(steps []string) ([]string, shotFolder) {
	if len(steps) > 0 {
		if m := makeShotDir.FindStringSubmatch(strings.TrimSpace(steps[0])); len(m) == 2 {
			return steps[1:], shotFolder(strings.TrimSuffix(m[1], "/") + "/")
		}
	}
	return steps, ""
}

func (folder shotFolder) frame(step string) string {
	m := adbFrame.FindStringSubmatch(step)
	if len(m) != 2 {
		return ""
	}
	if dir, _ := slash.Split(m[1]); folder != "" && dir != string(folder) {
		return ""
	}
	return m[1]
}

func shotListing(step string, paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	if step == "ls -l "+strings.Join(paths, " ") {
		return true
	}
	m := listShotPrefix.FindStringSubmatch(step)
	if len(m) != 2 || strings.HasSuffix(m[1], "/") {
		return false
	}
	for _, name := range paths {
		suffix, ok := strings.CutPrefix(name, m[1])
		if !ok || strings.Contains(suffix, "/") {
			return false
		}
	}
	return true
}

// Two successive actions are common when comparing animation states.
// Require one or two new frames immediately after EACH tap or swipe.
// This is not a general shell parser: any unfamiliar step opts out.
func pairedFrames(command string) (paths []string, split int) {
	steps := strings.Split(command, "&&")
	if !sameDevice(steps) {
		return nil, 0
	}
	steps, dir := shotDirectory(steps)
	touched := false
	for i, raw := range steps {
		step := strings.TrimSpace(raw)
		switch {
		case adbWait.MatchString(step):
		case captureGesture(step):
			if touched {
				if split != 0 || len(paths) == 0 {
					return nil, 0
				}
				split = len(paths)
			}
			touched = true
		case i == len(steps)-1 && shotListing(step, paths):
		default:
			name := dir.frame(step)
			if !touched || name == "" || len(paths)-split >= 2 {
				return nil, 0
			}
			paths = append(paths, name)
		}
	}
	if split == 0 || len(paths) <= split {
		return nil, 0
	}
	return paths, split
}

// The checklist is session state. Any second command or file operation
// in the batch would make authorship of a new screenshot ambiguous.
func soleCaptureCommand(calls []llm.ToolCall) string {
	var command string
	for _, c := range calls {
		switch c.Function.Name {
		case "todowrite", "todoread":
		case "bash":
			if command != "" || c.Function.Arguments == "" {
				return ""
			}
			command = c.Function.Arguments
		default:
			return ""
		}
	}
	return command
}

func (plan *shotPlan) capturePaths(v *visualProgress, command string) []string {
	if strings.Contains(command, " install ") && strings.Contains(command, "shell input ") {
		paths, pkg := v.installedGesture(command)
		plan.installedApp, plan.before = pkg, pkg != ""
		return paths
	}
	if frame, _ := v.installedView(command); frame != "" {
		plan.launch = true
		return []string{frame}
	}
	var paths []string
	if strings.Contains(command, "shell am force-stop ") {
		if frames := gestureAndRestart(command); len(frames) > 0 {
			plan.reload, plan.gestureReload = true, true
			return frames
		}
		before, after := reloadPaths(command)
		if before == "" || after == "" {
			return nil
		}
		paths, plan.reload = []string{before, after}, true
	} else if strings.Count(command, "shell input ") == 2 {
		paths, plan.split = pairedFrames(command)
	} else {
		paths, plan.before = playtestPaths(command)
	}
	return paths
}

func (v *visualProgress) requestedShot(calls []llm.ToolCall, policy *agent.Policy, mode string) *shotPlan {
	if !v.localModel || policy == nil || mode != agent.ModeCode && mode != agent.ModeAutonomous {
		return nil
	}
	args := soleCaptureCommand(calls)
	var a visualArgs
	if args == "" || json.Unmarshal([]byte(args), &a) != nil {
		return nil
	}
	plan := &shotPlan{command: args}
	paths := plan.capturePaths(v, a.Command)
	if len(paths) == 0 {
		return nil
	}
	for _, path := range paths {
		target := v.projectPath(path)
		if target == "" || slices.Contains(plan.paths, target) || !allowShot(policy, mode, path, target) {
			return nil
		}
		if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
			return nil
		}
		plan.paths = append(plan.paths, target)
	}
	return plan
}

// Check the requested and normalized names so a relative or absolute path rule
// can require the usual separate, explicit read. No implicit confirmations.
func allowShot(pol *agent.Policy, mode, path, target string) bool {
	if d, _ := pol.Decide(mode, "screenshot", `{"target":"android"}`); d != "allow" {
		return false
	}
	names := []string{path, target}
	if pol.ProjectDir != "" {
		rel, err := filepath.Rel(pol.ProjectDir, target)
		if err != nil || !filepath.IsLocal(rel) {
			return false
		}
		if !slices.Contains(names, filepath.ToSlash(rel)) {
			names = append(names, filepath.ToSlash(rel))
		}
	}
	for _, p := range names {
		args, _ := json.Marshal(map[string]string{"path": p})
		for _, tool := range []string{"read", "read_image"} {
			if d, _ := pol.Decide(mode, tool, string(args)); d != "allow" {
				return false
			}
		}
	}
	return true
}

func (v *visualProgress) attachShot(plan *shotPlan, ev map[string]string, r *agent.Execucio) {
	if plan == nil || r.Call.Function.Name != "bash" || r.Call.Function.Arguments != plan.command || len(r.Imatges) > 0 || ev["exit_code"] != "0" {
		return
	}
	if plan.installedApp != "" && !launched(r.Sortida, plan.installedApp) {
		return
	}
	frames, scales := v.requestedFrames(plan, r.DeviceInput)
	if len(frames) == 0 {
		return
	}
	r.Imatges = frames
	r.DeviceInput, r.DeviceCapture, r.DeviceBefore = (!plan.reload || plan.gestureReload) && !plan.launch, true, plan.before
	timing, frames := describeDeviceShots(plan, r, frames)
	r.Sortida = strings.TrimSpace(r.Sortida + "\n[Requested Android capture attached in command order. " + timing + " Inspect these frames directly without reopening the same files.]")
	if len(scales) > 0 {
		r.Sortida += "\n[" + strings.Join(scales, " ") + "]"
	}
	ev["output"] = agent.SenseMarcaExterna(r.Sortida)
	v.appendPreviews(ev, "android", frames)
}

func describeDeviceShots(plan *shotPlan, r *agent.Execucio, frames []string) (string, []string) {
	timing := "All views follow the input."
	if plan.launch {
		timing = installedPrompt
	} else if plan.reload {
		r.DeviceReload, timing = true, reloadPrompt
		if plan.gestureReload {
			timing = "All frames but the last follow the gesture. Compare the last two views, just before and after the requested app restart. Check progress, position and any pending action."
			frames = []string{frames[0], frames[len(frames)-1]}
		}
	} else if plan.split > 0 {
		r.DeviceSplit = plan.split
		timing = fmt.Sprintf("First %d frame(s) follow input 1, remaining %d follow input 2.", plan.split, len(frames)-plan.split)
		frames = []string{frames[0], frames[plan.split]}
	} else if plan.before {
		observation, index := observedMotion(frames)
		r.DeviceSample = index
		timing = "The first view precedes the input, the rest follow it." + observation
	}
	return timing, frames
}

func (v *visualProgress) requestedFrames(plan *shotPlan, input bool) (frames, scales []string) {
	for _, path := range plan.paths {
		info := v.freshShot(path)
		if len(plan.paths) == 1 {
			if path != v.adbPath || (!input && !plan.launch) {
				return nil, nil
			}
			info = v.adbFile
		}
		if info == nil {
			return nil, nil
		}
		src, scale := readBoundPNG(v.workspace, path, info)
		if src == "" {
			return nil, nil
		}
		frames = append(frames, src)
		if scale != "" && !slices.Contains(scales, scale) {
			scales = append(scales, scale)
		}
	}
	return frames, scales
}

func readBoundPNG(workspace, path string, expected os.FileInfo) (string, string) {
	rel, err := filepath.Rel(workspace, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", ""
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		return "", ""
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(rel)
	if err != nil {
		return "", ""
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, expected) || info.Size() != expected.Size() || !info.ModTime().Equal(expected.ModTime()) {
		return "", ""
	}
	raw, err := io.ReadAll(io.LimitReader(f, tools.MaxImageBytes+1))
	if err != nil || int64(len(raw)) != info.Size() || len(raw) > tools.MaxImageBytes || imageExt(raw) != "png" {
		return "", ""
	}
	return devicePNG(raw)
}

func devicePNG(raw []byte) (string, string) {
	src, err := projectRaster(raw)
	if err != nil {
		return "", ""
	}
	if base64.StdEncoding.EncodedLen(len(raw))+22 > 512<<10 {
		if data, scale := devicePreview(src); data != "" {
			return data, scale
		}
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), ""
}
