package web

import (
	"fmt"
	"image"

	"gregal/internal/agent"
)

// A successful smoke build often shows a label on a solid background.
// Keep that evidence for the final review, but save the single art critique
// for a view with actual content. A sparse image is never proof of a fault.
func (c *codeReview) compositionView() (codeReview, bool) {
	view := *c
	if c.sparseView {
		return view, false
	}
	if !c.gameFollowup && c.artReference == "" && !gameVisualIntent.MatchString(agent.VisualTaskText(c.goal)) {
		return view, true
	}
	view.images, view.sources = nil, nil
	for i, data := range c.images {
		if sparseScreen(data) {
			continue
		}
		view.images = append(view.images, data)
		if i < len(c.sources) {
			view.sources = append(view.sources, c.sources[i])
		}
	}
	if len(view.images) > 0 {
		return view, true
	}
	c.sparseView = true
	c.artNote = "The last view had very little visible content. If this is a startup or loading view, continue to the main interaction and show the actual running scene before judging it. Keep a deliberately minimal design when appropriate."
	return view, false
}

func sparseScreen(data string) bool {
	src, ok := decodeVisual(data)
	if !ok {
		return false
	}
	// A few hundred interior samples exclude system bars. Compare against
	// a corner inside the safe area, with tolerance for JPEG noise.
	b := src.Bounds()
	at := func(x, y int) [3]int {
		r, g, bl, _ := src.At(b.Min.X+(2*x+1)*b.Dx()/80, b.Min.Y+(2*y+1)*b.Dy()/80).RGBA()
		return [3]int{int(r >> 8), int(g >> 8), int(bl >> 8)}
	}
	bg := at(3, 3)
	different, outside := 0, 0
	for y := 2; y < 38; y++ {
		for x := 1; x < 39; x++ {
			for i, v := range at(x, y) {
				if v-bg[i] > 14 || bg[i]-v > 14 {
					different++
					// A small centered logo on an otherwise empty background
					// is common during Android cold starts.
					if x < 10 || x >= 30 || y < 14 || y >= 26 {
						outside++
					}
					if different >= 48 && (outside >= 8 || different >= 160) {
						return false
					}
					break
				}
			}
		}
	}
	return true
}

// Generated illustrations may contain opaque letterboxing. Suggest the
// measured source rectangle without trimming the original or assuming that
// intentional borders are a defect. Transparent sprites do not qualify.
func framingHint(src image.Image) string {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if min(w, h) < 160 {
		return ""
	}
	tone := func(x, y int) int {
		r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
		if a == 0xffff {
			if max(r, g, bl) < 16*257 {
				return -1
			}
			if min(r, g, bl) > 239*257 {
				return 1
			}
		}
		return 0
	}
	bars := func(length int, line func(int, int) int) (int, int) {
		key := line(0, 16)
		if key == 0 || line(length-1, 16) != key {
			return 0, 0
		}
		width := func(i, step int) int {
			for n := 0; n <= length/4; n++ {
				diff := 0
				for j := 0; j < 32; j++ {
					if line(i+n*step, j) != key {
						diff++
					}
					if diff > 1 {
						return n
					}
				}
			}
			return 0
		}
		start, end := width(0, 1), width(length-1, -1)
		if min(start, end) < length/25 {
			return 0, 0
		}
		return start, end
	}
	top, bottom := bars(h, func(y, j int) int { return tone((2*j+1)*w/64, y) })
	left, right := bars(w, func(x, j int) int { return tone(x, (2*j+1)*h/64) })
	if top+bottom+left+right == 0 {
		return ""
	}
	return fmt.Sprintf(" Nearly uniform margins detected. If unintended, inspect the inner source rectangle (x=%d, y=%d, width=%d, height=%d) when framing. Preserve its aspect ratio.", left, top, w-left-right, h-top-bottom)
}
