package web

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

const examplePlaytest = "adb shell input tap 100 200 && sleep 0.3 && adb exec-out screencap -p > tap.png"

func playtestCommand(command string) llm.ToolCall {
	var c llm.ToolCall
	c.Function.Name = "bash"
	raw, _ := json.Marshal(map[string]string{"command": command})
	c.Function.Arguments = string(raw)
	return c
}

func TestVisualPlaytestReturnsOnlyExplicitNewFrame(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	policy := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(examplePlaytest)
	request := func() *shotPlan { return v.requestedShot([]llm.ToolCall{call}, policy, agent.ModeCode) }
	plan := request()
	if plan == nil {
		t.Fatal("no plan")
	}
	path := plan.paths[0]
	if path != filepath.Join(v.workspace, "tap.png") {
		t.Fatal("not scheduled", path)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, 85), ",")[1])
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if request() != nil {
		t.Fatal("would read a preexisting project file")
	}
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	v.attachShot(plan, ev, &r)
	if !r.DeviceCapture || !r.DeviceInput || len(r.Imatges) != 1 || ev["visual_kind"] != "android" || !strings.Contains(ev["output"], "attached") || !r.Outcome().HasResult() {
		t.Fatal("missing observed frame")
	}
	if !strings.HasPrefix(r.Imatges[0], "data:image/png;base64,") || !strings.HasPrefix(ev["visual"], "data:image/jpeg;base64,") {
		t.Fatal("wrong model or UI representation")
	}
}

func TestVisualPlaytestDoesNotBypassPermissions(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true}
	pol := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(examplePlaytest)
	calls := []llm.ToolCall{call}
	for _, name := range []string{"screenshot", "read", "read_image"} {
		for _, deny := range []string{"ask", "deny"} {
			pol.Tools = map[string]string{name: deny}
			if v.requestedShot(calls, pol, agent.ModeCode) != nil {
				t.Fatal(name, deny)
			}
		}
	}
	pol.Tools = nil
	pol.Rules = config.PermRules{"read": {{Pattern: "tap.png", Decision: "ask"}}}
	if v.requestedShot(calls, pol, agent.ModeCode) != nil {
		t.Fatal("path approval")
	}
	pol.Rules = nil
	if v.requestedShot(calls, nil, agent.ModeCode) != nil || v.requestedShot(calls, pol, agent.ModeInspect) != nil || v.requestedShot(append(calls, call), pol, agent.ModeCode) != nil {
		t.Fatal("unscoped read")
	}
	v.localModel = false
	if v.requestedShot(calls, pol, agent.ModeCode) != nil {
		t.Fatal("remote generation")
	}
}

func TestVisualPlaytestRejectsUnboundFrames(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	for _, cmd := range []string{
		"echo " + examplePlaytest,
		"adb exec-out screencap -p > tap.png",
		"adb shell input tap 1 1 && adb pull /sdcard/private.png tap.png",
		strings.Replace(examplePlaytest, "tap.png", "../tap.png", 1),
		strings.Replace(examplePlaytest, "tap 100 200", "text hello", 1),
		strings.Replace(examplePlaytest, "tap 100 200", "keyevent HOME", 1),
		strings.Replace(examplePlaytest, "&&", ";", 1),
	} {
		if v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode) != nil {
			t.Fatal(cmd)
		}
	}
	call := playtestCommand(examplePlaytest)
	plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
	if plan == nil {
		t.Fatal("missing plan")
	}
	path := plan.paths[0]
	if e := os.WriteFile(path, []byte("not an image"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, code := range []string{"0", "1"} {
		r := agent.Execucio{Call: call}
		ev := map[string]string{"exit_code": code}
		v.add(ev, &r)
		v.attachShot(plan, ev, &r)
		if r.DeviceCapture || ev["visual"] != "" || len(r.Imatges) > 0 {
			t.Fatal("attached broken preview")
		}
	}
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, 100), ",")[1])
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	v.attachShot(plan, ev, &r)
	if r.DeviceCapture || ev["visual"] != "" {
		t.Fatal("attached file changed after capture")
	}
}

