package web

import "time"

// Preserve room for another revision during bursts of rapid gestures. A
// single tool result can still show a pair of views. This affects the
// gallery only, never the images returned to the model.
func (v *visualProgress) pausePreviews() bool {
	return len(v.frames) >= 6 && !v.lastLive.IsZero() && v.batchStart.Sub(v.lastLive) < 2*time.Minute
}

// On a long job the first eight views can be gone well before the
// next major edit. Reserve two live views for later revisions. Neither
// clicks alone nor repeated edits in a short burst can use this reserve.
func (v *visualProgress) liveSlots() int {
	n := len(v.frames)
	if n < 8 {
		return 8 - n
	}
	if n >= 10 || !v.lastLive.IsZero() || v.lastShown.IsZero() || v.batchStart.Sub(v.lastShown) < 2*time.Minute {
		return 0
	}
	return 10 - n
}

func (v *visualProgress) newRevision() {
	v.lastLive = time.Time{}
	v.latest = nil
}

// Send the latest distinct overflow once at the end of the turn.
type latePreview struct {
	kind   string
	src    string
	sample visualSample
}

func (v *visualProgress) rememberLate(kind string, images []string) {
	for _, raw := range previewFrames(kind, images, 2) {
		src, ok := decodeVisual(raw)
		if !ok {
			continue
		}
		sample := sampleVisual(src)
		if v.similar(sample) {
			continue
		}
		if n := len(v.latest); n != 0 && similarVisual([]visualSample{v.latest[n-1].sample}, sample) {
			continue
		}
		thumb := visualJPEG(src)
		if thumb == "" {
			continue
		}
		if len(v.latest) == 2 {
			v.latest[0] = v.latest[1]
			v.latest = v.latest[:1]
		}
		v.latest = append(v.latest, latePreview{kind: kind, src: thumb, sample: sample})
	}
}

func (v *visualProgress) flushLatest(emit func(string, any)) {
	for _, view := range v.latest {
		emit("visual_checkpoint", map[string]string{"visual": view.src, "visual_kind": view.kind})
	}
	v.latest = nil
}
