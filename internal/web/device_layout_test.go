package web

import (
	"strings"
	"testing"
)

const displayCapture = "adb -s emulator-5554 shell wm size 768x1536 && adb -s emulator-5554 shell wm density 240 && adb -s emulator-5554 shell am force-stop app.example && adb -s emulator-5554 shell am start -n app.example/.MainActivity && sleep 2 && adb -s emulator-5554 exec-out screencap -p > compact.png && adb -s emulator-5554 shell wm size 1080x2400 && adb -s emulator-5554 shell wm density 420 && file compact.png"

func TestAndroidLayoutUsesRequestedGeometryAtCapture(t *testing.T) {
	v := visualProgress{workspace: t.TempDir(), localModel: true}
	o := reviewTool("bash", "ok")
	o.Call = playtestCommand(displayCapture)
	ev := map[string]string{"exit_code": "0"}
	v.add(ev, &o)
	if !strings.Contains(o.Sortida, "512×1024 dp") || !strings.Contains(o.Sortida, "does not cover 320×640 dp") || strings.Contains(o.Sortida, "1080") {
		t.Fatal("wrong size or restored geometry used", o.Sortida)
	}
	if o.DeviceCapture || o.DeviceInput || v.adbPath != "" || len(o.Imatges) != 0 || ev["visual"] != "" {
		t.Fatal("geometry hint treated as a UI test")
	}
	for _, args := range [][2]string{{"840x1680", "420"}, {"640x1280", "320"}, {"1280x640", "320"}} {
		command := strings.NewReplacer("768x1536", args[0], "density 240", "density "+args[1]).Replace(displayCapture)
		d := androidLayoutHint(command)
		if !strings.Contains(d, "320×640 dp") && !strings.Contains(d, "640×320 dp") || strings.Contains(d, "does not cover") {
			t.Error(args, d)
		}
	}
}

func TestAndroidLayoutNeverGuessesOrReads(t *testing.T) {
	for _, cmd := range []string{
		"echo " + displayCapture,
		strings.Replace(displayCapture, "5554", "5558", 1),
		strings.Replace(displayCapture, "&&", ";", 1),
		strings.Replace(displayCapture, "240 ", "0 ", 1),
		strings.Replace(displayCapture, "size 768x1536", "size", 1),
		strings.Replace(displayCapture, "density 240", "density reset", 1),
		strings.Replace(displayCapture, "shell wm density 240", "shell wm density", 1),
		strings.Replace(displayCapture, "sleep 2", "echo please", 1),
		strings.Replace(displayCapture, "exec-out screencap -p > compact.png", "shell wm size", 1),
		"adb shell wm size 640x1280 && adb shell wm density 320",
	} {
		if h := androidLayoutHint(cmd); h != "" {
			t.Error(cmd, h)
		}
	}
	v := visualProgress{}
	o := reviewTool("bash", "ERROR: failed")
	o.Call = playtestCommand(displayCapture)
	v.add(map[string]string{"exit_code": "1"}, &o)
	if strings.Contains(o.Sortida, " dp") {
		t.Fatal("failed command", o.Sortida)
	}
}