const playtestSequence = "adb shell am start -n app.demo/.MainActivity >/dev/null && sleep 2 && adb exec-out screencap -p > before.png && adb shell input tap 200 500 && sleep 0.4 && adb exec-out screencap -p > motion.png && sleep 1 && adb exec-out screencap -p > after.png && ls -l before.png motion.png after.png"

func TestVisualPlaytestSequence(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(playtestSequence)
	plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
	if plan == nil || len(plan.paths) != 3 || !plan.before {
		t.Fatal(plan)
	}
	for i, path := range plan.paths {
		raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, uint8(i*90)), ",")[1])
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	v.attachShot(plan, ev, &r)
	if !r.DeviceCapture || !r.DeviceInput || !r.DeviceBefore || len(r.Imatges) != 3 {
		t.Fatal("missing device sequence")
	}
	if ev["visual"] == "" || ev["visual_second"] == "" || ev["visual"] == ev["visual_second"] || len(v.frames) != 2 {
		t.Fatal("wrong number of gallery frames")
	}
	checkFrameLabels(t, r)
}

func checkFrameLabels(t *testing.T, r agent.Execucio) {
	t.Helper()
	var d deviceFrames
	labels := d.sequence(r.Imatges, []string{"screencap, input tap, screencap, screencap (command exit 0)"}, r.DeviceBefore, r.DeviceSplit)
	if len(labels) != 3 || !strings.Contains(labels[0], "before input") || strings.Contains(labels[0], "after") || d.timed != r.Imatges[1] {
		t.Fatal(labels)
	}
}

func TestVisualPlaytestSequenceIsAllOrNothing(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	for _, bad := range []string{
		strings.Replace(playtestSequence, "&&", ";", 1),
		strings.Replace(playtestSequence, "&&", "||", 1),
		strings.Replace(playtestSequence, "adb shell input tap", "echo adb shell input tap", 1),
		strings.ReplaceAll(playtestSequence, "motion.png", "before.png"),
		strings.ReplaceAll(playtestSequence, "motion.png", "../motion.png"),
		strings.Replace(playtestSequence, "adb shell input tap", "adb -s emulator-5556 shell input tap", 1),
		strings.Replace(playtestSequence, "adb shell input tap", "adb shell input keyevent HOME && adb shell input tap", 1),
		playtestSequence + " && true",
		playtestSequence + " other.png",
		strings.Split(playtestSequence, " && ls -l")[0] + " && adb exec-out screencap -p > overflow.png",
	} {
		if v.requestedShot([]llm.ToolCall{playtestCommand(bad)}, pol, agent.ModeCode) != nil {
			t.Error("wrong plan", bad)
		}
	}
	pol.Rules = config.PermRules{"read_image": {{Pattern: "after.png", Decision: "deny"}}}
	if v.requestedShot([]llm.ToolCall{playtestCommand(playtestSequence)}, pol, agent.ModeCode) != nil {
		t.Error("ignored policy on last frame")
	}
}

const pairedInput = "adb -s emulator-5554 shell input tap 800 2040 && sleep 1.0 && adb -s emulator-5554 exec-out screencap -p > social_motion.png && sleep 1.4 && adb -s emulator-5554 exec-out screencap -p > social_settled.png && adb -s emulator-5554 shell input tap 280 2220 && sleep 1.0 && adb -s emulator-5554 exec-out screencap -p > sleep_motion.png && sleep 1.4 && adb -s emulator-5554 exec-out screencap -p > sleep_settled.png"

func TestVisualPlaytestChecklistAndTwoActions(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(pairedInput)
	var todo llm.ToolCall
	todo.Function.Name = "todowrite"
	plan := v.requestedShot([]llm.ToolCall{todo, call}, pol, agent.ModeCode)
	if plan == nil || plan.split != 2 || len(plan.paths) != 4 || plan.before {
		t.Fatal("no two-action sequence", plan)
	}
	for i, path := range plan.paths {
		if i == 3 {
			tryAttachPlaytestFailure(t, &v, call, plan, "0")
		}
		raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, uint8(i*70)), ",")[1])
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	tryAttachPlaytestFailure(t, &v, call, plan, "1")
	tryAttachPlaytestFailure(t, &v, playtestCommand(examplePlaytest), plan, "0")
	if v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode) != nil {
		t.Error("would read an old sequence")
	}
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	v.attachShot(plan, ev, &r)
	checkTwoActionResults(t, r, ev)
}

