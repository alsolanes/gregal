package tools

import "testing"

// Una ordre dins d'una altra és una ordre: es pregunta igual que si anés sola.
func TestNestedCommandsAsk(t *testing.T) {
	for _, cmd := range []string{
		`grep -l x *.pid | xargs kill`, `pgrep node | xargs -r -n 1 kill -9`, `echo x | xargs -I{} sh -c 'kill {}'`,
		`echo "$(shutdown now)"`, "echo \"`shutdown now`\"", `echo $(echo a; reboot)`, `diff <(reboot) b.txt`,
		`echo "$(echo "$(reboot)")"`, `if test -f a; then reboot; fi`, `for p in 1 2; do kill $p; done`,
		`(cd x && git push)`, `echo $(cat a` + "\n" + `reboot`,
	} {
		if _, ok := Risky(cmd, "/p", "/h"); !ok {
			t.Errorf("hauria de preguntar: %s", cmd)
		}
	}
}

func TestNestedReadsDoNotAsk(t *testing.T) {
	for _, cmd := range []string{
		`echo "avui és $(date +%F)"`, `echo $((1 + 2))`, `echo '$(reboot)'`, `ls | xargs -n1 basename`,
		`for f in *.go; do gofmt -l "$f"; done`, `if [ -f a ]; then cat a; fi`, `diff <(sort a) <(sort b)`,
		`git commit -m "Arregla kill (i reboot)"`, `X=$(grep -c 'reboot' log) && echo $X`, `(npm test)`,
		`git ls-files | xargs grep -n "kill"`, `echo "l'ordre: $(git log -1 --format='%s')"`,
	} {
		if r, ok := Risky(cmd, "/p", "/h"); ok {
			t.Errorf("%s: pregunta per %v", cmd, r)
		}
	}
	if all := RiskyAll(`echo $(echo a; reboot)`, "/p", "/h"); len(all) != 1 {
		t.Errorf("una sola ordre, una sola targeta: %v", all)
	}
}
