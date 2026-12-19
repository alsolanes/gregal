package jupyter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolateStyle(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "APPDATA", "AppData"} {
		t.Setenv(k, home)
	}
	t.Setenv("MATPLOTLIBRC", "")
	t.Setenv("MPLCONFIGDIR", filepath.Join(home, "mpl"))
	return home
}

func TestStyleEnvWritesTheHouseStyle(t *testing.T) {
	isolateStyle(t)
	env := styleEnv()
	if len(env) != 1 || !strings.HasPrefix(env[0], "MATPLOTLIBRC=") {
		t.Fatalf("env = %v", env)
	}
	raw, err := os.ReadFile(strings.TrimPrefix(env[0], "MATPLOTLIBRC="))
	if err != nil || !strings.Contains(string(raw), "axes.prop_cycle: cycler('color', ['257de0'") {
		t.Fatalf("style not written: %v", err)
	}
}

func TestStyleEnvRespectsTheUsersOwn(t *testing.T) {
	home := isolateStyle(t)
	t.Setenv("MATPLOTLIBRC", filepath.Join(home, "mine"))
	if env := styleEnv(); env != nil {
		t.Fatalf("overrode MATPLOTLIBRC: %v", env)
	}
	t.Setenv("MATPLOTLIBRC", "")
	if err := os.MkdirAll(filepath.Join(home, "mpl"), 0o700); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(home, "mpl", "matplotlibrc"), []byte("lines.linewidth: 3\n"), 0o600)
	if env := styleEnv(); env != nil {
		t.Fatalf("overrode the user's matplotlibrc: %v", env)
	}
}

func TestHouseStyleHasNoHashColours(t *testing.T) {
	// A matplotlibrc treats # as a comment: '#257de0' would silently vanish.
	for _, line := range strings.Split(string(houseStyle), "\n") {
		if i := strings.Index(line, "#"); i > 0 {
			t.Fatalf("inline # in %q", line)
		}
	}
}
