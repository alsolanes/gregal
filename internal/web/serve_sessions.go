package web

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// handleSessions llista les converses desades (GET) i n'esborra una
// (DELETE ?name=). El títol i la marca de temps en RFC3339 són el que la
// UI necessita per fer la llista de l'esquerra estil ChatGPT: agrupada per
// data i amb un nom que digui de què anava.
// callerSession és la sessió viva de la petició, sense crear-ne cap; si no
// n'hi ha, la mateixa s.
func (s *Server) callerSession(r *http.Request) *Server {
	h := s.hub
	if h == nil {
		return s
	}
	key := h.keyFor(userFrom(r), sessionID(r))
	h.mu.RLock()
	other := h.sess[key]
	h.mu.RUnlock()
	if other == nil {
		return s
	}
	return other
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "cal name", 400)
			return
		}
		if err := session.Delete(s.sessDir(), name); err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		s.mu.Lock()
		if s.convoFile == name {
			s.convoFile = "" // ja no escrivim en una conversa esborrada
		}
		s.mu.Unlock()
		s.readConversation(name)
		writeJSON(w, map[string]string{"deleted": name})
		return
	}
	infos, err := session.List(s.sessDir())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	// Link each saved conversation to its live in-memory session. Without
	// this mapping the sidebar reopened a snapshot in a new, idle tab whenever
	// the conversation had started running before the user clicked it.
	liveByConversation := map[string]string{}
	liveBusyByConversation := map[string]bool{}
	for _, live := range s.Hub().listFor(userFrom(r)) {
		name, _ := live["conversation"].(string)
		id, _ := live["id"].(string)
		if name == "" || id == "" {
			continue
		}
		busy, _ := live["busy"].(bool)
		previous := liveByConversation[name]
		if previous == "" || busy {
			liveByConversation[name] = id
			liveBusyByConversation[name] = busy
		}
	}
	// La ruta és global (la serveix la sessió default), però «current» és
	// la conversa de qui pregunta: el mòbil, amb la seva pròpia sessió,
	// veia marcada la de la pestanya principal de l'escriptori.
	caller := s.callerSession(r)
	caller.mu.Lock()
	current := caller.convoFile
	caller.mu.Unlock()
	type row struct {
		Name      string `json:"name"`
		Title     string `json:"title"`
		Msgs      int    `json:"msgs"`
		When      string `json:"when"`
		At        string `json:"at"`
		Workspace string `json:"workspace,omitempty"`
		// ProjectDir és el projecte on va la conversa a la barra lateral
		// (projectDirOf). Surt sempre, buit si no és de cap projecte: així
		// un client distingeix «general» d'un servidor antic sense el camp.
		ProjectDir string `json:"project_dir"`
		// Parent és la conversa mare (session.Session.Parent), si en té.
		Parent      string `json:"parent,omitempty"`
		Current     bool   `json:"current,omitempty"`
		Pinned      bool   `json:"pinned,omitempty"`
		LiveSession string `json:"live_session,omitempty"`
		LiveBusy    bool   `json:"live_busy,omitempty"`
		// Missing: la carpeta de la conversa ja no existeix (o no és accessible),
		// i obrir-la fallaria. La interfície l'aparta en lloc de mostrar un error.
		Missing bool `json:"missing,omitempty"`
	}
	out := []row{}
	titles, fresh, msgs := s.conversationTitles(), []string{}, map[string]int{}
	missing := map[string]bool{}
	for _, in := range infos {
		// Les converses dels vents (company-<vent>, rotllana-<grup>) són de
		// Gregal Vents i es llegeixen per la seva API: no surten al Codi.
		if strings.HasPrefix(in.Name, "company-") || strings.HasPrefix(in.Name, "rotllana-") {
			continue
		}
		if ws := strings.TrimSpace(in.Workspace); ws != "" {
			if _, seen := missing[ws]; !seen {
				resolved, err := resolveWorkspace(ws)
				if err == nil {
					err = s.user.Allow(resolved)
				}
				missing[ws] = err != nil
			}
		}
		if len(fresh) < freshTitles && !liveBusyByConversation[in.Name] {
			fresh, msgs[in.Name] = append(fresh, in.Name), in.Msgs
		}
		title := firstNonEmpty(titles[in.Name], in.Title)
		if title == "" {
			title = in.Name
		}
		out = append(out, row{
			Name:        in.Name,
			Title:       title,
			Msgs:        in.Msgs,
			When:        in.SavedAt.Format("02-01 15:04"),
			At:          in.SavedAt.Format(time.RFC3339),
			Workspace:   in.Workspace,
			ProjectDir:  projectDirOf(in.Workspace),
			Parent:      in.Parent,
			Current:     in.Name == current,
			Pinned:      in.Pinned,
			LiveSession: liveByConversation[in.Name],
			LiveBusy:    liveBusyByConversation[in.Name],
			Missing:     missing[strings.TrimSpace(in.Workspace)],
		})
	}
	s.nameConversations(fresh, msgs)
	writeJSON(w, out)
}

