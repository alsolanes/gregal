package web

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

const installViewCmd = "adb -s emulator-5554 install -r debug.apk && " + afterRestart
const installReceipt = "Performing Streamed Install\nSuccess\nStarting: Intent { cmp=app.example/.MainActivity }"

func launchFixture(t *testing.T) (*visualProgress, *agent.Policy) {
	t.Helper()
	v := &visualProgress{workspace: t.TempDir(), localModel: true, batchStart: time.Now()}
	if err := os.WriteFile(filepath.Join(v.workspace, "debug.apk"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	return v, &agent.Policy{ProjectDir: v.workspace}
}

func TestDeviceLaunchPreview(t *testing.T) {
	for _, tc := range []struct {
		name, receipt string
		ok            bool
	}{
		{"ready", installReceipt, true},
		{"windows", strings.ReplaceAll(installReceipt, "\n", "\r\n"), true},
		{"wrong app", strings.Replace(installReceipt, "app.example/", "app.example2/", 1), false},
		{"launch error", installReceipt + "\nError type 3", false},
		{"install error", "Failure\nStarting: Intent { cmp=app.example/.MainActivity }", false},
		{"no receipt", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, pol := launchFixture(t)
			call := playtestCommand(installViewCmd)
			plan := v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode)
			if plan == nil || !plan.launch || plan.reload || len(plan.paths) != 1 {
				t.Fatal(plan)
			}
			raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, 124), ",")[1])
			if err := os.WriteFile(plan.paths[0], raw, 0600); err != nil {
				t.Fatal(err)
			}
			r := agent.Execucio{Call: call, Sortida: tc.receipt}
			ev := map[string]string{"exit_code": "0"}
			v.add(ev, &r)
			v.attachShot(plan, ev, &r)
			if r.DeviceCapture != tc.ok || r.DeviceInput || r.DeviceReload || (len(r.Imatges) > 0) != tc.ok || (ev["visual"] != "") != tc.ok {
				t.Fatal("incorrect launch classification")
			}
			if !tc.ok {
				if v.adbPath != "" {
					t.Fatal("stale capture binding")
				}
				return
			}
			checkLaunchEvidence(t, r)
			if v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode) != nil {
				t.Fatal("reused an existing image")
			}
		})
	}
}

func TestDeviceLaunchScope(t *testing.T) {
	v, pol := launchFixture(t)
	plan := func(cmd string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode)
	}
	for _, prefix := range []string{`export PATH="/usr/bin:$PATH"; gradle --offline --max-workers=3 :app:assembleDebug`, "./gradlew assembleDebug"} {
		if p := plan(prefix + " && " + installViewCmd); p == nil || !p.launch {
			t.Error(prefix)
		}
	}
	for _, cmd := range []string{
		"gradle publish && " + installViewCmd,
		"./gradlew assembleDebug || " + installViewCmd,
		"./gradlew assembleDebug && echo Success && " + installViewCmd,
		"export PATH=\"$(echo hi):$PATH\"; gradle assembleDebug && " + installViewCmd,
		strings.ReplaceAll(installViewCmd, "emulator-5554", "handset"),
		strings.ReplaceAll(installViewCmd, " -s emulator-5554", ""),
		strings.Replace(installViewCmd, "5554", "5556", 1),
		strings.Replace(installViewCmd, "debug.apk", "../other.apk", 1),
		strings.Replace(installViewCmd, "debug.apk", "missing.apk", 1),
		strings.Replace(installViewCmd, "app.example/", "another.app/", 1),
		strings.Replace(installViewCmd, " && ", " ; ", 1),
		strings.Replace(installViewCmd, " && ", " && echo hi && ", 1),
		strings.Replace(installViewCmd, "restored.png", "../restored.png", 1),
		strings.Replace(installViewCmd, "sleep 1", "adb -s emulator-5554 shell input text secret", 1),
		installViewCmd + " && true",
	} {
		if plan(cmd) != nil {
			t.Error(cmd)
		}
	}
	pol.Rules = config.PermRules{"read_image": {{Pattern: "restored.png", Decision: "ask"}}}
	if plan(installViewCmd) != nil {
		t.Fatal("read confirmation bypassed")
	}
}

func checkLaunchEvidence(t *testing.T, r agent.Execucio) {
	t.Helper()
	c := &codeReview{edits: 1, visual: true, activity: []string{"input tap"}}
	c.observeResult(r, "android", "0")
	if !c.captured || len(c.sources) != 1 || !strings.Contains(c.sources[0], "install and launch") || strings.Contains(c.sources[0], "input tap") {
		t.Fatal(c.sources)
	}
}

