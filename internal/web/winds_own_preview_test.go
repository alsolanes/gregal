package web

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOnlySitesMadeInThisJobAreOwn(t *testing.T) {
	ws, ctx := t.TempDir(), context.Background()
	write := func(p string) string { return `{"path":"` + p + `","content":"x"}` }
	fresh := newPageDir(ws, "write", write("app/index.html"))
	if fresh != filepath.Join(ws, "app") {
		t.Fatalf("new site: %q", fresh)
	}
	var b windSiteChecks
	b.noteMade(ctx, fresh)
	if !b.madeHere(ctx, fresh) || b.madeHere(ctx, filepath.Join(ws, "old")) {
		t.Fatal("wrong site taken as own")
	}
	if err := os.MkdirAll(filepath.Join(ws, "old"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "old", "index.html"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"write", "old/extra.html"}, {"write", "old/index.html"}, {"edit", "app/index.html"}, {"write", "app/style.css"}} {
		if d := newPageDir(ws, c[0], write(c[1])); d != "" {
			t.Errorf("%v counted as a new site: %s", c, d)
		}
	}
}
