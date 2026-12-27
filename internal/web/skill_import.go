package web

import "net/http"

func (s *Server) handleSkillImport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	s.listSkillSources(w, r)
}
func (s *Server) listSkillSources(w http.ResponseWriter, r *http.Request) {
	sources := s.skillSources(r)
	if id := r.URL.Query().Get("source"); id != "" {
		for _, src := range sources {
			if src.ID == id {
				writeJSON(w, map[string]any{"items": src.cards(), "persona": src.persona()})
				return
			}
		}
		http.Error(w, "unknown source", http.StatusNotFound)
		return
	}
	if r.URL.Query().Get("offers") == "1" {
		writeJSON(w, map[string]any{"offers": s.profileOffers(sources)})
		return
	}
	writeJSON(w, map[string]any{"sources": sources})
}
