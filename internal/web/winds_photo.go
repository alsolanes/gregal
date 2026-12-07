package web

import (
	"bytes"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
)

// La foto d'un vent: la que la persona hi posa (galeria del mòbil, fitxer del
// web) en lloc de la cara dibuixada. Viu al costat de winds.json, una per vent,
// i es retalla i es redueix com la del perfil (squarePhoto).

var windPhotoMu sync.Mutex

// Un id de vent fa de nom de fitxer: res que pugui sortir de la carpeta.
var windPhotoID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

func (s *Server) windPhotoPath(id string) string {
	return filepath.Join(s.windStateDir(), "wind-photos", id+".png")
}

// windPhotoURL: l'adreça amb l'hora del fitxer (un client que n'ha vist una
// d'anterior la torna a baixar), o "" si el vent no en té.
func (s *Server) windPhotoURL(id string) string {
	if !windPhotoID.MatchString(id) {
		return ""
	}
	st, err := os.Stat(s.windPhotoPath(id))
	if err != nil {
		return ""
	}
	return "/api/winds/photo?wind=" + id + "&v=" + strconv.FormatInt(st.ModTime().UnixMilli(), 10)
}

// handleWindPhoto: ?wind=<id>. GET la serveix, POST amb la imatge com a cos la
// desa → {wind,photo}, DELETE la treu → {wind,photo:""}. Només els vents del
// compte: un id desconegut és 404.
func (s *Server) handleWindPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("wind")
	if !windPhotoID.MatchString(id) {
		http.Error(w, "wind required", http.StatusBadRequest)
		return
	}
	if _, ok := s.winds.ByID(id); !ok {
		http.Error(w, "unknown wind", http.StatusNotFound)
		return
	}
	path := s.windPhotoPath(id)
	switch r.Method {
	case http.MethodGet:
		if _, err := os.Stat(path); err != nil {
			http.Error(w, "no photo", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeFile(w, r, path)
	case http.MethodPost:
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, profilePhotoMaxBytes))
		if err != nil {
			http.Error(w, "photo too large (5 MB at most)", http.StatusBadRequest)
			return
		}
		img, err := squarePhoto(raw)
		if err != nil {
			http.Error(w, "not a JPEG, PNG or WebP image", http.StatusBadRequest)
			return
		}
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			http.Error(w, "cannot save photo", http.StatusInternalServerError)
			return
		}
		windPhotoMu.Lock()
		defer windPhotoMu.Unlock()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			http.Error(w, "cannot save photo", http.StatusInternalServerError)
			return
		}
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, out.Bytes(), 0o600); err != nil {
			http.Error(w, "cannot save photo", http.StatusInternalServerError)
			return
		}
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
			http.Error(w, "cannot save photo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"wind": id, "photo": s.windPhotoURL(id)})
	case http.MethodDelete:
		windPhotoMu.Lock()
		defer windPhotoMu.Unlock()
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			http.Error(w, "cannot remove photo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"wind": id, "photo": ""})
	default:
		http.Error(w, "GET, POST or DELETE only", http.StatusMethodNotAllowed)
	}
}
