package web

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"testing"

	"gregal/internal/config"

	"gregal/internal/tools"
)

func TestPhotoRelevanceSourcesAndAbstention(t *testing.T) {
	base, _ := url.Parse("https://sagradafamilia.org/temple")
	official := pagePhoto(base, []byte(`<html><head><meta property="og:title" content="Sagrada Família"><meta content="/temple.jpg" property="og:image"></head></html>`))
	if official.Img != "https://sagradafamilia.org/temple.jpg" {
		t.Fatal(official)
	}
	wiki := tools.ImageHit{Title: "Sagrada Familia", Img: "https://upload.wikimedia.org/p.jpg", Page: "https://en.wikipedia.org/wiki/Sagrada_Familia"}
	museum := tools.ImageHit{Title: "Sagrada Família", Img: "https://art.museum/p.jpg", Page: "https://art.museum/gaudi"}
	wrong := tools.ImageHit{Title: "Sagrada Família", Img: "https://art.museum/logo.png", Page: museum.Page}
	hits := []tools.ImageHit{wiki, wrong, museum, official, official}
	q := "Sagrada Familia Barcelona"
	got := choosePhotos(t.Context(), q, hits, 4, nil)
	if len(got) != 3 || got[0] != official || got[1] != museum {
		t.Fatal(got)
	}
	reject := func(context.Context, string, string) bool { return false }
	if got := choosePhotos(t.Context(), q, hits, 1, reject); len(got) != 0 {
		t.Fatal(got)
	}
	if photoRank("Sagrada Falsedat Barcelona", wiki) > 0 || photoRank("Park Guell Barcelona", wiki) > 0 {
		t.Fatal("unrelated photo")
	}
	for _, raw := range []string{"http://127.0.0.1/x", "https://user:pw@example.org/x", "https://localhost/x", "file:///tmp/x"} {
		if pagePhoto(base, []byte(`<meta property="og:image" content="`+raw+`">`)).Img != "" {
			t.Fatal(raw)
		}
	}
	reply := "Dissabte.\n\n![Camp](image: Camp Nou Barcelona)"
	if editorialImages("Quan juga el Barça?", reply) != "Dissabte." || editorialImages("Quan juga el Barça? Ensenya fotos", reply) != reply {
		t.Fatal("schedule photos")
	}
}

type photoTestTransport struct{ data []byte }

func (p photoTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(p.data)), Request: req}, nil
}

func TestPhotoVisionReceivesBytesAndRejectsMismatch(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 180, 120))); err != nil {
		t.Fatal(err)
	}
	prev := photoClient
	photoClient = &http.Client{Transport: photoTestTransport{b.Bytes()}}
	t.Cleanup(func() { photoClient = prev })
	called := make(chan bool, 2)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called <- true
		data, _ := io.ReadAll(r.Body)
		if !bytes.Contains(data, []byte("data:image/png;base64,")) || !bytes.Contains(data, []byte("Camp Nou")) {
			t.Error("missing visual input")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"NO"}}]}`)
	}))
	defer provider.Close()
	s := goalTestServer(t)
	if s.photoReview() != nil {
		t.Fatal("text-only model")
	}
	s.cfg.Providers["p"] = config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Roles["vision"] = config.Role{Provider: "p", Model: "vision-test"}
	check := s.photoReview()
	if check == nil || check(t.Context(), "Camp Nou", "https://example.org/stadium.png") || len(called) != 1 {
		t.Fatal("vision rejection")
	}
}
