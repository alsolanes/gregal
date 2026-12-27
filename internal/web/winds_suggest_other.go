package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// «X en sap més de …»: en acabar un torn d'un xat 1:1, l'app proposa un altre
// vent si ho faria millor. Abans la tria era per paraules (rankWindSpecialists),
// i una paraula en comú bastava: sota un pa amb ou sortia «Lluerna en sap més
// d'estadística i regressions». Ara ho decideix el model del vent, que entén
// la conversa.
//
// La crida porta el mateix que portarà el torn següent (system + torns, com
// «Continua», winds_prompt.go) i només hi afegeix la pregunta al final: el
// prefix ja és a la caché del proveïdor i a llama.cpp és el mateix slot, així
// que costa poc i, de passada, deixa la caché preparada per al torn següent.
//
// Es fa només quan un client ho demana: el torn torna una clau (`suggest` al
// `done`) i GET /api/winds/suggest-other?key=… fa la crida un sol cop. Un client
// que no ho fa servir no paga res. Si el model falla, l'app torna a la tria per
// paraules.

type windSuggestPending struct {
	owner   *Server
	wind    companion.Wind
	history []llm.Message
	at      time.Time
	once    sync.Once
	pick    string
	err     error
}

var windSuggestOthers sync.Map // clau -> *windSuggestPending

// windSuggestKeep: quant es guarda la conversa d'un torn esperant que l'app pregunti.
const windSuggestKeep = 10 * time.Minute

// windSuggestMaxCandidates: com el bloc d'equip de Gregal (gregalTeamBrief).
const windSuggestMaxCandidates = 15

// windSuggestOtherLoop és la crida al model; els tests la substitueixen.
var windSuggestOtherLoop = func(s *Server, ctx context.Context, msgs []llm.Message) (string, error) {
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	p, role := s.windRoleRef()
	s.mu.Unlock()
	if client == nil {
		return "", errors.New("no model")
	}
	// No és una crida lateral (WithSideCall): ha d'anar al slot de la conversa.
	out, _, err := client.ChatFO(llm.WithThink(ctx, "no"), cfg.PrimTarget(p, role), cfg.FallbackTarget(role), msgs, role.Temperature, 60, nil)
	return out, err
}

// windSuggestCandidates: els altres vents amb ofici (Gregal i el mateix vent no).
func (s *Server) windSuggestCandidates(current string) []companion.Wind {
	if s.winds == nil {
		return nil
	}
	var out []companion.Wind
	for _, w := range mustWinds(s) {
		if w.ID == current || strings.TrimSpace(w.Role) == "" {
			continue
		}
		out = append(out, w)
		if len(out) == windSuggestMaxCandidates {
			break
		}
	}
	return out
}

// offerWindSuggest desa la conversa del torn i en torna la clau ("" si no hi
// ha cap altre vent a proposar).
func (s *Server) offerWindSuggest(wind companion.Wind, history []llm.Message) string {
	if len(s.windSuggestCandidates(wind.ID)) == 0 {
		return ""
	}
	now := time.Now()
	windSuggestOthers.Range(func(k, v any) bool {
		if now.Sub(v.(*windSuggestPending).at) > windSuggestKeep {
			windSuggestOthers.Delete(k)
		}
		return true
	})
	key := newMessageID()
	windSuggestOthers.Store(key, &windSuggestPending{owner: s, wind: wind, history: append([]llm.Message(nil), history...), at: now})
	return key
}

// windSuggestQuestion és el que s'afegeix al final de la conversa.
func windSuggestQuestion(candidates []companion.Wind) string {
	var b strings.Builder
	b.WriteString("[Question from the app, not from the user. Do not answer the user and do not use tools.]\n")
	b.WriteString("Would one of these specialist winds clearly do better than you at what the user wants in this conversation right now?\n")
	for _, w := range candidates {
		b.WriteString("- " + w.ID + " · " + w.Name + ": " + oneLine(w.Role, 120) + "\n")
	}
	b.WriteString("Name one only when the request is squarely its trade (a recipe for the cook, a regression for the statistician). " +
		"A word in common is not enough, and neither is a topic you already handled well. Reply with exactly its id, or NONE.")
	return b.String()
}

// windSuggestPick llegeix la resposta: l'id (o el nom) d'un candidat, o "".
func windSuggestPick(out string, candidates []companion.Wind) string {
	// L'última línia amb text: si el model hi posa una frase abans, la resposta és al final.
	lines := strings.Split(strings.TrimSpace(out), "\n")
	line := strings.Trim(strings.TrimSpace(lines[len(lines)-1]), "`*\"'«»“”.:- ")
	if line == "" || strings.EqualFold(line, "none") {
		return ""
	}
	for _, w := range candidates {
		if line == w.ID || strings.EqualFold(line, w.Name) {
			return w.ID
		}
	}
	return ""
}

func (s *Server) runWindSuggest(p *windSuggestPending) {
	candidates := s.windSuggestCandidates(p.wind.ID)
	if len(candidates) == 0 {
		return
	}
	msgs := windContinueHistory(s, p.wind, p.history, 0)
	msgs = append(msgs, llm.Message{Role: "user", Content: windSuggestQuestion(candidates)})
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	out, err := windSuggestOtherLoop(s, ctx, msgs)
	if err != nil {
		p.err = err
		log.Printf("vents suggeriment %s: %s", p.wind.ID, redactError(err))
		return
	}
	p.pick = windSuggestPick(out, candidates)
}

// handleWindSuggestOther: GET ?key=… → {wind:"<id>"|""}; si el model ha
// fallat, {wind:"", error:"…"} perquè l'app faci la tria per paraules.
func (s *Server) handleWindSuggestOther(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	v, ok := windSuggestOthers.Load(r.URL.Query().Get("key"))
	if !ok || v.(*windSuggestPending).owner != s {
		writeJSON(w, map[string]any{"wind": ""})
		return
	}
	p := v.(*windSuggestPending)
	p.once.Do(func() { s.runWindSuggest(p) })
	if p.err != nil {
		writeJSON(w, map[string]any{"wind": "", "error": redactError(p.err)})
		return
	}
	writeJSON(w, map[string]any{"wind": p.pick})
}