func checkTwoActionResults(t *testing.T, r agent.Execucio, ev map[string]string) {
	t.Helper()
	if !r.DeviceCapture || !r.DeviceInput || r.DeviceBefore || r.DeviceSplit != 2 || len(r.Imatges) != 4 || !strings.Contains(ev["output"], "input 2") {
		t.Fatal("lost capture order")
	}
	for i, key := range []string{"visual", "visual_second"} {
		img, ok := decodeVisual(r.Imatges[2*i])
		if !ok || ev[key] == "" || ev[key] != visualJPEG(img) {
			t.Error("preview missing first frame of an action", key)
		}
	}
	checkTwoActionReview(t, r, ev["visual_kind"])
}

func checkTwoActionReview(t *testing.T, r agent.Execucio, kind string) {
	t.Helper()
	c := &codeReview{visual: true, edits: 1}
	c.device.note("entry", nil, false)
	c.observeResult(r, kind, "0")
	images, sources := c.device.comparison(c.images, c.sources)
	if len(images) != 4 || len(sources) != 4 || images[0] != "entry" || images[1] != r.Imatges[0] || images[2] != r.Imatges[2] || images[3] != r.Imatges[3] || !strings.Contains(sources[1], "input 1 of 2") || !strings.Contains(sources[2], "input 2 of 2") {
		t.Error("review received wrong gestures", sources)
	}
}

func tryAttachPlaytestFailure(t *testing.T, v *visualProgress, call llm.ToolCall, plan *shotPlan, exit string) {
	t.Helper()
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": exit}
	v.attachShot(plan, ev, &r)
	if r.DeviceCapture || len(r.Imatges) > 0 || ev["visual"] != "" || len(v.frames) > 0 {
		t.Fatal("attached an incomplete or unrelated capture")
	}
}

func TestVisualPlaytestStrictPairAndBatch(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true}
	pol := &agent.Policy{ProjectDir: v.workspace}
	for _, cmd := range []string{
		strings.Replace(pairedInput, "&&", ";", 1),
		strings.Replace(pairedInput, "&&", "||", 1),
		strings.Replace(pairedInput, "tap 280 2220", "keyevent BACK", 1),
		strings.Replace(pairedInput, "tap 800 2040", "text data", 1),
		strings.Replace(pairedInput, "5554", "5558", 1),
		strings.Replace(pairedInput, "sleep_motion.png", "social_motion.png", 1),
		strings.Replace(pairedInput, "sleep_settled.png", "../other.png", 1),
		pairedInput + " && echo done",
		pairedInput + " && adb -s emulator-5554 exec-out screencap -p > extra.png",
		"adb -s emulator-5554 exec-out screencap -p > start.png && " + pairedInput,
		"adb -s emulator-5554 shell input tap 5 5 && " + pairedInput,
		examplePlaytest + " && adb shell input tap 5 5",
		"adb shell input tap 5 5 && " + examplePlaytest,
	} {
		if v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode) != nil {
			t.Error("unbound or incomplete pair", cmd)
		}
	}
	for _, name := range []string{"todowrite", "todoread", "bash", "read", "write", "browser", "shell", "unknown"} {
		extra := playtestCommand("ls")
		extra.Function.Name = name
		calls := []llm.ToolCall{playtestCommand(examplePlaytest), extra}
		if (v.requestedShot(calls, pol, agent.ModeAutonomous) != nil) != (name == "todowrite" || name == "todoread") {
			t.Error("bad batch decision", name)
		}
	}
	request := func(cmd string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode)
	}
	if p := request(examplePlaytest + " && adb shell input swipe 5 5 8 8 300 && adb exec-out screencap -p > next.png && ls -l tap.png next.png"); p == nil || p.split != 1 || len(p.paths) != 2 {
		t.Error("two single frames", p)
	}
	pol.Rules = config.PermRules{"read_image": {{Pattern: "sleep_settled.png", Decision: "ask"}}}
	if request(pairedInput) != nil {
		t.Error("last frame requires approval")
	}
}

