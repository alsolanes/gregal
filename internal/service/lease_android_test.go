package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAndroidLeaseSurvivesInterruptedStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), LockName)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	first, err := acquireLease(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquireLease(path); err == nil {
		t.Fatal("second server acquired a live lock")
	}
	// Simulate process death without Release.
	if err := first.file.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := acquireLease(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Release(); err != nil {
		t.Fatal(err)
	}
}
