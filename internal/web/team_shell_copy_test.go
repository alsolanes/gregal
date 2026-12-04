package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Sense bwrap, el shell de la colla corre a la còpia del seient: hi pot
// executar proves i escriure-hi, però no instal·lar ni tocar el sistema.
func TestCrewShellInCopyRunsInTheSeatCopy(t *testing.T) {
	if crewShellConfined() {
		t.Skip("aquesta màquina té bwrap: s'hi fa servir el shell aïllat")
	}
	copyDir := t.TempDir()
	b := crewToolBoundary{workspace: copyDir, allowed: []string{"out.txt"}}
	out, _, err := b.execute(context.Background(), "bash", `{"command":"echo hola > out.txt && cat out.txt"}`)
	if err != nil {
		t.Fatalf("shell: %v (%s)", err, out)
	}
	if !strings.Contains(out, "hola") {
		t.Fatalf("sortida = %q", out)
	}
	if raw, err := os.ReadFile(filepath.Join(copyDir, "out.txt")); err != nil || !strings.Contains(string(raw), "hola") {
		t.Fatalf("havia d'escriure a la còpia: %v %q", err, raw)
	}
	if _, _, err := b.execute(context.Background(), "bash", `{"command":"npm install -g cowsay"}`); err == nil || !strings.Contains(err.Error(), "NOT RUN") {
		t.Fatalf("instal·lar global s'havia de denegar: %v", err)
	}
	ro := crewToolBoundary{workspace: copyDir, readOnly: true}
	if _, _, err := ro.execute(context.Background(), "bash", `{"command":"echo x"}`); err == nil {
		t.Fatal("un seient de només lectura no té shell sense aïllament")
	}
}

func TestCrewShellEnvDropsCredentials(t *testing.T) {
	env := crewShellEnv([]string{"PATH=/bin", "OPENAI_API_KEY=x", "GH_TOKEN=y", "GREGAL_API_TOKEN=z", "DB_PASSWORD=w", "HOME=/h"})
	if strings.Join(env, ",") != "PATH=/bin,HOME=/h" {
		t.Fatalf("env = %v", env)
	}
}

// El shell de la colla respecta el timeout de la crida, com fora: abans
// tallava sempre als 2 minuts encara que l'eina oferís fins a 600 s.
func TestCrewShellHonoursTheTimeoutArgument(t *testing.T) {
	b := crewToolBoundary{workspace: t.TempDir()}
	start := time.Now()
	if _, _, err := b.execute(context.Background(), "bash", `{"command":"sleep 4","timeout":1}`); err == nil {
		t.Fatal("havia de tallar a 1 s")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatalf("no ha respectat el timeout: %v", time.Since(start))
	}
	if out, _, err := b.execute(context.Background(), "bash", `{"command":"sleep 1 && echo fet","timeout":10}`); err != nil || !strings.Contains(out, "fet") {
		t.Fatalf("amb 10 s n'hi ha prou: %v %q", err, out)
	}
}
