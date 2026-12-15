package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCrewCopyActionsAreRooted(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "control.txt")
	if err := os.WriteFile(outside, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	b := crewToolBoundary{workspace: dir}
	const task = "mkdir -p tmp/new && touch tmp/new/stamp && echo 'Bon dia' > tmp/new/text && echo Sol >> tmp/new/text && test -s tmp/new/text && cat tmp/new/text"
	out, _, err := b.shellInCopy(t.Context(), task, time.Second)
	if err != nil || out != "Bon dia\nSol\n" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tmp", "new", "stamp")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.shellInCopy(t.Context(), "rm -rf tmp/new", time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tmp", "new")); !os.IsNotExist(err) {
		t.Fatal("scratch folder still present")
	}
	for _, cmd := range []string{
		"echo x > " + shellQuote(filepath.ToSlash(outside)),
		"cat ../not-in-the-copy", "echo x > ../outside.txt",
		"touch .git/config", "touch ./.gregal/config.yaml",
		"echo $HOME", "echo `date`", "echo $(date)", "echo x &",
		"touch first && go test ./...", "cat a | cat", "test -e file; touch second",
		"sleep 0 || echo ignored", "echo word 2> file", "touch file:*", "cat notes*",
		"touch first && touch ../../other", "node --test", "sh ./build.sh",
	} {
		if _, ok := copyPlan(cmd); ok {
			t.Errorf("unexpected plan for %q", cmd)
		}
		if _, _, err := b.shellInCopy(t.Context(), cmd, time.Second); err == nil {
			t.Errorf("unattended command %q succeeded", cmd)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "first")); !os.IsNotExist(err) {
		t.Fatal("partial execution of invalid plan")
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(dir, "link")); err == nil {
		for _, cmd := range []string{"cat link/control.txt", "echo changed > link/control.txt", "rm -rf link"} {
			if _, _, err := b.shellInCopy(t.Context(), cmd, time.Second); err == nil {
				t.Fatalf("link %q was accepted", cmd)
			}
		}
	}
	if raw, err := os.ReadFile(outside); err != nil || string(raw) != "original" {
		t.Fatalf("control %q %v", raw, err)
	}
}

func TestCrewActualCommandsRequireFreshConsent(t *testing.T) {
	dir := t.TempDir()
	const cmd = "echo hello && echo world"
	const host = "go version"
	var asked int
	b := crewToolBoundary{workspace: dir, confirmHost: func(_ context.Context, s string, d time.Duration) bool {
		asked++
		if s != host || d != 15*time.Second {
			t.Fatalf("confirmation for %q %v", s, d)
		}
		return asked == 1
	}}
	for _, safe := range []string{cmd, "sleep 0"} {
		if _, _, err := b.shellInCopy(t.Context(), safe, time.Second); err != nil {
			t.Fatal(err)
		}
	}
	if asked != 0 {
		t.Fatal("an internal operation asked for host privileges")
	}
	out, _, err := b.shellInCopy(t.Context(), host, 15*time.Second)
	if err != nil || !strings.Contains(out, "go version") {
		t.Fatalf("approved check %q %v", out, err)
	}
	if _, _, err := b.shellInCopy(t.Context(), host, 15*time.Second); err == nil || !strings.Contains(err.Error(), "NOT RUN") {
		t.Fatalf("reused an old host permission: %v", err)
	}
	if _, _, err := b.shellInCopy(t.Context(), "npm install -g example", 15*time.Second); err == nil {
		t.Fatal("global change allowed")
	}
	if asked != 2 {
		t.Fatalf("wanted two one-shot confirmations, got %d", asked)
	}
}
