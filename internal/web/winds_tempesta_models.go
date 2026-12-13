package web

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"gregal/internal/session"
)

// «A fons» (winds_tempesta.go) amb els models que tria l'usuari: un per a
// cada angle i un per a la síntesi. Es desen amb les altres preferències de
// model de l'usuari (com el model dels vents, scope «vents»), amb la clau
// «~tempesta.<slot>». Sense tria, o si el model ja no existeix, mana la tria
// automàtica de tempestaModels i tempestaSynthRole.

// tempestaSlots: els angles de tempestaAngles i la síntesi.
var tempestaSlots = []string{"direct", "sources", "skeptic", "synth"}

// tempestaAuto es desa quan l'usuari torna a «Automàtic»: el fitxer de
// preferències no admet valors buits.
const tempestaAuto = "auto"

func tempestaModelKey(slot string) string { return tempestaModelSlots.key(slot) }

// tempestaDescs: què fa cada agent, per a l'app (la consigna del model és
// el brief de tempestaAngles).
var tempestaDescs = map[string][2]string{
	"direct":  {"Respon la pregunta pas a pas i comprova els fets clau amb eines.", "Answers the question step by step and checks the key facts with tools."},
	"sources": {"Busca fonts oficials i actuals i hi basa cada afirmació.", "Looks for official, current sources and bases every claim on them."},
	"skeptic": {"Busca el parany, el cas límit o l'alternativa que faria fallar la resposta òbvia.", "Looks for the trap, edge case or better option that would make the obvious answer wrong."},
}

// tempestaChosen és el model que l'usuari ha triat per a slot, si encara
// es pot fer servir. Conserva la resta del rol dels vents (temperatura,
// tokens). Cal s.mu agafat.
func (s *Server) tempestaChosen(slot string) (routedRole, bool) {
	return s.slotChosen(tempestaModelKey(slot))
}

// modelSlots és un grup d'agents amb un model triable cadascun: els d'«A
// fons» i els del cap de gabinet (el cap, que planifica i ajunta, i els
// treballadors, que fan la feina). Cada tria es desa amb clau prefix+slot.
type modelSlots struct {
	prefix string
	slots  []string
}

var (
	tempestaModelSlots = modelSlots{"~tempesta.", tempestaSlots}
	gabinetModelSlots  = modelSlots{"~gabinet.", []string{"chief", "worker"}}
)

func (g modelSlots) key(slot string) string { return g.prefix + slot }

// slotChosen és el model triat per a la clau, si encara es pot fer servir.
// Conserva la resta del rol dels vents (temperatura, tokens). Cal s.mu agafat.
func (s *Server) slotChosen(key string) (routedRole, bool) {
	ov := s.modelOverride[key]
	pName, m, ok := splitModel(ov)
	if !ok || s.unavailableModels[key] == ov {
		return routedRole{}, false
	}
	prov, ok := s.cfg.Providers[pName]
	if !ok {
		return routedRole{}, false
	}
	_, r := s.windRoleRef()
	r.Provider, r.Model = pName, m
	return routedRole{p: prov, role: r}, true
}

// refreshTempestaModels comprova (amb la memòria cau de
// refreshModelAvailability) que els models triats encara existeixen.
func (s *Server) refreshTempestaModels() { s.refreshSlotModels(tempestaModelSlots) }

func (s *Server) refreshSlotModels(g modelSlots) {
	// At most four checks. Independent providers should not add their
	// timeouts together, and modelDirectory shares requests per endpoint.
	var wg sync.WaitGroup
	s.mu.Lock()
	for _, slot := range g.slots {
		key := g.key(slot)
		if _, _, chosen := splitModel(s.modelOverride[key]); chosen && time.Since(s.modelCheckedAt[key]) >= modelAvailabilityCacheTTL {
			wg.Go(func() {
				defer recoverGo("slot models")
				s.refreshModelAvailability(key)
			})
		}
	}
	s.mu.Unlock()
	wg.Wait()
}

// slotChoices: slot → "provider/model" triat, o "" (automàtic). Cal s.mu agafat.
func (s *Server) slotChoices(g modelSlots) map[string]string {
	out := map[string]string{}
	for _, slot := range g.slots {
		v := s.modelOverride[g.key(slot)]
		if _, _, ok := splitModel(v); !ok {
			v = ""
		}
		out[slot] = v
	}
	return out
}

// GET/POST /api/winds/tempesta/models: els models d'«A fons». POST
// {slot, model} desa un slot; model buit = automàtic.
func (s *Server) handleTempestaModels(w http.ResponseWriter, r *http.Request) {
	s.handleSlotModels(tempestaModelSlots, w, r)
}

// GET/POST /api/winds/gabinet/models: el model del cap de gabinet (chief:
// planifica i ajunta) i el dels treballadors (worker), com «A fons».
func (s *Server) handleGabinetModels(w http.ResponseWriter, r *http.Request) {
	s.handleSlotModels(gabinetModelSlots, w, r)
}

func (s *Server) handleSlotModels(g modelSlots, w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var req struct {
			Slot  string `json:"slot"`
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "petició il·legible", http.StatusBadRequest)
			return
		}
		if !slices.Contains(g.slots, req.Slot) {
			http.Error(w, "agent desconegut", http.StatusBadRequest)
			return
		}
		key := g.key(req.Slot)
		raw := strings.TrimSpace(req.Model)
		pName, m, ok := splitModel(raw)
		s.mu.Lock()
		prov, found := s.cfg.Providers[pName]
		previous := s.modelOverride[key]
		s.mu.Unlock()
		value := tempestaAuto
		if raw != "" {
			if !ok || !found || strings.TrimSpace(m) == "" {
				http.Error(w, "cal provider/model d'un provider configurat", http.StatusBadRequest)
				return
			}
			if !s.validateChatModel(w, pName, prov, m) {
				return
			}
			value = pName + "/" + m
		}
		s.mu.Lock()
		current, exists := s.cfg.Providers[pName]
		if s.modelOverride[key] != previous || (raw != "" && (!exists || current.BaseURL != prov.BaseURL || current.APIKey != prov.APIKey)) {
			s.mu.Unlock()
			http.Error(w, "La connexió o el model ha canviat. Torna a triar el model.", http.StatusConflict)
			return
		}
		if r.Context().Err() != nil {
			s.mu.Unlock()
			return
		}
		if err := session.SaveModelDefault(s.usuari(), key, value); err != nil {
			s.mu.Unlock()
			http.Error(w, "no puc desar la preferència de model: "+err.Error(), http.StatusInternalServerError)
			return
		}
		s.modelOverride[key] = value
		delete(s.unavailableModels, key)
		if value == tempestaAuto {
			delete(s.modelCheckedAt, key)
		} else {
			if s.modelCheckedAt == nil {
				s.modelCheckedAt = make(map[string]time.Time)
			}
			s.modelCheckedAt[key] = time.Now()
		}
		s.autosaveLocked()
		s.mu.Unlock()
	default:
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	models := s.slotChoices(g)
	s.mu.Unlock()
	writeJSON(w, map[string]any{"models": models})
}
