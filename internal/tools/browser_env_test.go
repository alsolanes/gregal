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
