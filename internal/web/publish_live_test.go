package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Publicar fa una còpia; el resultat diu on es veu la carpeta en directe per
// comprovar un arreglament sense tornar a publicar.
func TestPublishPointsToTheLivePreviewForChecks(t *testing.T) {
	proj := t.TempDir()
	t.Setenv("GREGAL_PROJECTES", proj)
	s, _ := companionTestServer(t)
	web := filepath.Join(proj, "cafe")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte("<h1>Cafè</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := s.runPublishTool(context.Background(), proj, `{"dir":"`+filepath.ToSlash(web)+`","title":"Cafè"}`)
	if err != nil {
		t.Fatal(err)
	}
	want := s.previewBase() + "projectes/cafe/"
	if !strings.Contains(out, want) || !strings.Contains(out, "instead of publishing again") {
		t.Fatalf("sense enllaç en directe (%s): %s", want, out)
	}
	if got := s.livePreviewPath(t.TempDir()); got != "" {
		t.Fatalf("una carpeta de fora no té previsualització: %q", got)
	}
}
