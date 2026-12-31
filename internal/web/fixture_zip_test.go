package web

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"math/rand"
	"path/filepath"
	"testing"
)

// zipPNG reads one PNG asset from a lab archive. The archives of the
// review round are the offline fixtures; they are never modified and the
// tests that use them skip without lab/.
func zipPNG(t *testing.T, archive, path string) image.Image {
	t.Helper()
	r, err := zip.OpenReader(filepath.Join("..", "..", "lab", archive))
	if err != nil {
		t.Skipf("lab fixture %s unavailable: %v", archive, err)
	}
	defer r.Close()
	for _, f := range r.File {
		if f.Name != path {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer rc.Close()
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

// The self-contained fixtures below are generated with the standard
// library so the visual pipeline checks run on CI with no archives, no
// binaries and no project assets.

// nightHero renders a synthetic stand-in for the observatory hero: a
// starfield over a mountain ridge with a moon, portrait orientation.
// Every pixel stays outside the near-black and near-white bands that the
// framing check treats as letterboxing, and content spans the canvas.
func nightHero(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h-1)
		row := color.NRGBA{R: uint8(30 - 10*t), G: uint8(30 - 6*t), B: uint8(62 + 20*t), A: 255}
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, row)
		}
	}
	// A ridgeline with two peaks so no full row or column is uniform.
	for x := 0; x < w; x++ {
		u := float64(x) / float64(w-1)
		ridge := float64(h) * (0.68 - 0.07*math.Sin(5*u*math.Pi) - 0.14*math.Exp(-math.Pow((u-0.55)/0.2, 2)))
		for y := int(ridge); y < h; y++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 26, G: 24, B: 32, A: 255})
		}
	}
	// Stars and a moon, capped below the near-white letterbox threshold.
	rng := rand.New(rand.NewSource(7))
	star := color.NRGBA{R: 232, G: 228, B: 206, A: 255}
	for i := 0; i < 900; i++ {
		x := rng.Intn(w)
		y := rng.Intn(int(float64(h) * 0.62))
		img.SetNRGBA(x, y, star)
	}
	moonR := float64(w) / 14
	mx, my := float64(w)*0.74, float64(h)*0.16
	for y := int(my - moonR); y <= int(my+moonR); y++ {
		for x := int(mx - moonR); x <= int(mx+moonR); x++ {
			if x < 0 || y < 0 || x >= w || y >= h {
				continue
			}
			if math.Hypot(float64(x)-mx, float64(y)-my) <= moonR {
				img.SetNRGBA(x, y, color.NRGBA{R: 228, G: 224, B: 198, A: 255})
			}
		}
	}
	return img
}

// letterboxHero centres a smaller night scene inside uniform near-black
// bars: the defect class the framing check exists to flag.
func letterboxHero() *image.NRGBA {
	content := nightHero(480, 320)
	img := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 8, G: 8, B: 8, A: 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(80, 80, 560, 400), content, content.Bounds().Min, draw.Src)
	return img
}

// loadingView mimics an Android cold start: a small centred mark on a
// solid background, the sparse view the composition review must skip.
func loadingView() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 640, 960))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 40, G: 44, B: 52, A: 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(280, 430, 360, 510), image.NewUniform(color.NRGBA{R: 214, G: 216, B: 224, A: 255}), image.Point{}, draw.Src)
	return img
}

// capsuleCutout renders a solid capsule between two points on a fully
// transparent canvas: a lying or standing figure cutout.
func capsuleCutout(w, h int, x0, y0, x1, y1, radius float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fg := color.NRGBA{R: 188, G: 152, B: 112, A: 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if segDist(float64(x), float64(y), x0, y0, x1, y1) <= radius {
				img.SetNRGBA(x, y, fg)
			}
		}
	}
	return img
}

// ellipseCutout renders a compact axis-aligned figure, like a seated pose.
func ellipseCutout(w, h int, cx, cy, a, b float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fg := color.NRGBA{R: 168, G: 148, B: 128, A: 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := (float64(x)-cx)/a, (float64(y)-cy)/b
			if dx*dx+dy*dy <= 1 {
				img.SetNRGBA(x, y, fg)
			}
		}
	}
	return img
}

func segDist(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	t := ((px-x0)*dx + (py-y0)*dy) / (dx*dx + dy*dy)
	t = math.Min(1, math.Max(0, t))
	return math.Hypot(x0+t*dx-px, y0+t*dy-py)
}

// opaqueBounds replicates the subject-bounds scan of transparentAsset so
// the expected note can be derived from the generated geometry itself.
func opaqueBounds(img *image.NRGBA) image.Rectangle {
	var bounds image.Rectangle
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.NRGBAAt(x, y).A >= 128 {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return bounds
}
