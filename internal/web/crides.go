package web

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"gregal/internal/agent"
	"gregal/internal/companion"
	callreg "gregal/internal/crida"
	"gregal/internal/despesa"
	"gregal/internal/llm"
	"gregal/internal/profile"
)

// Crides: «l'equip et necessita». Un sol registre al servidor per a les
// decisions, revisions, preguntes i mencions adreçades a una persona. Cada
// crida nova surt per les novetats (safata, notificació i push al mòbil).

var (
	cridesMu     sync.Mutex
	cridesStores = map[string]*callreg.Store{}
	despesaLeds  = map[string]*despesa.Ledger{}
)

// cridaStore és el registre de crides de l'equip (un per carpeta de dades:
// les crides són de l'equip, no d'una sessió).
func cridaStore() *callreg.Store {
	dir := profile.DataDir()
	cridesMu.Lock()
	defer cridesMu.Unlock()
	if st, ok := cridesStores[dir]; ok {
		return st
	}
	st := callreg.Open(dir)
	cridesStores[dir] = st
	return st
}

// teamLedger és el compte de la despesa de l'equip.
func teamLedger() *despesa.Ledger {
	dir := profile.DataDir()
	cridesMu.Lock()
	defer cridesMu.Unlock()
	if l, ok := despesaLeds[dir]; ok {
		return l
	}
	l := despesa.Open(dir)
	despesaLeds[dir] = l
	return l
}

// teamPeople és a qui pot cridar l'equip.
func (s *Server) teamPeople() []callreg.Person {
	s.mu.Lock()
	cfg := s.cfg
	s.mu.Unlock()
	if cfg == nil {
		return nil
	}
	var out []callreg.Person
	for _, p := range cfg.TeamPeople() {
		out = append(out, callreg.Person{Name: p.Name, GitHub: p.GitHub})
	}
	return out
}

// callWind és el vent que signa la novetat d'una crida.
func (s *Server) callWind(from string) companion.Wind {
	if s.winds != nil {
		if w, ok := s.winds.ByRef(from); ok {
			return w
		}
		if w, ok := s.winds.ByRef("gregal"); ok {
			return w
		}
	}
	name := from
	if name == "" {
		name = "Gregal"
	}
	return companion.Wind{ID: "gregal", Name: name}
}

// raiseCall registra una crida i, si és nova i notify, l'envia a les novetats.
func (s *Server) raiseCall(c callreg.Call, notify bool) (callreg.Call, error) {
	got, isNew, err := cridaStore().Raise(c)
	if err != nil {
		return got, err
	}
	if isNew && notify {
		recordNovetat(s, s.callWind(c.From), "crida:"+got.ID, got.Text())
	}
	return got, nil
}

// mentionCalls crea una crida per a cada persona mencionada en un text.
func (s *Server) mentionCalls(from, text, link, ref, source string) {
	for _, p := range callreg.Mentioned(text, s.teamPeople()) {
		if _, err := s.raiseCall(callreg.Call{From: from, To: p.Name, Kind: callreg.KindMention, Source: source,
			Why: oneLineKeepBreaks(text, 600), Link: link, Ref: ref + "@" + strings.ToLower(p.Name)}, true); err != nil {
			log.Printf("crida per menció: %s", redactError(err))
		}
	}
}

// chargeTeam apunta al compte de l'equip el que ha costat una feina.
// Models sense preu conegut (locals) no compten.
func (s *Server) chargeTeam(meter *llm.UsageMeter, goal, role string) {
	u, _, _ := meter.Total()
	if u.PromptTokens == 0 && u.CompletionTokens == 0 {
		return
	}
	s.mu.Lock()
	_, r := s.roleRef()
	s.mu.Unlock()
	usd, ok := agent.CostUSD(r.Provider, r.Model, u.PromptTokens, u.PromptTokensDetails.CachedTokens, u.CompletionTokens)
	if !ok {
		return
	}
	if err := teamLedger().Charge(goal, role, usd); err != nil {
		log.Printf("despesa de l'equip: %s", redactError(err))
	}
}

// handleCalls: GET llista (state, to), POST crea una crida.
func (s *Server) handleCalls(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		state := strings.TrimSpace(r.URL.Query().Get("state"))
		if state == "" {
			state = callreg.StateOpen
		} else if state == "all" {
			state = ""
		}
		calls, err := cridaStore().List(state, strings.TrimSpace(r.URL.Query().Get("to")))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if calls == nil {
			calls = []callreg.Call{}
		}
		writeJSON(w, map[string]any{"calls": calls})
	case http.MethodPost:
		var req callreg.Call
		if !decodeSmall(w, r, &req) {
			return
		}
		c, err := s.raiseCall(req, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"call": c})
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
	}
}

// handleCallAnswer: {id, answer, reason} tanca una crida amb la decisió.
func (s *Server) handleCallAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID      string `json:"id"`
		Answer  string `json:"answer"`
		Reason  string `json:"reason"`
		Dismiss bool   `json:"dismiss"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	by := firstNonEmpty(s.usuari(), "local")
	var c callreg.Call
	var err error
	if req.Dismiss {
		c, err = cridaStore().Dismiss(req.ID, by)
	} else {
		c, err = cridaStore().Answer(req.ID, by, req.Answer, req.Reason)
	}
	switch {
	case errors.Is(err, callreg.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, callreg.ErrClosed):
		writeJSONStatus(w, http.StatusConflict, map[string]any{"error": err.Error(), "call": c})
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		writeJSON(w, map[string]any{"call": c})
	}
}

// handleCallScan busca mencions @persona als comentaris del projecte.
func (s *Server) handleCallScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	root := s.cwd
	s.mu.Unlock()
	hits, err := callreg.ScanCode(root, s.teamPeople(), 200)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	raised := 0
	for _, h := range hits {
		c, err := s.raiseCall(callreg.Call{From: "codi", To: h.Person.Name, Kind: callreg.KindMention, Source: "code",
			Why: h.Text, Link: fmt.Sprintf("%s:%d", h.File, h.Line), Ref: fmt.Sprintf("code:%s:%d", h.File, h.Line)}, true)
		if err == nil && c.State == callreg.StateOpen {
			raised++
		}
	}
	writeJSON(w, map[string]any{"found": len(hits), "open": raised})
}

// handleTeamStop: GET l'estat de l'interruptor i la despesa d'avui; POST
// {on, why} atura o reprèn tot l'equip.
func (s *Server) handleTeamStop(w http.ResponseWriter, r *http.Request) {
	l := teamLedger()
	if r.Method == http.MethodPost {
		var req struct {
			On  bool   `json:"on"`
			Why string `json:"why"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		if err := l.Stop(req.On, req.Why); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else if r.Method != http.MethodGet {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	stopped, why, err := l.Stopped()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total, _, _, _ := l.Spent("", "")
	s.mu.Lock()
	budget := s.cfg.Team.Budget
	s.mu.Unlock()
	writeJSON(w, map[string]any{"stopped": stopped, "why": why, "spent_today_usd": total, "budget": budget})
}
