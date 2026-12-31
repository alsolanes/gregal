package tools

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestChromeGetsTheRealWindowsProfile(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("només a Windows")
	}
	real, err := os.UserHomeDir()
	if err != nil || len(real) < 3 || real[1] != ':' {
		t.Skip("sense perfil de Windows")
	}
	env := []string{"PATH=x", "HOMEDRIVE=" + real[:2], "HOMEPATH=" + real[2:], `USERPROFILE=C:\proves\casa`}
	got := chromeEnv(env)
	var profile string
	n := 0
	for _, kv := range got {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "USERPROFILE") {
			profile = v
			n++
		}
	}
	if n != 1 || !strings.EqualFold(profile, real) {
		t.Fatalf("USERPROFILE = %q (%d vegades), volia %q", profile, n, real)
	}
	same := []string{"HOMEDRIVE=" + real[:2], "HOMEPATH=" + real[2:], "USERPROFILE=" + real}
	if out := chromeEnv(same); len(out) != len(same) {
		t.Fatalf("un entorn normal no s'ha de tocar: %v", out)
	}
}

func TestBrowserUnavailableTellsTheModelNotToImitateIt(t *testing.T) {
	b := &Browser{port: 1}
	err := b.esperaCDPFor(0)
	if err == nil || !strings.Contains(err.Error(), "jsdom") {
		t.Fatalf("err = %v", err)
	}
}

func TestViewportSizeOverridesOnlyValidDimensions(t *testing.T) {
	for _, c := range []struct {
		width, height float64
		w, h          int
		mobile        bool
	}{{844, 390, 844, 390, true}, {360, 654, 360, 654, true}, {1440, 900, 1440, 900, false}, {0, 600, 390, 600, true},
		{0, 0, 390, 844, true}, {768, 2, 768, 1024, true}, {9999, 9999, 390, 844, true}} {
		w, h, mobile := viewportSize(c.width, c.height)
		if w != c.w || h != c.h || mobile != c.mobile {
			t.Errorf("%+v → %d×%d mobile=%v", c, w, h, mobile)
		}
	}
}

func TestEmulatedViewportKeepsTheProportionsOfEachDevice(t *testing.T) {
	cases := []struct {
		width  float64
		w, h   int
		mobile bool
	}{{390, 390, 844, true}, {768, 768, 1024, true}, {1280, 1280, 800, false}}
	for _, c := range cases {
		w, h, m := viewportFor(c.width)
		if w != c.w || h != c.h || m != c.mobile {
			t.Errorf("%v → %dx%d mobile=%v, volia %dx%d mobile=%v", c.width, w, h, m, c.w, c.h, c.mobile)
		}
	}
}

func TestResponsiveLayoutHints(t *testing.T) {
	for _, tc := range []struct{ metrics, want string }{
		{`{"below":12,"touch":{"small":2,"min":19}}`, "smallest 19 px"},
		{`{"below":12,"touch":{"small":2,"min":33}}`, ""},
		{`{"below":12,"touch":{"small":1,"min":19}}`, ""},
		{`{"below":12,"touch":{"detached":1}}`, "keep each pair together"},
		{`{"below":12,"touch":{"detached":99}}`, ""},
		{`{"below":210,"fieldGap":121}`, "at least 121 CSS px below each of two controls"},
		{`{"below":24,"wholeItems":2,"firstTop":160}`, "2 article/list item box(es) inside this viewport with centers exposed, first starts at y=160 CSS px"},
		{`{"below":0,"popup":{"left":40,"right":320,"width":390,"top":80,"bottom":350,"height":844,"formOver":0,"sampled":13,"whole":13}}`, "within the form width. 13/13"},
		{`{"below":0,"popup":{"left":40,"right":320,"width":320,"top":80,"bottom":350,"height":844,"formOver":20,"sampled":15,"whole":12}}`, "20 px beyond the form. 12/15"},
		{`{"below":0,"popup":{"left":40,"right":320,"width":320,"top":80,"bottom":350,"height":844,"formOver":20,"sampled":15,"whole":16}}`, ""},
		{`{"below":2,"joinedBreaks":1}`, "1 hidden line break"},
		{`{"below":0,"coverWidth":22,"lowerPanel":true}`, "lower third"},
		{`{"below":0,"coverWidth":80,"lowerPanel":true}`, ""},
		{`{"below":0,"coverWidth":23}`, "23% of its source width"},
		{`{"below":250,"coverHeight":39}`, "39% of its source height"},
		{`{"below":0,"coverWidth":80,"coverHeight":50}`, ""},
		{`{"below":0}`, ""},
	} {
		note := layoutNote(tc.metrics, nil)
		if !strings.Contains(note, tc.want) || tc.want == "" && (strings.Contains(note, "Check") || strings.Contains(note, "lower third")) {
			t.Errorf("%s -> %s", tc.metrics, note)
		}
	}
}

func TestFramingReportsOnlyValidSourceRegions(t *testing.T) {
	frame := frameArea{Left: 35, Right: 83, Top: 0, Bottom: 100}
	overlay := frameArea{Left: 40, Right: 60, Top: 15, Bottom: 72}
	for _, tc := range []struct {
		f    *coverFrame
		want string
	}{
		{nil, ""},
		{&coverFrame{}, ""},
		{&coverFrame{Frame: frameArea{Right: 100, Bottom: 100}}, ""},
		{&coverFrame{Frame: frame}, "x=35–83% y=0–100%"},
		{&coverFrame{Frame: frame, Overlay: &overlay}, "x=40–60% y=15–72%"},
		{&coverFrame{Frame: frame, Overlay: &frameArea{Left: 30, Right: 75, Bottom: 100}}, ""},
		{&coverFrame{Frame: frameArea{Left: -1, Right: 70, Bottom: 33}}, ""},
		{&coverFrame{Frame: frameArea{Left: 24, Right: 18, Bottom: 88}}, ""},
		{&coverFrame{Frame: frameArea{Left: 24, Right: 101, Bottom: 44}}, ""},
	} {
		got := tc.f.note()
		if (tc.want == "" && got != "") || !strings.Contains(got, tc.want) {
			t.Errorf("want %q got %q", tc.want, got)
		}
	}
}
