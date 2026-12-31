package web

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func testScene(overlay bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 320, 640))
	fill := func(box image.Rectangle, c color.RGBA) {
		draw.Draw(img, box, &image.Uniform{C: c}, image.Point{}, draw.Src)
	}
	fill(img.Bounds(), color.RGBA{20, 23, 32, 255})
	fill(image.Rect(60, 300, 260, 307), color.RGBA{227, 221, 212, 255})
	fill(image.Rect(88, 317, 232, 323), color.RGBA{230, 223, 213, 255})
	if overlay {
		fill(image.Rect(20, 66, 300, 295), color.RGBA{98, 75, 60, 255})
	}
	return img
}

func TestVisualWaitsForSceneAfterMinimalBuild(t *testing.T) {
	ctx := context.Background()
	c := newCodeReview("Fes un joc Android", agent.ModeCode, true)
	c.observeResult(reviewTool("local_art", "asset", "original"), "art", "")
	c.observe(reviewTool("write", "success"))
	loading := visualJPEG(testScene(false))
	scene := visualJPEG(testScene(true))
	c.observe(reviewTool("screenshot", "ok", loading))
	read := func(_ context.Context, h []llm.Message) (string, error) {
		if len(h[1].Images) != 2 || h[1].Images[0] != scene || h[1].Images[1] != "original" {
			t.Fatal("wrong review point")
		}
		return "{}", nil
	}
	for step := 3; step <= 5; step++ {
		c.checkpoint(ctx, step, 40, false, read)
	}
	if c.artRead || !c.captured || !c.sparseView || !strings.Contains(c.artNote, "loading") || c.artReference == "" {
		t.Fatal("spent the art pass before a scene was available")
	}
	c.observe(reviewTool("screenshot", "ok", scene))
	c.checkpoint(ctx, 7, 40, false, read)
	if !c.artRead || c.sparseView || c.artReference != "" || c.artNote != "" || len(c.images) != 2 {
		t.Fatal("did not preserve review evidence")
	}
}

func TestVisualSparseStillEligibleForFinalCheck(t *testing.T) {
	c := newCodeReview("Crea un joc per al mòbil", agent.ModeCode, true)
	c.observe(reviewTool("write", "ok"))
	frame := visualJPEG(testScene(false))
	c.observe(reviewTool("screenshot", "ok", frame))
	calls := 0
	read := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if h[0].Content != independentReview || len(h[1].Images) != 1 || h[1].Images[0] != frame {
			t.Fatal("lost original evidence")
		}
		return "{}", nil
	}
	c.checkpoint(context.Background(), 4, 40, false, read)
	c.checkpoint(context.Background(), 35, 40, true, read)
	if calls != 1 || !c.reserved {
		t.Fatal(calls)
	}
}

func TestProjectArtFramingRespectsTransparencyAndOrientation(t *testing.T) {
	for _, test := range []struct {
		box  image.Rectangle
		fill color.Color
		want string
	}{
		{image.Rect(0, 60, 320, 560), color.Black, "x=0, y=60, width=320, height=500"},
		{image.Rect(32, 0, 270, 640), color.White, "x=32, y=0, width=238, height=640"},
		{image.Rect(0, 60, 320, 560), color.Transparent, ""},
		{image.Rect(0, 60, 320, 640), color.Black, ""},
		{image.Rect(0, 2, 320, 635), color.Black, ""},
		{image.Rectangle{}, color.Black, ""},
	} {
		img := testScene(true)
		draw.Draw(img, img.Bounds(), &image.Uniform{C: test.fill}, image.Point{}, draw.Src)
		draw.Draw(img, test.box, testScene(true), test.box.Min, draw.Src)
		got := framingHint(img)
		if (got == "") != (test.want == "") || !strings.Contains(got, test.want) {
			t.Errorf("box %v, got %q", test.box, got)
		}
	}
}

func TestVisualWaitsForCenteredLogo(t *testing.T) {
	splash := image.NewRGBA(image.Rect(0, 0, 320, 640))
	draw.Draw(splash, splash.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(splash, image.Rect(106, 266, 214, 374), image.Black, image.Point{}, draw.Src)
	if !sparseScreen(visualJPEG(splash)) {
		t.Error("centered startup logo should not use the design review")
	}
	draw.Draw(splash, image.Rect(60, 456, 260, 512), image.Black, image.Point{}, draw.Src)
	if sparseScreen(visualJPEG(splash)) {
		t.Error("view with controls must remain eligible")
	}
}
