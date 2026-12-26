package shell

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// L'intèrpret triat ha d'existir i executar de debò una ordre: és el que
// va fallar al portable de Windows ("sh" a pèl, sense mirar si hi era).
func TestArgvExecutaAQualsevolSO(t *testing.T) {
	name, args := Argv("echo hola-des-de-la-shell")
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	if !strings.Contains(string(out), "hola-des-de-la-shell") {
		t.Fatalf("sortida inesperada de %s: %q", name, out)
	}
	if Name() != name {
		t.Fatalf("Name()=%q, Argv diu %q", Name(), name)
	}
}

// A Git Bash les rutes C:\... s'han de traduir a /c/... (si no, cada ls
// amb ruta absoluta falla); URL i la resta no es toquen.
func TestNormalitzaPathsWindows(t *testing.T) {
	if runtime.GOOS != "windows" || !IsPOSIX() {
		t.Skip("només Windows amb sh POSIX")
	}
	for _, c := range []struct{ in, want string }{
		{`ls "C:\Users\x\f.txt"`, `ls "/c/Users/x/f.txt"`},
		{`type C:/a/b.txt`, `type /c/a/b.txt`},
		{`ls C:\a\b.txt, echo fi`, `ls /c/a/b.txt, echo fi`},
		{`curl https://a.b/c/d`, `curl https://a.b/c/d`},
		{`echo "ratio 3:4"`, `echo "ratio 3:4"`},
		{`ls /c/ja/be`, `ls /c/ja/be`},
		{`echo C:`, `echo C:`},
		{`cp 'C:\a\b.txt' --to=D:\c`, `cp '/c/a/b.txt' --to=/d/c`},
		{`node -e "read('C:/a/b')" C:/c`, `node -e "read('C:/a/b')" /c/c`},
		{`echo "say \"hi\" at C:/a"`, `echo "say \"hi\" at C:/a"`},
		{"cd C:/a && python - <<'E'\nopen('C:/b')\nE", "cd /c/a && python - <<'E'\nopen('C:/b')\nE"},
	} {
		if got := NormalitzaPathsWindows(c.in); got != c.want {
			t.Errorf("%q → %q, volia %q", c.in, got, c.want)
		}
	}
}

func TestNulRedirectionsBecomeDevNullOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" || !IsPOSIX() {
		t.Skip("només amb el sh del Git a Windows")
	}
	cases := map[string]string{
		`node --version && ls x 2>nul`: `node --version && ls x 2>/dev/null`,
		`echo a > NUL && echo b`:       `echo a >/dev/null && echo b`,
		`dir &>nul; echo fet`:          `dir &>/dev/null; echo fet`,
		`cat nul.txt`:                  `cat nul.txt`,
		`echo a >nulles`:               `echo a >nulles`,
	}
	for in, want := range cases {
		if got := NormalitzaPathsWindows(in); got != want {
			t.Errorf("%q → %q, volia %q", in, got, want)
		}
	}
}
