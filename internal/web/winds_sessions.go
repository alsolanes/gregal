package web

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// Sessions per vent: cada vent tenia UNA conversa (company-<id>) i la
// persona només podia buidar-la. Amb sessions, un mateix vent pot tenir
// fils separats (un per tema, un per projecte) i canviar-hi, com fa el
// xat general amb /api/sessions.
//
// Nomenclatura al disc: company-<vent>-s<unix> (la conversa històrica,
// sense sufix, també és una sessió: la primera de la llista).

// WindSessionInfo és una fila de la llista de sessions d'un vent.
type WindSessionInfo struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Msgs    int    `json:"msgs"`
	When    string `json:"when"`
	At      string `json:"at"`
	Current bool   `json:"current,omitempty"`
}

var windSessionsMu sync.Mutex // protects the active-session map shared by server views

var windSessionSuffix = regexp.MustCompile(`^-s\d+$`)

// isWindSessionOf diu si name és una sessió (o la històrica) del vent.
func isWindSessionOf(wind, name string) bool {
	prefix := "company-" + wind
	return name == prefix || (strings.HasPrefix(name, prefix+"-s") && windSessionSuffix.MatchString(strings.TrimPrefix(name, prefix)))
}

// windSessionName és la sessió activa del vent: la marcada al registre o,
// per defecte, la conversa històrica.
func (s *Server) windSessionName(windID string) string {
	key := s.windSessionKey(windID)
	windSessionsMu.Lock()
	active := s.windActiveSession[key]
	windSessionsMu.Unlock()
	if active != "" {
		return active
	}
	return "company-" + windID
}

func (s *Server) windSessionKey(windID string) string {
	return s.sessDir() + "|" + windID
}

// requestedWindHistory pins a request to the selected thread. Older clients
// without a session still use the server's active thread at request start.
func (s *Server) requestedWindHistory(w http.ResponseWriter, wind, name string) (*windHistoryEntry, bool) {
	if name == "" {
		return windHistory(s, wind), true
	}
	if !isWindSessionOf(wind, name) {
		http.Error(w, "not a session of this wind", http.StatusBadRequest)
		return nil, false
	}
	if name != "company-"+wind {
		if _, err := session.Load(s.sessDir(), name); err != nil {
			http.Error(w, "no such session", http.StatusNotFound)
			return nil, false
		}
	}
	return windHistoryFor(s, name), true
}

