package tools

import (
	"strings"
	"testing"
)

// Una opció llarga d'un script (--force-plain) no és codi en una cadena: la
// comanda es mira per programes, i una paraula dins d'un argument no la
// bloqueja. Mesurat el 2026-12-04: aquest printf va tancar una tasca autònoma.
func TestOpcioLlargaNoEsCodiEnCadena(t *testing.T) {
	passen := []string{
		`printf '%s\n' '{"id":"a","code":"x=41"}' '{"op":"shutdown"}' | python backend/kernel_helper.py --force-plain`,
		`python tool.py --check 'reboot'`,
		`node build.js --cache --note "sudo is not needed"`,
		`python -m pytest --cov -k shutdown`,
	}
	for _, cmd := range passen {
		if d := ordreDenegada(cmd); d != "" {
			t.Errorf("%q no s'ha de denegar: %q", cmd, d)
		}
	}
	// El codi en una cadena continua mirat per subcadena, i l'ordre de debò,
	// denegada.
	denegades := []struct {
		cmd      string
		enCadena bool
	}{
		{`python -c "import os; os.system('shutdown /s')"`, true},
		{`node --eval "require('child_process').exec('shutdown /s')"`, true},
		{`node --eval="require('child_process').exec('reboot')"`, true},
		{`bash -lc 'sudo ls'`, true},
		// Opcions llargues de l'intèrpret, abans de cap script.
		{`pwsh --c "shutdown /s /t 0"`, true},
		{`powershell --com "Remove-Item -Recurse C:/x"`, true},
		{`su --session-command "reboot"`, true},
		{`fish --init-command "shutdown now"`, true},
		{`node --experimental-loader data:text/javascript,x --note shutdown`, true},
		// I les que carreguen codi, també després del script.
		{`node build.js --eval "require('child_process').exec('reboot')"`, true},
		{`shutdown /s /t 0`, false},
		{`python tool.py --force-plain && shutdown /s`, false},
		{`python tool.py --force-plain | sudo tee x`, false},
	}
	for _, c := range denegades {
		d, enCadena := ordreDenegadaOn(c.cmd, false)
		if d == "" || enCadena != c.enCadena {
			t.Errorf("%q: patró %q, enCadena %v (volia denegada, enCadena %v)", c.cmd, d, enCadena, c.enCadena)
		}
	}
}

// Quan el patró surt de codi en una cadena, el motiu diu què passa i com
// continuar; l'ordre de debò rep el motiu curt de sempre.
func TestMotiuOrdreDenegadaEnCadena(t *testing.T) {
	if got := motiuOrdreDenegadaOn("shutdown", false); got != "patró bloquejat: shutdown" {
		t.Errorf("l'ordre de debò no porta pista: %q", got)
	}
	got := motiuOrdreDenegadaOn("shutdown", true)
	if !strings.HasPrefix(got, "patró bloquejat: shutdown") || !strings.Contains(got, "write or edit tool") || !strings.Contains(got, "«shutdown»") {
		t.Errorf("en una cadena ha de dir com continuar: %q", got)
	}
	// curl ja té la seva pista.
	if got := motiuOrdreDenegadaOn("curl", true); got != motiuOrdreDenegada("curl") {
		t.Errorf("curl conserva la seva pista: %q", got)
	}
	_, motiu := Classify(`python -c "s.replace('shutdown','quit')"`)
	if !strings.Contains(motiu, "write or edit tool") {
		t.Errorf("la política ha de donar la pista: %q", motiu)
	}
}
