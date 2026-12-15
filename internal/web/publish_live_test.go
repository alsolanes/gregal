package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishDoesNotChangePrivateOrLANToPublicFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GREGAL_PROJECTES", dir)
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_PUBLISH_DOMAIN", "")
	s, _ := companionTestServer(t)
	// No usable site name for a bare folder with a leading underscore.
	root := filepath.Join(dir, "_")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("prova"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{`{"dir":"_","visibility":"lan"}`, `{"dir":"_","visibility":"private"}`, `{"dir":"_","preview":true}`} {
		out, err := s.runPublishTool(context.Background(), dir, args)
		if err == nil || !strings.Contains(err.Error(), "No public copy") || out != "" {
			t.Errorf("%s: %q, %v", args, out, err)
		}
	}
}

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
	want := "project:cafe/index.html"
	if !strings.Contains(out, want) || !strings.Contains(out, "instead of publishing again") || strings.Contains(out, s.previewBase()) {
		t.Fatalf("sense enllaç en directe (%s): %s", want, out)
	}
	if got := s.livePreviewPath(t.TempDir()); got != "" {
		t.Fatalf("una carpeta de fora no té previsualització: %q", got)
	}
}
