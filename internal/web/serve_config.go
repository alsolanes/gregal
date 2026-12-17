package web

import (
	"encoding/json"
	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
	"net/http"
	"sort"
	"strings"
	"time"
)

func (s *Server) permissiveNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.permissive
}

// autoReviewNow llegeix el mode auto-review (amb mutex).
func (s *Server) autoReviewNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.autoReview
}

// handlePermissive: GET → {on, review}; POST {on} → activa/desactiva el
// mode permissiu (l'agent tira sense demanar; deny continua bloquejant);
// POST {review: true} → mode auto-review (el revisor decideix; exclusiu amb
// permissiu). Només sessió: es perd en reiniciar el servidor.
func (s *Server) handlePermissive(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		s.mu.Lock()
		on, review := s.permissive, s.autoReview
		s.mu.Unlock()
		writeJSON(w, map[string]bool{"on": on, "review": review})
		return
	}
	var req struct {
		On     bool `json:"on"`
		Review bool `json:"review"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	s.autoReview = req.Review
	s.permissive = req.On && !req.Review
	on := s.permissive
	s.mu.Unlock()
	writeJSON(w, map[string]bool{"on": on, "review": req.Review})
}

// --- controls ---

// currentActMode és el mode al qual torna Actua. Amb s.mu.
func (s *Server) currentActMode() string {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		return s.mode
	}
	if s.actMode != "" {
		return s.actMode
	}
	if agent.UIMode(s.cfg.Mode) == agent.UIModeAct && s.cfg.Mode != "" {
		return s.cfg.Mode
	}
	return agent.ModeCode
}

// setModeLocked canvia el mode i el desa al config (sense escriure'l). El
// mode permissiu antic (aprova-ho tot) ara és part de l'Autonomia total:
// s'encén amb autonomous, perquè un torn en curs també deixi de preguntar,
// i s'apaga amb qualsevol altre mode. Amb s.mu.
func (s *Server) setModeLocked(mode string) {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		s.actMode = s.mode
	}
	if agent.UIMode(mode) == agent.UIModeAct {
		s.actMode = mode
	}
	s.mode = mode
	s.cfg.Mode = mode
	s.permissive = mode == agent.ModeAutonomous
}

// handleAccess: GET → {access, mode}; POST {access: ask|edits|full} → el
// permís d'Actua (agent/access.go). ask i edits queden al config
// (permissions.access); full és el mode autònom. Triar-lo des de Pregunta
// o Planifica passa a Actua, que és on compta. Els noms antics del menú
// (manual, accept, auto, review) també valen.
func (s *Server) handleAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.Lock()
		out := map[string]string{"access": agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()), "mode": s.mode}
		s.mu.Unlock()
		writeJSON(w, out)
		return
	}
	var req struct {
		Access string `json:"access"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	access := agent.AccessFromWord(req.Access)
	if access == "" || strings.TrimSpace(req.Access) == "" {
		http.Error(w, "access invàlid (ask|edits|full)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	// Amb «full» també cal treure un «ask» desat: els vents segueixen AskEdits.
	if access == agent.AccessAsk {
		s.cfg.Permissions.Access = config.AccessAsk
	} else {
		s.cfg.Permissions.Access = ""
	}
	mode := agent.ModeFor(agent.UIModeAct, access)
	if access != agent.AccessFull && s.currentActMode() == agent.ModeDebug {
		mode = agent.ModeDebug // la depuració és Actua: s'hi queda
	}
	s.setModeLocked(mode)
	if s.policy != nil {
		cp := *s.policy
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		s.policy = &cp
	}
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "permís aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"access": access, "mode": mode})
}

func (s *Server) handleMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	// També accepta els noms que veu la persona (ask, plan, act…). «act»
	// torna a l'últim mode d'Actua, amb el seu permís.
	act := agent.IsActWord(req.Mode)
	if m := agent.ModeFromWord(req.Mode); m != "" {
		req.Mode = m
	}
	if !agent.ValidMode(req.Mode) {
		http.Error(w, "mode invàlid (chat|plan|code|autonomous|inspect|goal|debug)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	if act {
		req.Mode = s.currentActMode()
	}
	s.setModeLocked(req.Mode)
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "mode aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

// tr tria el text que la UI mostrarà tal qual segons l'idioma configurat
// (lang: ca|en), com fa el bot de Telegram. Sense config, anglès: és el
// valor per defecte de Lang().
func (s *Server) tr(ca, en string) string {
	if s != nil && s.cfg != nil && s.cfg.Lang() == "ca" {
		return ca
	}
	return en
}

// handleLang canvia l'idioma. És d'aplicació, no de sessió: decideix en
// quina llengua respon l'agent, i tenir dues pestanyes responent diferent
// seria més confusió que comoditat.
func (s *Server) handleLang(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	ok := false
	for _, l := range config.LangsSuportats {
		if req.Lang == l {
			ok = true
		}
	}
	if !ok {
		http.Error(w, "idioma invàlid ("+strings.Join(config.LangsSuportats, "|")+")", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Language
	s.cfg.Language = req.Lang
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Language = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "idioma no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "lang": req.Lang})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	switch req.Mode {
	case "off", "manual", "auto", "both", "strict":
	default:
		http.Error(w, "verify invàlid (off|manual|auto|both|strict)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Verify.Mode
	s.cfg.Verify.Mode = req.Mode
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Verify.Mode = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "verify no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

func (s *Server) handleRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// "auto" torna la tria al router. Sense això, triar un rol una vegada
	// l'apagava per a la resta de la sessió i no hi havia manera de
	// desfer-ho: un camí d'anada sense tornada amagat dins d'un desplegable.
	if req.Role == "auto" {
		s.rolePinned = false
		s.role = s.cfg.InitialRole()
		writeJSON(w, map[string]any{"role": s.role, "pinned": false})
		return
	}
	if _, ok := s.cfg.Roles[req.Role]; !ok {
		http.Error(w, "rol desconegut", 400)
		return
	}
	s.role = req.Role
	s.rolePinned = true
	writeJSON(w, map[string]any{"role": req.Role, "pinned": true})
}

//nolint:gocyclo // pre-existing complexity, tracked as tech debt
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
	if err := session.SaveModelDefault(s.usuari(), roleName, selection); err != nil {
		s.mu.Unlock()
		http.Error(w, "no puc desar la preferència de model: "+err.Error(), http.StatusInternalServerError)
		return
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

//nolint:gocyclo // pre-existing complexity, tracked as tech debt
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
	s.mu.Lock()
	for _, pr := range provs {
		p, ok := s.cfg.Providers[pr.name]
		if !ok || p.BaseURL != pr.base || p.APIKey != pr.key {
			s.mu.Unlock()
			http.Error(w, "Els proveïdors han canviat. Actualitza la llista.", http.StatusConflict)
			return
		}
	}
	ov, hasOv := s.modelOverride[s.role]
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
	if hasOv {
		selected = ov
		cur = ov
		selectedProvider, _, validSelection := splitModel(ov)
		_, providerQueried := models[selectedProvider]
		if validSelection && providerQueried && errs[selectedProvider] == "" {
			available := kinds[ov] == llm.ModelKindChat
			selectedAvailable = &available
			s.mu.Lock()
			if s.modelOverride[role] == ov {
				if s.unavailableModels == nil {
					s.unavailableModels = map[string]string{}
				}
				if s.modelCheckedAt == nil {
					s.modelCheckedAt = map[string]time.Time{}
				}
				if available {
					delete(s.unavailableModels, role)
				} else {
					s.unavailableModels[role] = ov
				}
				s.modelCheckedAt[role] = time.Now()
			}
			s.mu.Unlock()
			if available {
				cur = ov
			} else {
				cur = fallback
			}
		} else if _, _, ok := splitModel(ov); ok {
			s.mu.Lock()
			knownUnavailable := s.unavailableModels[role] == ov
			s.mu.Unlock()
			if knownUnavailable {
				unavailable := false
				selectedAvailable = &unavailable
				cur = fallback
			}
		}
	}
	writeJSON(w, map[string]any{
		"models": models, "kinds": kinds, "caps": caps, "errors": errs, "current": cur, "role": role,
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

// handleSessions llista les converses desades (GET) i n'esborra una
// (DELETE ?name=). El títol i la marca de temps en RFC3339 són el que la
// UI necessita per fer la llista de l'esquerra estil ChatGPT: agrupada per
// data i amb un nom que digui de què anava.
// callerSession és la sessió viva de la petició, sense crear-ne cap; si no
// n'hi ha, la mateixa s.
