package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecursiveSearchScope(t *testing.T) {
	for cmd, want := range map[string]bool{"cd src && find . -name x | head": true, "grep -rn x . | head": true, "grep -n x a.go": false, "go test ./... | grep x": false, "find . -delete": false, "echo 'grep -r'": false, "grep -r x . && go build": false} {
		if RecursiveSearch(cmd) != want {
			t.Error(cmd)
		}
	}
	root := t.TempDir()
	sub := filepath.Join(root, "copy")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".git", "a.go"} {
		if err := os.WriteFile(filepath.Join(sub, name), []byte("nestedValue"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for dir, want := range map[string]bool{root: false, sub: true} {
		out, err := Grep("nestedValue", dir, "*.go", 10)
		if err != nil || strings.Contains(out, "a.go") != want {
			t.Fatal(out, err)
		}
	}
}
