package web

import (
	"fmt"
	"image"
)

// Only compare an explicit baseline and subsequent frames from the
// same gesture. Keep no new images or coordinates in the session.
// A pixel change can be an unrelated idle animation or a clock tick.
func observedMotion(frames []string) (string, int) {
	if len(frames) < 2 || len(frames) > 3 {
		return "", 0
	}
	var snapshots [3]motionSample
	for i, data := range frames {
		src, ok := decodeVisual(data)
		if !ok || min(src.Bounds().Dx(), src.Bounds().Dy()) < 128 {
			return "", 0
		}
		snapshots[i] = sampleMotion(src)
		if snapshots[i].size != snapshots[0].size {
			return "", 0
		}
	}
	early := snapshots[0].difference(&snapshots[1])
	final := snapshots[0].difference(&snapshots[len(frames)-1])
	summary := fmt.Sprintf(" Approximate change in sampled interior pixels from baseline %.1f%%.", final)
	if len(frames) == 3 {
		summary = fmt.Sprintf(" Approximate change in sampled interior pixels from baseline %.1f%% then %.1f%%.", early, final)
	}
	sample := motionFrame(early, final, len(frames))
	switch {
	case max(early, final) < 0.2:
		return summary + " Little visible response. Verify which control fired and check hit bounds on the object itself after cropping.", sample
	case len(frames) == 3 && early < 0.2:
		return summary + " Little early change. If motion was intended, verify the timing and interpolated positions.", sample
	case len(frames) == 3 && snapshots[1].difference(&snapshots[2]) < 0.2:
		return summary + " The last two samples look alike. Check the timing before claiming visible motion.", sample
	default:
		return summary + " Confirm the intended effect separately.", sample
	}
}

const motionCols, motionRows = 96, 144

type motionSample struct {
	size   image.Point
	pixels [motionCols * motionRows][3]uint8
}

func sampleMotion(src image.Image) motionSample {
	b := src.Bounds()
	s := motionSample{size: b.Size()}
	for row := range motionRows {
		// Skip the top and bottom 5% to avoid most system chrome.
		y := b.Min.Y + (row*2+17)*b.Dy()/320
		for col := range motionCols {
			x := b.Min.X + (2*col+1)*b.Dx()/(motionCols*2)
			r, g, blue, _ := src.At(x, y).RGBA()
			s.pixels[row*motionCols+col] = [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(blue >> 8)}
		}
	}
	return s
}

func (s *motionSample) difference(other *motionSample) float64 {
	n := 0
	for i, p := range s.pixels {
		for c, v := range p {
			u := other.pixels[i][c]
			if max(v, u)-min(v, u) >= 20 {
				n++
				break
			}
		}
	}
	return float64(n) * 100 / float64(len(s.pixels))
}

func motionFrame(early, final float64, count int) int {
	// Spend a single close look on a change within the scene. Ignore
	// near-identical frames and likely whole-screen transitions.
	sample := 0
	if early >= 0.2 && early < 45 {
		sample = 1
	} else if early < 0.2 && final >= 0.2 && final < 45 {
		sample = count - 1
	}
	return sample
}
