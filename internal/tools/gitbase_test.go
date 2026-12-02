package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func baseRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t", "-c", "core.autocrlf=false"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	write(t, dir, "a.go", "package a\n")
	write(t, dir, "b.go", "package b\n")
	run("add", ".")
	run("commit", "-qm", "inici")
	return dir
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// La feina sense commit que ja hi era quan va arrencar el torn (d'una altra
// sessió) no surt al diff del torn; el que fa el torn, sí.
func TestGitDiffSinceIgnoraLaFeinaDAbans(t *testing.T) {
	dir := baseRepo(t)
	write(t, dir, "a.go", "package a\n\n// d'una altra sessió\n")
	write(t, dir, "aliena.txt", "nou d'una altra sessió\n")

	base := GitSnapshot(dir)
	if base.Commit == "" {
		t.Fatal("amb canvis, la base ha de ser un commit")
	}
	if d := GitDiffSince(dir, base); d != "" {
		t.Fatalf("sense canvis del torn, el diff ha de ser buit:\n%s", d)
	}

	write(t, dir, "b.go", "package b\n\n// del torn\n")
	write(t, dir, "nou.go", "package nou\n")
	d := GitDiffSince(dir, base)
	for _, want := range []string{"b.go", "// del torn", "nou.go"} {
		if !strings.Contains(d, want) {
			t.Errorf("hi falta %q:\n%s", want, d)
		}
	}
	for _, no := range []string{"d'una altra sessió", "aliena.txt"} {
		if strings.Contains(d, no) {
			t.Errorf("no hi hauria de ser %q:\n%s", no, d)
		}
	}
	// El diff complet de sempre continua veient-ho tot.
	if !strings.Contains(GitDiff(dir), "aliena.txt") {
		t.Error("GitDiff ha de continuar ensenyant tot el directori")
	}
}

// Un directori net: la base és HEAD.
func TestGitDiffSinceDesDeHEAD(t *testing.T) {
	dir := baseRepo(t)
	base := GitSnapshot(dir)
	if base.Commit != "" {
		t.Fatalf("net, sense commit de base: %q", base.Commit)
	}
	write(t, dir, "a.go", "package a\n\n// canvi\n")
	if d := GitDiffSince(dir, base); !strings.Contains(d, "// canvi") {
		t.Fatalf("hi falta el canvi:\n%s", d)
	}
}

// Les cerques no entren a les altres còpies del repo.
func TestIsWorktreesDir(t *testing.T) {
	for path, want := range map[string]bool{
		filepath.Join("repo", ".claude", "worktrees"): true,
		filepath.Join("repo", ".gregal", "worktrees"): true,
		filepath.Join("repo", "docs", "worktrees"):    false,
		filepath.Join("repo", ".claude"):              false,
	} {
		if got := isWorktreesDir(path); got != want {
			t.Errorf("%s: %v, vol %v", path, got, want)
		}
	}
}
