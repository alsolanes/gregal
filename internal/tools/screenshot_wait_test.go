package tools

import (
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestScreenshotRequestedDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, ms := range []int{-10, 0, 1800, 90000} {
			start := time.Now()
			err := waitForShot(t.Context(), ms)
			elapsed := time.Since(start)
			if err != nil || elapsed != time.Duration(max(0, min(ms, 5000)))*time.Millisecond {
				t.Fatal(ms, elapsed, err)
			}
		}
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Millisecond)
		defer cancel()
		start := time.Now()
		if err := waitForShot(ctx, 1800); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 15*time.Millisecond {
			t.Fatal(err)
		}
	})
}

func TestScreenshotDistinctFilesAndFailureCleanup(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(key, dir)
	}
	// No device or screen access in these tests.
	save := func(_ context.Context, out string) error {
		f, err := os.Create(out)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		return png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	}
	seen := make(map[string]bool)
	for range 4 {
		name, err := shotFile(t.Context(), save)
		if err != nil || name == "" || seen[name] || filepath.Ext(name) != ".png" {
			t.Fatal(err, name)
		}
		seen[name] = true
		t.Cleanup(func() { _ = os.Remove(name) })
	}
	var partial string
	_, err := shotFile(t.Context(), func(_ context.Context, path string) error {
		partial = path
		return os.WriteFile(path, []byte("partial"), 0600)
	})
	if err == nil || partial == "" {
		t.Error("accepted a partial image")
	}
	if _, err := os.Stat(partial); !errors.Is(err, os.ErrNotExist) {
		t.Error("left an unreadable capture")
	}
}
