package web

import (
	"bytes"
	"context"
	"image/png"
	"io"
	"net/http"
	"strings"
)

// A direct, explicitly initiated edit. The client sends a bounded square PNG
// and keeps the original, selection and undo history on the user's device.
func (s *Server) handleImageStudio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	role, p, kind := s.imageBackend()
	if kind != "role" || !halogenImageModel(role.Model) {
		http.Error(w, s.tr("Configura Flux com a model d’imatges.", "Configure Flux as the image model."), http.StatusConflict)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		http.Error(w, "Invalid image request", 400)
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	prompt := strings.TrimSpace(r.PostFormValue("prompt"))
	if prompt == "" || len([]rune(prompt)) > 1500 {
		http.Error(w, "Invalid prompt", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), imageToolTimeout)
	defer cancel()
	var raw []byte
	var err error
	if r.PostFormValue("action") == "edit" {
		f, _, e := r.FormFile("source")
		if e != nil {
			http.Error(w, "Missing image", 400)
			return
		}
		defer func() { _ = f.Close() }()
		data, e := io.ReadAll(f)
		if e != nil || !validStudioTile(data) {
			http.Error(w, "Expected a 512 × 512 PNG", 400)
			return
		}
		raw, _, _, err = requestFluxEdit(ctx, role, p, prompt, [][]byte{data})
	} else if r.PostFormValue("action") == "create" {
		raw, err = openAIImage(ctx, p, role.Model, prompt, r.PostFormValue("shape"))
	} else {
		http.Error(w, "Unknown image action", 400)
		return
	}
	if err != nil {
		http.Error(w, imageFailure(role, err), http.StatusBadGateway)
		return
	}
	if imageExt(raw) == "" {
		http.Error(w, "Invalid image response", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(raw))
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(raw)
}

func validStudioTile(data []byte) bool {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	return err == nil && cfg.Width == 512 && cfg.Height == 512
}
