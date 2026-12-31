package web

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"testing"
)

// A frame already within the preview budget must reach the retry unchanged:
// every image sent to readIssue was bounded on capture or in comparison, so
// re-encoding it would only cost time and add generation loss.
func TestRetryFrameKeepsBoundedImagesUnchanged(t *testing.T) {
	wide := image.NewRGBA(image.Rect(0, 0, 1024, 768))
	for x := range 1024 {
		for y := range 768 {
			wide.Set(x, y, color.RGBA{uint8(x ^ y), uint8(x ^ (y * 3)), uint8((x * 5) ^ (y*7)&0xff), 255})
		}
	}
	flat, _ := fitJPEG(image.NewRGBA(image.Rect(0, 0, 1800, 120)), 82, maxVisualPreview, 1800)
	if flat == "" || retryFrame(flat) == flat {
		t.Fatal("wide JPEG escaped retry resizing")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, wide); err != nil {
		t.Fatal(err)
	}
	big := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	small := visualJPEG(wide)
	if small == "" || len(small) > maxVisualPreview {
		t.Fatalf("fixture: expected a bounded thumb, got %d bytes", len(small))
	}
	if retryFrame(small) != small {
		t.Fatal("bounded frame was re-encoded on retry")
	}
	if retryFrame("data:image/png;base64,not-an-image") != "data:image/png;base64,not-an-image" {
		t.Fatal("undecodable frame must pass through")
	}
	shrunk := retryFrame(big)
	if shrunk == big || len(shrunk) > maxVisualPreview || !strings.HasPrefix(shrunk, "data:image/jpeg;base64,") {
		t.Fatal("oversized frame was not bounded for the retry")
	}
	if _, ok := decodeVisual(shrunk); !ok {
		t.Fatal("retry produced an unusable frame")
	}
}

func TestDeviceReviewKeepsTimedInputAcrossIdleAndRestart(t *testing.T) {
	var d deviceFrames
	d.note("idle", nil, false)
	d.note("timed", []string{"input tap, screencap (command exit 0)"}, true)
	d.note("separate", []string{"input tap (command exit 0)"}, false)
	d.note("pull", []string{"screencap (command exit 0)"}, true)
	a := d.note("settled", []string{"input tap (command exit 0)"}, false)
	b := d.note("restored", []string{"am start (command exit 0)"}, false)
	images, sources := d.comparison([]string{"settled", "restored"}, []string{a, b})
	if !slices.Equal(images, []string{"idle", "timed", "settled", "restored"}) || len(sources) != 4 || !strings.Contains(sources[1], "input tap, screencap") || sources[2] != a || sources[3] != b {
		t.Fatal(images, sources)
	}
	images, sources = d.comparison([]string{"timed", "settled"}, []string{d.timedSource, a})
	if !slices.Equal(images, []string{"idle", "timed", "settled"}) || len(sources) != 3 {
		t.Fatal("duplicate timed keyframe", images)
	}
	images, _ = d.comparison([]string{"unrelated", "settled"}, []string{"browser", a})
	if len(images) != 2 {
		t.Fatal("mixed surfaces", images)
	}
}

func TestDeviceEvidenceRequiresActualInputAndCapture(t *testing.T) {
	var d deviceFrames
	d.note("start", nil, false)
	d.note("first", []string{"input tap (command exit 0)"}, false)
	d.note("second", []string{"screencap (command exit 0)"}, true)
	if d.timed != "" {
		t.Fatal("separate tap and capture cannot establish timing")
	}
	if (reviewArgs{}).uiCheck("read_image", "") || !(reviewArgs{}).uiCheck("read_image", "android") {
		t.Fatal("arbitrary image counted as UI")
	}
}

func TestDeviceReviewAssociatesSameInteractionBeforeAndAfter(t *testing.T) {
	var d deviceFrames
	d.note("earlier-screen", nil, false)
	d.note("other-action", []string{"input tap, screencap (command exit 0)"}, true)
	pics := []string{"before", "during", "after"}
	src := d.sequence(pics, []string{"exec-out screencap, input tap, exec-out screencap, exec-out screencap (command exit 0)"}, true, 0)
	images, labels := d.comparison(pics[1:], src[1:])
	if !slices.Equal(images, pics) || len(labels) != 3 || !strings.Contains(labels[0], "before input") || !strings.Contains(labels[1], "input tap") {
		t.Fatal("wrong interaction baseline", images, labels)
	}
}

func TestPageViewportEvidenceUsesCSSWidth(t *testing.T) {
	c := &codeReview{visual: true, edits: 1}
	a := reviewArgs{Target: "page", Path: "index.html"}
	c.observeScreens("screenshot", "page", a, []string{"phone-large-pixel-count", "desktop"})
	if len(c.sources) != 2 || !strings.Contains(c.sources[0], "390 CSS px") || !strings.Contains(c.sources[1], "1280 CSS px") || !c.captured {
		t.Fatal(c.sources)
	}
	a.Width = 1440
	c.observeScreens("screenshot", "page", a, []string{"new desktop"})
	if !strings.Contains(c.sources[1], "1440 CSS px") {
		t.Fatal(c.sources)
	}
	a.Width = 0
	c.observeScreens("screenshot", "page", a, []string{"unknown width"})
	if strings.Contains(c.sources[1], "CSS px") {
		t.Error("guessed width when a capture was missing", c.sources)
	}
	c.observeScreens("browser", "browser", a, []string{"one", "two"})
	if strings.Contains(strings.Join(c.sources, " "), "CSS px") {
		t.Error("browser action mistaken for page pair", c.sources)
	}
}
