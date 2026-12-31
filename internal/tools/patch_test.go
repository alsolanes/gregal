package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePatchTmp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// Tres blocs d'un cop, inclosa inserció per línia.
func TestPatchMulti(t *testing.T) {
	p := writePatchTmp(t, "a1\nb1\nc1\nd1\n")
	err := Patch(p, []PatchOp{
		{Old: "a1", New: "a2"},
		{Old: "c1", New: "c2"},
		{AfterLine: 2, New: "X"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := string(mustReadPatch(t, p))
	if got != "a2\nb1\nX\nc2\nd1\n" {
		t.Fatalf("resultat: %q", got)
	}
}

// Bloc ambigu: error i fitxer intacte (atomicitat).
func TestPatchAtomic(t *testing.T) {
	orig := "x\ny\nx\n"
	p := writePatchTmp(t, orig)
	if err := Patch(p, []PatchOp{{Old: "a-ok", New: "b"}, {Old: "x", New: "z"}}); err == nil {
		t.Fatal("hauria de fallar (ambigu)")
	}
	if got := string(mustReadPatch(t, p)); got != orig {
		t.Fatalf("fitxer tocat: %q", got)
	}
	if err := Patch(p, []PatchOp{{Old: "no-hi-és", New: "b"}}); err == nil {
		t.Fatal("hauria de fallar (absent)")
	}
	if got := string(mustReadPatch(t, p)); got != orig {
		t.Fatalf("fitxer tocat: %q", got)
	}
	if err := Patch(p, []PatchOp{{AfterLine: 99, New: "b"}}); err == nil {
		t.Fatal("hauria de fallar (fora de rang)")
	}
}

func mustReadPatch(t *testing.T, p string) []byte {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestPatchAmbiguousSavedLines(t *testing.T) {
	orig := "one\r\nα\r\nSECRET_CONTEXT\r\nβ\r\nα\r\nend\r\n"
	p := writePatchTmp(t, orig)
	err := Patch(p, []PatchOp{{AfterLine: 1, New: "earlier\nchanges"}, {Old: "α", New: "x"}})
	if err == nil || !strings.Contains(err.Error(), "lines [2 5]") || !strings.Contains(err.Error(), "No edits") || strings.Contains(err.Error(), "SECRET_CONTEXT") {
		t.Fatal(err)
	}
	if got := string(mustReadPatch(t, p)); got != orig {
		t.Fatal("failed patch saved earlier ops")
	}
	if err := Edit(p, "α", "x"); err == nil || !strings.Contains(err.Error(), "lines [2 5]") {
		t.Fatal(err)
	}
}

func TestAmbiguousLinesBounded(t *testing.T) {
	if s := matchingLines(strings.Repeat("x\nx\n", 100), "x\nx\n"); !strings.Contains(s, "[1 3 5 7 9 11]") {
		t.Fatal(s)
	}
	if s := matchingLines("abc abc\r\nabc\r\n", "abc"); !strings.Contains(s, "[1 2]") {
		t.Fatal(s)
	}
	if s := matchingLines("llista", "missing"); s != "" {
		t.Fatal(s)
	}
}
