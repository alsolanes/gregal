package web

import (
	"image"
	"image/draw"
	"strings"
	"testing"
)

func TestDeviceMotionEvidence(t *testing.T) {
	initial := testScene(true)
	original := visualJPEG(initial)
	// Clock and nav bar alone should not be evidence of a tap effect.
	draw.Draw(initial, image.Rect(0, 0, 320, 18), image.White, image.Point{}, draw.Src)
	draw.Draw(initial, image.Rect(0, 622, 320, 640), image.Black, image.Point{}, draw.Src)
	idle := visualJPEG(initial)
	draw.Draw(initial, image.Rect(160, 220, 210, 275), image.White, image.Point{}, draw.Src)
	moved := visualJPEG(initial)
	for _, tc := range []struct {
		views []string
		want  string
	}{
		{[]string{original, idle}, "Little visible response"},
		{[]string{original, idle, moved}, "Little early change"},
		{[]string{original, moved, moved}, "last two samples"},
		{[]string{original, moved, idle}, "Confirm the intended effect separately"},
		{[]string{original, moved}, "Confirm the intended effect separately"},
	} {
		if s, _ := observedMotion(tc.views); !strings.Contains(s, tc.want) {
			t.Error(tc.want, s)
		}
	}
	for _, seq := range [][]string{{original}, {original, "invalid"}, {original, visualJPEG(image.NewRGBA(image.Rect(0, 0, 150, 240)))}, {original, idle, moved, original}} {
		if s, i := observedMotion(seq); s != "" || i != 0 {
			t.Error(s)
		}
	}
}

func TestDeviceNavigationIsNotAGesture(t *testing.T) {
	for _, step := range []string{"keyevent KEYCODE_HOME", "keyevent 4", "text Hola", "tap 55 71 && adb shell input keyevent BACK"} {
		input, path := adbCheck("adb shell input " + step + " && adb exec-out screencap -p > state.png")
		if input || path != "state.png" {
			t.Error(step, input, path)
		}
	}
	paths, before := playtestPaths(strings.Replace(playtestSequence, "start -n", "start -W -n", 1))
	if len(paths) != 3 || !before {
		t.Error(paths, before)
	}
}
