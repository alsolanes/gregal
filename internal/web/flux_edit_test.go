package web

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFluxEdit(t *testing.T) {
	hits := 0
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/v1/images/edits" || r.Method != "POST" {
			t.Errorf("wrong endpoint %v", r.URL)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		if r.FormValue("model") != "flux2-klein-4b" || r.FormValue("prompt") != "combine" || len(r.MultipartForm.File["image[]"]) != 2 {
			t.Error("wrong edit body")
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(fakePNG)}}}); err != nil {
			t.Error(err)
			return
		}
	}))
	defer up.Close()
	s := imageRoleServer(t, up.URL, "flux2-klein-4b")
	id, err := s.saveWindImage(fakePNG, "png")
	if err != nil {
		t.Fatal(err)
	}
	src := windImageLink(id)
	for _, inputs := range [][]string{{"../config.yaml"}, {"https://example.test/a.png"}, {src, src, src, src, src}, {src + "x"}} {
		if _, err := s.imageDo(context.Background(), imageArgs{Prompt: "combine", Sources: inputs}); err == nil {
			t.Fatal("bad source accepted")
		}
	}
	if _, err := s.imageDo(context.Background(), imageArgs{Prompt: "combine", Sources: []string{src, src}}); err != nil || hits != 1 {
		t.Fatalf("calls=%d err=%v", hits, err)
	}
}

func TestFluxLiveRoundTrip(t *testing.T) {
	base := os.Getenv("GREGAL_TEST_FLUX_URL")
	if base == "" {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			size := 256
			if r.URL.Path == "/v1/images/edits" {
				size = 512
			}
			var b bytes.Buffer
			if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, size, size))); err != nil {
				t.Error(err)
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(b.Bytes())}}}); err != nil {
				t.Error(err)
			}
		}))
		defer up.Close()
		base = up.URL
	}
	s := imageRoleServer(t, base, "flux2-klein-4b")
	var sources []string
	for i, prompt := range []string{"Studio product photograph of a sculptural amber glass table lamp, a curved brass stem and a deep teal ceramic base, soft warm light, cream backdrop, centered, no lettering", "Keep the lamp shape and brass stem. Change the background to deep midnight blue and the base to coral red. Soft rim light."} {
		start := time.Now()
		out, err := s.imageDo(context.Background(), imageArgs{Prompt: prompt, Shape: "draft", Sources: sources})
		if err != nil {
			t.Fatal(err)
		}
		match := imageLine.FindStringSubmatch(out)
		if match == nil {
			t.Fatal("missing image link")
		}
		id := match[2][len(windImageLink("")):]
		raw, err := os.ReadFile(filepath.Join(s.windImagesDir(), id))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		t.Log(i, img.Bounds(), time.Since(start))
		if img.Bounds().Dx() != 256*(i+1) || img.Bounds().Dy() != 256*(i+1) {
			t.Fatal("unexpected dimensions")
		}
		if dir := os.Getenv("GREGAL_TEST_FLUX_OUTPUT"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, []string{"lamp-draft.png", "lamp-edit.png"}[i]), raw, 0600); err != nil {
				t.Fatal(err)
			}
		}
		sources = []string{windImageLink(id)}
	}
}
