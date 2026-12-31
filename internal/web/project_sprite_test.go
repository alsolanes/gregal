package web

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
)

func spriteScene(bg color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(3, 5, 83, 105))
	draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(23, 15, 63, 95), image.NewUniform(color.NRGBA{253, 157, 83, 255}), image.Point{}, draw.Src)
	return img
}

func TestProjectArtCutout(t *testing.T) {
	for _, tc := range []struct {
		key string
		bg  color.NRGBA
	}{
		{"green", color.NRGBA{23, 245, 21, 255}},
		{"magenta", color.NRGBA{243, 4, 236, 255}},
		{"green", color.NRGBA{}},
	} {
		img := spriteScene(tc.bg)
		out, note := transparentAsset(img, tc.key)
		if out == nil || !strings.Contains(note, "x=20 y=10 width=40 height=80") {
			t.Error(note)
			continue
		}
		if _, _, _, a := out.At(0, 0).RGBA(); a != 0 {
			t.Error("opaque background")
		}
		if out.At(40, 50) != img.At(43, 55) || img.At(3, 5) != tc.bg {
			t.Fatal("changed the foreground or source")
		}
		if _, _, _, a := out.At(19, 50).RGBA(); a != 0 {
			t.Error("wrong boundary")
		}
	}
	for _, img := range []*image.NRGBA{
		spriteScene(color.NRGBA{40, 60, 78, 255}),
		spriteScene(color.NRGBA{255, 0, 255, 255}),
		spriteScene(color.NRGBA{0, 255, 0, 255}), image.NewNRGBA(image.Rect(0, 0, 12, 100)),
	} {
		if img.NRGBAAt(3, 5).G == 255 {
			draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{0, 255, 0, 255}), image.Point{}, draw.Src)
		}
		if got, _ := transparentAsset(img, "green"); got != nil {
			t.Error("accepted unreliable matte")
		}
	}
}

func TestProjectArtKeyedEdges(t *testing.T) {
	for _, tc := range []struct {
		pixel   []byte
		magenta bool
	}{
		{[]byte{120, 160, 119, 160}, false}, {[]byte{169, 124, 165, 160}, true},
	} {
		keyPixel(tc.pixel, tc.magenta, 220)
		if tc.pixel[3] == 0 || tc.pixel[3] >= 160 || keyStrength(tc.pixel, tc.magenta) > 0 {
			t.Error("bad alpha or spill", tc.pixel)
		}
	}
}

func TestProjectArtCreatesTransparentPNG(t *testing.T) {
	var count atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		var q struct{ Prompt string }
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil || !strings.Contains(q.Prompt, "orange prop") || !strings.Contains(q.Prompt, "#00FF00") {
			t.Error("wrong matte request")
		}
		bg := color.NRGBA{0, 244, 14, 255}
		if count.Load() > 1 {
			bg = color.NRGBA{70, 80, 78, 255}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, spriteScene(bg)); err != nil {
			t.Error(err)
		}
		_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(b.Bytes()))
	}))
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL + "/v1"}}
	ws := t.TempDir()
	a := s.projectArt(ws)
	if _, msg := parseArtRequest(ws, `{"path":"bad.png","prompt":"sprite","cutout":"all"}`); msg == "" {
		t.Fatal("accepted invalid matte")
	}
	in := `{"path":"fg.png","shape":"square","prompt":"orange prop","cutout":"green"}`
	msg, preview := a.generate(context.Background(), in)
	if !strings.Contains(msg, "Transparent PNG") || len(preview) != 1 {
		t.Fatal(msg)
	}
	assertSpriteFileAlpha(t, ws)
	msg, preview = a.generate(context.Background(), strings.Replace(in, "fg.png", "bad.png", 1))
	if _, err := os.Stat(filepath.Join(ws, "bad.png")); !os.IsNotExist(err) || !strings.HasPrefix(msg, "ERROR:") || preview != nil || count.Load() != 2 {
		t.Fatal("unexpected file or retry", msg)
	}
}

func assertSpriteFileAlpha(t *testing.T, ws string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ws, "fg.png"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Fatal("alpha lost on disk")
	}
}

func TestProjectArtPoseIdentity(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, spriteScene(color.NRGBA{0, 244, 14, 255})); err != nil {
		t.Fatal(err)
	}
	body := base64.StdEncoding.EncodeToString(b.Bytes())
	var requests atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		if n > 1 {
			prompt := r.FormValue("prompt")
			if r.URL.Path != "/v1/images/edits" || !strings.Contains(prompt, "#00FF00") || !strings.Contains(prompt, "in motion") {
				t.Error("wrong variation", prompt)
			}
			if strings.Contains(prompt, "appearance only") != (n == 2) || strings.Contains(prompt, "exact same subject") != (n == 3) {
				t.Errorf("reference role %d: %s", n, prompt)
			}
		}
		_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, body)
	}))
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL + "/v1"}}
	a := s.projectArt(t.TempDir())
	for i, args := range []string{
		`{"path":"pose.png","prompt":"painted setting","shape":"square"}`,
		`{"path":"town.png","prompt":"actor in motion","cutout":"green","reference":"pose.png","shape":"square"}`,
		`{"path":"next.png","prompt":"actor in motion","cutout":"green","reference":"town.png","shape":"square"}`,
	} {
		msg, imgs := a.generate(t.Context(), args)
		if len(imgs) != 1 || strings.Contains(msg, "another pose") != (i > 0) {
			t.Fatal(msg)
		}
	}
	if requests.Load() != 3 {
		t.Fatal(requests.Load())
	}
}

