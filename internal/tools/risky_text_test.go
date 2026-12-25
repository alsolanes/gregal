package tools

import (
	"strings"
	"testing"
)

func TestReadingTheSystemDoesNotAsk(t *testing.T) {
	for _, cmd := range []string{
		`tail -50 /var/log/x.log | grep -Ei 'error|warn|restart|shutdown|start' | tail -20`,
		`for f in *.log; do tail $f | grep -E "level=(ERROR|WARN)|reboot|kill"; done`,
		`systemctl --user show x.service -p ExecStart -p Restart`,
		`systemctl status x restart`,
		`systemctl --no-pager list-timers | grep 'a;reboot'`,
	} {
		if r, ok := Risky(cmd, "/p", "/h"); ok {
			t.Errorf("%s: pregunta per %v", cmd, r)
		}
	}
}

// Res del que s'executa no es pot amagar darrere d'un grep.
func TestSearchTextNeverHidesACommand(t *testing.T) {
	for _, cmd := range []string{
		`grep 'a' x; reboot`, `grep 'a|b' x | xargs reboot`, `grep "$(reboot; echo a)" x`,
		"grep \"`reboot; echo a`\" x", `echo 'x | grep '; reboot; echo ''`, `echo "x | grep "; reboot; echo ""`,
		"# l'app\necho 'b|grep c' ; reboot; echo 'd'", `grep $'a\'b' x; reboot; echo 'c'`, `grep 'a' <(reboot)`,
		`bash -c "grep 'a' x; reboot"`, `eval grep 'x; reboot'`, `ssh h grep 'x; reboot'`, `grep x\' y; reboot; echo \'`,
		`rg --pre 'sh; reboot' x`, `grep 'a; reboot`, "grep 'a' x\nreboot", `grep 'a' x&reboot`,
	} {
		if got := WithoutSearchText(cmd); !strings.Contains(got, "reboot") {
			t.Errorf("ha amagat una ordre: %s → %s", cmd, got)
		}
	}
	for _, cmd := range []string{
		`grep 'a' x; reboot`, `echo 'x | grep '; reboot; echo ''`, `systemctl -H show restart x`, `systemctl --host show restart x`,
		`systemctl --user restart show`, `systemctl daemon-reload`,
	} {
		if _, ok := Risky(cmd, "/p", "/h"); !ok {
			t.Errorf("hauria de preguntar: %s", cmd)
		}
	}
}
