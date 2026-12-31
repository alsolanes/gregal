package web

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

const beforeRestart = "adb -s emulator-5554 exec-out screencap -p > state.png && "
const afterRestart = "adb -s emulator-5554 shell am force-stop app.example && sleep 1 && adb -s emulator-5554 shell am start -n app.example/.MainActivity && sleep 2 && adb -s emulator-5554 exec-out screencap -p > restored.png"
const restartCommand = beforeRestart + afterRestart

func TestDeviceReloadPair(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	call := playtestCommand(restartCommand)
	plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
	if plan == nil || !plan.reload || len(plan.paths) != 2 {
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
	if !r.DeviceCapture || !r.DeviceReload || r.DeviceInput || len(r.Imatges) != 2 || ev["visual_second"] == "" || !strings.Contains(r.Sortida, "persisted") {
		t.Fatal("restart is a comparison, not a tap")
	}
	verifyReloadEvidence(t, r)
}

func verifyReloadEvidence(t *testing.T, r agent.Execucio) {
	t.Helper()
	c := &codeReview{visual: true, edits: 1}
	c.device.note("entry", nil, false)
	c.device.note("gesture", []string{"input tap"}, true)
	c.observeResult(r, "android", "0")
	frames, labels := c.device.comparison(c.images, c.sources)
	if len(frames) != 4 || frames[1] != "gesture" || frames[2] != r.Imatges[0] || frames[3] != r.Imatges[1] || !strings.Contains(labels[2], "before app restart") || !strings.Contains(labels[3], "relaunch") {
		t.Fatal(labels)
	}
	r.Imatges[1] = r.Imatges[0]
	c.observeResult(r, "android", "0")
	if len(c.images) != 2 || c.images[0] != c.images[1] || len(c.sources) != 2 {
		t.Fatal("identical pixels lost chronological provenance")
	}
}

func TestDeviceReloadPermissions(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true}
	pol := &agent.Policy{ProjectDir: v.workspace}
	plan := func(command string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(command)}, pol, agent.ModeCode)
	}
	for _, cmd := range []string{
		strings.Replace(restartCommand, "5554", "5556", 1),
		strings.ReplaceAll(restartCommand, " -s emulator-5554", ""),
		strings.ReplaceAll(restartCommand, "emulator-5554", "phone"),
		strings.Replace(restartCommand, "app.example/", "another.app/", 1),
		strings.Replace(restartCommand, " && ", " ; ", 1),
		strings.Replace(restartCommand, "sleep 1", "echo private", 1),
		strings.Replace(restartCommand, "restored.png", "state.png", 1),
		strings.Replace(restartCommand, "restored.png", "../restored.png", 1),
		beforeRestart + "adb -s emulator-5554 shell input keyevent KEYCODE_HOME && " + afterRestart,
		afterRestart, restartCommand + " && true",
	} {
		if plan(cmd) != nil {
			t.Error(cmd)
		}
	}
	pol.Rules = config.PermRules{"read": {{Pattern: "restored.png", Decision: "deny"}}}
	if plan(restartCommand) != nil {
		t.Error("read restriction bypassed")
	}
}

func TestDeviceReloadOnlyExplicitReadAfterSingleCapture(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	command := "adb -s emulator-5554 shell input keyevent KEYCODE_HOME && " + afterRestart + " && adb -s emulator-5554 shell wm density && ls -lh app/build/outputs/apk/debug/app-debug.apk"
	file := v.projectPath("restored.png")
	raw := testVisual(t, 124)
	png, _ := base64.StdEncoding.DecodeString(strings.Split(raw, ",")[1])
	if e := os.WriteFile(file, png, 0600); e != nil {
		t.Fatal(e)
	}
	r := agent.Execucio{Call: playtestCommand(command)}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	if r.DeviceCapture || r.DeviceInput || v.adbPath != file || ev["visual"] != "" {
		t.Fatal("incorrect standalone binding")
	}
	read := reviewTool("read_image", "OK", raw)
	args, _ := json.Marshal(map[string]string{"path": file})
	read.Call.Function.Arguments = string(args)
	v.add(ev, &read)
	if !read.DeviceCapture || read.DeviceInput || ev["visual_kind"] != "android" || v.adbPath != "" {
		t.Fatal("missing explicit capture or stale binding")
	}
}

func TestDeviceGestureThenRestart(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	pol := &agent.Policy{ProjectDir: v.workspace}
	const adb = "adb -s emulator-5554 "
	const cmd = adb + "shell input tap 540 2260 && sleep 0.4 && " + adb + "exec-out screencap -p > move.png && sleep 1.6 && " + adb + "exec-out screencap -p > settled.png && " + restartCommand
	plan := func(command string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(command)}, pol, agent.ModeCode)
	}
	for _, bad := range []string{
		strings.Replace(cmd, "5554", "5556", 1),
		strings.Replace(cmd, "move.png", "restored.png", 1),
		strings.Replace(cmd, "sleep 1.6", "echo ok", 1),
		strings.Replace(cmd, "input tap 540 2260", "input text secret", 1),
		strings.Replace(cmd, ".example/", ".other/", 1),
		strings.Replace(cmd, "move.png", "../move.png", 1),
		cmd + " && " + beforeRestart,
	} {
		if plan(bad) != nil {
			t.Error(bad)
		}
	}
	pol.Rules = config.PermRules{"read": {{Pattern: "settled.png", Decision: "ask"}}}
	if plan(cmd) != nil {
		t.Fatal("missing confirmation")
	}
	pol.Rules = nil
	p := plan(cmd)
	if p == nil || !p.gestureReload || len(p.paths) != 4 {
		t.Fatal(p)
	}
	for i, path := range p.paths {
		raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, uint8(32*i)), ",")[1])
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	r := agent.Execucio{Call: playtestCommand(cmd), Sortida: "Starting: Intent { cmp=app.example/.MainActivity }"}
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &r)
	v.attachShot(p, ev, &r)
	if !r.DeviceCapture || !r.DeviceInput || !r.DeviceReload || len(r.Imatges) != 4 || ev["visual_second"] == "" || !strings.Contains(r.Sortida, "last two views") {
		t.Fatal("incomplete gesture and restart")
	}
	checkGestureRestartEvidence(t, r)
}

func checkGestureRestartEvidence(t *testing.T, r agent.Execucio) {
	t.Helper()
	c := &codeReview{visual: true, edits: 1}
	c.device.note("entry", nil, false)
	c.observeResult(r, "android", "0")
	frames, labels := c.device.comparison(c.images, c.sources)
	if len(frames) != 4 || frames[1] != r.Imatges[0] || frames[2] != r.Imatges[2] || frames[3] != r.Imatges[3] || !strings.Contains(labels[2], "before app restart") || !strings.Contains(labels[1], "input tap") {
		t.Fatal(labels)
	}
}
