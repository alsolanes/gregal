//go:build live

// Prova de debò: engega Chrome/Edge. go test -tags live ./internal/tools -run ScreenshotPageDeDebo
package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScreenshotPageDeDebo(t *testing.T) {
	dir := t.TempDir()
	html := `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><title>Prova</title><style>.ample{width:900px;background:red}</style><div class="ample">hola</div><script src="app.js"></script>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "app.js"), []byte(`console.error("trencat"); noExisteix();`), 0o644)
	out, imgs, err := ScreenshotPage(context.Background(), ScreenshotArgs{Target: "page", Path: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(out)
	if len(imgs) != 2 || !strings.Contains(out, "OVERFLOW") || strings.Contains(out, "no <meta") || !strings.Contains(out, "trencat") || !strings.Contains(out, "noExisteix") {
		t.Fatalf("%d imatges, sortida:\n%s", len(imgs), out)
	}
}
