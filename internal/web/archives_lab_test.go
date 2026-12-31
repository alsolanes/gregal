//go:build gregal_lab

package web

import (
	"archive/zip"
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// zipPNG reads one PNG asset from a lab archive. The archives of the
// review round are the offline fixtures; they are never modified and the
// tests require GREGAL_LAB_DIR.
func zipPNG(t *testing.T, archive, path string) image.Image {
	t.Helper()
	r, err := zip.OpenReader(filepath.Join(os.Getenv("GREGAL_LAB_DIR"), archive))
	if err != nil {
		t.Fatalf("lab fixture %s unavailable: %v", archive, err)
	}
	defer func() { _ = r.Close() }()
	for _, f := range r.File {
		if f.Name != path {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rc.Close() }()
		data := make([]byte, f.UncompressedSize64)
		if _, err := io.ReadFull(rc, data); err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return nrgba(img)
	}
	t.Fatalf("%s: missing %s", archive, path)
	return nil
}

func nrgba(img image.Image) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	return dst
}

// The same checks against the real hero asset of the review round, when
// the lab archives are available.
func TestObservatoryLabHero(t *testing.T) {
	assertHeroThroughVisualPipeline(t, nrgba(zipPNG(t, "observatori-y.zip", "assets/nit-pirineu.png")))
}

// The real cutouts of the review round, when the lab archives are
// available: the sleeping pose is about +20 degrees, the others silent.
func TestSilhouetteLabPoses(t *testing.T) {
	sleeping := nrgba(zipPNG(t, "vida-i-fonts.zip", "assets/nora_sleeping.png"))
	_, note := transparentAsset(sleeping, "")
	if !strings.Contains(note, "about +20 degrees") {
		t.Fatalf("sleeping cutout angle not reproduced: %q", note)
	}
	if !strings.Contains(note, "match the head to the pillow") {
		t.Fatalf("support guidance missing: %q", note)
	}
	if !strings.Contains(note, "x=81 y=172 width=375 height=190") {
		t.Fatalf("cutout bounds changed: %q", note)
	}
	for _, name := range []string{"assets/nora_eating.png", "assets/nora_working.png", "assets/nora_standing.png"} {
		_, note := transparentAsset(nrgba(zipPNG(t, "vida-i-fonts.zip", name)), "")
		if strings.Contains(note, "degrees") {
			t.Fatalf("%s wrongly flagged as diagonal: %q", name, note)
		}
	}
}
