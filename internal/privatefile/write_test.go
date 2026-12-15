package privatefile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteProtectsPrivateSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "prefs")
	if err := os.WriteFile(path, []byte("old settings"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0 {
		t.Fatalf("private mode: %v %v", st, err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0600); err != nil {
			t.Error(err)
		}
	})
	if Write(dir, nil) == nil || Write(path, []byte("bad")) == nil {
		t.Error("overwrote a directory or a read-only file")
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "new" {
		t.Errorf("lost settings: %q, %v", raw, err)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Error("leaked temp file")
	}
}

func TestWriteKeepsSymlink(t *testing.T) {
	dir := t.TempDir()
	target, link := filepath.Join(dir, "prefs"), filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal("cannot create settings symlink", err)
	}
	if Write(link, nil) == nil {
		t.Error("replaced a dangling symlink")
	}
	if err := Write(target, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := Write(link, []byte("two")); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(target); err != nil || string(raw) != "two" {
		t.Error("did not preserve the link")
	}
}
