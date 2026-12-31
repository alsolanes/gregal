package web

import (
	"fmt"
	"image"
	"strings"
	"testing"
)

// A hero photograph (the commission whose booking panel covered part of
// the dome) must pass through Gregal's visual pipeline without a false
// letterbox/crop hint and must count as real content for the composition
// review. The core test uses a generated night-sky scene; the prompt
// guardrails for scene coherence and overlay occlusion stay pinned so the
// critique is not tuned away from the defect class of that round.
func TestObservatoryHeroThroughVisualPipeline(t *testing.T) {
	assertHeroThroughVisualPipeline(t, nightHero(720, 960))
}

// The same checks against the real hero asset of the review round, when
// the lab archives are available.
func TestObservatoryLabHero(t *testing.T) {
	assertHeroThroughVisualPipeline(t, nrgba(zipPNG(t, "observatori-y.zip", "assets/nit-pirineu.png")))
}

func assertHeroThroughVisualPipeline(t *testing.T, hero *image.NRGBA) {
	t.Helper()
	src, ok := decodeVisual(visualJPEG(hero))
	if !ok {
		t.Fatal("hero image failed to decode")
	}
	if hint := framingHint(src); hint != "" {
		t.Fatalf("false crop hint on the hero: %q", hint)
	}
	if sparseScreen(visualJPEG(src)) {
		t.Fatal("a starfield hero must not count as a sparse view")
	}
	if !strings.Contains(artReview, "second moon") || !strings.Contains(artReview, "several aspect ratios") {
		t.Fatal("scene-coherence guard missing from the art review")
	}
	if !strings.Contains(browserVisualWorkflow, "covers part of the hero subject") {
		t.Fatal("overlay guard missing from the browser workflow")
	}
}

// A uniform border is a real defect and must be measured, with the inner
// source rectangle reported exactly.
func TestFramingHintDetectsLetterbox(t *testing.T) {
	hint := framingHint(letterboxHero())
	want := fmt.Sprintf("(x=%d, y=%d, width=%d, height=%d)", 80, 80, 480, 320)
	if !strings.Contains(hint, want) {
		t.Fatalf("letterbox hero not measured: %q", hint)
	}
}

// A small centred mark on a solid background is a loading view, not
// evidence for the composition review.
func TestSparseLoadingView(t *testing.T) {
	if !sparseScreen(visualJPEG(loadingView())) {
		t.Fatal("a loading view with a small centred mark must count as sparse")
	}
}