// handlePinSession changes navigation metadata without creating a second
// conversation file. It is deliberately separate from DELETE and resume.
func (s *Server) handlePinSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name   string `json:"name"`
		Pinned bool   `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "cal name", http.StatusBadRequest)
		return
	}
	// Coordina lectura, actualització i escriptura amb els autosaves de totes
	// les pestanyes vives que poden apuntar al mateix fitxer. Si escrivíssim
	// primer i propaguéssim el bool després, un autosave concurrent podria
	// tornar a posar el valor antic.
	var locked []*Server
	if h := s.hub; h != nil {
		h.mu.RLock()
		keys := make([]string, 0, len(h.sess))
		for key, candidate := range h.sess {
			if sameUserScope(candidate.user, s.user) {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			candidate := h.sess[key]
			candidate.mu.Lock()
			locked = append(locked, candidate)
		}
		h.mu.RUnlock()
	} else {
		s.mu.Lock()
		locked = append(locked, s)
	}
	unlock := func() {
		for _, candidate := range locked {
			candidate.mu.Unlock()
		}
	}
	sess, err := session.Load(s.sessDir(), req.Name)
	if err != nil {
		unlock()
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	sess.Pinned = req.Pinned
	if _, err := session.SaveSession(s.sessDir(), sess); err != nil {
		unlock()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, candidate := range locked {
		if candidate.convoFile == sess.Name {
			candidate.pinned = sess.Pinned
		}
	}
	unlock()
	writeJSON(w, map[string]any{"name": sess.Name, "pinned": sess.Pinned})
}

func sameUserScope(a, b *User) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Name == b.Name
}

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.convo) == 0 {
		http.Error(w, "res a desar", 400)
		return
	}
	path, err := session.SaveSession(s.sessDir(), session.Session{
		Name:           req.Name,
		SessionID:      s.id,
		LastRunID:      s.currentRunID,
		Role:           s.role,
		Pinned:         s.pinned,
		Parent:         s.parentConvo,
		Workspace:      s.cwd,
		Compacted:      s.compacted,
		ModelOverrides: cloneModelOverrides(s.modelOverride),
		Convo:          s.convo,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"path": path})
}

// handleRewind desfés els canvis de fitxers de la sessió (journal global).
func (s *Server) handleRewind(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	// G2: amb diverses sessions vives el journal és compartit; desfem
	// només els fitxers del workspace d'aquesta sessió.
	// Als repos git també torna el workspace a la foto d'abans de la sessió
	// (desfà el que ha fet bash); fora de git és el journal de sempre.
	s.mu.Lock()
	ws := s.cwd
	s.mu.Unlock()
	out, err := tools.GitCPs.RewindAll(s.id, ws, s.rewindFilter())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.mu.Lock()
	s.convo = truncConvoWeb(s.convo, tools.Active.ConvoLenAtFor(s.id, 0))
	s.mu.Unlock()
	if strings.TrimSpace(out) == "" {
		out = "res a desfer"
	}
	writeJSON(w, map[string]string{"summary": out})
}

// handleCheckpoints llista els checkpoints per pas (un per escriptura).
func (s *Server) handleCheckpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "només GET", 405)
		return
	}
	type view struct {
		Seq  int    `json:"seq"`
		Op   string `json:"op"`
		Path string `json:"path"`
		At   string `json:"at"`
		// Git: número de la foto git (op "snapshot"); es rebobina amb
		// /api/rewind-to {"git": N}. Kind: turn | step.
		Git  int    `json:"git,omitempty"`
		Kind string `json:"kind,omitempty"`
		when time.Time
	}
	cps := tools.Active.Checkpoints()
	gits := tools.GitCPs.List(s.id)
	out := make([]view, 0, len(cps)+len(gits))
	for _, e := range cps {
		if f := s.rewindFilter(); f != nil && !f(e.Path) {
			continue
		}
		out = append(out, view{Seq: e.Seq, Op: e.Op, Path: e.Path, At: e.At.Format("15:04:05"), when: e.At})
	}
	for _, g := range gits {
		out = append(out, view{Seq: g.Seq, Op: "snapshot", Path: g.Label, At: g.At.Format("15:04:05"), Git: g.N, Kind: g.Kind, when: g.At})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].when.Before(out[j].when) })
	writeJSON(w, out)
}

// handleRewindTo torna al checkpoint seq ({"seq": N}).
func (s *Server) handleRewindTo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		Seq *int `json:"seq"`
		Git *int `json:"git"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Seq == nil && req.Git == nil) {
		http.Error(w, "cal {\"seq\": N} o {\"git\": N} (vegeu /api/checkpoints)", 400)
		return
	}
	if req.Git != nil {
		// Foto git: journal fins al seu Seq + working tree sencer (bash inclòs).
		out, convoLen, err := tools.GitCPs.RewindTo(s.id, *req.Git, s.rewindFilter())
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if convoLen >= 0 {
			s.mu.Lock()
			s.convo = truncConvoWeb(s.convo, convoLen)
			s.mu.Unlock()
		}
		if strings.TrimSpace(out) == "" {
			out = "res a desfer"
		}
		writeJSON(w, map[string]string{"summary": out})
		return
	}
	out, err := tools.Active.RewindFiltered(*req.Seq, s.rewindFilter())
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.mu.Lock()
	s.convo = truncConvoWeb(s.convo, tools.Active.ConvoLenAtFor(s.id, *req.Seq))
	s.mu.Unlock()
	writeJSON(w, map[string]string{"summary": out})
}

