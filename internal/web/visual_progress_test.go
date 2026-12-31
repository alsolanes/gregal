package web

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testVisual(t *testing.T, shade uint8) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 50, 80))
	for y := range 80 {
		for x := range 50 {
			img.SetRGBA(x, y, color.RGBA{shade, shade, shade, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestVisualProgressPrivacyAndDeduplication(t *testing.T) {
	v := visualProgress{workspace: t.TempDir()}
	shot := testVisual(t, 80)
	add := func(tool, args, src string) map[string]string {
		o := reviewTool(tool, "done", src)
		o.Call.Function.Arguments = args
		ev := map[string]string{"exit_code": "0", "name": tool}
		v.add(ev, &o)
		return ev
	}
	for _, e := range []map[string]string{
		add("screenshot", `{"target":"screen"}`, shot),
		add("read_image", `{"path":"photo.png"}`, shot),
		add("browser", `{"action":"screenshot"}`, "https://external.test"),
		add("browser", `{"action":"screenshot"}`, "data:image/svg+xml;base64,AAAA"),
	} {
		if e["visual"] != "" {
			t.Fatal("unscoped preview")
		}
	}
	if err := os.Mkdir(filepath.Join(v.workspace, "shots"), 0755); err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.Split(shot, ",")[1])
	if err := os.WriteFile(filepath.Join(v.workspace, "shots/game.png"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	add("bash", `{"command":"adb shell input tap 100 200 && adb exec-out screencap -p > shots/game.png && file shots/game.png"}`, "")
	ev := add("read_image", fmt.Sprintf(`{"path":%q}`, filepath.Join(v.workspace, "shots", "game.png")), shot)
	if ev["visual_kind"] != "android" || !strings.HasPrefix(ev["visual"], "data:image/jpeg;base64,") || len(ev["visual"]) > maxVisualPreview {
		t.Fatal("invalid preview")
	}
	if !bytes.Contains(interactiveEventPayload("tool_result", ev), []byte("visual_kind")) {
		t.Fatal("lost preview on replay")
	}
	if add("screenshot", `{"target":"android"}`, testVisual(t, 81))["visual"] != "" {
		t.Fatal("near duplicate")
	}
	if add("local_art", "{}", shot)["visual_kind"] != "art" {
		t.Fatal("missing art")
	}
	for i := range 15 {
		add("screenshot", `{"target":"page"}`, testVisual(t, uint8(i*12)))
	}
	if len(v.frames) != 8 || v.assets != 1 {
		t.Fatal("wrong preview count")
	}
}

func TestVisualPairAndBrowserBatch(t *testing.T) {
	v := visualProgress{}
	add := func(name, args string, images ...string) map[string]string {
		o := reviewTool(name, "done", images...)
		o.Call.Function.Arguments = args
		e := map[string]string{"name": name}
		v.add(e, &o)
		return e
	}
	a, b := testVisual(t, 10), testVisual(t, 100)
	pair := add("screenshot", `{"target":"page"}`, a, b)
	if pair["visual"] == "" || pair["visual_second"] == "" || pair["visual"] == pair["visual_second"] || !bytes.Contains(interactiveEventPayload("tool_result", pair), []byte("visual_second")) {
		t.Fatal("missing second viewport")
	}
	if len(add("screenshot", `{"target":"page"}`, a, b)) != 1 {
		t.Fatal("duplicate pair")
	}
	if add("browser", `{"action":"batch","steps":[{"action":"click"},{"action":"screenshot"}]}`, testVisual(t, 200))["visual_kind"] != "browser" {
		t.Fatal("missed screenshot in batch")
	}
	if add("browser", `{"action":"batch","steps":[{"action":"click"}]}`, testVisual(t, 245))["visual"] != "" {
		t.Fatal("unconfirmed image")
	}
	if add("browser", `{"action":"press","key":"ArrowRight","seconds":0.2}`, testVisual(t, 245))["visual_kind"] != "browser" {
		t.Fatal("missed screenshot on held key")
	}
}
func TestVisualBeforeAndAfterInOneBatch(t *testing.T) {
	v := visualProgress{}
	start, middle, end := testVisual(t, 30), testVisual(t, 60), testVisual(t, 150)
	e := map[string]string{}
	v.appendPreviews(e, "browser", []string{start, middle, end})
	if e["visual"] == "" || e["visual_second"] == "" || !v.similar(sampleVisual(mustDecodeVisual(t, end))) || v.similar(sampleVisual(mustDecodeVisual(t, middle))) {
		t.Fatal("missing before/after")
	}
	v.frames = append(v.frames, make([]visualSample, 5)...)
	e = map[string]string{}
	v.appendPreviews(e, "browser", []string{middle, middle, testVisual(t, 222)})
	if e["visual_second"] != "" || len(v.frames) != 8 || v.similar(sampleVisual(mustDecodeVisual(t, middle))) {
		t.Fatal("last slot did not keep final state")
	}
}

func TestVisualDeviceBindingRequiresFreshDirectCapture(t *testing.T) {
	for _, cmd := range []string{"adb exec-out screencap -p > screen.png && adb shell input tap 1 1", "echo adb shell input tap 1 1", "adb shell input tap 1 1 || true", "cat file ; adb exec-out screencap -p > private.png", "adb exec-out screencap -p > private.png && cp other private.png"} {
		if input, path := adbCheck(cmd); input || path != "" {
			t.Errorf("unexpected binding %q", cmd)
		}
	}
	v := visualProgress{workspace: t.TempDir()}
	shot := testVisual(t, 140)
	path := filepath.Join(v.workspace, "screen.png")
	raw, _ := base64.StdEncoding.DecodeString(strings.Split(shot, ",")[1])
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := reviewTool("bash", "")
	cmd.Call.Function.Arguments = `{"command":"adb -s emulator-5554 shell input tap 90 300 && sleep 1 && adb -s emulator-5554 exec-out screencap -p > screen.png"}`
	ev := map[string]string{"exit_code": "1"}
	v.add(ev, &cmd)
	if cmd.DeviceInput || v.adbPath != "" {
		t.Fatal("failed command")
	}
	ev["exit_code"] = "0"
	v.add(ev, &cmd)
	if !cmd.DeviceInput || v.adbPath != path {
		t.Fatal("missing device action")
	}
	o := reviewTool("edit", "done")
	v.add(ev, &o)
	read := reviewTool("read_image", "file", shot)
	read.Call.Function.Arguments = `{"path":"screen.png"}`
	v.add(ev, &read)
	if ev["visual"] != "" || read.DeviceCapture {
		t.Fatal("stale after edit")
	}
	v.add(ev, &cmd)
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	v.add(ev, &read)
	if ev["visual"] != "" || read.DeviceCapture {
		t.Fatal("changed file")
	}
}

func mustDecodeVisual(t *testing.T, data string) image.Image {
	t.Helper()
	img, ok := decodeVisual(data)
	if !ok {
		t.Fatal("bad fixture")
	}
	return img
}

func TestVisualLocalModelKeepsDeviceDetails(t *testing.T) {
	// Uncompressed test data stands in for a large device screenshot.
	src := image.NewRGBA(image.Rect(0, 0, 810, 1800))
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	raw := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	for _, test := range []struct {
		name, args    string
		local, shrink bool
	}{
		{"screenshot", `{"target":"android"}`, true, true},
		{"screenshot", `{"target":"android"}`, false, false},
		{"read_image", `{"path":"private.png"}`, true, false},
	} {
		v := visualProgress{localModel: test.local}
		o := reviewTool(test.name, "ok", raw)
		o.Call.Function.Arguments = test.args
		ev := map[string]string{}
		v.add(ev, &o)
		if (o.Imatges[0] != raw) != test.shrink {
			t.Fatal(test)
		}
		if strings.Contains(o.Sortida, "810×1800 px, preview 720×1600 px") != test.shrink {
			t.Fatal("wrong preview scale", test)
		}
		if test.shrink {
			b := mustDecodeVisual(t, o.Imatges[0]).Bounds()
			if b.Dx() != 720 || b.Dy() != 1600 || len(o.Imatges[0]) > 384<<10 || !strings.HasPrefix(ev["visual"], "data:image/jpeg;") {
				t.Fatal(b)
			}
		}
	}
}

func TestVisualAndroidTapWithSizeCheck(t *testing.T) {
	if input, _ := adbCheck("adb shell wm size && adb shell input tap 270 1630 && sleep 2"); !input {
		t.Fatal("tap after read-only size query lost")
	}
	for _, cmd := range []string{"adb shell wm size 840x1680 && adb shell input tap 100 200", "adb shell wm size || adb shell input tap 1 1", "adb shell wm density"} {
		if input, _ := adbCheck(cmd); input {
			t.Fatal(cmd)
		}
	}
}

func TestVisualLocalizedChangeSurvivesDeduplication(t *testing.T) {
	v := visualProgress{frames: []visualSample{sampleVisual(mustDecodeVisual(t, testVisual(t, 80)))}}
	// The dark background stays still while one progress bar grows.
	scene := mustDecodeVisual(t, testVisual(t, 81)).(*image.RGBA)
	if !v.similar(sampleVisual(scene)) {
		t.Fatal("minor color noise counted as a change")
	}
	for y := 55; y < 58; y++ {
		for x := 20; x < 30; x++ {
			scene.SetRGBA(x, y, color.RGBA{20, 200, 190, 255})
		}
	}
	after := sampleVisual(scene)
	if v.similar(after) {
		t.Fatal("lost localized change")
	}
	v.frames = append(v.frames, after)
	if !v.similar(after) {
		t.Fatal("identical frame should be suppressed")
	}
}

func TestVisualAndroidPullMustFollowCaptureOnSameDevice(t *testing.T) {
	const real = "adb shell input tap 270 1740 && adb shell screencap -p /sdcard/vida_move.png && adb pull /sdcard/vida_move.png /work/vida_move.png"
	if ok, path := adbCheck(real); !ok || path != "/work/vida_move.png" {
		t.Fatal(ok, path)
	}
	withSerial := strings.ReplaceAll(real, "adb ", "adb -s emulator-5554 ")
	if ok, path := adbCheck(withSerial); !ok || path != "/work/vida_move.png" {
		t.Fatal(ok, path)
	}
	for _, bad := range []string{
		"adb pull /sdcard/vida_move.png /work/vida_move.png",
		"adb -s emulator-5554 shell input tap 90 300 && sleep 1 && adb exec-out screencap -p > screen.png",
		strings.Replace(real, "adb pull /sdcard/vida_move", "adb pull /sdcard/other", 1),
		strings.Replace(real, " && adb pull", " && sleep 1 && adb pull", 1),
		strings.Replace(withSerial, "5554 pull", "5556 pull", 1),
		strings.Replace(withSerial, "5554 shell input", "5556 shell input", 1),
		strings.Replace(real, "adb pull", "echo adb pull", 1),
		strings.Split(real, " && adb pull")[0],
		real + " && adb shell input tap 100 200",
		real + " || true",
	} {
		if ok, path := adbCheck(bad); ok || path != "" {
			t.Errorf("bound invalid command %q", bad)
		}
	}
}

func TestVisualCheckpointLatestDistinctScreens(t *testing.T) {
	v := visualProgress{}
	add := func(tool, args string, shades ...uint8) map[string]string {
		var images []string
		for _, shade := range shades {
			images = append(images, testVisual(t, shade))
		}
		o := reviewTool(tool, "done", images...)
		o.Call.Function.Arguments = args
		e := map[string]string{}
		v.add(e, &o)
		return e
	}
	const page = `{"target":"page"}`
	for i := range 7 {
		if add("screenshot", page, uint8(i*15))["visual"] == "" {
			t.Fatal("missing initial view")
		}
	}
	last := add("screenshot", page, 105, 120)
	if last["visual"] == "" || last["visual_second"] != "" || len(v.latest) != 1 {
		t.Fatal("last live view split")
	}
	if add("screenshot", page, 135, 150)["visual"] != "" || len(v.latest) != 2 {
		t.Fatal("late view treated as tool preview")
	}
	add("screenshot", `{"target":"android"}`, 180)
	add("screenshot", `{"target":"android"}`, 181)
	add("read_image", `{"path":"private.png"}`, 195)
	add("screenshot", `{"target":"screen"}`, 210)
	if add("local_art", "{}", 225)["visual_kind"] != "art" {
		t.Fatal("art displaced by late views")
	}
	assertVisualCheckpoints(t, &v)
}

func assertVisualCheckpoints(t *testing.T, v *visualProgress) {
	t.Helper()
	var kinds, frames []string
	emit := func(event string, data any) {
		m := data.(map[string]string)
		if event != "visual_checkpoint" || len(m) != 2 || !bytes.Contains(interactiveEventPayload(event, data), []byte("visual_kind")) {
			t.Fatal("invalid checkpoint")
		}
		kinds = append(kinds, m["visual_kind"])
		frames = append(frames, m["visual"])
	}
	v.flushLatest(emit)
	v.flushLatest(emit)
	if strings.Join(kinds, ",") != "page,android" || len(frames) != 2 || len(v.latest) != 0 || len(v.frames) != 8 {
		t.Fatal("checkpoints repeated or lost", kinds)
	}
	for i, shade := range []uint8{150, 180} {
		if frames[i] != visualJPEG(mustDecodeVisual(t, testVisual(t, shade))) {
			t.Fatalf("frame %d", i)
		}
	}
}

func TestVisualBurstReservesLiveViews(t *testing.T) {
	for _, resume := range []string{"edit", "timer", "shell"} {
		t.Run(resume, func(t *testing.T) {
			v := visualProgress{batchStart: time.Now()}
			add := func(tool, args, result string, shades ...uint8) map[string]string {
				o := reviewTool(tool, result)
				o.Call.Function.Arguments = args
				for _, shade := range shades {
					o.Imatges = append(o.Imatges, testVisual(t, shade))
				}
				e := map[string]string{"exit_code": "0"}
				v.add(e, &o)
				return e
			}
			shot := func(shades ...uint8) map[string]string {
				return add("screenshot", `{"target":"page"}`, "done", shades...)
			}
			startGalleryBurst(t, &v, add, shot)
			switch resume {
			case "timer":
				v.batchStart = v.batchStart.Add(time.Minute)
			case "edit":
				add("patch", `{"path":"ui.css"}`, "done")
			case "shell":
				add("bash", `{"command":"echo 'h1{}' > ui.css"}`, "done")
			}
			if shot(170, 190)["visual_second"] == "" || len(v.latest) > 0 || len(v.frames) != 8 {
				t.Fatal("missed new views or retained stale previews")
			}
			if shot(220)["visual"] != "" || len(v.latest) != 1 {
				t.Fatal("lost overflow")
			}
			add("write", `{"path":"ui.js"}`, "done")
			if len(v.latest) != 0 || shot(240)["visual"] != "" || len(v.latest) != 1 {
				t.Fatal("stale revision or cap bypassed")
			}
		})
	}
}

func startGalleryBurst(t *testing.T, v *visualProgress, add func(string, string, string, ...uint8) map[string]string, shot func(...uint8) map[string]string) {
	t.Helper()
	for i := range 6 {
		if shot(uint8(i * 16))["visual"] == "" {
			t.Fatal("missing initial view")
		}
	}
	v.batchStart = v.batchStart.Add(time.Minute)
	if shot(100, 120)["visual"] != "" || len(v.latest) != 2 {
		t.Fatal("burst used reserved slots")
	}
	add("write", `{"path":"README.md"}`, "done")
	add("edit", `{"path":"ui.css"}`, "ERROR: failed")
	if add("local_art", "{}", "ok", 155)["visual"] == "" || len(v.latest) != 2 || shot(130)["visual"] != "" {
		t.Fatal("unrelated change displaced screenshots")
	}
}

func TestVisualLateEditLivePair(t *testing.T) {
	for _, split := range []bool{false, true} {
		v := visualProgress{batchStart: time.Unix(42, 0)}
		shot := func(tones ...uint8) map[string]string {
			out := map[string]string{}
			var imgs []string
			for _, tone := range tones {
				imgs = append(imgs, testVisual(t, tone))
			}
			v.appendPreviews(out, "page", imgs)
			return out
		}
		for i := range 8 {
			if shot(uint8(15 * i))["visual"] == "" {
				t.Fatal("missing initial frame", i)
			}
			v.batchStart = v.batchStart.Add(2 * time.Minute)
		}
		if shot(120)["visual"] != "" {
			t.Fatal("reserve used before a change")
		}
		v.newRevision()
		if split {
			checkLatePairs(t, &v, shot)
		} else if shot(135, 180)["visual_second"] == "" {
			t.Fatal("missed paired views")
		}
		if len(v.frames) != 10 || len(v.latest) != 0 {
			t.Fatal("lost late revision")
		}
		v.newRevision()
		v.batchStart = v.batchStart.Add(time.Hour)
		if shot(195, 210)["visual"] != "" || len(v.latest) != 2 || v.liveSlots() != 0 {
			t.Fatal("missing end checkpoints or unbounded gallery")
		}
	}
}

func checkLatePairs(t *testing.T, v *visualProgress, shot func(...uint8) map[string]string) {
	t.Helper()
	if shot(135)["visual"] == "" || shot(150)["visual"] != "" {
		t.Fatal("did not pace single frames")
	}
	v.newRevision()
	v.batchStart = v.batchStart.Add(119 * time.Second)
	if shot(165)["visual"] != "" {
		t.Fatal("reserve used early")
	}
	v.batchStart = v.batchStart.Add(time.Second)
	if shot(180)["visual"] == "" {
		t.Fatal("missed second edit")
	}
}

func TestVisualProgressDisplaysFileNameAlone(t *testing.T) {
	shot := testVisual(t, 120)
	for _, tc := range []struct{ tool, args, expected string }{
		{"local_art", `{"path":"art/lum/vespre 2.png"}`, "vespre 2.png"},
		{"local_art", `{"path":"art/il·lustració.png"}`, "il·lustració.png"},
		{"local_art", `{"path":"art/habitació.PNG"}`, "habitació.PNG"},
		{"local_art", `{"path":"art/ex\u202e.png"}`, ""},
		{"local_art", `{"path":"art/word\nfile.png"}`, ""},
		{"local_art", `{"path":"art/.hidden.png"}`, ""},
		{"screenshot", `{"target":"page","path":"art/name.png"}`, ""},
	} {
		v := visualProgress{}
		result := reviewTool(tc.tool, "done", shot)
		result.Call.Function.Arguments = tc.args
		ev := map[string]string{"name": tc.tool}
		v.add(ev, &result)
		if ev["visual_asset"] != tc.expected {
			t.Error(tc.args, ev["visual_asset"])
		}
		payload := interactiveEventPayload("tool_result", ev)
		if bytes.Contains(payload, []byte("art/")) || bytes.Contains(payload, []byte("visual_asset")) != (tc.expected != "") {
			t.Error(tc.args, "unexpected durable data")
		}
	}
}
