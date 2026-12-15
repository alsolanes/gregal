package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverviewPorcelain(t *testing.T) {
	raw := "# branch.head feature/x\x00" +
		"1 .M N... 1 2 3 a b a b\tc\n.txt\x00" +
		"2 R. N... 1 2 3 a b R100 final name\x00? old name\x00" +
		"u UU N... 1 2 3 4 a b c conflict.go\x00" +
		"? nou.txt\x00" +
		"1 D. N... 1 2 3 a b gone.txt\x00" +
		"? partial"
	got := parseOverview([]byte(raw))
	if got.Branch != "feature/x" || got.Conflicts != 1 || !got.Partial || got.Count != 5 || len(got.Files) != 4 {
		t.Fatalf("overview=%+v", got)
	}
	for i, want := range []GitOverviewFile{{"a b\tc\n.txt", "modified"}, {"final name", "renamed"}, {"conflict.go", "conflict"}, {"nou.txt", "untracked"}} {
		if got.Files[i] != want {
			t.Errorf("%+v, want %+v", got.Files[i], want)
		}
	}
}

func TestOverviewRealRepository(t *testing.T) {
	root := gitRepo(t)
	if got := WorkspaceOverview(t.Context(), root); !got.Available || got.Count != 0 || got.Branch == "" {
		t.Fatal(got)
	}
	for _, name := range []string{"a.txt", "foto gran.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(strings.Repeat("SECRET\n", 10000)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got := WorkspaceOverview(t.Context(), root)
	raw, _ := json.Marshal(got)
	if !got.Available || got.Count != 2 || got.Partial || strings.Contains(string(raw), "SECRET") || len(raw) > 512 {
		t.Fatalf("status should be small and independent of contents: %d bytes", len(raw))
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if WorkspaceOverview(ctx, root).Available {
		t.Fatal("canceled request must not report a clean project")
	}
}