// resetSessionCounters neteja ratxa, cost i avís (sessió nova o reprsa).
func (s *Server) resetSessionCounters() {
	s.gated = false
	s.streak = 0
	s.sessCost = 0
	s.sessCostKnown = false
	s.budgetWarned = false
}

// autosave desa la conversa sense que ningú ho demani, en acabar cada torn.
// Abans només es desava clicant «Nova sessió»: si tancaves l'app, o
// senzillament seguies treballant, la conversa no existia enlloc i la llista
// de l'esquerra era una sola entrada anònima. Ara cada conversa és un fitxer
// amb títol, com a ChatGPT o Claude.
//
// Cal tenir s.mu.
func (s *Server) autosaveLocked() {
	if len(s.convo) == 0 {
		return
	}
	name := s.convoFile
	if name == "" {
		name = session.NewNameIn(s.sessDir())
	}
	path, err := session.SaveSession(s.sessDir(), session.Session{
		Name:           name,
		SessionID:      s.id,
		LastRunID:      s.currentRunID,
		Role:           s.role,
		Pinned:         s.pinned,
		Parent:         s.parentConvo,
		Workspace:      s.cwd,
		Compacted:      s.compacted,
		ModelOverrides: cloneModelOverrides(s.modelOverride),
		Convo:          s.convo,
	})
	if err != nil {
		return // desar és millor-esforç: mai no ha de tombar un torn
	}
	s.convoFile = strings.TrimSuffix(filepath.Base(path), ".json")
}

// autosave agafa el mutex i desa (per cridar-lo des de fora d'una secció
// crítica, en acabar el torn).
func (s *Server) autosave() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.autosaveLocked()
}