// windSessionList torna les sessions del vent: l'activa primer, la resta
// per data (la més recent a dalt).
func (s *Server) windSessionList(windID string) []WindSessionInfo {
	infos, _ := session.ListMatching(s.sessDir(), func(name string) bool { return isWindSessionOf(windID, name) })
	active := s.windSessionName(windID)
	names := s.conversationTitles()
	out := []WindSessionInfo{}
	for _, in := range infos {
		if !isWindSessionOf(windID, in.Name) {
			continue
		}
		title := firstNonEmpty(names[in.Name], in.Title)
		if title == "" {
			title = in.Name
		}
		out = append(out, WindSessionInfo{
			Name:    in.Name,
			Title:   title,
			Msgs:    in.Msgs,
			When:    in.SavedAt.Format("02-01 15:04"),
			At:      in.SavedAt.Format(time.RFC3339),
			Current: in.Name == active,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		return out[i].At > out[j].At
	})
	return out
}

// handleWindSessions gestiona les sessions d'un vent:
//
//	GET    /api/winds/sessions?wind=<id> → {wind, sessions:[…]}
//	POST   /api/winds/sessions   {wind} → crea una sessió nova i l'activa
//	DELETE /api/winds/sessions   {wind, name, allow_active?} → esborra només el fil indicat
func (s *Server) handleWindSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		wind := strings.TrimSpace(r.URL.Query().Get("wind"))
		if wind == "" {
			http.Error(w, "cal wind", 400)
			return
		}
		if _, ok := s.winds.ByID(wind); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		rows := s.windSessionList(wind)
		// Some clients only open this wind, never the main thread list.
		var fresh []string
		counts := make(map[string]int)
		for _, row := range rows[:min(len(rows), freshTitles)] {
			if _, busy := windInflightTurnOf(historyKey(s, "wind", row.Name)); !busy && row.Msgs >= 2 {
				fresh = append(fresh, row.Name)
				counts[row.Name] = row.Msgs
			}
		}
		s.nameConversations(fresh, counts)
		writeJSON(w, map[string]any{"wind": wind, "sessions": rows})
		return
	}
	var req struct {
		Project     string `json:"project"`
		Wind        string `json:"wind"`
		Name        string `json:"name"`
		AllowActive bool   `json:"allow_active"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	wind := strings.TrimSpace(req.Wind)
	if _, ok := s.winds.ByID(wind); !ok {
		http.Error(w, "unknown wind", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPost:
		if req.Project != "" && !validThreadProject(req.Project) {
			http.Error(w, "invalid project", 400)
			return
		}
		// Nova sessió: nom amb marca de temps, activada al registre i
		// desada buida al disc perquè surti a la llista des del primer
		// moment. La conversa històrica queda i es pot reobrir.
		name := fmt.Sprintf("company-%s-s%d", wind, time.Now().UnixNano())
		wd, _ := s.winds.ByID(wind)
		title := "Company — " + wind
		if wd.ID != "" {
			title = "Company — " + wd.Name
		}
		if _, err := session.SaveSession(s.sessDir(), session.Session{Name: name, Title: title, Role: "chat"}); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if req.Project != "" {
			if err := s.setThreadProject(name, req.Project); err != nil {
				_ = session.Delete(s.sessDir(), name)
				http.Error(w, err.Error(), 500)
				return
			}
		}
		key := s.windSessionKey(wind)
		windSessionsMu.Lock()
		s.windActiveSession[key] = name
		windSessionsMu.Unlock()
		writeJSON(w, map[string]any{"wind": wind, "name": name, "sessions": s.windSessionList(wind)})
	case http.MethodDelete:
		name := strings.TrimSpace(req.Name)
		if name == "" {
			http.Error(w, "cal name", 400)
			return
		}
		if !isWindSessionOf(wind, name) {
			http.Error(w, "not a session of this wind", http.StatusBadRequest)
			return
		}
		key := s.windSessionKey(wind)
		turn := windDirectTurn(s, wind)
		if !turn.TryLock() {
			http.Error(w, "session has a running turn", http.StatusConflict)
			return
		}
		defer turn.Unlock()
		windSessionsMu.Lock()
		active := s.windActiveSession[key]
		isActive := active == name || (active == "" && name == "company-"+wind)
		if isActive && !req.AllowActive {
			windSessionsMu.Unlock()
			http.Error(w, "cannot delete the active session", http.StatusConflict)
			return
		}
		hist := windHistoryFor(s, name)
		hist.mu.Lock()
		err := session.Delete(s.sessDir(), name)
		if err == nil {
			s.forgetConversationTitle(name)
			hist.messages = nil
			hist.gen++
			hist.deleted = true
			if isActive {
				delete(s.windActiveSession, key)
			}
			// The default name can be used again. Keep outstanding references
			// invalidated, but let the next conversation start with fresh state.
			if name == "company-"+wind {
				windHistories.CompareAndDelete(historyKey(s, "wind", name), hist)
			}
		}
		hist.mu.Unlock()
		windSessionsMu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		_ = s.setThreadProject(name, "")
		writeJSON(w, map[string]bool{"ok": true})
	default:
		http.Error(w, "GET, POST or DELETE required", http.StatusMethodNotAllowed)
	}
}

// handleWindSessionOpen activa una sessió concreta del vent i n'exporta
// l'historial perquè el client el pinti de cop.
func (s *Server) handleWindSessionOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Wind string `json:"wind"`
		Name string `json:"name"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	wind := strings.TrimSpace(req.Wind)
	name := strings.TrimSpace(req.Name)
	if _, ok := s.winds.ByID(wind); !ok {
		http.Error(w, "unknown wind", http.StatusBadRequest)
		return
	}
	if !isWindSessionOf(wind, name) {
		http.Error(w, "not a session of this wind", http.StatusBadRequest)
		return
	}
	key := s.windSessionKey(wind)
	hist := windHistoryFor(s, name)
	windSessionsMu.Lock()
	hist.mu.RLock()
	if _, err := session.Load(s.sessDir(), name); err != nil {
		hist.mu.RUnlock()
		windSessionsMu.Unlock()
		http.Error(w, "no such session", http.StatusNotFound)
		return
	}
	messages := append([]llm.Message(nil), hist.messages...)
	hist.mu.RUnlock()
	messages, inflight := withWindInflight(historyKey(s, "wind", name), messages)
	s.windActiveSession[key] = name
	windSessionsMu.Unlock()
	messages, start, valid := historyPage(w, r, messages)
	if !valid {
		return
	}
	writeJSON(w, map[string]any{"wind": wind, "name": name, "start": start, "history": petHistoryJSON(messages), "sessions": s.windSessionList(wind), "inflight": inflight, "progress": windProgressOf(historyKey(s, "wind", name))})
}
