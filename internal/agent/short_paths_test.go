package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What a search returns must open with read as it is written.
func TestSearchAboveWorkingFolderReturnsFullPaths(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	file := filepath.Join(work, "rebuts", "a.txt")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for searched, want := range map[string]string{"": "rebuts/a.txt", work: "rebuts/a.txt", filepath.Dir(file): "rebuts/a.txt", root: file, "rebuts": "rebuts/a.txt", "..": file} {
		if got := shortPaths(file, work, searched); got != want {
			t.Errorf("search in %q: %q, want %q", strings.TrimPrefix(searched, root), got, want)
		}
	}
}
