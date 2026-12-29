package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/goal"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// Vents de Gregal: companions personals amb nom de vent, color, persona i
// xat amb context de projecte. La feina proactiva no la fan ells: es crea com
// un job del sistema (Feines), que ja dispara i notifica.
//
//	GET  /api/winds                → {avatarTheme,winds:[{id,name,color,role,avatar}]}
//	GET  /api/winds/chat?wind=<id> → {wind,history:[{from,text}]}
//	POST /api/winds/chat           → {reply,wind,history}
//	POST /api/winds                → crea/actualitza un vent {name,color,role,persona}
//	DELETE /api/winds              → {id}
//	POST /api/winds/avatar-theme   → {theme}: cares, esperit, cap, rosa, mapa, minairo, pelut o free

// windHistoryEntry conserva l'historial en memòria i el desa al magatzem
// durador després de cada resposta (mateix patró que les mascotes).
// gen compta els torns publicats: el commit d'un torn només desa si cap
// altre torn ha publicat entremig (evita que un torn lent trepitgi un de
// nou sense bloquejar el GET durant la crida al model).
type windHistoryEntry struct {
	deleted  bool
	name     string
	mu       sync.RWMutex
	loadOnce sync.Once
	messages []llm.Message
	gen      uint64
}

var windHistories sync.Map // conversationHistoryKey -> *windHistoryEntry

// Direct turns still share one cancellation and steering target per wind.
// Serializing them across threads prevents one client cancelling the other.
var windDirectTurns sync.Map

// Un torn de cua es pot cancel·lar mentre espera el fil, sense haver
// d'esperar que acabi una crida llarga del model.
type windTurnGate chan struct{}

func (g windTurnGate) Lock()   { g <- struct{}{} }
func (g windTurnGate) Unlock() { <-g }
func (g windTurnGate) TryLock() bool {
	select {
	case g <- struct{}{}:
		return true
	default:
		return false
	}
}

func windDirectTurn(s *Server, id string) windTurnGate {
	turn, _ := windDirectTurns.LoadOrStore(historyKey(s, "wind", id), make(windTurnGate, 1))
	return turn.(windTurnGate)
}

func windHistory(s *Server, windID string) *windHistoryEntry {
	return windHistoryFor(s, s.windSessionName(windID))
}

func windHistoryFor(s *Server, name string) *windHistoryEntry {
	h, _ := windHistories.LoadOrStore(historyKey(s, "wind", name), &windHistoryEntry{name: name})
	entry := h.(*windHistoryEntry)
	entry.loadOnce.Do(func() {
		if saved, err := session.Load(s.sessDir(), name); err == nil {
			entry.messages = append([]llm.Message(nil), saved.Convo...)
			restoreAutomaticKinds(name, entry.messages, visibleNovetats(s, loadNovetats(s)))
			// Els encàrrecs desats abans que es guardessin llegibles portaven
			// l'etiqueta per al model: es mostren com els d'ara, sense reescriure el fitxer.
			for i, m := range entry.messages {
				if task, ok := strings.CutPrefix(m.Content, handoffTag); ok && m.Role == "user" {
					entry.messages[i].Content = handoffShown(s.cfg.Lang(), "Gregal", task)
				}
			}
		}
	})
	return entry
}

func saveWindHistory(s *Server, w companion.Wind, history []llm.Message) error {
	return saveWindHistoryTo(s, w, s.windSessionName(w.ID), history)
}

func saveWindHistoryTo(s *Server, w companion.Wind, name string, history []llm.Message) error {
	title := "Company — " + w.Name
	if name != "company-"+w.ID {
		for _, msg := range history {
			if msg.Role == "user" && msg.Content != "" {
				title = oneLine(msg.Content, 70)
				break
			}
		}
	}
	_, err := session.SaveSession(s.sessDir(), session.Session{
		Name:  name,
		Title: title,
		Role:  "chat",
		Convo: append([]llm.Message(nil), podaHistorialVent(history)...),
	})
	return err
}

// windTurnRead és el que un torn ha llegit del fil en començar: la generació
// i una còpia dels missatges. En desar, serveix per saber què hi ha entrat
// mentre el model treballava.
type windTurnRead struct {
	gen  uint64
	snap []llm.Message
}

