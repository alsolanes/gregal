package web

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func studioEditServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/edits" || r.FormValue("prompt") != "red glass" {
			t.Error("wrong edit request")
		}
		file, _, err := r.FormFile("image")
		if err != nil {
			t.Error(err)
			return
		}
		if err := file.Close(); err != nil {
			t.Error(err)
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(fakePNG)}}}); err != nil {
			t.Error(err)
			return
		}
	}))
}

func TestImageStudioSelection(t *testing.T) {
	upstream := studioEditServer(t)
	defer upstream.Close()
	s := imageRoleServer(t, upstream.URL, "flux2-klein-4b")
	for _, size := range []int{32, 512} {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		if err := form.WriteField("action", "edit"); err != nil {
			t.Error(err)
			return
		}
		if err := form.WriteField("prompt", "red glass"); err != nil {
			t.Error(err)
			return
		}
		f, err := form.CreateFormFile("source", "tile.png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, size, size))); err != nil {
			t.Fatal(err)
		}
		if err := form.Close(); err != nil {
			t.Error(err)
			return
		}
		req := httptest.NewRequest(http.MethodPost, "/api/image/studio", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		rec := httptest.NewRecorder()
		s.handleImageStudio(rec, req)
		if size == 512 {
			if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), fakePNG) {
				t.Fatalf("edit %d", rec.Code)
			}
		} else if rec.Code != 400 {
			t.Fatalf("bad dimensions accepted: %d", rec.Code)
		}
	}
}

func TestLocalToolMenuKeepsSchemas(t *testing.T) {
	text := "Search for matches in a directory. " + strings.Repeat("More detail. ", 50)
	orig := []llm.ToolSpec{{Name: "grep", Description: text, Parameters: map[string]any{"type": "object"}}, {Name: "bash", Description: text}}
	local := localToolMenu("http://127.0.0.1:8080", orig)
	if len(local) != 2 || local[0].Description == text || local[1].Description != text || orig[0].Description != text {
		t.Fatal("unexpected description change")
	}
	local[0].Description = text
	a, _ := json.Marshal(local)
	b, _ := json.Marshal(localToolMenu("https://example.test/v1", orig))
	if !bytes.Equal(a, b) {
		t.Error("local schema changed")
	}
}
