package web

import (
	"fmt"
	"image"
	"regexp"
	"strings"
	"testing"
)

// A lying cutout about twenty degrees off the horizontal must have that
// axis measured and reported with the support guidance and the exact
// subject bounds; upright and compact poses must stay silent. The core
// test generates the cutouts with the standard library.
func TestSilhouetteGeneratedPoses(t *testing.T) {
	sleeping := capsuleCutout(480, 300, 60, 120, 400, 240, 26)
	_, note := transparentAsset(sleeping, "")
	if angle := silhouetteAngle(note); angle < 15 || angle > 25 || angle <= 0 {
		t.Fatalf("lying cutout axis not measured as about +20 degrees: %q", note)
	}
	if !strings.Contains(note, "match the head to the pillow") {
		t.Fatalf("support guidance missing: %q", note)
	}
	b := opaqueBounds(sleeping)
	want := fmt.Sprintf("x=%d y=%d width=%d height=%d", b.Min.X, b.Min.Y, b.Dx(), b.Dy())
	if !strings.Contains(note, want) {
		t.Fatalf("cutout bounds changed: got %q, want %s", note, want)
	}
	for name, img := range map[string]*image.NRGBA{
		"standing": capsuleCutout(480, 300, 240, 40, 240, 250, 30),
		"eating":   ellipseCutout(480, 300, 240, 150, 70, 55),
	} {
		if _, note := transparentAsset(img, ""); strings.Contains(note, "degrees") {
			t.Fatalf("%s pose wrongly flagged as diagonal: %q", name, note)
		}
	}
}

var silhouetteAngleRe = regexp.MustCompile(`about \+?(\d+) degrees`)

// silhouetteAngle extracts the measured axis angle from a hint note.
func silhouetteAngle(note string) int {
	m := silhouetteAngleRe.FindStringSubmatch(note)
	if m == nil {
		return -1
	}
	n := 0
	for _, r := range m[1] {
		n = n*10 + int(r-'0')
	}
	return n
}