// This case combines a fresh launch, baseline, action and two states.
// A successful command alone cannot certify the effect of the action.
const afterInstallTap = " && adb -s emulator-5554 shell input tap 200 245 && sleep 0.3 && adb -s emulator-5554 exec-out screencap -p > mid.png && sleep 1 && adb -s emulator-5554 exec-out screencap -p > end.png"

func TestDeviceLaunchThenTap(t *testing.T) {
	for _, correct := range []bool{false, true} {
		v, pol := launchFixture(t)
		c := playtestCommand("gradle --offline assembleDebug && " + installViewCmd + afterInstallTap)
		plan := v.requestedShot([]llm.ToolCall{c}, pol, agent.ModeCode)
		if plan == nil || plan.installedApp != "app.example" || plan.reload || plan.launch || !plan.before || len(plan.paths) != 3 {
			t.Fatal(plan)
		}
		for i, path := range plan.paths {
			raw, _ := base64.StdEncoding.DecodeString(strings.Split(testVisual(t, byte(66+i*45)), ",")[1])
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
		r := agent.Execucio{Call: c, Sortida: installReceipt}
		if !correct {
			r.Sortida = strings.Replace(r.Sortida, "app.example", "different.app", 1)
		}
		ev := map[string]string{"exit_code": "0"}
		v.add(ev, &r)
		v.attachShot(plan, ev, &r)
		checkLaunchTap(t, correct, r, ev)
	}
}

func checkLaunchTap(t *testing.T, correct bool, r agent.Execucio, ev map[string]string) {
	t.Helper()
	if r.DeviceCapture != correct || r.DeviceInput != correct || r.DeviceBefore != correct || r.DeviceReload || correct != (len(r.Imatges) == 3) || correct != (ev["visual_second"] != "") {
		t.Fatal("bad launch and gesture classification", correct)
	}
	if correct {
		review := &codeReview{edits: 1, visual: true}
		review.observeResult(r, "android", "0")
		if !review.captured || len(review.images) == 0 || !strings.Contains(r.Sortida, "precedes the input") {
			t.Fatal("missing multi-frame evidence")
		}
	}
}

func TestDeviceInstallGestureScope(t *testing.T) {
	v, pol := launchFixture(t)
	request := func(cmd string) *shotPlan {
		return v.requestedShot([]llm.ToolCall{playtestCommand(cmd)}, pol, agent.ModeCode)
	}
	combined := installViewCmd + afterInstallTap
	for _, cmd := range []string{
		installViewCmd + strings.Replace(afterInstallTap, "5554", "5556", 1),
		strings.ReplaceAll(combined, "emulator-5554", "handset"),
		strings.Replace(combined, "app.example/", "another.app/", 1),
		strings.Replace(combined, "shell input tap 200 245", "shell input text sample", 1),
		strings.Replace(combined, "tap 200 245", "keyevent KEYCODE_HOME", 1),
		strings.Replace(combined, "mid.png", "restored.png", 1),
		strings.Replace(combined, "mid.png", "../mid.png", 1),
		strings.Replace(combined, "mid.png", "mid.png && echo ok", 1),
		strings.Replace(combined, "sleep 0.3", "sleep 0.3 || true", 1),
		strings.Replace(combined, "debug.apk", "missing.apk", 1),
		strings.Replace(combined, "adb -s emulator-5554 exec-out screencap -p > restored.png && ", "", 1),
		combined + " && echo done",
	} {
		if request(cmd) != nil {
			t.Error(cmd)
		}
	}
	pol.Rules = config.PermRules{"read_image": {{Pattern: "mid.png", Decision: "ask"}}}
	if request(combined) != nil {
		t.Fatal("read permission bypassed")
	}
}

func TestDeviceDynamicCommandNeverAttached(t *testing.T) {
	v, pol := launchFixture(t)
	cmd := `SERIAL=$(adb devices | awk 'NR==2 {print $1}') && ` + strings.ReplaceAll(installViewCmd+afterInstallTap, "emulator-5554", `"$SERIAL"`)
	call := playtestCommand(cmd)
	if v.requestedShot([]llm.ToolCall{call}, pol, agent.ModeCode) != nil {
		t.Fatal("dynamic command")
	}
	out := agent.Execucio{Call: call, Sortida: installReceipt}
	v.add(map[string]string{"exit_code": "0"}, &out)
	if !strings.Contains(out.Sortida, "literal serial") || len(out.Imatges) != 0 || out.DeviceCapture || out.DeviceInput || v.adbPath != "" {
		t.Fatal("missing guidance or unverified control")
	}
}
