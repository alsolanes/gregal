package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/events"
	"gregal/internal/identity"
	"gregal/internal/llm"
	"gregal/internal/news"
	"gregal/internal/runs"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// Hub multiplexa sessions vives. Fins a la 1.1 el servidor tenia UNA
// conversa i un sol worker: un segon /api/agent responia 409. Ara cada
// sessió és un *Server propi (conversa, mode, rol, permisos, workspace) i
// el Hub els reparteix segons l'id que demani el client.
//
// Compatibilitat: sense id s'usa la sessió "default", que és exactament el
// *Server que ja existia. Els clients antics (Android, VS Code, Telegram,
// webapp 0.9.x) no s'assabenten del canvi.
type Hub struct {
	windTurns  windDrain
	mu         sync.RWMutex
	def        *Server
	sess       map[string]*Server
	order      []string
	eventStore *events.Store
	eventErr   error
	queue      *runs.Queue
	persistent persistentJobs
	news       *news.Service
	// computer: accions recents de l'agent a l'ordinador i les seues
	// captures, per propietari (B13, ordinador_accions.go).
	computer *computerStore
	// plug és l'estat viu dels plugins (plugins.go): encesos, apagats i
	// els bucles de fons que tenen en marxa.
	plug pluginRuntime
	// apiRoutes són les rutes /api de l'última construcció del router
	// (mux, APIRoutes). Amb mu.
	apiRoutes []string
}

// DefaultSession és l'id implícit quan el client no en demana cap.
const DefaultSession = "default"

var sessIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// convoNameRe accepta un nom de conversa desada (session.slugify en fa
// minúscules, xifres i guions; els noms antics poden dur majúscules o _).
var convoNameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// Hub crea (o retorna) el hub que té aquest servidor com a sessió default.
func (s *Server) Hub() *Hub {
	if s.hub != nil {
		return s.hub
	}
	h := &Hub{def: s, sess: map[string]*Server{DefaultSession: s}, order: []string{DefaultSession}, queue: runs.New()}
	// Un sol fitxer per perfil permet que el cursor sigui global i estable
	// encara que el client canviï de pestanya. Si el disc no és escrivible,
	// la resta del servei continua funcionant i l'API ho tracta com a buida.
	h.eventStore, _ = events.Open(filepath.Join(session.DefaultDir(), "events.jsonl"))
	h.computer = &computerStore{dir: filepath.Join(session.DefaultDir(), "ordinador-accions")}
	tools.SetComputerActionSink(h.recordComputerAction)
	if h.eventStore != nil {
		h.queue.SeedIDs(int64(h.eventStore.MaxRunID()))
	}
	s.id = DefaultSession
	s.createdAt = time.Now()
	s.hub = h
	return h
}

// Queue és la cua d'execucions compartida: tots els torns de totes les
// sessions hi passen, vinguin del web, del TUI delegat o de la API v2.
func (h *Hub) Queue() *runs.Queue {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.queue == nil {
		h.queue = runs.New()
		if h.eventStore != nil {
			h.queue.SeedIDs(int64(h.eventStore.MaxRunID()))
		}
	}
	return h.queue
}

func (h *Hub) appendEvent(e events.Event) error {
	if h == nil || h.eventStore == nil {
		return errors.New("registre d'events no disponible")
	}
	_, err := h.eventStore.Append(e)
	if err != nil {
		h.mu.Lock()
		h.eventErr = err
		h.mu.Unlock()
	}
	return err
}

