package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Un git que no acaba no pot deixar penjat qui el crida: passat GitTimeout,
// GitDiff fa com si no hi hagués repo. Abans el final d'un torn de Codi va
// quedar 88 minuts esperant l'estat del repo i el diff per al revisor.
func TestGitDiffGivesUpAfterGitTimeout(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@example.org"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hola\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if GitDiff(dir) == "" {
		t.Fatal("amb temps, GitDiff veu el fitxer nou")
	}
	old := GitTimeout
	GitTimeout = time.Nanosecond
	defer func() { GitTimeout = old }()
	start := time.Now()
	if d := GitDiff(dir); d != "" {
		t.Fatalf("passat el termini, GitDiff torna buit: %q", d)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("GitDiff no ha respectat el termini")
	}
}