func TestProjectArtNoHintWithoutForegroundReference(t *testing.T) {
	q := artRequest{Prompt: "set at sunset", Reference: "noon.png"}
	if q.artPrompt(true) != q.Prompt || q.artPrompt(false) != q.Prompt {
		t.Error("changed scene variation")
	}
	q.Reference = ""
	q.Cutout = "magenta"
	if s := q.artPrompt(false); !strings.Contains(s, "#FF00FF") || strings.Contains(s, "reference") {
		t.Error(s)
	}
}

func TestGamePoseAllowance(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, spriteScene(color.NRGBA{0, 244, 14, 255})); err != nil {
		t.Fatal(err)
	}
	body := base64.StdEncoding.EncodeToString(b.Bytes())
	var n atomic.Int32
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := n.Add(1)
		if i > artAttempts && (r.URL.Path != "/v1/images/edits" || !strings.Contains(r.FormValue("prompt"), "exact same subject")) {
			t.Error("bonus request was not a cutout variation")
		}
		_, _ = fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, body)
	}))
	defer api.Close()
	s := goalTestServer(t)
	s.cfg.Roles = map[string]config.Role{"image": {Model: "flux2-klein-4b", Provider: "local"}}
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: api.URL + "/v1"}}
	a := s.projectArt(t.TempDir())
	run := func(want bool, args string) {
		t.Helper()
		count := n.Load()
		msg, imgs := a.generate(t.Context(), args)
		if (len(imgs) == 1) != want || (n.Load() != count) != want {
			t.Fatal(msg, want, n.Load())
		}
	}
	run(true, `{"path":"actor.png","cutout":"green","prompt":"actor"}`)
	for i := range 3 {
		run(true, fmt.Sprintf(`{"path":"room%d.png","prompt":"setting"}`, i))
	}
	const sleeping = `{"path":"sleeping.png","reference":"actor.png","cutout":"green","prompt":"asleep"}`
	run(false, sleeping)
	a.poses.Store(true)
	if !strings.Contains(a.spec().Description, "additional attempts") {
		t.Fatal("missing pose limits")
	}
	run(false, `{"path":"extra.png","prompt":"unrelated"}`)
	run(false, `{"path":"extra.png","prompt":"unrelated","cutout":"green"}`)
	run(false, `{"path":"extra.png","prompt":"unrelated","reference":"actor.png"}`)
	run(false, `{"path":"extra.png","prompt":"unrelated","reference":"room1.png","cutout":"green"}`)
	run(true, sleeping)
	seated := strings.Replace(sleeping, "sleeping.png", "seated.png", 1)
	a.poses.Store(false)
	run(false, seated)
	a.poses.Store(true)
	run(true, seated)
	run(false, strings.Replace(sleeping, "sleeping.png", "extra.png", 1))
	if n.Load() != 6 || a.attempts.Load() != 6 {
		t.Fatal(n.Load(), a.attempts.Load())
	}
}

func TestGameArtworkPreviewsBounded(t *testing.T) {
	var v visualProgress
	for i := range 7 {
		ev := map[string]string{}
		v.appendPreviews(ev, "art", []string{testVisual(t, uint8(50+i*12))})
		if (i < 6) != (ev["visual"] != "") {
			t.Fatal("unexpected preview", i)
		}
	}
	if v.assets != 6 || len(v.frames) > 0 {
		t.Fatal("consumed screenshot slots")
	}
}

func TestWideSilhouetteReportsSignedSlope(t *testing.T) {
	for _, tc := range []struct {
		rise  int
		label string
	}{{1, "+27 degrees"}, {-1, "-27 degrees"}, {0, ""}} {
		src := image.NewNRGBA(image.Rect(0, 0, 180, 144))
		for x := 20; x < 160; x++ {
			for offset := -6; offset <= 6; offset++ {
				y := 72 + tc.rise*(x/2-45) + offset
				src.SetNRGBA(x, y, color.NRGBA{255, 0, 0, 255})
			}
		}
		out, note := transparentAsset(src, "green")
		if out == nil || (tc.label == "" && strings.Contains(note, "axis")) || !strings.Contains(note, tc.label) {
			t.Error(note)
		}
		for x := 42; x < 140; x++ {
			for y := 0; y < 144; y++ {
				src.SetNRGBA(x, y, color.NRGBA{})
			}
		}
		if hint := silhouetteHint(src, image.Rect(20, 32, 160, 113)); hint != "" {
			t.Error("disjoint subjects", hint)
		}
	}
	if hint := silhouetteHint(spriteScene(color.NRGBA{}), image.Rect(23, 15, 63, 95)); hint != "" {
		t.Error(hint)
	}
}