func (h *Hub) eventError() error {
	if h == nil || h.eventStore == nil {
		return errors.New("registre d'events no disponible")
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.eventErr
}

// sessionID llegeix l'id de sessió de la petició: capçalera X-Gregal-Session
// primer, ?session= després. Un id invàlid es tracta com a absent.
func sessionID(r *http.Request) string {
	id := strings.TrimSpace(r.Header.Get("X-Gregal-Session"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("session"))
	}
	if id == "" || !sessIDRe.MatchString(id) {
		return DefaultSession
	}
	return id
}

// resolve retorna la sessió de la petició i la crea si encara no existeix.
func (h *Hub) resolve(r *http.Request) *Server {
	return h.SessionFor(userFrom(r), sessionID(r))
}

// keyFor és la clau INTERNA d'una sessió. És injectiva per la tupla
// exacta (principal, id): cap concatenació amb '-' (anna+b-mobil i
// anna-b+mobil hi col·lisionarien) ni cap "unprefixing" del nom
// (un id de sessió que comença com el nom d'usuari perdia el tros).
//
// Els principals compartits (mode local: cap usuari, o Tothom amb token
// únic) mantenen la clau antiga: l'id pelat, com sempre.
func (h *Hub) keyFor(user *User, id string) string {
	if id == "" || !sessIDRe.MatchString(id) {
		id = DefaultSession
	}
	if user == nil || user.Tothom {
		return id
	}
	return identity.Key(user.Name) + "-" + id
}

// wireID és l'id de sessió que viatja al client: el mateix que envia
// l'usuari, mai la clau interna (que porta el hash del principal).
// El resultat s'ha de llegir SOTA s.mu o sense cap lock del Server.
func (s *Server) wireID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.wire != "" {
		return s.wire
	}
	return s.id
}

