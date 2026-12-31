package web

import (
	"context"
	"errors"
	"image"
	"image/draw"
	"slices"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

const badPose = `{"issue":"pose","action":"play","body":"arms extended far away from the prop"}`

func TestPoseHintUsesKnownIssuesOnly(t *testing.T) {
	for k, want := range map[string]string{"pose": "contact points", "clipped": "anchor", "duplicate": "drawing"} {
		if hint := poseHint(strings.Replace(badPose, "pose", k, 1)); !strings.Contains(hint, want) || strings.Contains(hint, "arms extended") {
			t.Error(k, hint)
		}
	}
	for _, raw := range []string{"", "{}", "[]", "not json", `{"issue":"pose"}`, `{"issue":"match"}`, `{"issue":"uncertain"}`,
		strings.Replace(badPose, "pose", "match", 1), strings.Replace(badPose, "pose", "uncertain", 1), strings.Replace(badPose, "play", " ", 1),
		strings.Replace(badPose, "play", strings.Repeat("x", 101), 1), strings.Replace(badPose, "play", strings.Repeat("z", 1100), 1),
		strings.Replace(badPose, "body", "fix", 1), strings.Replace(badPose, "}", `,"fix":"go"}`, 1),
	} {
		if poseHint(raw) != "" {
			t.Error(raw)
		}
	}
}

func poseSequence(t *testing.T) agent.Execucio {
	t.Helper()
	src := testScene(true)
	original := visualJPEG(src)
	draw.Draw(src, image.Rect(120, 200, 180, 280), image.White, image.Point{}, draw.Src)
	moved := visualJPEG(src)
	o := reviewTool("bash", "exit code 0", original, original, moved)
	o.DeviceInput, o.DeviceCapture = true, true
	o.Call.Function.Arguments = `{"command":"adb shell input tap 44 55"}`
	plan := &shotPlan{before: true}
	o.DeviceBefore = true
	describeDeviceShots(plan, &o, o.Imatges)
	if o.DeviceSample != 2 {
		t.Fatal(o.DeviceSample)
	}
	return o
}

func TestPoseReadsSingleGestureOnce(t *testing.T) {
	c := &codeReview{goal: "Fes un joc Android", visual: true}
	o := poseSequence(t)
	originals := slices.Clone(o.Imatges)
	reads := 0
	read := func(ctx context.Context, h []llm.Message) (string, error) {
		reads++
		if len(h) != 2 || h[0].Content != poseRule || len(h[0].Images) != 0 || !slices.Equal(h[1].Images, []string{originals[0], originals[2]}) || strings.Contains(h[1].Content, "adb") {
			t.Fatal("wrong review scope")
		}
		return badPose, nil
	}
	c.checkPose(t.Context(), &o, read)
	c.steer("Refina el joc")
	c.checkPose(t.Context(), &o, read)
	if !slices.Equal(o.Imatges, originals) || reads != 1 || strings.Count(o.Sortida, "frame 3") != 1 || !strings.Contains(o.Sortida, "contact points") || c.captured || len(c.images) > 0 || c.reviewed > 0 {
		t.Fatal(reads, o.Sortida)
	}
}

func TestPoseIgnoresUnmatchedAndFailed(t *testing.T) {
	c := &codeReview{goal: "Fes un joc Android", visual: true}
	src := poseSequence(t)
	reject := func(context.Context, []llm.Message) (string, error) {
		t.Fatal("unexpected request")
		return "", nil
	}
	soon, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	c.checkPose(soon, &src, reject)
	for _, other := range []*codeReview{nil, {visual: true, goal: "Fes una agenda Android"}, {goal: "Crea un joc"}} {
		other.checkPose(t.Context(), &src, reject)
	}
	for _, alter := range []func(*agent.Execucio){
		func(o *agent.Execucio) { o.DeviceSample = 0 }, func(o *agent.Execucio) { o.DeviceSample = 3 },
		func(o *agent.Execucio) { o.DeviceBefore = false }, func(o *agent.Execucio) { o.DeviceCapture = false },
		func(o *agent.Execucio) { o.DeviceReload = true }, func(o *agent.Execucio) { o.DeviceSplit = 1 },
		func(o *agent.Execucio) { o.DeviceInput = false }, func(o *agent.Execucio) { o.Sortida = "ERROR: not run" },
		func(o *agent.Execucio) { o.Call.Function.Name = "read_image" }, func(o *agent.Execucio) { o.Imatges = []string{"", "", o.Imatges[2]} },
		func(o *agent.Execucio) { o.Imatges = append(slices.Clone(o.Imatges), o.Imatges[2]) },
	} {
		r := src
		alter(&r)
		c.checkPose(t.Context(), &r, reject)
	}
	for _, err := range []error{nil, errors.New("vision unavailable")} {
		test := *c
		r := src
		test.checkPose(t.Context(), &r, func(context.Context, []llm.Message) (string, error) {
			if err != nil {
				return badPose, err
			}
			return `{"issue":"match"}`, nil
		})
		if !test.poseRead || r.Sortida != src.Sortida {
			t.Fatal(r.Sortida)
		}
	}
}