// readWindTurn fa la foto del fil amb hist.mu agafat (lectura o escriptura).
func readWindTurn(hist *windHistoryEntry) windTurnRead {
	return windTurnRead{gen: hist.gen, snap: append([]llm.Message(nil), hist.messages...)}
}

func sameWindMessage(a, b llm.Message) bool {
	return a.Role == b.Role && a.ID == b.ID && a.Ts == b.Ts && a.Kind == b.Kind && a.Content == b.Content
}

// windAppendedSince torna el que s'ha afegit al fil des de la foto. ok és
// fals si la foto ja no s'hi reconeix (el fil s'ha buidat o substituït).
func windAppendedSince(snap, cur []llm.Message) (extra []llm.Message, ok bool) {
	if len(snap) == 0 {
		return cur, true
	}
	last := snap[len(snap)-1]
	for i := len(cur) - 1; i >= 0; i-- {
		if sameWindMessage(cur[i], last) {
			return cur[i+1:], true
		}
	}
	return nil, false
}

// startWindTurn desa el missatge de la persona al fil abans de cridar el
// model. Un torn pot durar minuts: si el servidor es reinicia entremig (una
// actualització, una caiguda), el missatge ja és al disc i no es perd sense
// rastre. Torna la foto nova del fil. Si el fil ha canviat des de la foto, no
// toca res (false) i el missatge es desa al final, com abans.
func (s *Server) startWindTurn(wind companion.Wind, hist *windHistoryEntry, read windTurnRead, base []llm.Message, msg llm.Message) (windTurnRead, bool) {
	hist.mu.Lock()
	defer hist.mu.Unlock()
	if hist.deleted {
		return read, false
	}
	extra, ok := windAppendedSince(read.snap, hist.messages)
	if hist.gen != read.gen || !ok || len(extra) > 0 {
		return read, false
	}
	next := append(append([]llm.Message(nil), base...), msg)
	if err := saveWindHistoryTo(s, wind, hist.name, next); err != nil {
		return read, false
	}
	hist.messages = podaHistorialVent(next)
	hist.gen++
	return readWindTurn(hist), true
}

// commitWindTurn desa el torn al fil que va llegir. history és el que el torn
// va llegir (els primers keep missatges) més el que hi ha afegit. Un torn pot
// durar minuts i, entremig, al fil hi entren coses que no són seves (un
// recordatori, una nota de memòria, un encàrrec): es conserven, davant del
// torn, en lloc de trepitjar-les o de llençar el torn. Només si el fil s'ha
// buidat o esborrat mentrestant el torn no es desa.
func (s *Server) commitWindTurn(wind companion.Wind, hist *windHistoryEntry, read windTurnRead, keep int, history []llm.Message) ([]llm.Message, error) {
	hist.mu.Lock()
	defer hist.mu.Unlock()
	extra, ok := windAppendedSince(read.snap, hist.messages)
	// Buidat o esborrat a mig torn: la generació ha canviat i la foto ja no
	// s'hi reconeix (o era buida i el fil també ho és ara).
	if hist.deleted || (hist.gen != read.gen && (!ok || len(read.snap)+len(hist.messages) == 0)) {
		return append([]llm.Message(nil), hist.messages...), nil
	}
	if len(extra) > 0 {
		if keep > len(history) {
			keep = len(history)
		}
		merged := make([]llm.Message, 0, len(history)+len(extra))
		merged = append(merged, history[:keep]...)
		merged = append(merged, extra...)
		history = append(merged, history[keep:]...)
	}
	if err := saveWindHistoryTo(s, wind, hist.name, history); err != nil {
		return nil, err
	}
	hist.messages = podaHistorialVent(history)
	hist.gen++
	return history, nil
}

// clearWindHistory buida la conversa amb un vent (disc + memòria).
// El vent i el seu perfil es queden: només marxa el xat.
func (s *Server) clearWindHistory(wind companion.Wind, hist *windHistoryEntry) error {
	hist.mu.Lock()
	defer hist.mu.Unlock()
	if hist.deleted && hist.name != "company-"+wind.ID {
		return fmt.Errorf("session no longer exists")
	}
	if err := saveWindHistoryTo(s, wind, hist.name, nil); err != nil {
		return err
	}
	hist.messages = nil
	hist.gen++
	return nil
}

