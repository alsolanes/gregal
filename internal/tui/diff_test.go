package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffLinesCanviSimple(t *testing.T) {
	ops := diffLines(splitLines("a\nb\nc"), splitLines("a\nB\nc"))
	var kinds string
	for _, o := range ops {
		kinds += string(o.kind)
	}
	if kinds != " -+ " {
		t.Fatalf("seqüència %q", kinds)
	}
}

func TestExecToolWithDiffReal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(p, []byte("a\nb\nc\n"), 0644); err != nil {
		t.Fatal(err)
	}
	args := fmt.Sprintf(`{"path":%q,"old_string":"b\n","new_string":"B!\n"}`, p)
	out, diff, _, err := execToolWithDiff("edit", args)
	if err != nil {
		t.Fatalf("edit: %v (%s)", err, out)
	}
	if !strings.Contains(diff, "− b") || !strings.Contains(diff, "+ B!") {
		t.Fatalf("diff mut:\n%s", diff)
	}
	// Sense canvis = sense diff.
	_, diff2, _, err := execToolWithDiff("read", fmt.Sprintf(`{"path":%q}`, p))
	if err != nil || diff2 != "" {
		t.Fatalf("read ha de tornar sense diff: %v %q", err, diff2)
	}
}
