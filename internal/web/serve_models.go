package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

func (s *Server) handleModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
		Scope string `json:"scope"` // opcional: "vents" = model per defecte dels vents, no el de la feina
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Model) == "" {
		http.Error(w, "model buit", http.StatusBadRequest)
		return
	}

	// L'app només pot seleccionar un model que el provider anunciï ara. Això
	// impedeix guardar un override inventat que fallaria més tard al primer torn.
	raw := strings.TrimSpace(req.Model)
	scope := strings.TrimSpace(req.Scope)
	if scope != "" && scope != windsModelScope {
		http.Error(w, "àmbit de model desconegut", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	roleName := s.role
	role, ok := s.cfg.Roles[roleName]
	providerName, modelName := role.Provider, raw
	if p, m, hasProvider := splitModel(raw); hasProvider {
		providerName, modelName = p, m
	}
	if scope == windsModelScope {
		// Els vents tenen model propi, independent del de la feina: com que
		// "vents" no és un rol del config, el provider ha de venir explícit.
		roleName = windsModelScope
		p, m, hasProvider := splitModel(raw)
		if !hasProvider || strings.TrimSpace(m) == "" {
			s.mu.Unlock()
			http.Error(w, "cal provider/model per al model dels vents", http.StatusBadRequest)
			return
		}
		providerName, modelName = p, m
	}
	provider, found := s.cfg.Providers[providerName]
	previous := s.modelOverride[roleName]
	s.mu.Unlock()
	if !ok || !found || strings.TrimSpace(modelName) == "" {
		http.Error(w, "provider o model desconegut", http.StatusBadRequest)
		return
	}
	if !s.validateChatModel(w, providerName, provider, modelName) {
		return
	}
	selection := providerName + "/" + modelName
	s.mu.Lock()
	current, exists := s.cfg.Providers[providerName]
	if !exists || current.BaseURL != provider.BaseURL || current.APIKey != provider.APIKey ||
		(scope == "" && roleName != s.role) || s.modelOverride[roleName] != previous {
		s.mu.Unlock()
		http.Error(w, "La connexió o el rol ha canviat. Torna a triar el model.", http.StatusConflict)
		return
	}
	if r.Context().Err() != nil {
		s.mu.Unlock()
		return
	}
	// Un sol model: triar-ne un treu els que s'havien triat per a altres rols
	// o, als vents, per als agents d'«A fons» i del cap de gabinet.
	drop := slices.DeleteFunc(slices.Clone(workRoles), func(name string) bool { return name == roleName })
	if scope == windsModelScope {
		drop = nil
		for _, g := range []modelSlots{tempestaModelSlots, gabinetModelSlots} {
			for _, slot := range g.slots {
				drop = append(drop, g.key(slot))
			}
		}
	}
	if err := session.ChooseModelDefault(s.usuari(), roleName, selection, drop...); err != nil {
		s.mu.Unlock()
		http.Error(w, "no puc desar la preferència de model: "+err.Error(), http.StatusInternalServerError)
		return
	}
	for _, key := range drop {
		delete(s.modelOverride, key)
		delete(s.unavailableModels, key)
		delete(s.modelCheckedAt, key)
	}
	s.modelOverride[roleName] = selection
	delete(s.unavailableModels, roleName)
	// The live provider validation above also covers the first turn.
	if s.modelCheckedAt == nil {
		s.modelCheckedAt = make(map[string]time.Time)
	}
	s.modelCheckedAt[roleName] = time.Now()
	s.autosaveLocked()
	s.mu.Unlock()
	writeJSON(w, map[string]string{"provider": providerName, "model": modelName, "selection": selection})
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	type prov struct {
		name, base, key string
	}
	var provs []prov
	includeLocal := r.URL.Query().Get("include_local") == "1"
	configuredOnly := r.URL.Query().Get("configured_only") == "1" || strings.EqualFold(r.URL.Query().Get("configured_only"), "true")
	for n, p := range s.cfg.Providers {
		if configuredOnly && !p.HasAPIKey() && (!includeLocal || !keylessLocal(p)) {
			continue
		}
		provs = append(provs, prov{n, p.BaseURL, p.APIKey})
	}
	sort.Slice(provs, func(i, j int) bool { return provs[i].name < provs[j].name })
	s.mu.Unlock()

	// Llistat en paral·lel (cada provider té el seu timeout de 4 s). Una
	// sola petició per provider dona els IDs i la classe de cada model.
	type res struct {
		name  string
		infos []llm.ModelInfo
		err   string
	}
	out := make(chan res, len(provs))
	refresh := r.URL.Query().Get("refresh") == "1"
	for _, pr := range provs {
		go func(pr prov) {
			if strings.TrimSpace(pr.key) == "" {
				for _, preset := range config.Cataleg() {
					if !preset.Local && strings.TrimSuffix(pr.base, "/") == preset.BaseURL {
						out <- res{name: pr.name, err: "API key required"}
						return
					}
				}
			}
			infos, err := s.catalogues.list(pr.name, pr.base, pr.key, refresh)
			r := res{name: pr.name, infos: infos}
			if err != nil {
				r.err = err.Error()
			}
			out <- r
		}(pr)
	}
	models := map[string][]string{}
	errs := map[string]string{}
	providerNames := map[string]string{}
	// kinds i caps van per "provider/id": els clients que ja llegien models
	// no canvien, i els nous saben què és cada model sense endevinar-ho.
	kinds := map[string]string{}
	caps := map[string]modelCaps{}
	for range provs {
		r := <-out
		var ids []string
		if r.infos != nil {
			ids = make([]string, 0, len(r.infos))
		}
		for _, m := range r.infos {
			ids = append(ids, m.ID)
			if m.Name != "" {
				providerNames[m.ID] = m.Name
			}
			key := r.name + "/" + m.ID
			kinds[key] = m.Kind
			if m.Vision || m.Reasoning || m.Context > 0 {
				caps[key] = modelCaps{Vision: m.Vision, Reasoning: m.Reasoning, Context: m.Context}
			}
		}
		// Mai nil: un proveïdor caigut ha de sortir com a llista buida (els clients
		// deserialitzen Map<String, List<String>> i un null trenca el JSON sencer).
		if ids == nil {
			ids = []string{}
		}
		models[r.name] = ids
		if r.err != "" {
			errs[r.name] = r.err
		}
	}
	rememberProviderModelNames(providerNames)
	s.mu.Lock()
	for _, pr := range provs {
		p, ok := s.cfg.Providers[pr.name]
		if !ok || p.BaseURL != pr.base || p.APIKey != pr.key {
			s.mu.Unlock()
			http.Error(w, "Els proveïdors han canviat. Actualitza la llista.", http.StatusConflict)
			return
		}
	}
	key, ov := s.chosenModel()
	ventsSel := s.modelOverride[windsModelScope]
	role := s.role
	configuredRole, roleConfigured := s.cfg.Roles[role]
	unlimited := s.unlimitedProviders()
	s.mu.Unlock()
	cur := ""
	if roleConfigured {
		cur = configuredRole.Provider + "/" + configuredRole.Model
	}
	fallback := cur
	selected := ""
	var selectedAvailable *bool
	if ov != "" {
		selected = ov
		cur = ov
		selectedProvider, _, validSelection := splitModel(ov)
		_, providerQueried := models[selectedProvider]
		if validSelection && providerQueried && errs[selectedProvider] == "" {
			available := kinds[ov] == llm.ModelKindChat
			selectedAvailable = &available
			s.mu.Lock()
			if s.modelOverride[key] == ov {
				if s.unavailableModels == nil {
					s.unavailableModels = map[string]string{}
				}
				if s.modelCheckedAt == nil {
					s.modelCheckedAt = map[string]time.Time{}
				}
				if available {
					delete(s.unavailableModels, key)
				} else {
					s.unavailableModels[key] = ov
				}
				s.modelCheckedAt[key] = time.Now()
			}
			s.mu.Unlock()
		} else if _, _, ok := splitModel(ov); ok {
			s.mu.Lock()
			knownUnavailable := s.unavailableModels[key] == ov
			s.mu.Unlock()
			if knownUnavailable {
				unavailable := false
				selectedAvailable = &unavailable
			}
		}
	}
	levels := make(map[string][]string)
	for provider, ids := range models {
		for _, id := range ids {
			levels[provider+"/"+id] = thinkOptionsFor(id)
		}
	}
	for _, ref := range []string{cur, ventsSel} {
		if _, id, ok := splitModel(ref); ok {
			levels[ref] = thinkOptionsFor(id)
		}
	}
	writeJSON(w, map[string]any{
		"vents_think_options": levels,
		"models":              models, "kinds": kinds, "caps": caps, "errors": errs, "current": cur, "role": role,
		"selected_override": selected, "selected_available": selectedAvailable,
		"fallback":       fallback,
		"vents_selected": ventsSel,
		"names":          modelNames(models),
		"unlimited":      unlimited,
	})
}

// unlimitedProviders són els proveïdors on iterar molt no costa per crida:
// locals, llama-server/Ollama propis o marcats amb unlimited: true. El mode
// autònom (que pot fer centenars de crides) els recomana.
func (s *Server) unlimitedProviders() []string {
	out := []string{}
	for name, p := range s.cfg.Providers {
		if p.Unlimited || llm.IsLocalBase(p.BaseURL) || llm.SelfHosted(p.BaseURL) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