const groupedCaptures = "mkdir -p captures && adb -s emulator-5554 shell input tap 330 550 && sleep 0.3 && adb -s emulator-5554 exec-out screencap -p > captures/tap-early.png && sleep 1.4 && adb -s emulator-5554 exec-out screencap -p > captures/tap-late.png && ls -l captures/tap-*.png"

func TestVisualPlaytestFolderAndListing(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	planFor := func(cmd string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode)
	}
	for _, cmd := range []string{
		strings.Replace(groupedCaptures, "mkdir -p captures", "mkdir -p somewhere", 1),
		strings.Replace(groupedCaptures, "mkdir -p captures", "mkdir -p captures && echo bad", 1),
		strings.Replace(groupedCaptures, "captures/tap-*", "captures/*", 1),
		strings.Replace(groupedCaptures, "captures/tap-*", "captures/other-*", 1),
		strings.Replace(groupedCaptures, "captures/tap-late", "captures/tap-more/late", 1),
		strings.Replace(groupedCaptures, "&&", ";", 1),
		groupedCaptures + " && pwd",
		groupedCaptures + " notes.png",
	} {
		if planFor(cmd) != nil {
			t.Error(cmd)
		}
	}
	for _, cmd := range []string{groupedCaptures, strings.Replace(groupedCaptures, "ls -l ", "ls -lh ", 1), strings.TrimPrefix(groupedCaptures, "mkdir -p captures && ")} {
		if p := planFor(cmd); p == nil || len(p.paths) != 2 || p.before {
			t.Error(cmd)
		}
	}
	pol.Rules = config.PermRules{"read_image": {{Pattern: "captures/tap-late.png", Decision: "ask"}}}
	if planFor(groupedCaptures) != nil {
		t.Fatal("ignored rule for one of the files")
	}
	if allowShot(pol, agent.ModeCode, filepath.Join(v.workspace, "captures", "tap-late.png"), filepath.Join(v.workspace, "captures", "tap-late.png")) {
		t.Fatal("ignored relative rule on absolute path")
	}
}

func TestVisualPlaytestFolderNeverExpandsGlob(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(groupedCaptures)
	plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
	if plan == nil {
		t.Fatal("missing plan")
	}
	if e := os.Mkdir(filepath.Join(v.workspace, "captures"), 0700); e != nil {
		t.Fatal(e)
	}
	for i, path := range append(plan.paths, filepath.Join(v.workspace, "captures", "tap-other.png")) {
		raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, uint8(i*90)), ",")[1])
		if e := os.WriteFile(path, raw, 0600); e != nil {
			t.Fatal(e)
		}
	}
	r := agent.Execucio{Call: call}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	v.attachShot(plan, ev, &r)
	if !r.DeviceCapture || !r.DeviceInput || len(r.Imatges) != 2 || ev["visual_second"] == "" || strings.Contains(r.Sortida, "sampled interior") {
		t.Fatal("only the requested two post-input views can be attached")
	}
}

func TestVisualPlaytestSingleListedView(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	const command = "adb -s emulator-5554 shell input tap 100 415 && sleep 2 && adb -s emulator-5554 exec-out screencap -p > shots/phone.png && "
	for _, tc := range []struct {
		list string
		want bool
	}{
		{"ls -l shots/phone.png", true}, {"ls -lh shots/phone.png", true},
		{"ls -l shots/*.png", false}, {"ls -l shots/old.png", false},
		{"ls -l shots/phone.png && cat more.txt", false},
	} {
		call := playtestCommand(command + tc.list)
		plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
		if (plan != nil) != tc.want {
			t.Error(tc.list)
		}
	}
}
