package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Les captures es desen a part de la reproducció i les velles s'esborren.
func TestSaveTurnShotPrunesOldOnes(t *testing.T) {
	dir := t.TempDir()
	c := &computerStore{dir: dir}
	first := c.saveTurnShot("local", []byte{0xff, 0xd8})
	if first == "" {
		t.Fatal("no s'ha desat")
	}
	if b, ok := c.shot("local", first); !ok || len(b) != 2 {
		t.Fatal("no es pot servir")
	}
	if got := c.recent("local", 0, 0); len(got) != 0 {
		t.Fatalf("no és cap acció de la reproducció: %d", len(got))
	}
	for i := 0; i < turnShotsKeep; i++ {
		c.saveTurnShot("local", []byte{1})
	}
	if _, ok := c.shot("local", first); ok {
		t.Fatal("la més vella s'havia d'esborrar")
	}
	b, _ := os.ReadFile(filepath.Join(c.ownerDir("local"), "torns.txt"))
	if n := len(strings.Fields(string(b))); n != turnShotsKeep {
		t.Fatalf("índex: %d", n)
	}
}