// windGoalTitles llegeix els títols de les tasques obertes del backlog del
// projecte (el mode objectiu hi desa el que concreta).
func (s *Server) windGoalTitles() []string {
	s.migraObjectius()
	open, err := goal.Open(s.sessionCwd())
	if err != nil {
		return nil
	}
	var titles []string
	for _, it := range open {
		titles = append(titles, it.Title)
		if len(titles) == 5 {
			break
		}
	}
	return titles
}

// handleWinds gestiona el catàleg de vents.
func (s *Server) handleWinds(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		windLibraryMu.Lock()
		defer windLibraryMu.Unlock()
		var req companion.Wind
		if !decodeSmall(w, r, &req) {
			return
		}
		var saved companion.Wind
		var err error
		create := r.URL.Query().Get("create") == "1"
		if create && req.ID != "" {
			http.Error(w, "creation does not accept an id", http.StatusBadRequest)
			return
		}
		if id, fresh := s.freshWindID(req, create); fresh {
			saved, err = s.winds.SaveNew(req, id)
		} else {
			saved, err = s.winds.Save(req)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"wind": saved})
		return
	}
	if r.Method == http.MethodDelete {
		var req struct {
			ID string `json:"id"`
		}
		if !decodeSmall(w, r, &req) || strings.TrimSpace(req.ID) == "" {
			http.Error(w, "id obligatori", http.StatusBadRequest)
			return
		}
		if err := s.archiveWind(req.ID); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET, POST or DELETE required", http.StatusMethodNotAllowed)
		return
	}
	// Gregal, l'assistent principal (B14), hi és sempre.
	s.ensureGregalWind()
	list, err := s.winds.List()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	out := make([]map[string]any, 0, len(list))
	for _, w := range list {
		out = append(out, map[string]any{"id": w.ID, "created": w.Created, "name": w.Name, "color": w.Color, "role": w.Role, "style": w.Style, "squad": w.Squad, "specialty": w.Specialty, "kit": kitOf(w), "followups": followupsLabel(w), "avatar": w.Avatar, "photo": s.windPhotoURL(w.ID)})
	}
	writeJSON(w, map[string]any{"winds": out, "avatarTheme": s.avatarTheme(), "draftScope": windDraftScope(userFrom(r))})
}

// El tema d'avatars és del compte i viu al costat de winds.json, com el nom
// col·lectiu: un pack per a tots els vents, o "free" (cada vent el seu Avatar).
const avatarThemeFile = "avatar-theme.json"

type avatarThemeSetting struct {
	Theme string `json:"theme"`
}

func validAvatarTheme(theme string) bool { return theme == "free" || companion.ValidAvatar(theme) }

// avatarTheme torna el tema desat; sense triar (o il·legible), els minairons
// es dibuixen com a minairons i la resta amb els Peluts (boletes del color de
// cada vent). Abans eren les Llegendes de feltre (folk): marrons i amb
// barretina, en petit semblaven tots tions.
func (s *Server) avatarTheme() string {
	var saved avatarThemeSetting
	raw, err := os.ReadFile(filepath.Join(s.windStateDir(), avatarThemeFile))
	if err == nil && json.Unmarshal(raw, &saved) == nil && validAvatarTheme(saved.Theme) {
		return saved.Theme
	}
	if presetAliases[normCollective(s.loadCollective().Plural)] == "minairons" {
		return "minairo"
	}
	return "pelut"
}

// handleWindsAvatarTheme: POST {theme} desa el tema d'avatars del compte.
func (s *Server) handleWindsAvatarTheme(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req avatarThemeSetting
	if !decodeSmall(w, r, &req) {
		return
	}
	if !validAvatarTheme(req.Theme) {
		http.Error(w, "unknown avatar theme", http.StatusBadRequest)
		return
	}
	if err := writeWindJSON(filepath.Join(s.windStateDir(), avatarThemeFile), req); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	writeJSON(w, req)
}

// windLoop és la via de cerca del vent; els tests la substitueixen. Per
// defecte, el loop d'inspecció amb eines web (web_search, web_fetch), amb el
// model per defecte dels vents (windRoleRef). Torna l'exploració sencera:
// el text i si ha quedat parcial (pressupost exhaurit) perquè el client
// pugui oferir «continua».
var windLoop = func(s *Server, ctx context.Context, brief string, routed ...*routedRole) (exploracio, error) {
	p, role := s.windRoleRef()
	if len(routed) > 0 && routed[0] != nil {
		p, role = routed[0].p, routed[0].role
	}
	return s.runReadOnlyLoopForRole(ctx, brief, windTurnSteps, p, role)
}

