package web

import (
	"context"

	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

var fakeJPEG = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, []byte("jpeg-body")...)
var fakePNG = append([]byte("\x89PNG\r\n\x1a\n"), []byte("png-body")...)

var imageLine = regexp.MustCompile(`!\[([^\]]*)\]\((/api/winds/image\?id=[a-f0-9]{24}\.(jpg|png|webp))\)`)

// Sense cap model d'imatges configurat, el vent fa servir el servei gratuït;
// la imatge queda desada al servidor i es baixa per la ruta amb clau.
func TestWindImageFreeServiceSavesAndServes(t *testing.T) {
	s, _ := companionTestServer(t)
	var asked string
	free := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(fakeJPEG)
	}))
	defer free.Close()
	useFreeService(t, free.URL)

	out, err := s.imageDo(context.Background(), imageArgs{Wind: "llevant", Prompt: "a bowl of fideuà, top view", Title: "La fideuà [nova]", Shape: "landscape"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(asked, "fideu") || !strings.Contains(asked, "width=1152") {
		t.Fatalf("free service request = %q", asked)
	}
	m := imageLine.FindStringSubmatch(out)
	if m == nil || m[1] != "La fideuà (nova)" || m[3] != "jpg" {
		t.Fatalf("tool result = %q", out)
	}

	rec := httptest.NewRecorder()
	s.handleWindImage(rec, httptest.NewRequest(http.MethodGet, m[2], nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Body.String() != string(fakeJPEG) {
		t.Fatalf("serve: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, bad := range []string{"../config.yaml", "abc.jpg", strings.Repeat("a", 24) + ".svg"} {
		rec := httptest.NewRecorder()
		s.handleWindImage(rec, httptest.NewRequest(http.MethodGet, "/api/winds/image?id="+bad, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: %d", bad, rec.Code)
		}
	}
}

// useFreeService apunta el servei gratuït a un servidor de prova i no espera
// de debò els 45 s entre imatges.
func useFreeService(t *testing.T, base string) {
	oldBase, oldWait := pollinationsBase, pollinationsWait
	pollinationsBase = base + "/prompt/"
	pollinationsWait = func(time.Duration) time.Duration { return 0 }
	pollinationsMu.Lock()
	pollinationsLast = time.Time{}
	pollinationsMu.Unlock()
	t.Cleanup(func() { pollinationsBase, pollinationsWait = oldBase, oldWait })
}