// handleNew desa la conversa actual (si n'hi ha) i neteja per començar-ne una.
func (s *Server) handleNew(w http.ResponseWriter, r *http.Request) {
	if s.hasActiveTurn() {
		http.Error(w, "aquesta sessió encara té una tasca en marxa; obre una sessió nova", http.StatusConflict)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// La conversa ja es desa sola a cada torn: aquí només cal tancar-la
	// (deixar d'escriure al seu fitxer) i començar-ne una de nova. Abans
	// aquest desat en creava una còpia amb un nom nou cada vegada.
	saved := ""
	if len(s.convo) > 0 {
		s.autosaveLocked()
		saved = s.convoFile
	}
	s.convo = nil
	s.lastPrompt.Store(0)
	s.compacted = ""
	s.prefix.Reset()
	s.convoFile = ""
	s.currentRunID = 0
	s.pinned = false
	s.parentConvo = ""
	s.modelOverride = s.defaultModelOverrides()
	s.unavailableModels = map[string]string{}
	s.modelCheckedAt = map[string]time.Time{}
	s.remembers.Clear(webRememberScope)
	s.resetSessionCounters()
	writeJSON(w, map[string]string{"saved": saved})
}

func (s *Server) handleResume(w http.ResponseWriter, r *http.Request) {
	if s.hasActiveTurn() {
		http.Error(w, "aquesta sessió encara té una tasca en marxa; obre una sessió nova", http.StatusConflict)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "nom buit", 400)
		return
	}
	sess, err := session.Load(s.sessDir(), req.Name)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	// Validate the recorded workspace before replacing the live conversation.
	// A missing or forbidden folder must never silently fall back to the
	// workspace of the currently selected session.
	var restoredWorkspace string
	if strings.TrimSpace(sess.Workspace) != "" {
		restoredWorkspace, err = resolveWorkspace(sess.Workspace)
		if err == nil {
			err = s.user.Allow(restoredWorkspace)
		}
		if err != nil {
			http.Error(w, "workspace de la sessió no disponible: "+err.Error(), http.StatusConflict)
			return
		}
	}
	recovered := s.recoverInterruptedSession(&sess)
	s.mu.Lock()
	// Restaurem el resum compactat d'aquesta sessió si en tenia. Les
	// sessions d'abans el duien a part (anava al system): ara és el primer
	// missatge de la conversa. AmbResum és idempotent.
	s.convo = agent.AmbResum(sess.Convo, sess.Compacted)
	s.compacted = sess.Compacted
	s.prefix.Reset()
	// Reprendre és continuar-la, no clonar-la: els torns següents
	// reescriuen aquesta mateixa conversa.
	s.convoFile = sess.Name
	s.currentRunID = sess.LastRunID
	s.pinned = sess.Pinned
	s.parentConvo = sess.Parent
	s.role = sess.Role
	if sess.ModelOverrides != nil {
		s.modelOverride = s.withUserWindsModel(cloneModelOverrides(sess.ModelOverrides))
	} else {
		// Sessions saved before model overrides were serialized inherit the
		// user's latest defaults when first resumed.
		s.modelOverride = s.defaultModelOverrides()
	}
	s.unavailableModels = map[string]string{}
	s.modelCheckedAt = map[string]time.Time{}
	s.resetSessionCounters()
	// Només es repren la carpeta si encara és un directori: si l'han esborrada
	// (o ve d'una altra màquina), es queda la que ja té la sessió.
	if restoredWorkspace != "" && directoriExisteix(restoredWorkspace) {
		s.cwd = restoredWorkspace
		if s.policy != nil {
			s.policy.ProjectDir = restoredWorkspace
		}
	}
	s.mu.Unlock()
	if restoredWorkspace != "" {
		rememberWorkspace(restoredWorkspace)
	}

	s.mu.Lock()
	activeWs := s.cwd
	s.mu.Unlock()
	s.remembers.Clear(webRememberScope)
	s.readConversation(sess.Name)
	writeJSON(w, map[string]any{
		"msgs":       len(sess.Convo),
		"role":       sess.Role,
		"title":      firstNonEmpty(s.conversationTitles()[sess.Name], sess.Title),
		"name":       sess.Name,
		"workspace":  activeWs,
		"compacted":  sess.Compacted,
		"transcript": resumeTranscript(sess.Convo),
		"recovered":  recovered,
	})
}

// hasActiveTurn impedeix substituir la conversa mentre un worker encara hi
// escriu. Inclou els torns encuats, que agentBusy encara no reflecteix.
func (s *Server) hasActiveTurn() bool {
	if s.queueHasActiveTurn() {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.agentBusy || s.planRunning
}

func (s *Server) queueHasActiveTurn() bool {
	for _, run := range s.Hub().Queue().ListSession(s.id) {
		// Un torn de vent reprès després d'una decisió és feina del vent, no
		// d'aquesta sessió de codi: no la marca com a «treballant».
		if run.State.Active() && !strings.HasPrefix(run.Key, windDecisionRunKey) {
			return true
		}
	}
	return false
}
