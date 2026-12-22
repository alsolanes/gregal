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
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func TestTurnLanguagePreferenceAndHistory(t *testing.T) {
	for _, q := range []string{"No cal, mira quan juga el Barça", "Quan juga el Barça?", "Sí, fes-ho", "OK"} {
		if got := turnLanguage("ca", "en", q, nil); got != "Catalan" {
			t.Errorf("%s: %s", q, got)
		}
	}
	hist := []llm.Message{{Role: "user", Content: "Respon en anglès, si us plau"}, {Role: "assistant", Content: "Respon en català"}, {Role: "tool", Content: "en català"}}
	if turnLanguage("ca", "ca", "OK", hist) != "English" || turnLanguage("ca", "ca", "En català, sisplau", hist) != "Catalan" {
		t.Fatal("language change")
	}
	hist = []llm.Message{{Role: "user", Content: "Què em recomanes per sopar aquesta nit amb els nens?"}}
	if turnLanguage("", "en", "ok", hist) != "Catalan" || turnLanguage("en", "ca", "ok", hist) != "English" {
		t.Fatal("ambiguous turn")
	}
	s := goalTestServer(t)
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-Gregal-Language", "ca")
	ctx := s.withReplyLanguage(t.Context(), r, hist, "Sí")
	for _, q := range []string{"Sí", "This is some text in English"} {
		prompt := windTurnMessages("System", nil, q)
		last := &prompt[len(prompt)-1]
		setTurnLanguage(ctx, last, q)
		if !strings.HasSuffix(last.Content, "reply in Catalan]") || strings.Contains(last.Content, "reply in English") {
			t.Fatal(last.Content)
		}
	}
	messages := []llm.Message{{Role: "system", Content: "Be helpful"}, {Role: "tool", Content: "English result"}}
	result := applyReplyLanguage(ctx, messages)
	if !strings.Contains(result[0].Content, "Reply in Catalan") || result[1].Content != "English result" || messages[0].Content != "Be helpful" {
		t.Fatal(result)
	}
}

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
		io.WriteString(w, `{"choices":[{"message":{"content":"NO"}}]}`)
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
