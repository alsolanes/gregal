package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"gregal/internal/config"
	"gregal/internal/session"
)

// thinkScope és la clau (dins modelOverride, que ja es desa per usuari) del
// nivell de raonament triat a la UI. No és un rol: se superposa al think del
// rol actiu. «default» o res = el que digui el config del rol.
const thinkScope = "~think"

// thinkLevels són els nivells que la UI ofereix, en ordre. «auto» raona on
// aporta (agent.ThinkPerPas) i «no» l'apaga.
var thinkLevels = []string{"default", "auto", "no", "low", "medium", "high", "max"}

func validThinkLevel(l string) bool {
	for _, x := range thinkLevels {
		if x == l {
			return true
		}
	}
	return false
}

// Keep the legacy global preference as a fallback until the user picks a
// level for this provider and model. Never send an unsupported effort.
func thinkKey(r config.Role) string { return thinkScope + ":" + r.Provider + "/" + r.Model }
func (s *Server) thinkLevel(r config.Role) string {
	l, ok := s.modelOverride[thinkKey(r)]
	if !ok {
		l = s.modelOverride[thinkScope]
	}
	if l == "" || l == "default" || !slices.Contains(thinkOptionsFor(r.Model), l) {
		return ""
	}
	return l
}

// withThinkLevel aplica el nivell triat a un rol. El revisor no el rep: el seu
// think és explícit i curt (veredicte d'una línia).
func (s *Server) withThinkLevel(name string, r config.Role) config.Role {
	if name == "reviewer" {
		return r
	}
	if l := s.thinkLevel(r); l != "" {
		r.Think = l
	}
	return r
}

// POST /api/think {level}: canvia el nivell de raonament i el desa per usuari.
func (s *Server) handleThink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Level string `json:"level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", http.StatusBadRequest)
		return
	}
	level := strings.ToLower(strings.TrimSpace(req.Level))
	if !validThinkLevel(level) {
		http.Error(w, "nivell desconegut", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, role := s.roleRefBase(s.role)
	if level != "default" && !slices.Contains(thinkOptionsFor(role.Model), level) {
		http.Error(w, "nivell no admès pel model", http.StatusBadRequest)
		return
	}
	key := thinkKey(role)
	if err := session.SaveModelDefault(s.usuari(), key, level); err != nil {
		http.Error(w, "no puc desar el nivell: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.modelOverride[key] = level
	s.autosaveLocked()
	writeJSON(w, map[string]any{"think": level, "levels": thinkOptionsFor(role.Model)})
}
