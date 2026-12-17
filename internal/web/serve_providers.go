package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"gregal/internal/config"
	"gregal/internal/llm"
	"net/http"
	"os"
	"sort"
	"strings"
)

//nolint:gocyclo // pre-existing complexity, tracked as tech debt
func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodGet {
		s.mu.Lock()
		defer s.mu.Unlock()
		defer bloquejaConfig(s.cfg)()
		type prov struct {
			Name         string   `json:"name"`
			URL          string   `json:"url"`
			Type         string   `json:"type,omitempty"` // protocol: buit (chat completions) | anthropic | openai-responses
			Key          string   `json:"key"`            // emmascarada: (buida) | ${VAR} | sí (oculta)
			UsedBy       []string `json:"used_by"`
			HasAPIKey    bool     `json:"has_api_key"`
			KeylessLocal bool     `json:"keyless_local,omitempty"`
		}
		usedBy := map[string][]string{}
		for rn, r := range s.cfg.Roles {
			usedBy[r.Provider] = append(usedBy[r.Provider], rn+"/"+r.Model)
		}
		var out []prov
		for n, p := range s.cfg.Providers {
			out = append(out, prov{Name: n, URL: p.BaseURL, Type: p.Type, Key: p.MaskedKey(), UsedBy: usedBy[n], HasAPIKey: p.HasAPIKey(), KeylessLocal: keylessLocal(p)})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		roles := map[string]map[string]any{}
		for rn, r := range s.cfg.Roles {
			roles[rn] = map[string]any{"provider": r.Provider, "model": r.Model, "long_run": r.LongRunsAllowed()}
		}
		writeJSON(w, map[string]any{"providers": out, "roles": roles, "autonomous": s.cfg.AutonomousConfig(), "catalog": config.Cataleg(), "images": s.imagesInfo()})
		return
	}
	var req struct {
		Action       string `json:"action"` // add|rm|rol|url|key|test|local_models|local_setup
		ImageModel   string `json:"image_model"`
		Name         string `json:"name"`
		URL          string `json:"url"`
		Key          string `json:"key"`
		Role         string `json:"role"`
		Provider     string `json:"provider"`
		Model        string `json:"model"`
		LongRun      bool   `json:"long_run"`
		MaxMinutes   int    `json:"max_minutes"`
		MaxToolSteps int    `json:"max_tool_steps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "json invàlid", 400)
		return
	}
	// A connection test is read-only. Never block chat or configuration while
	// waiting for a provider to respond.
	var msg string
	var err error
	if req.Action == "local_models" || req.Action == "local_setup" || req.Action == "local_check" {
		if req.Key != "" {
			http.Error(w, "use POST without credentials", http.StatusBadRequest)
			return
		}
		// Recheck the advertised models on save, outside both config locks.
		selection, probeErr := config.ProbeLocal(r.Context(), req.Name, req.URL)
		if probeErr != nil {
			http.Error(w, probeErr.Error(), http.StatusBadGateway)
			return
		}
		if req.Action == "local_models" {
			writeJSON(w, selection)
			return
		}
		if req.Action == "local_check" {
			report, probeErr := selection.ProbeTools(r.Context(), req.Model)
			if probeErr != nil {
				http.Error(w, probeErr.Error(), http.StatusBadRequest)
				return
			}
			writeJSON(w, report)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if r.Context().Err() != nil {
			return
		}
		unlock := bloquejaConfig(s.cfg)
		name, saveErr := s.cfg.ApplyLocal(selection, req.Model, req.ImageModel, s.cfgPath)
		unlock()
		if saveErr != nil {
			http.Error(w, saveErr.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"provider": name, "model": req.Model, "warning": s.useConfiguredModelsLocked()})
		return
	}
	if req.Action == "check_key" {
		// Never take an arbitrary destination from the request or send a
		// credential to a custom endpoint with the same name as a preset.
		preset, ok := config.ProveidorPerNom(strings.TrimSpace(req.Name))
		s.mu.Lock()
		_, providers := modelMaps(s.cfg)
		existing, found := providers[preset.Nom]
		s.mu.Unlock()
		if !ok || preset.Local || strings.TrimSpace(req.Key) == "" || (found && existing.BaseURL != preset.BaseURL) {
			http.Error(w, "select a hosted provider preset", 400)
			return
		}
		status := llm.CheckModelAccessFor(r.Context(), preset.BaseURL, strings.TrimSpace(req.Key), preset.Type)
		writeJSON(w, map[string]string{"status": status})
		return
	}
	if req.Action == "test" {
		msg, err = s.testProvider(strings.TrimSpace(req.Name))
	} else {
		s.mu.Lock()
		defer s.mu.Unlock()
		msg, err = s.providerAction(req.Action, req.Name, req.URL, req.Key, req.Role, req.Provider, req.Model, req.LongRun, req.MaxMinutes, req.MaxToolSteps)
	}
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if req.Action == "preset" {
		writeJSON(w, map[string]string{"msg": msg, "warning": s.useConfiguredModelsLocked()})
		return
	}
	writeJSON(w, map[string]string{"msg": msg})
}

//nolint:gocyclo // pre-existing complexity, tracked as tech debt
func (s *Server) providerAction(action, name, url, key, role, provider, model string, longRun bool, maxMinutes, maxToolSteps int) (string, error) {
	name = strings.TrimSpace(name)
	// La config és de tot el Hub: un sol canvi alhora (config_shared.go).
	defer bloquejaConfig(s.cfg)()
	save := func() error { return s.cfg.Save(s.cfgPath) }
	switch action {
	case "preset":
		preset, ok := config.ProveidorPerNom(name)
		if !ok || preset.Local || preset.DefaultModel == "" {
			return "", errors.New("select a hosted provider preset")
		}
		if existing, found := s.cfg.Providers[preset.Nom]; found && existing.BaseURL != preset.BaseURL {
			return "", errors.New("custom endpoint retained; assign its roles manually")
		}
		oldProviders, oldRoles := s.cfg.Providers, s.cfg.Roles
		providers := make(map[string]config.Provider, len(oldProviders)+1)
		for n, p := range oldProviders {
			providers[n] = p
		}
		if _, found := providers[preset.Nom]; !found {
			providers[preset.Nom] = config.Provider{Type: preset.Type, BaseURL: preset.BaseURL, APIKey: "${" + preset.EnvVar + "}"}
		}
		roles := make(map[string]config.Role, len(oldRoles))
		for n, r := range oldRoles {
			// Imatges, visió i veu es queden com eren: el model de xat del
			// preset no dibuixa, no parla i potser no veu.
			if optionalRoles[n] {
				roles[n] = r
				continue
			}
			r.Provider, r.Model = preset.Nom, preset.DefaultModel
			r.ContextWindow, r.FallbackProvider, r.FallbackModel, r.Think = 0, "", "", ""
			roles[n] = r
		}
		s.cfg.Providers, s.cfg.Roles = providers, roles
		if _, found := oldProviders[preset.Nom]; !found {
			s.cfg.SetRawKey(preset.Nom, "${"+preset.EnvVar+"}")
		}
		if err := save(); err != nil {
			s.cfg.Providers, s.cfg.Roles = oldProviders, oldRoles
			return "", err
		}
		if _, found := oldProviders[preset.Nom]; !found {
			p := providers[preset.Nom]
			p.APIKey = os.Getenv(preset.EnvVar)
			s.cfg.Providers = ambClau(s.cfg.Providers, preset.Nom, p)
			s.cfg.SetRawKey(preset.Nom, "${"+preset.EnvVar+"}")
		}
		return "Provider preset selected: " + preset.Etiqueta, nil
	case "add":
		if !validProvName(name) {
			return "", errors.New(s.tr("nom invàlid (lletres, digits, - i _)", "invalid name (letters, digits, - and _)"))
		}
		url = strings.TrimSuffix(strings.TrimSpace(url), "/")
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			return "", errors.New(s.tr("url ha de començar per http:// o https://", "the URL must start with http:// or https://"))
		}
		if _, ok := s.cfg.Providers[name]; ok {
			return "", errors.New(s.tr("ja existeix: ", "already exists: ") + name)
		}
		s.cfg.Providers = ambClau(s.cfg.Providers, name, config.Provider{BaseURL: url, APIKey: os.ExpandEnv(strings.TrimSpace(key))})
		s.cfg.SetRawKey(name, strings.TrimSpace(key))
		// Una clau vella amb el mateix nom (d'un provider esborrat) no ha
		// de tornar a aparèixer.
		if err := forgetStoredKey(name); err != nil {
			return "", err
		}
		if raw := strings.TrimSpace(key); raw != "" && !strings.HasPrefix(raw, "${") {
			if _, err := s.storeLiteralKey(name, raw); err != nil {
				return "", err
			}
		}
		if err := save(); err != nil {
			return "", err
		}
		msg := s.tr("provider "+name+" desat", "Provider "+name+" saved")
		if ids, err := fetchModelIDs(url, os.ExpandEnv(strings.TrimSpace(key))); err == nil && len(ids) > 0 {
			msg += " — models: " + shortIDs(ids)
		}
		return msg, nil
	case "url":
		p, ok := s.cfg.Providers[name]
		if !ok {
			return "", errors.New(s.tr("no existeix: ", "does not exist: ") + name)
		}
		url = strings.TrimSuffix(strings.TrimSpace(url), "/")
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			return "", errors.New(s.tr("url ha de començar per http:// o https://", "the URL must start with http:// or https://"))
		}
		p.BaseURL = url
		s.cfg.Providers = ambClau(s.cfg.Providers, name, p)
		if err := save(); err != nil {
			return "", err
		}
		return name + " → " + url, nil
	case "rm":
		if _, ok := s.cfg.Providers[name]; !ok {
			return "", errors.New(s.tr("no existeix: ", "does not exist: ") + name)
		}
		for rn, r := range s.cfg.Roles {
			if r.Provider == name {
				return "", errors.New(s.tr("en ús pel rol ", "in use by role ") + rn)
			}
		}
		s.cfg.Providers = senseClau(s.cfg.Providers, name)
		if err := save(); err != nil {
			return "", err
		}
		if err := forgetStoredKey(name); err != nil {
			return "", err
		}
		return s.tr("provider "+name+" esborrat", "Provider "+name+" deleted"), nil
	case "rol":
		provider, model = strings.TrimSpace(provider), strings.TrimSpace(model)
		if role == "image" && provider == "" && model == "" {
			// Sense rol image, les imatges tornen al de franc (pollinations).
			old := s.cfg.Roles
			s.cfg.Roles = senseClau(old, "image")
			if err := save(); err != nil {
				s.cfg.Roles = old
				return "", err
			}
			return s.tr("imatges: automàtiques (pollinations, sense clau)", "Pictures: automatic (pollinations, no key)"), nil
		}
		r, ok := s.cfg.Roles[role]
		if !ok && !optionalRoles[role] {
			return "", errors.New(s.tr("rol desconegut: ", "unknown role: ") + role)
		}
		if role == "image" && strings.EqualFold(model, "off") {
			// Imatges apagades: no cal provider (imageBackend no el mira).
			if provider != "" {
				if _, ok := s.cfg.Providers[provider]; !ok {
					return "", errors.New(s.tr("provider desconegut: ", "unknown provider: ") + provider)
				}
				r.Provider = provider
			}
			r.Model = "off"
			s.cfg.Roles = ambClau(s.cfg.Roles, role, r)
			if err := save(); err != nil {
				return "", err
			}
			return s.tr("imatges apagades", "Pictures switched off"), nil
		}
		if _, ok := s.cfg.Providers[provider]; !ok {
			return "", errors.New(s.tr("provider desconegut: ", "unknown provider: ") + provider)
		}
		if model == "" && !ok {
			return "", errors.New(s.tr("cal un model per al rol ", "a model is needed for role ") + role)
		}
		r.Provider = provider
		if model != "" {
			r.Model = model
		}
		// Una sola consulta al provider: si respon, el model ha d'existir
		// (quan no s'ha dit quin) i ha de ser de la classe del rol. Si no
		// respon, es desa igualment, com sempre.
		if infos, err := fetchModelInfo(s.cfg.Providers[provider].BaseURL, s.cfg.Providers[provider].APIKey); err == nil && len(infos) > 0 {
			kind := modelKindIn(infos, r.Model)
			if model == "" && kind == "" {
				ids := make([]string, 0, len(infos))
				for _, m := range infos {
					ids = append(ids, m.ID)
				}
				return "", fmt.Errorf(s.tr("%s no té el model %s — disponibles: %s", "%s does not offer model %s — available: %s"), provider, r.Model, shortIDs(ids))
			}
			if err := s.roleKindError(role, r.Model, kind); err != nil {
				return "", err
			}
		}
		s.cfg.Roles = ambClau(s.cfg.Roles, role, r)
		if err := save(); err != nil {
			return "", err
		}
		return fmt.Sprintf(s.tr("rol %s → %s/%s", "Role %s → %s/%s"), role, provider, r.Model), nil
	case "long_run":
		r, ok := s.cfg.Roles[role]
		if !ok {
			return "", errors.New(s.tr("rol desconegut: ", "unknown role: ") + role)
		}
		r.LongRun = &longRun
		s.cfg.Roles = ambClau(s.cfg.Roles, role, r)
		if err := save(); err != nil {
			return "", err
		}
		if longRun {
			return s.tr("tirades llargues activades per al rol ", "Long runs enabled for role ") + role, nil
		}
		return s.tr("tirades llargues desactivades per al rol ", "Long runs disabled for role ") + role, nil
	case "autonomous_limits":
		if maxMinutes < 1 || maxMinutes > 10080 {
			return "", errors.New(s.tr("durada invàlida (1–10080 minuts)", "invalid duration (1–10080 minutes)"))
		}
		if maxToolSteps < 1 || maxToolSteps > 10000 {
			return "", errors.New(s.tr("nombre d'eines invàlid (1–10000)", "invalid tool-call count (1–10000)"))
		}
		s.cfg.Agent.Autonomous.MaxMinutes = maxMinutes
		s.cfg.Agent.Autonomous.MaxToolSteps = maxToolSteps
		if err := save(); err != nil {
			return "", err
		}
		return fmt.Sprintf(s.tr("mode autònom: %d minuts / %d eines", "Autonomous mode: %d minutes / %d tool calls"), maxMinutes, maxToolSteps), nil
	case "preset_key":
		// Check the destination again under the write lock. The user may
		// have changed it while the external catalogue was being checked.
		preset, ok := config.ProveidorPerNom(name)
		existing, found := s.cfg.Providers[name]
		if !ok || preset.Local || preset.Nom != name || found && existing.BaseURL != preset.BaseURL {
			return "", errors.New("select a hosted provider preset")
		}
		fallthrough
	case "key":
		raw := strings.TrimSpace(key)
		p, ok := s.cfg.Providers[name]
		if !ok {
			// First run offers the complete hosted catalogue, even if a preset
			// has not been added to the user's config yet.
			preset, known := config.ProveidorPerNom(name)
			if !known || preset.Local || preset.Nom != name || raw == "" || raw == "-" {
				return "", errors.New(s.tr("no existeix: ", "does not exist: ") + name)
			}
			p = config.Provider{Type: preset.Type, BaseURL: preset.BaseURL}
			s.cfg.SetRawKey(name, "${"+preset.EnvVar+"}")
		}
		if raw == "-" {
			raw = ""
		}
		if action == "preset_key" {
			p.APIKey = raw
		} else {
			p.APIKey = os.ExpandEnv(raw)
		}
		s.cfg.Providers = ambClau(s.cfg.Providers, name, p)
		if strings.HasPrefix(raw, "${") || raw == "" {
			s.cfg.SetRawKey(name, raw)
			// Buidar-la o passar a ${VAR} vol dir que la clau desada ja no
			// mana: si no l'esborrem, en tornar a arrencar reviuria.
			if err := forgetStoredKey(name); err != nil {
				return "", err
			}
			if err := save(); err != nil {
				return "", err
			}
			if raw == "" {
				return s.tr("clau de "+name+" esborrada", "API key for "+name+" removed"), nil
			}
			return s.tr("clau de "+name+" desada", "API key for "+name+" saved"), nil
		}
		persisted, err := s.storeLiteralKey(name, raw)
		if err != nil {
			return "", err
		}
		if err := save(); err != nil {
			return "", err
		}
		if persisted {
			return s.tr("clau de "+name+" desada al magatzem de claus (deixa-la buida per esborrar-la)", "API key for "+name+" saved to the key store (leave it empty to remove it)"), nil
		}
		return s.tr("clau activa només en memòria: aquest servidor no desa claus (GREGAL_PERSIST_KEYS=1 per desar-les)", "API key active in memory only: this server does not save keys (set GREGAL_PERSIST_KEYS=1 to save them)"), nil
	default:
		return "", errors.New(s.tr("acció desconeguda", "unknown action"))
	}
}

// persistKeys diu si les claus escrites per l'API es desen al magatzem de
// claus (GREGAL_PERSIST_KEYS=1). Per defecte no: un servidor compartit no
// ha de deixar a disc el secret que algú hi ha enganxat de passada.
func persistKeys() bool {
	v := strings.TrimSpace(os.Getenv("GREGAL_PERSIST_KEYS"))
	return v == "1" || strings.EqualFold(v, "true")
}

// storeLiteralKey desa una clau literal al magatzem de claus (auth.yaml,
// 0600) si el servidor ho permet, com fa el TUI: mai al config.yaml. Les
// apps (escriptori i Android) engeguen el seu servidor amb
// GREGAL_PERSIST_KEYS=1 perquè és d'un sol usuari i es reinicia sovint.
// Si no es desa, la clau queda activa només en memòria.
func (s *Server) storeLiteralKey(name, raw string) (bool, error) {
	if !persistKeys() {
		return false, nil
	}
	s.cfg.SetRawKey(name, "")
	return true, config.SaveKey(name, raw)
}

// forgetStoredKey esborra la clau desada d'un provider, si n'hi ha. No crea
// auth.yaml quan no hi ha res a esborrar.
func forgetStoredKey(name string) error {
	if _, ok := config.LoadAuth()[name]; !ok {
		return nil
	}
	return config.SaveKey(name, "")
}

// fetchModelIDs retorna els IDs de GET <base>/models.
func fetchModelIDs(base, key string) ([]string, error) {
	return llm.ProbeModels(base, key)
}

// fetchModelInfo és el mateix GET amb la classe i les capacitats de cada
// model (xat, imatges, embeddings, veu, rerank).
func fetchModelInfo(base, key string) ([]llm.ModelInfo, error) {
	return llm.ProbeModelInfo(base, key)
}

// modelCaps és el que /api/models diu d'un model a caps (només si en sap
// alguna cosa).
type modelCaps struct {
	Vision    bool `json:"vision"`
	Reasoning bool `json:"reasoning"`
	Context   int  `json:"context"`
}

// modelKindIn torna la classe d'id dins la llista, o "" si no hi és.
func modelKindIn(infos []llm.ModelInfo, id string) string {
	for _, m := range infos {
		if m.ID == id {
			return m.Kind
		}
	}
	return ""
}

// optionalRoles són els rols que no són de text: no hi són per defecte, la
// UI els pot crear i un preset de provider no els toca (el model de xat
// del preset no fa imatges ni parla).
var optionalRoles = map[string]bool{"image": true, "vision": true, "speech": true, "transcribe": true}

// notChatModel explica per què un model no serveix per xatejar i on es tria.
func (s *Server) notChatModel(model, kind string) string {
	switch kind {
	case llm.ModelKindImage:
		return fmt.Sprintf(s.tr("%s genera imatges: tria'l a Configuració → Imatges", "%s makes pictures: choose it in Settings → Images"), model)
	case llm.ModelKindEmbedding:
		return fmt.Sprintf(s.tr("%s és un model d'embeddings, no de xat", "%s is an embedding model, not a chat model"), model)
	case llm.ModelKindAudio:
		return fmt.Sprintf(s.tr("%s és un model de veu, no de xat", "%s is a speech model, not a chat model"), model)
	case llm.ModelKindRerank:
		return fmt.Sprintf(s.tr("%s és un model de reordenació (rerank), no de xat", "%s is a rerank model, not a chat model"), model)
	}
	return fmt.Sprintf(s.tr("%s no és un model de xat", "%s is not a chat model"), model)
}

// roleKindError diu si un model de classe kind no serveix per al rol: image
// vol un model d'imatges; speech i transcribe, un de veu (el nom sovint no
// ho delata, així que només es refusa el que segur que no ho és); la resta,
// vision inclòs, un de xat. kind buit (no se sap) no refusa res.
func (s *Server) roleKindError(role, model, kind string) error {
	if kind == "" {
		return nil
	}
	switch role {
	case "image":
		if kind != llm.ModelKindImage {
			return fmt.Errorf(s.tr("%s no genera imatges: per a Imatges tria un model d'imatges (flux, gpt-image…)", "%s does not make pictures: for Images choose an image model (flux, gpt-image…)"), model)
		}
	case "speech", "transcribe":
		if kind != llm.ModelKindAudio && kind != llm.ModelKindChat {
			return errors.New(s.notChatModel(model, kind))
		}
	default:
		if kind != llm.ModelKindChat {
			return errors.New(s.notChatModel(model, kind))
		}
	}
	return nil
}

// imagesInfo diu d'on surten les imatges (el mateix que imageBackend):
// auto = pollinations, gratuït i sense clau; off = apagades; model = el rol
// image del config.
func (s *Server) imagesInfo() map[string]string {
	role, _, kind := s.imageBackend()
	switch kind {
	case "off":
		return map[string]string{"mode": "off", "provider": "", "model": ""}
	case "role":
		return map[string]string{"mode": "model", "provider": role.Provider, "model": role.Model}
	}
	return map[string]string{"mode": "auto", "provider": "", "model": ""}
}

func shortIDs(ids []string) string { return llm.ShortIDs(ids) }

func (s *Server) testProvider(name string) (string, error) {
	s.mu.Lock()
	p, ok := s.cfg.Providers[name]
	s.mu.Unlock()
	if !ok {
		return "", errors.New(s.tr("no existeix: ", "does not exist: ") + name)
	}
	infos, err := s.catalogues.list(name, p.BaseURL, p.APIKey, true)
	if err != nil {
		return "", err
	}
	ids := make([]string, 0, len(infos))
	for _, info := range infos {
		ids = append(ids, info.ID)
	}
	if len(ids) == 0 {
		return s.tr("respon (sense llista de models)", "responds (no model list)"), nil
	}
	return fmt.Sprintf(s.tr("respon (%d models): %s", "responds (%d models): %s"), len(ids), shortIDs(ids)), nil
}

func validProvName(n string) bool {
	if n == "" {
		return false
	}
	for _, r := range n {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}
