package tools

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A busy Commons search returns an API error inside a successful HTTP response.
// An ordinary empty result must not trigger an extra request.
func TestCommonsPhotosBusy(t *testing.T) {
	var articleCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/search":
			if q.Get("gsrsearch") == "Empty" {
				_, _ = w.Write([]byte(`{"batchcomplete":""}`))
				return
			}
			_, _ = w.Write([]byte(`{"error":{"code":"cirrussearch-too-busy-error"}}`))
		case "/article":
			articleCalls++
			if q.Get("generator") != "images" || q.Get("titles") != "Calaf" || q.Get("prop") != "imageinfo" {
				t.Errorf("unexpected article request: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"query":{"pages":{
				"1":{"title":"Fitxer:Icona.png","imageinfo":[{"url":"https://upload.wikimedia.org/i.png","mime":"image/png"}]},
				"2":{"title":"Fitxer:Bandera_de_Calaf.svg","imageinfo":[{"url":"https://upload.wikimedia.org/f.svg","mime":"image/svg+xml"}]},
				"3":{"title":"Fitxer:Castell_de_Calaf.jpg","imageinfo":[{"url":"https://upload.wikimedia.org/a.jpg","thumburl":"https://upload.wikimedia.org/thumb/a.jpg","descriptionurl":"https://commons.wikimedia.org/wiki/File:Castell_de_Calaf.jpg","mime":"image/jpeg"}]}
			}}}`))
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	photos := func(term string) ([]ImageHit, error) {
		return commonsPhotos(context.Background(), srv.URL+"/search", srv.URL+"/article", term)
	}
	hits, err := photos("Calaf")
	want := ImageHit{Title: "Castell de Calaf", Img: "https://upload.wikimedia.org/thumb/a.jpg", Page: "https://commons.wikimedia.org/wiki/File:Castell_de_Calaf.jpg"}
	if err != nil || len(hits) != 1 || hits[0] != want {
		t.Fatalf("article fallback = %+v, %v", hits, err)
	}
	if hits, err = photos("Empty"); err != nil || len(hits) != 0 {
		t.Errorf("ordinary empty search = %+v, %v", hits, err)
	}
	if _, err = photos("Calaf|Other"); err == nil || articleCalls != 1 {
		t.Errorf("expected a single article request, got %d", articleCalls)
	}
}

func TestWebImages(t *testing.T) {
	allowLocalFetch = true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("categories") != "images" {
			t.Errorf("categories = %q, volia images", r.URL.Query().Get("categories"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[
			{"title":"Foto cistella","url":"https://pagina.com","img_src":"https://img.com/a.jpg"},
			{"title":"Sense imatge","url":"https://x.com","img_src":""}
		]}`))
	}))
	defer srv.Close()
	t.Setenv("SEARXNG_URL", srv.URL)
	out, err := WebImages(context.Background(), "cistella basquet", 6)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "https://img.com/a.jpg") || !strings.Contains(out, "Foto cistella") {
		t.Errorf("resposta sense la imatge:\n%s", out)
	}
	if strings.Contains(out, "Sense imatge") {
		t.Errorf("resultats sense img_src no hi han de sortir:\n%s", out)
	}
}

// TestWebImagesCommonsFallback: sense SearXNG, les imatges surten de Wikimedia
// Commons, en ordre de rellevància, sense SVG i amb la miniatura lleugera.
func TestWebImagesCommonsFallback(t *testing.T) {
	allowLocalFetch = true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("gsrnamespace") != "6" || r.URL.Query().Get("gsrsearch") != "Camp Nou" {
			t.Errorf("consulta inesperada: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":{"pages":{
			"9":{"title":"File:Camp_Nou_obres_2025.jpg","index":2,"imageinfo":[{"url":"https://upload.wikimedia.org/a.jpg","thumburl":"https://upload.wikimedia.org/thumb/a.jpg/960px-a.jpg","descriptionurl":"https://commons.wikimedia.org/wiki/File:Camp_Nou_obres_2025.jpg","mime":"image/jpeg"}]},
			"7":{"title":"File:Camp Nou logo.svg","index":1,"imageinfo":[{"url":"https://upload.wikimedia.org/logo.svg","descriptionurl":"https://commons.wikimedia.org/wiki/File:Camp_Nou_logo.svg","mime":"image/svg+xml"}]},
			"5":{"title":"File:Camp Nou des de l'aire.png","index":3,"imageinfo":[{"url":"https://upload.wikimedia.org/b.png","descriptionurl":"https://commons.wikimedia.org/wiki/File:b.png","mime":"image/png"}]}
		}}}`))
	}))
	defer srv.Close()
	t.Setenv("SEARXNG_URL", "")
	saved, savedLead := commonsAPI, wikiLeadAPI
	commonsAPI, wikiLeadAPI = srv.URL, ""
	t.Cleanup(func() { commonsAPI, wikiLeadAPI = saved, savedLead })
	fakeOpenverse(t, http.StatusTooManyRequests, "")
	out, err := WebImages(context.Background(), "Camp Nou", 6)
	if err != nil {
		t.Fatal(err)
	}
	first, second := strings.Index(out, "960px-a.jpg"), strings.Index(out, "b.png")
	if first < 0 || second < 0 || first > second || strings.Contains(out, "logo.svg") {
		t.Fatalf("ordre, miniatura o filtre SVG malament:\n%s", out)
	}
	if !strings.Contains(out, "1. Camp Nou obres 2025") || !strings.Contains(out, "page: https://commons.wikimedia.org/wiki/File:Camp_Nou_obres_2025.jpg") {
		t.Fatalf("títol o pàgina malament:\n%s", out)
	}
}

func fakeOpenverse(t *testing.T, status int, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	saved := openverseAPI
	openverseAPI = srv.URL
	t.Cleanup(func() { openverseAPI = saved; srv.Close() })
}

// The free photo library comes first, with the credit its licence asks for.
func TestWebImagesUsesTheFreePhotoLibrary(t *testing.T) {
	allowLocalFetch = true
	t.Setenv("SEARXNG_URL", "")
	fakeOpenverse(t, http.StatusOK, `{"results":[
		{"title":"Night Sparklers","license":"cc0","creator":"X","url":"https://cdn.example/a.jpg","foreign_landing_url":"https://stock.example/a"},
		{"title":"Bride","license":"by","creator":"Anna","url":"https://cdn.example/b.jpg","foreign_landing_url":"https://stock.example/b"}]}`)
	out, err := WebImages(context.Background(), "bride and groom", 6)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1. Night Sparklers\n", "https://cdn.example/a.jpg", "2. Bride (CC BY, Anna)", "https://stock.example/b"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

// A saturated engine is not «there is no photo of this»: the model kept
// trying other words for a dozen steps.
func TestWebImagesSaysWhenTheSearchIsDown(t *testing.T) {
	allowLocalFetch = true
	t.Setenv("SEARXNG_URL", "")
	fakeOpenverse(t, http.StatusTooManyRequests, "")
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"error":{"code":"cirrussearch-too-busy-error"}}`))
	}))
	defer busy.Close()
	saved, savedLead := commonsAPI, wikiLeadAPI
	commonsAPI, wikiLeadAPI = busy.URL, ""
	t.Cleanup(func() { commonsAPI, wikiLeadAPI = saved, savedLead })
	if _, err := WebImages(context.Background(), "wedding", 6); !errors.Is(err, ErrImagesUnavailable) {
		t.Fatalf("err = %v", err)
	}
}
