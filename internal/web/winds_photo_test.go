package web

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func windPhotoCall(t *testing.T, s *Server, method, wind string, body []byte, want int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindPhoto(rec, httptest.NewRequest(method, "/api/winds/photo?wind="+wind, bytes.NewReader(body)))
	if rec.Code != want {
		t.Fatalf("%s /api/winds/photo?wind=%s: %d %s, vol %d", method, wind, rec.Code, rec.Body.String(), want)
	}
	return rec
}

func windPhotoOf(t *testing.T, s *Server, id string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWinds(rec, httptest.NewRequest(http.MethodGet, "/api/winds", nil))
	var out struct {
		Winds []struct {
			ID    string `json:"id"`
			Photo string `json:"photo"`
		} `json:"winds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, w := range out.Winds {
		if w.ID == id {
			return w.Photo
		}
	}
	t.Fatalf("no wind %s", id)
	return ""
}

// La foto d'un vent es retalla en quadrat, surt al catàleg i es pot treure;
// un vent que no existeix o un id que no és un nom de fitxer no hi arriben.
func TestWindPhotoIsSquareListedAndRemovable(t *testing.T) {
	s := rutinaTestServer(t)
	if got := windPhotoOf(t, s, "xaloc"); got != "" {
		t.Fatalf("sense foto, buit: %q", got)
	}
	windPhotoCall(t, s, http.MethodGet, "xaloc", nil, http.StatusNotFound)

	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, image.NewRGBA(image.Rect(0, 0, 900, 400)), nil); err != nil {
		t.Fatal(err)
	}
	rec := windPhotoCall(t, s, http.MethodPost, "xaloc", raw.Bytes(), 200)
	var up struct{ Wind, Photo string }
	if err := json.Unmarshal(rec.Body.Bytes(), &up); err != nil || up.Wind != "xaloc" ||
		!strings.HasPrefix(up.Photo, "/api/winds/photo?wind=xaloc&v=") {
		t.Fatalf("resposta: %s", rec.Body.String())
	}
	if got := windPhotoOf(t, s, "xaloc"); got != up.Photo {
		t.Fatalf("catàleg photo = %q, vol %q", got, up.Photo)
	}
	img, _, err := image.Decode(windPhotoCall(t, s, http.MethodGet, "xaloc", nil, 200).Body)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 256 || b.Dy() != 256 {
		t.Fatalf("quadrat de 256: %v", b)
	}

	windPhotoCall(t, s, http.MethodPost, "xaloc", []byte("no és una imatge"), http.StatusBadRequest)
	windPhotoCall(t, s, http.MethodPost, "ningu", raw.Bytes(), http.StatusNotFound)
	windPhotoCall(t, s, http.MethodGet, "..%2F..%2Fwinds", nil, http.StatusBadRequest)

	windPhotoCall(t, s, http.MethodDelete, "xaloc", nil, 200)
	if got := windPhotoOf(t, s, "xaloc"); got != "" {
		t.Fatalf("esborrada, buit: %q", got)
	}
	windPhotoCall(t, s, http.MethodGet, "xaloc", nil, http.StatusNotFound)
}
