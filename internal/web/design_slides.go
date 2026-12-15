package web

import (
	"net/http"
	"strconv"

	"gregal/internal/ooxml"
)

// The studio fills this empty native presentation in the browser. The server
// receives a page count and never sees the project, page text or images.
func (s *Server) handleDesignSlides(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	count, err := strconv.Atoi(r.URL.Query().Get("pages"))
	if err != nil || count < 1 || count > 64 {
		http.Error(w, "invalid page count", 400)
		return
	}
	p := ooxml.NewPptx(ooxml.GetTheme(""), "Gregal")
	blank, err := p.PickLayout("blank")
	if err != nil {
		http.Error(w, "layout unavailable", 500)
		return
	}
	for i := 0; i < count; i++ {
		p.AddSlide(blank, -1)
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		http.Error(w, "presentation unavailable", 500)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=600")
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.presentationml.presentation")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(data)
}