// SessionFor retorna la sessió (usuari, id), creant-la si cal.
func (h *Hub) SessionFor(user *User, id string) *Server {
	key := h.keyFor(user, id)
	h.mu.RLock()
	s := h.sess[key]
	h.mu.RUnlock()
	if s != nil {
		return s
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if s = h.sess[key]; s != nil {
		return s
	}
	s = h.clone(key)
	s.user = user
	s.wire = id
	// Les eines MCP globals porten credencials de l'administrador: un
	// altre compte només veu les que no en porten (B5, auditoria).
	agent.SetSessionExtrasGate(s.id, s.mcpGate())
	// Estat PER USUARI: vents, rotllanes i objectius propis. Només per als
	// usuaris de debò d'un servidor multiusuari: el Tothom (token únic,
	// mode local) i l'admin legacy continuen a l'estat compartit, que és
	// com ha funcionat sempre. Els stores es canvien aquí, no a clone(),
	// perquè l'usuari només es coneix un cop feta la sessió.
	if user != nil && !user.Tothom {
		dir := userStateDir(h.def.cfgPath, user.Name)
		s.winds = companion.NewWindStore(dir)
		s.rotllanes = NewRotllanaStore(dir)
		s.goalDir = dir
	}
	// Each newly created conversation starts with this user's most recent
	// model choices. Resuming a saved conversation replaces these defaults
	// with the model choices stored alongside that conversation.
	s.modelOverride = s.defaultModelOverrides()
	// Si el workspace que s'ha copiat no és seu (la còpia ve del servidor),
	// la sessió comença a la seua carpeta: si no, tindria l'arbre i els
	// fitxers tancats fins que en triés una.
	//
	// L'ordre és: la carpeta de treball (`home`), la primera arrel i, si
	// no hi ha res, el que ja hi havia.
	if user != nil {
		inici := user.Home
		if inici == "" {
			inici = user.Arrel()
		}
		if inici != "" && (user.Allow(s.cwd) != nil || !directoriExisteix(s.cwd)) {
			s.cwd = inici
			if s.policy != nil {
				s.policy.ProjectDir = s.cwd
			}
		}
	}
	h.sess[key] = s
	h.order = append(h.order, key)
	return s
}

// Session retorna la sessió id de qui no ha identificat ningú (el TUI i els
// clients locals de sempre).
func (h *Hub) Session(id string) *Server { return h.SessionFor(nil, id) }

// clone fabrica una sessió nova amb la configuració compartida però amb
// estat de conversa propi. cfg, client i jobs són compartits a posta: els
// providers i els models són de l'aplicació, no de la pestanya.
func (h *Hub) clone(id string) *Server {
	d := h.def
	cfg := d.cfg
	s := &Server{
		cfg: cfg, cfgPath: d.cfgPath, client: d.client, goalDir: d.goalDir,
		winds:     d.winds,
		rotllanes: d.rotllanes,
		jobs:      d.jobs, mcp: d.mcp, Token: d.Token, cwd: d.cwd, hub: h, id: id,
		instanceID: d.instanceID,
		// users també es comparteix: una sessió clonada ha de poder
		// resoldre qui pregunta (/api/me, /api/login des d'una pestanya).
		users:             d.users,
		createdAt:         time.Now(),
		role:              cfg.InitialRole(),
		mode:              cfg.Mode,
		autoReview:        cfg.Permissions.AutoReview(),
		modelOverride:     map[string]string{},
		unavailableModels: map[string]string{},
		modelCheckedAt:    map[string]time.Time{},
		approvals:         map[string]approvalReq{},
		questions:         map[string]questionReq{},
		remembers:         agent.NewRemember(),
		policy:            agent.PolicyFromConfig(cfg, d.cwd),
		// windActiveSession és compartit: la sessió oberta d'un vent és
		// una sola per tot el servidor (winds_sessions.go), igual que el
		// magatzem de vents.
		windActiveSession: d.windActiveSession,
	}
	s.lligaPermisosRecordats()
	return s
}

// owns diu si una sessió viva pertany al principal que llista. Cada client
// veu només les seves pestanyes: l'anònim (TUI) les anònimes, el Tothom
// (token únic) les obertes pel Tothom, i un usuari autenticat només les seves.
func (h *Hub) owns(lister, session *User) bool {
	if lister == nil {
		return session == nil
	}
	if lister.Tothom {
		return session != nil && session.Tothom
	}
	if session == nil || session.Tothom {
		return false
	}
	return lister.Name == session.Name
}

// Close tanca una sessió viva. La default no es pot tancar (és la que
// serveix els clients que no envien id).
func (h *Hub) Close(id string) bool { return h.CloseFor(nil, id) }

// CloseFor tanca una sessió de l'usuari. Ningú no pot tancar la d'un altre:
// la clau porta el nom a dins.
func (h *Hub) CloseFor(user *User, id string) bool {
	key := h.keyFor(user, id)
	if key == h.keyFor(user, DefaultSession) {
		return false
	}
	h.mu.Lock()
	s := h.sess[key]
	if s != nil {
		delete(h.sess, key)
		for i, n := range h.order {
			if n == key {
				h.order = append(h.order[:i], h.order[i+1:]...)
				break
			}
		}
	}
	h.mu.Unlock()
	if s == nil {
		return false
	}
	s.stopRun()
	// Tancar la pestanya s'endú els seus processos de segon pla: si no,
	// un `npm run dev` quedaria orfe fins a reiniciar el servidor.
	agent.Procs().KillSession(key)
	closeShellTerm(key)
	tools.CloseBrowserFor(key)
	return true
}

// list retorna el resum de cada sessió viva, en ordre de creació.
func (h *Hub) list() []map[string]any { return h.listFor(nil) }

// listFor retorna només les sessions de l'usuari: a la barra de pestanyes
// no hi ha de sortir la conversa de ningú altre.
func (h *Hub) listFor(user *User) []map[string]any {
	h.mu.RLock()
	ids := append([]string(nil), h.order...)
	byID := make(map[string]*Server, len(h.sess))
	for k, v := range h.sess {
		byID[k] = v
	}
	h.mu.RUnlock()
	out := make([]map[string]any, 0, len(ids))
	byDir := make(map[string]map[string]string)
	for _, id := range ids {
		s := byID[id]
		if s == nil {
			continue
		}
		if !h.owns(user, s.user) {
			continue
		}
		queued := s.queueHasActiveTurn()
		s.mu.Lock()
		wire := s.wire
		if wire == "" {
			wire = s.id
		}
		item := map[string]any{
			"id": wire, "title": s.title, "msgs": len(s.convo),
			"busy": queued || s.agentBusy || s.planRunning || s.flowRunning, "mode": s.mode,
			// waiting: hi ha una aprovació o una pregunta esperant resposta. La
			// barra lateral ho ha de saber encara que aquesta pestanya no hagi
			// rebut l'event (recàrrega, una altra finestra, l'app reconnectada):
			// si no, la sessió semblava «treballant» mentre esperava a algú.
			"waiting":      len(s.approvals)+len(s.questions) > 0,
			"conversation": s.convoFile,
			"role":         s.role, "cwd": s.cwd, "project": projectName(s.cwd),
			"worktree":      tools.WorktreeNameOf(s.cwd),
			"created_at":    s.createdAt.UTC().Format(time.RFC3339),
			"sess_cost_usd": s.sessCost, "sess_cost_known": s.sessCostKnown,
		}
		untitled, saved, dir := s.title == "", s.convoFile, s.sessDir()
		if untitled {
			item["title"] = firstUserLine(s.convo)
		}
		if activity := s.workshopSnapshotLocked(); activity != nil {
			item["activity"] = activity
		}
		s.mu.Unlock()
		// La capçalera diu el mateix títol que la llista de converses desades.
		if saved != "" {
			names, seen := byDir[dir]
			if !seen {
				names = s.conversationTitles()
				byDir[dir] = names
			}
			if name := names[saved]; name != "" {
				item["conversation_title"] = name
				if untitled {
					item["title"] = name
				}
			} else if untitled {
				if infos, _ := session.ListMatching(dir, func(n string) bool { return n == saved }); len(infos) == 1 && infos[0].Title != "" {
					item["title"] = infos[0].Title
				}
			}
		}
		out = append(out, item)
	}
	return out
}

// firstUserLine dona un títol provisional a partir del primer missatge
// de l'usuari, retallat: així la llista de pestanyes diu alguna cosa abans
// que l'usuari posi nom a la sessió.
func firstUserLine(convo []llm.Message) string {
	for _, m := range convo {
		if m.Role != "user" || m.Kind != "" {
			continue
		}
		t := strings.TrimSpace(strings.SplitN(session.TopicText(m.Content), "\n", 2)[0])
		if t == "" {
			continue
		}
		if r := []rune(t); len(r) > 48 {
			t = string(r[:48]) + "…"
		}
		return t
	}
	return ""
}

// newSessionID dona un id curt i únic per a una pestanya nova.
func newSessionID() string {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "s" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return "s" + hex.EncodeToString(b)
}

// adminOnly embolcalla un handler de sessió i el deixa només a l'amo del
// servidor. Amb diversos usuaris, els jobs del servidor i el token de GitHub
// no són de tothom: qui no és admin rep 403 i el mateix missatge que si la
// ruta no existís.
//
// Sense autenticació (ús local, el TUI i l'escriptori de sempre) tot passa.
func adminOnly(fn func(*Server, http.ResponseWriter, *http.Request)) func(*Server, http.ResponseWriter, *http.Request) {
	return func(s *Server, w http.ResponseWriter, r *http.Request) {
		if u := userFrom(r); u != nil && !u.Admin {
			http.Error(w, `{"error":"només per a l'administrador"}`, http.StatusForbidden)
			return
		}
		fn(s, w, r)
	}
}

// adminWrites deixa llegir a tothom i reserva els canvis a l'administrador:
// els proveïdors i les claus són de tot el servidor, i amb comptes un altre
// usuari podia canviar el model o la clau de tothom.
func adminWrites(fn func(*Server, http.ResponseWriter, *http.Request)) func(*Server, http.ResponseWriter, *http.Request) {
	return func(s *Server, w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			adminOnly(fn)(s, w, r)
			return
		}
		fn(s, w, r)
	}
}

