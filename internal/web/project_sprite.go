package web

import (
	"fmt"
	"image"
	"image/draw"
	"math"
)

// A room carries composition as well as style. A figure carries identity.
// Remember which reference was actually created, independent of filename.
type projectReference struct {
	preview []byte
	cutout  bool
}

// The image service can return an opaque RGB canvas. Request a colour
// absent from the foreground, then key only pixels in that hue. Reject a
// weak or missing matte rather than writing a rectangle into the scene.
// No external decoder, workspace reads or additional model requests.
func (q artRequest) artPrompt(foreground bool) string {
	if q.Cutout == "" {
		return q.Prompt
	}
	key := "bright chroma green (#00FF00)"
	if q.Cutout == "magenta" {
		key = "vivid magenta (#FF00FF)"
	}
	instruction := ""
	switch {
	case foreground:
		instruction = "Keep the exact same subject, proportions, identifying details and colors except for requested changes. Replace the backdrop completely. "
	case q.Reference != "":
		instruction = "Use the reference for appearance only. Draw just the requested foreground subject in isolation. Remove the entire setting including any room, platform and ground. "
	}
	return instruction + q.Prompt + ". Isolated full subject with all edges visible and clear padding. Uniform solid " + key + " background, edge to edge, flat and unlit. Keep that key color entirely out of the subject. No floor, shadow behind the subject, scenery, text or borders."
}

func keyStrength(p []byte, magenta bool) int {
	r, g, b := int(p[0]), int(p[1]), int(p[2])
	if magenta {
		return min(r, b) - g
	}
	return g - max(r, b)
}

// Estimate matte strength from the perimeter before touching any colour.
// Preserve an already transparent image provided by the configured service.
func detectMatte(src *image.NRGBA, magenta bool) (int, bool) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	matched, total, clear := 0, 0, 0
	sample := func(x, y int) {
		off := src.PixOffset(x, y)
		p := src.Pix[off : off+4]
		if p[3] < 12 {
			clear++
			return
		}
		if value := keyStrength(p, magenta); value > 48 {
			matched++
			total += value
		}
	}
	for x := range w {
		sample(x, 0)
		sample(x, h-1)
	}
	for y := range h {
		sample(0, y)
		sample(w-1, y)
	}
	perimeter := 2 * (w + h)
	if clear*4 >= perimeter*3 {
		return 0, true
	}
	if matched*4 < perimeter*3 {
		return 0, false
	}
	return total / matched, true
}

// Soften the transition on antialiased edges and reduce green/magenta
// spill. Preserve the source alpha and colours far from the chosen hue.
func keyPixel(p []byte, magenta bool, strength int) {
	value := keyStrength(p, magenta)
	if value <= 8 {
		return
	}
	stop := max(40, strength*3/5)
	if value >= stop {
		clear(p)
		return
	}
	p[3] = byte(int(p[3]) * (stop - value) / (stop - 8))
	if magenta {
		p[0] -= byte(value)
		p[2] -= byte(value)
	} else {
		p[1] -= byte(value)
	}
}

func transparentAsset(img image.Image, key string) (image.Image, string) {
	size := img.Bounds().Size()
	if min(size.X, size.Y) < 16 || size.X*size.Y > 4_194_304 {
		return nil, ""
	}
	dst := image.NewNRGBA(image.Rectangle{Max: size})
	draw.Draw(dst, dst.Bounds(), img, img.Bounds().Min, draw.Src)
	magenta := key == "magenta"
	level, ok := detectMatte(dst, magenta)
	if !ok {
		return nil, ""
	}
	var opaque, clearPixels int
	var bounds image.Rectangle
	for y := range size.Y {
		for x := range size.X {
			off := dst.PixOffset(x, y)
			p := dst.Pix[off : off+4]
			if level > 0 {
				keyPixel(p, magenta, level)
			}
			if p[3] < 16 {
				clearPixels++
			}
			if p[3] >= 128 {
				opaque++
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	area := size.X * size.Y
	if opaque*50 < area || clearPixels*8 < area {
		return nil, ""
	}
	return dst, fmt.Sprintf(" Transparent PNG. The preview uses white behind transparent pixels. Approximate subject bounds in source pixels: x=%d y=%d width=%d height=%d. Check edges in the actual scene.", bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy()) + silhouetteHint(dst, bounds)
}

// Estimate the main axis of a strongly diagonal, wide silhouette.
// Sample only the alpha of the in-memory cutout. Do not infer which
// end is the head or alter the saved artwork.
func silhouetteHint(img *image.NRGBA, bounds image.Rectangle) string {
	if bounds.Dx() < 48 || bounds.Dx()*5 < bounds.Dy()*6 {
		return ""
	}
	step := (bounds.Dx() + 255) / 256
	var n, x, y, xx, yy, xy float64
	columns, covered := 0, 0
	for i := bounds.Min.X; i < bounds.Max.X; i += step {
		columns++
		hit := false
		for j := bounds.Min.Y; j < bounds.Max.Y; j += step {
			if img.NRGBAAt(i, j).A < 128 {
				continue
			}
			hit = true
			a, b := float64(i-bounds.Min.X), float64(j-bounds.Min.Y)
			n++
			x += a
			y += b
			xx += a * a
			yy += b * b
			xy += a * b
		}
		if hit {
			covered++
		}
	}
	if n < 96 || covered*5 < columns*4 {
		return ""
	}
	vx, vy, cov := n*xx-x*x, n*yy-y*y, n*xy-x*y
	if vx <= vy || vy <= 0 || cov*cov < .45*vx*vy {
		return ""
	}
	angle := math.Round(math.Atan2(2*cov, vx-vy) * 90 / math.Pi)
	if math.Abs(angle) < 8 {
		return ""
	}
	return fmt.Sprintf(" Silhouette axis about %+.0f degrees left to right in image space (positive slopes down). Check both ends against the intended support. For a lying actor match the head to the pillow and feet to the foot of the bed. If the diagonals cross, check facing, mirror or rotate the sprite as appropriate and inspect a frame mid-action.", angle)
}
