package tools

import (
	"runtime"
	"testing"
)

// `2>nul` (Windows) i `2> /dev/null` no escriuen enlloc: no demanen permís.
// Una redirecció a un fitxer de debò sí.
func TestNullRedirectsDoNotNeedApproval(t *testing.T) {
	safe := []string{"ls -la 2> /dev/null", "node --version &>/dev/null", "grep -r x . 2>&1"}
	if runtime.GOOS == "windows" {
		safe = append(safe, `node --version && ls "C:\proves" 2>nul`, "dir 2>NUL")
	}
	for _, c := range safe {
		if d, why := Classify(c); d != "allow" {
			t.Errorf("%q → %s (%s)", c, d, why)
		}
	}
	for _, c := range []string{"ls > llista.txt", "echo x >> /dev/nullx", "ls 2>nul.txt"} {
		if d, _ := Classify(c); d == "allow" {
			t.Errorf("%q no hauria de passar sense permís", c)
		}
	}
}
