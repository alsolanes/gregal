package web

import (
	"fmt"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

const modelAvailabilityCacheTTL = time.Minute

// windsModelScope és la clau del model per defecte dels vents: no és un rol
// del config (no defineix temperatura ni límits), només una preferència de
// model que windRoleRef aplica damunt del rol base del servidor.
const windsModelScope = "vents"

// windRoleRef resol amb quin provider/model parlen els vents: el rol base
// del servidor, però amb el model per defecte propi si l'usuari n'ha triat
// un (POST /api/model amb scope "vents"). Si el provider ja no és al config,
// mana el rol base.
// Cal cridar-lo amb s.mu agafat, com roleRef().
// windRouteRole és windRoleRef + el router per tasca: una pregunta curta del
// vent baixa al rol chat (barat) i una feina pesada puja al rol fort, com ja
// passa als torns d'agent. L'override d'usuari dels vents mana sempre; el
// router només actua quan no n'hi ha (o està esborrat).
func (s *Server) windRouteRole(task string) (config.Provider, config.Role, string) {
	p, r := s.windRoleRef()
	if r.Chosen {
		return p, r, ""
	}
	s.mu.Lock()
	rol, motiu := s.cfg.Route(task, false, s.role)
	s.mu.Unlock()
	if rol == s.role {
		return p, r, ""
	}
	if _, ok := s.cfg.Roles[rol]; !ok {
		return p, r, ""
	}
	rp, rr := s.roleRefFor(rol)
	return rp, rr, motiu
}

// windTurnModel és el model triat al compositor per a un sol torn d'un vent
// («provider/model», com a /api/models): passa per davant del model per
// defecte dels vents i del router. El provider ha d'existir al config; si el
// model no hi és, el torn falla com amb qualsevol altre model caigut.
func (s *Server) windTurnModel(sel string) (*routedRole, error) {
	sel = strings.TrimSpace(sel)
	pp, m, ok := splitModel(sel)
	if !ok || strings.TrimSpace(m) == "" || len(sel) > 200 {
		return nil, fmt.Errorf("cal provider/model")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prov, found := s.cfg.Providers[pp]
	if !found {
		return nil, fmt.Errorf("provider desconegut")
	}
	_, r := s.windRoleBase()
	return &routedRole{p: prov, role: s.withThinkLevel(s.role, r.UseModel(pp, strings.TrimSpace(m)))}, nil
}

// windRoleRef segueix el nivell de raonament triat a l'app, com la resta: amb
// el think: no de la configuració els vents feien la feina sense pensar-la.
func (s *Server) windRoleRef() (config.Provider, config.Role) {
	p, r := s.windRoleBase()
	return p, s.withThinkLevel(s.role, r)
}

func (s *Server) windRoleBase() (config.Provider, config.Role) {
	p, r := s.roleRefBase(s.role)
	ov, ok := s.modelOverride[windsModelScope]
	if !ok {
		return p, r
	}
	if pp, m, ok := splitModel(ov); ok {
		if prov, ok := s.cfg.Providers[pp]; ok {
			return prov, r.UseModel(pp, m)
		}
		return p, r
	}
	if prov, ok := s.cfg.Providers[r.Provider]; ok {
		return prov, r.UseModel(r.Provider, ov)
	}
	return p, r
}

// chosenModel és el model que la persona ha triat per a la feina («» si no
// n'ha triat cap) i la clau on és desat. Se'n desa un de sol, amb el rol que
// hi havia actiu; les tries d'abans podien ser una per rol, i llavors mana la
// del rol actiu. Cal s.mu agafat.
func (s *Server) chosenModel() (key, selection string) {
	for _, name := range append([]string{s.role}, workRoles...) {
		if ov := s.modelOverride[name]; ov != "" && config.IsTextRole(name) {
			return name, ov
		}
	}
	return s.role, ""
}

// workRoles són els rols on s'ha pogut desar el model de la feina.
var workRoles = []string{"code", "chat", "think", "reviewer"}

// chosenCfg és el config per a la feina que no porta un rol concret
// (revisions, equips, grafs): si hi ha un model triat, el fan servir tots.
func (s *Server) chosenCfg() *config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg == nil {
		return nil
	}
	_, r := s.roleRefBase(s.role)
	return s.cfgFor(r)
}

// cfgFor és s.cfg.For sense que una edició del config s'hi creui.
func (s *Server) cfgFor(r config.Role) *config.Config {
	defer bloquejaConfig(s.cfg)()
	return s.cfg.For(r)
}

// chosenUnavailable diu quin model triat ha deixat de servir el provider. No
// se'n fa servir cap altre d'amagat: el torn ho diu i la persona en tria un.
func (s *Server) chosenUnavailable() string {
	s.mu.Lock()
	key, _ := s.chosenModel()
	s.mu.Unlock()
	selection, unavailable := s.refreshModelAvailability(key)
	if !unavailable {
		return ""
	}
	return fmt.Sprintf(s.tr("El model que has triat, %s, ara no està disponible. Tria'n un altre per continuar.",
		"The model you chose, %s, is not available right now. Choose another one to continue."), selection)
}

func (s *Server) defaultModelOverrides() map[string]string {
	user := ""
	if s != nil && s.user != nil {
		user = s.user.Name
	}
	defaults, err := session.LoadModelDefaults(user)
	if err != nil || defaults == nil {
		return map[string]string{}
	}
	return cloneModelOverrides(defaults)
}

// withUserWindsModel posa el model dels vents de l'usuari damunt dels
// overrides d'una conversa: és una preferència de l'usuari (POST /api/model
// amb scope "vents"), no de cada conversa. Reprendre una conversa desada
// abans de triar-lo l'esborrava, i els vents tornaven al model per defecte
// fins i tot després d'un reinici (la primera cosa que fa la UI és reprendre
// l'última conversa).
func (s *Server) withUserWindsModel(overrides map[string]string) map[string]string {
	if overrides == nil {
		overrides = map[string]string{}
	}
	defaults := s.defaultModelOverrides()
	for key, val := range defaults {
		if strings.HasPrefix(key, thinkScope+":") {
			overrides[key] = val
		}
	}
	if sel, ok := defaults[windsModelScope]; ok {
		overrides[windsModelScope] = sel
	} else {
		delete(overrides, windsModelScope)
	}
	return overrides
}

func cloneModelOverrides(overrides map[string]string) map[string]string {
	copy := make(map[string]string, len(overrides))
	for role, selection := range overrides {
		copy[role] = selection
	}
	return copy
}

// refreshModelAvailability checks a persisted override outside s.mu. A stale
// or removed model stops the turn (chosenUnavailable), while transient provider
// errors leave the user's selection untouched.
//
// Only the first check for a role waits for the provider. After that a
// stale result is used at once and refreshed in the background: the
// synchronous GET /models ran before every turn that started more than a
// minute after the previous one (most human turns) and cost 0.4-4 s on the
// critical path.
func (s *Server) refreshModelAvailability(role string) (string, bool) {
	s.mu.Lock()
	selection := s.modelOverride[role]
	if selection == "" {
		s.mu.Unlock()
		return "", false
	}
	checked := s.modelCheckedAt[role]
	if !checked.IsZero() {
		unavailable := s.unavailableModels[role] == selection
		if unavailable && time.Since(checked) >= modelAvailabilityCacheTTL {
			// El torn no pot començar: val la pena mirar si ja ha tornat.
			s.mu.Unlock()
			return s.checkModelAvailability(role)
		}
		if time.Since(checked) >= modelAvailabilityCacheTTL {
			// Marked now so concurrent turns don't start several refreshes.
			s.modelCheckedAt[role] = time.Now()
			go func() { defer recoverGo("models"); s.checkModelAvailability(role) }()
		}
		s.mu.Unlock()
		return selection, unavailable
	}
	s.mu.Unlock()
	return s.checkModelAvailability(role)
}

// checkModelAvailability asks the provider whether the override still exists.
func (s *Server) checkModelAvailability(role string) (string, bool) {
	s.mu.Lock()
	selection := s.modelOverride[role]
	if selection == "" {
		s.mu.Unlock()
		return "", false
	}
	roles, providers := modelMaps(s.cfg)
	providerName, modelName, ok := splitModel(selection)
	if !ok {
		providerName = roles[role].Provider
		modelName = selection
	}
	provider, providerExists := providers[providerName]
	s.mu.Unlock()
	// The first turn can reuse the picker catalogue. Several agents with
	// different models on the same endpoint also share the in-flight probe.
	var infos []llm.ModelInfo
	var err error
	if providerExists {
		infos, err = s.catalogues.list(providerName, provider.BaseURL, provider.APIKey, false)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	roles, providers = modelMaps(s.cfg)
	current, exists := providers[providerName]
	actual := s.modelOverride[role]
	if err != nil || actual != selection || exists != providerExists ||
		current.BaseURL != provider.BaseURL || current.APIKey != provider.APIKey ||
		(!ok && providerName != roles[role].Provider) {
		return actual, actual != "" && s.unavailableModels[role] == actual
	}
	if s.modelCheckedAt == nil {
		s.modelCheckedAt = map[string]time.Time{}
	}
	s.modelCheckedAt[role] = time.Now()
	if modelKindIn(infos, modelName) == llm.ModelKindChat {
		delete(s.unavailableModels, role)
		return selection, false
	}
	if s.unavailableModels == nil {
		s.unavailableModels = map[string]string{}
	}
	s.unavailableModels[role] = selection
	return selection, true
}

// useConfiguredModelsLocked follows an explicit change in the setup wizard.
// Scope this to the active session and the user's new conversations. Leave
// other users, saved sessions and per-model thinking preferences alone.
func (s *Server) useConfiguredModelsLocked() string {
	roles := append([]string{windsModelScope}, workRoles...)
	changed := false
	for _, role := range roles {
		changed = changed || s.modelOverride[role] != ""
		delete(s.modelOverride, role)
		delete(s.unavailableModels, role)
		delete(s.modelCheckedAt, role)
	}
	if changed {
		s.autosaveLocked()
	}
	if err := session.ClearModelDefaults(s.usuari(), roles...); err != nil {
		return s.tr("Revisa el model en obrir una conversa nova. No s’han pogut actualitzar les preferències del perfil.", "Check the model when you open a new chat. Profile preferences could not be updated.")
	}
	return ""
}

// windSideRoleRef is sideRoleRef for what the winds do on the side (offers,
// memory, suggestions, notes…). The model chosen for the winds does that too.
func (s *Server) windSideRoleRef() (config.Provider, config.Role, bool) {
	s.mu.Lock()
	chosen := s.modelOverride[windsModelScope] != ""
	p, r := s.windRoleRef()
	s.mu.Unlock()
	if chosen && r.Chosen {
		return p, r, true
	}
	return s.sideRoleRef()
}