// routedRole és el resultat del router per a un torn de vent: qui l'ha calculat
// ja n'ha fet log; el loop només necessita el proveïdor i el rol finals.
type routedRole struct {
	p    config.Provider
	role config.Role
}

// handleWindChat és el xat amb un vent: persona + context de projecte.
func (s *Server) handleWindChat(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		id := strings.TrimSpace(r.URL.Query().Get("wind"))
		wind, ok := s.winds.ByID(id)
		if !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		hist, ok := s.requestedWindHistory(w, wind.ID, r.URL.Query().Get("session"))
		if !ok {
			return
		}
		hist.mu.RLock()
		messages := append([]llm.Message(nil), hist.messages...)
		hist.mu.RUnlock()
		messages, inflight := withWindInflight(historyKey(s, "wind", hist.name), messages)
		messages, start, valid := historyPage(w, r, messages)
		if !valid {
			return
		}
		writeJSON(w, map[string]any{"wind": wind.ID, "session": hist.name, "start": start, "history": petHistoryJSON(messages), "busy": s.windTurnBusy("wind", wind.ID), "inflight": inflight, "progress": windProgressOf(historyKey(s, "wind", hist.name))})
		return
	}
	// DELETE buida la conversa amb el vent (el vent es queda).
	if r.Method == http.MethodDelete {
		var req struct {
			ID      string `json:"id"`
			Wind    string `json:"wind"`
			Session string `json:"session"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		id := strings.TrimSpace(req.Wind)
		if id == "" {
			id = strings.TrimSpace(req.ID)
		}
		wind, ok := s.winds.ByID(id)
		if !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		hist, ok := s.requestedWindHistory(w, id, firstNonEmpty(req.Session, r.URL.Query().Get("session")))
		if !ok {
			return
		}
		if err := s.clearWindHistory(wind, hist); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET, POST or DELETE required", http.StatusMethodNotAllowed)
		return
	}
	s.handleWindTurn(w, r, false)
}

// freshWindID: un vent nou amb el nom d'un vent arxivat no pot heretar-ne
// l'historial ni la memòria (abans, crear «Llevant» després d'arxivar-ne un
// altre feia que el nou recordés converses que mai havia tingut). Si l'id que
// li tocaria encara té rastre al disc, en tria un de lliure («llevant-2»).
func (s *Server) freshWindID(req companion.Wind, create bool) (string, bool) {
	if strings.TrimSpace(req.ID) != "" || strings.TrimSpace(req.Name) == "" {
		return "", false
	}
	base := companion.Slug(req.Name)
	if base == "" && create {
		base = "wind"
	}
	if _, exists := s.winds.ByID(base); exists && !create {
		return "", false
	} else if !exists && !s.windHasResidue(base) {
		return base, create
	}
	for n := 2; n < 1000; n++ {
		id := fmt.Sprintf("%s-%d", base, n)
		if _, exists := s.winds.ByID(id); !exists && !s.windHasResidue(id) {
			return id, true
		}
	}
	// Never fall back to updating the first wind when all suffixes are taken.
	return "w-" + respHash(base, avuiID()), true
}

// windHasResidue diu si un id de vent encara té historial o estat al disc.
func (s *Server) windHasResidue(id string) bool {
	// Un vent arxivat amb aquest id (la biblioteca el pot restaurar amb el seu
	// historial): el nou no el pot trepitjar.
	if items, err := s.archiveViews(libraryRead{idsOnly: true}); err == nil {
		for _, it := range items {
			if it.Wind.ID == id {
				return true
			}
		}
	}
	for _, sub := range []string{"wind-memory", "wind-knowledge", "wind-skills", "wind-documents", "wind-tasks", "wind-shelves"} {
		matches, _ := filepath.Glob(filepath.Join(s.windStateDir(), sub, id+"*"))
		for _, m := range matches {
			base := filepath.Base(m)
			if base == id || strings.HasPrefix(base, id+".") {
				return true
			}
		}
	}
	return false
}

// followupsLabel és el valor que veu el client ("on"/"off"): una cadena, perquè
// un client que torni a enviar el vent tal qual no trenqui el desat.
func followupsLabel(w companion.Wind) string {
	if w.FollowupsOn() {
		return "on"
	}
	return "off"
}
