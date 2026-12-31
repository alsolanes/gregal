package agent

import (
	"math"
	"testing"
)

// Executable form of the corrected clock of the life-simulation review
// round (lab/vida-i-corregida-fonts.zip): integer elapsed units plus a
// saved remainder, and each action split at walk/action boundaries. The
// reference passes 84 time combinations; this reproduces them offline so
// the emulator session only has to confirm the APK behaves the same.
//
// combinations = durations × update rates × step patterns.
func TestClockRemainderCombinations(t *testing.T) {
	durations := []int{1, 5, 47, 600, 3600, 28800} // seconds, including the 600 s rest and an 8 h sleep
	rates := []int{1, 4, 10, 20, 30, 60, 120}      // updates per second, including the 20 Hz of the round
	patterns := []string{"uniform", "bursts"}
	combinations := 0
	for _, dur := range durations {
		for _, hz := range rates {
			for _, pattern := range patterns {
				combinations++
				steps := stepTimes(dur, hz, pattern)
				want := dur // one game minute per real second while idle

				// The reference pattern: millisecond units, remainder kept.
				var units, remainder int64
				for _, ms := range steps {
					remainder += ms
					units += remainder / 1000
					remainder %= 1000
				}
				gotUnits := units
				// A long step must give the same result as many small ones.
				if float64(gotUnits) != float64(want) {
					t.Fatalf("units+%dms remainder: %d combos in, want %d units, got %d", remainder, combinations, want, gotUnits)
				}

				// The original pattern: a Float clock incremented per step,
				// starting from the beginning of day 30 (43200 min).
				var floatMinutes float32 = 30 * 1440
				const base = 30 * 1440
				for _, ms := range steps {
					floatMinutes += float32(ms) / 1000
				}
				drift := float64(floatMinutes-base) - float64(want)
				// Small runs stay within float noise; the documented
				// failure is the long 20 Hz rest (600 s, 12000 uniform
				// steps of 0.05f → 609.375). Larger burst steps drift less.
				if pattern == "uniform" && dur == 600 && hz == 20 && math.Abs(drift) < 9 {
					t.Fatalf("expected the documented Float drift on the 600 s rest at 20 Hz, got %v", drift)
				}
				if math.Abs(drift) > 9 && dur < 600 {
					t.Fatalf("unexpected drift %.3f on short run", drift)
				}
			}
		}
	}
	if combinations != 84 {
		t.Fatalf("expected the 84 reference combinations, got %d", combinations)
	}
}

// stepTimes torna els talls en ms d'una sessió de dur segons a hz
// actualitzacions per segon; "bursts" agrupa actualitzacions amb pauses,
// "uniform" les reparteix.
func stepTimes(dur, hz int, pattern string) []int64 {
	tickMs := int64(1000 / hz) // whole ms per tick, as a real loop would
	var steps []int64
	switch pattern {
	case "uniform":
		for range dur * hz {
			steps = append(steps, tickMs)
		}
		// Keep the total exact: distribute the truncated residue.
		if lost := int64(dur)*1000 - int64(len(steps))*tickMs; lost > 0 {
			steps[len(steps)-1] += lost
		}
	case "bursts":
		// Ten updates, then a pause that skips several ticks.
		remaining := int64(dur) * 1000
		for i := 0; remaining > 0; i++ {
			step := tickMs
			if i%10 == 9 {
				step = tickMs * 7 // a skipped stretch in one update
			}
			if step > remaining {
				step = remaining
			}
			steps = append(steps, step)
			remaining -= step
		}
	}
	return steps
}