// route lliga un handler de sessió a la sessió que demana la petició.
func (h *Hub) route(fn func(*Server, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		noteClientBase(r)
		fn(h.resolve(r), w, r)
	}
}

// global lliga un handler que no depèn de la pestanya (providers, models,
// jobs, office) però sí de qui pregunta: s'executa a la sessió default de
// l'usuari, no a la d'un altre.
func (h *Hub) global(fn func(*Server, http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fn(h.SessionFor(userFrom(r), DefaultSession), w, r)
	}
}

// --- endpoints de sessions vives ---

func (h *Hub) handleLiveSessions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"sessions": h.listFor(userFrom(r)), "current": sessionID(r)})
}

func (h *Hub) handleOpenSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Cwd   string `json:"cwd"`
		// Parent: la conversa desada des de la qual s'obre aquesta sessió.
		// La conversa nova la recorda (session.Session.Parent) i la barra
		// lateral la niua a sota.
		Parent string `json:"parent"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	id := strings.TrimSpace(req.ID)
	if id == "" {
		id = newSessionID()
	}
	if !sessIDRe.MatchString(id) {
		http.Error(w, "id de sessió invàlid", 400)
		return
	}
	s := h.SessionFor(userFrom(r), id)
	if strings.TrimSpace(req.Title) != "" {
		s.mu.Lock()
		s.title = strings.TrimSpace(req.Title)
		s.mu.Unlock()
	}
	if parent := strings.TrimSpace(req.Parent); parent != "" {
		// Només un nom de conversa: res de rutes ni noms que no es podrien desar.
		if !convoNameRe.MatchString(parent) {
			http.Error(w, "conversa mare invàlida", 400)
			return
		}
		s.mu.Lock()
		s.parentConvo = parent
		s.mu.Unlock()
	}
	if cwd := strings.TrimSpace(req.Cwd); cwd != "" {
		// Ningú no obre una sessió a la carpeta d'un altre.
		if err := s.user.Allow(cwd); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		if err := s.setWorkspace(cwd); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	}
	s.mu.Lock()
	wire := s.wire
	if wire == "" {
		wire = s.id
	}
	out := map[string]any{"id": wire, "title": s.title, "cwd": s.cwd, "project": projectName(s.cwd)}
	s.mu.Unlock()
	writeJSON(w, out)
}

func (h *Hub) handleCloseSession(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	id := strings.TrimSpace(req.ID)
	if id == "" {
		id = sessionID(r)
	}
	if !h.CloseFor(userFrom(r), id) {
		http.Error(w, "no es pot tancar aquesta sessió", 400)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "closed": id})
}

// handleCancel atura el torn en curs de la sessió (xat, agent o pla).
func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	stopped := s.stopRun()
	writeJSON(w, map[string]any{"ok": true, "cancelled": stopped})
}

// stopRun talla el torn en curs de la sessió a la cua compartida. Cert si
// n'hi havia cap de viu. Els torns només en cua no es toquen: pertanyen a
// qui els ha enviat i es poden cancel·lar per ID des de la API v2.
func (s *Server) stopRun() bool {
	stopped := false
	s.mu.Lock()
	id := s.activeRun
	s.mu.Unlock()
	if id == 0 {
		// Cursa: la cua marca el torn com a «running» abans que
		// l'executor n'hagi registrat l'id, i entremig hi cap una
		// premuda d'Atura. Sense això, qui atura just quan el torn
		// arrenca no atura res: el botó respon que sí i el torn segueix
		// (i amb ell la mar de la capçalera, que és el que es veia).
		for _, r := range s.Hub().Queue().ListSession(s.id) {
			if r.State.Active() {
				id = r.ID
				break
			}
		}
	}
	if id != 0 && s.Hub().Queue().Cancel(id) {
		stopped = true
	}
	// El bucle de goal no passa per la cua: conserva el tall legacy.
	s.mu.Lock()
	c := s.runCancel
	s.runCancel = nil
	tc := s.teamCancel
	s.teamCancel = nil
	s.mu.Unlock()
	if c != nil {
		c()
		stopped = true
	}
	// El torn d'equip té tall propi perquè la seva cancel·lació no depèn
	// del fetch que el va engegar (una altra pestanya el pot aturar).
	if tc != nil {
		tc()
		stopped = true
	}
	return stopped
}

// runContext obre el context legacy (mode goal) i el desa perquè la
// cancel·lació el pugui tallar. El defer que retorna l'ha de tancar sempre.
func (s *Server) runContext() (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.runCancel != nil {
		s.runCancel()
	}
	s.runCancel = cancel
	s.mu.Unlock()
	return ctx, func() {
		cancel()
		s.mu.Lock()
		if s.runCancel != nil {
			s.runCancel = nil
		}
		s.mu.Unlock()
	}
}

// setActiveRun registra el torn que s'està executant en aquesta sessió
// (0 = cap) perquè /api/agent/cancel el pugui trobar sense conèixer la v2.
func (s *Server) setActiveRun(id int64) {
	s.mu.Lock()
	s.activeRun = id
	s.mu.Unlock()
}

// projectName és el nom curt del workspace per a la capçalera.
// projectName és el nom que es mostra (i que llegeix el model) d'una carpeta.
// La carpeta d'un compte gestionat es diu com el hash del nom (server_accounts.go):
// es mostra el nom del compte en lloc de 64 xifres.
func projectName(dir string) string {
	base := filepath.Base(strings.TrimRight(dir, "/\\"))
	if root := managedRoot(); len(base) == 64 && root != "" && filepath.Clean(filepath.Dir(dir)) == filepath.Clean(root) {
		if list, err := readManaged(); err == nil {
			for _, a := range list {
				if identity.Key(a.Name) == base {
					return a.Name
				}
			}
		}
	}
	return base
}
