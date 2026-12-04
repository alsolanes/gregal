package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
)

// Les mides que Halogen documenta per a flux2-klein-4b; qualsevol altra la
// rebutja. https://peonist.ai/halogen/docs/NPU/#images
var halogenOfficialSizes = []string{
	"256x256", "512x512", "768x768", "1024x1024", "768x512", "512x768", "1024x768", "768x1024",
	"1024x576", "576x1024", "640x512", "512x640", "896x512", "512x896", "1024x448", "448x1024",
	"1024x512", "512x1024", "1024x640", "640x1024",
}

type imageUpstream struct {
	*httptest.Server
	paths  []string
	bodies []map[string]any
}

func newImageUpstream(t *testing.T, reply func(w http.ResponseWriter, r *http.Request)) *imageUpstream {
	t.Helper()
	u := &imageUpstream{}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		u.paths = append(u.paths, r.Method+" "+r.URL.Path)
		u.bodies = append(u.bodies, body)
		reply(w, r)
	}))
	t.Cleanup(u.Close)
	return u
}

func imageRoleServer(t *testing.T, base, model string) *Server {
	t.Helper()
	s, _ := companionTestServer(t)
	s.cfg.Providers["halogen"] = config.Provider{BaseURL: base + "/v1"}
	s.cfg.Roles["image"] = config.Role{Provider: "halogen", Model: model}
	return s
}

// Amb roles.image a flux2-klein-4b, cada forma de l'eina es demana amb una
// mida de la llista de Halogen, sense steps, i la imatge (data[].b64_json)
// es desa i se serveix com sempre.
func TestHalogenImageAsksOnlyOfficialSizes(t *testing.T) {
	up := newImageUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(fakePNG)}}})
	})
	s := imageRoleServer(t, up.URL, "flux2-klein-4b")
	want := map[string]string{"": "1024x1024", "square": "1024x1024", "portrait": "576x1024", "landscape": "1024x576", "panorama": "1024x1024"}
	for shape, size := range want {
		before := len(up.bodies)
		out, err := s.imageDo(context.Background(), imageArgs{Wind: "llevant", Prompt: "a lighthouse at dusk", Title: "El far", Shape: shape})
		if err != nil {
			t.Fatalf("shape %q: %v", shape, err)
		}
		if len(up.bodies) != before+1 || up.paths[before] != "POST /v1/images/generations" {
			t.Fatalf("shape %q: calls %v", shape, up.paths[before:])
		}
		// Exactament aquests camps: ni steps, ni quality, ni cap altre.
		if !sameJSON(up.bodies[before], map[string]any{"model": "flux2-klein-4b", "prompt": "a lighthouse at dusk", "n": float64(1), "size": size}) {
			t.Errorf("shape %q: body %v, want size %s", shape, up.bodies[before], size)
		}
		if !containsString(halogenOfficialSizes, size) {
			t.Errorf("shape %q: size %q is not on Halogen's list", shape, size)
		}
		servesPNG(t, s, shape, out)
	}
	for shape, size := range halogenFluxSizes {
		if !containsString(halogenOfficialSizes, size) {
			t.Errorf("halogenFluxSizes[%q] = %q is not on Halogen's list", shape, size)
		}
	}
}

// servesPNG: el resultat de l'eina porta la línia de markdown i la imatge es
// baixa per la ruta de sempre.
func servesPNG(t *testing.T, s *Server, shape, out string) {
	t.Helper()
	m := imageLine.FindStringSubmatch(out)
	if m == nil || m[3] != "png" || !strings.Contains(out, "flux2-klein-4b") {
		t.Fatalf("shape %q: tool result %q", shape, out)
	}
	rec := httptest.NewRecorder()
	s.handleWindImage(rec, httptest.NewRequest(http.MethodGet, m[2], nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || rec.Body.String() != string(fakePNG) {
		t.Fatalf("shape %q: serve %d %q", shape, rec.Code, rec.Header().Get("Content-Type"))
	}
}

// Les mides de sempre no canvien per als altres models.
func TestOtherImageModelsKeepTheirSizes(t *testing.T) {
	up := newImageUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": base64.StdEncoding.EncodeToString(fakePNG)}}})
	})
	s := imageRoleServer(t, up.URL, "gpt-image-1")
	for shape, size := range map[string]string{"square": "1024x1024", "portrait": "1024x1536", "landscape": "1536x1024"} {
		if _, err := s.imageDo(context.Background(), imageArgs{Prompt: "a boat", Shape: shape}); err != nil {
			t.Fatal(err)
		}
		if got := up.bodies[len(up.bodies)-1]["size"]; got != size {
			t.Errorf("%s: size %v, want %s", shape, got, size)
		}
	}
}

// Si Halogen falla, es diu: ni es prova pel xat ni es va al servei gratuït.
func TestHalogenImageFailureGoesNowhereElse(t *testing.T) {
	free := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the free service was called: %s", r.URL)
		_, _ = w.Write(fakeJPEG)
	}))
	defer free.Close()
	useFreeService(t, free.URL)

	up := newImageUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"message":"flux2-klein-4b does not fit in host memory","code":"host_memory"}}`))
	})
	s := imageRoleServer(t, up.URL, "flux2-klein-4b")
	_, err := s.imageDo(context.Background(), imageArgs{Prompt: "a lighthouse", Shape: "portrait"})
	if err == nil {
		t.Fatal("no error")
	}
	for _, part := range []string{"flux2-klein-4b", "Halogen", "HTTP 503", "host_memory"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q lacks %q", err, part)
		}
	}
	if len(up.paths) != 1 || up.paths[0] != "POST /v1/images/generations" {
		t.Fatalf("calls: %v", up.paths)
	}

	// Halogen apagat: el mateix, sense cap altra crida.
	up.Close()
	if _, err := s.imageDo(context.Background(), imageArgs{Prompt: "a lighthouse"}); err == nil || !strings.Contains(err.Error(), "flux2-klein-4b") {
		t.Fatalf("down: %v", err)
	}
}

// Quan no s'arriba al servidor d'imatges, el vent sap qui no respon però no on
// és: l'adreça (que el vent podria repetir al xat) es queda al registre.
func TestImageServerDownDoesNotGiveAwayItsAddress(t *testing.T) {
	for _, model := range []string{"flux2-klein-4b", "gpt-image-1"} {
		up := newImageUpstream(t, func(w http.ResponseWriter, r *http.Request) {})
		s := imageRoleServer(t, up.URL, model)
		up.Close()
		_, err := s.imageDo(context.Background(), imageArgs{Prompt: "a lighthouse"})
		if err == nil || !strings.Contains(err.Error(), model) || !strings.Contains(err.Error(), "is not answering") {
			t.Fatalf("%s down: %v", model, err)
		}
		noUpstreamAddress(t, up.URL, err.Error())
	}
	// El que el servidor respon ell mateix sí que es diu.
	up := newImageUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"size 640x640 is not supported"}}`))
	})
	s := imageRoleServer(t, up.URL, "gpt-image-1")
	if _, err := s.imageDo(context.Background(), imageArgs{Prompt: "a lighthouse"}); err == nil || !strings.Contains(err.Error(), "HTTP 400") || !strings.Contains(err.Error(), "640x640 is not supported") {
		t.Fatalf("an answered error: %v", err)
	}
}

// sameJSON: els dos objectes tenen exactament les mateixes claus i valors.
func sameJSON(got, want map[string]any) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}
