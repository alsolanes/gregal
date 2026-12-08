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
