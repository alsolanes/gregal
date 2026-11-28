package agent

import (
	"os"
	"path/filepath"

	"strings"
	"testing"
)

func TestExecVerificacioOk(t *testing.T) {
	codi, sortida := execVerificacio(t.Context(), "", "echo hola-verify")
	if codi != 0 {
		t.Fatalf("codi %d, volia 0", codi)
	}
	if !strings.Contains(sortida, "hola-verify") {
		t.Fatalf("sortida %q sense l'eco", sortida)
	}
}

func TestExecVerificacioKo(t *testing.T) {
	codi, _ := execVerificacio(t.Context(), "", "exit 3")
	if codi != 3 {
		t.Fatalf("codi %d, volia 3", codi)
	}
}

func TestVerifyEnvTeGo(t *testing.T) {
	trobats := []string{}
	for _, d := range []string{"sdk/go/bin", "go/bin", ".local/bin"} {
		if st, err := os.Stat(filepath.Join(os.Getenv("HOME"), d)); err == nil && st.IsDir() {
			trobats = append(trobats, d)
		}
	}
	if len(trobats) == 0 {
		t.Skip("sense toolchains coneguts en aquesta màquina")
	}
	env := verifyEnv()
	var path string
	for _, kv := range env {
		if strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			path = kv
		}
	}
	for _, d := range trobats {
		if !strings.Contains(path, filepath.FromSlash(d)) {
			t.Fatalf("el PATH del gate no inclou %s", d)
		}
	}
}
