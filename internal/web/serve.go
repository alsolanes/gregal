// Package web és la webapp local del gregal (`gregal serve`): xat amb
// streaming + agent amb aprovacions, mateix motor que el TUI.
package web

import (
	"context"
	"crypto/md5"
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gregal/internal/agent"
	"gregal/internal/catalog"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/jobs"
	"gregal/internal/llm"
	"gregal/internal/mcp"
	"gregal/internal/tools"
)

// Server guarda l'estat (una sessió; un agent a la vegada).
type liveEvent struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type activeAgent struct {
	ID        int         `json:"id"`
	Task      string      `json:"task"`
	StartedAt time.Time   `json:"started_at"`
	Role      string      `json:"role"`
	Mode      string      `json:"mode"`
	Project   string      `json:"project"`
	Events    []liveEvent `json:"events"`
	// Progress és l'últim event `progress` del torn (fase, estat,
	// comptadors). No entra a Events: es renova cada pocs segons i
	// n'expulsaria les entrades útils. Es reemplaça sencer, mai es muta.
	Progress map[string]string `json:"progress,omitempty"`
}

type Server struct {
	phone     *phonePairing // only configured by --phone before serving
	docUndo   *docUndoPoint // últim torn de Docs, protegit per mu
	cfg       *config.Config
	cfgPath   string
	client    *llm.Client
	winds     *companion.WindStore
	rotllanes *RotllanaStore
	policy    *agent.Policy
	cwd       string
	goalDir   string

	mu    sync.Mutex
	convo []llm.Message
	// compacted és el resum de la conversa ja compactada: el model el rep
	// com a primer missatge de convo (agent.MissatgeResum), no al system
	// prompt, i la convo només duu el tram recent. Aquí es guarda per
	// desar-lo amb la sessió. Sense compactar, una sessió llarga creixia
	// sense límit fins que el model tallava el context pel seu compte.
	compacted string
	// prefix congela el system prompt de la sessió (agent.PrefixEstable).
	prefix agent.PrefixEstable
	// convoFile és el fitxer d'aquesta conversa al magatzem de sessions.
	// Es fixa al primer desat automàtic i no canvia més: així cada torn
	// reescriu la mateixa conversa en comptes d'anar deixant còpies, i no
	// es perd res encara que tanquis l'app sense clicar «Nova sessió».
	convoFile    string
	currentRunID int64
	pinned       bool
	// parentConvo és la conversa des de la qual s'ha obert aquesta sessió
	// (session.Session.Parent). Es desa amb la conversa i la barra lateral
	// la niua a sota de la mare.
	parentConvo   string
	role          string
	rolePinned    bool    // cert si l'usuari ha fixat el rol (router apagat)
	gated         bool    // strict: CAL REVISAR pendent d'aprovar (C2b)
	streak        int     // CAL REVISAR seguits (escalat C2)
	sessCost      float64 // USD acumulats de la sessió (pressupost C2)
	sessCostKnown bool    // cert si algun torn ha tingut preu (0 inclòs)
	budgetWarned  bool
	mode          string
	modelOverride map[string]string // rol → "provider/model"
	// windActiveSession és la sessió oberta de cada vent (winds_sessions.go):
	// company-<vent> (la històrica) o company-<vent>-s<unix>. Els vents
	// poden tenir més d'un fil i el xat sempre va a l'activa.
	windActiveSession map[string]string
	// unavailableModels registra les seleccions que handleModels ha comprovat
	// que ja no anuncia el provider. La preferència es conserva però el runtime
	// usa el model base del rol fins que torni a estar disponible.
	unavailableModels map[string]string
	modelCheckedAt    map[string]time.Time
	catalogues        modelDirectory
	lastGoalID        string // últim objectiu creat o executat

	agentBusy bool
	// steer: missatges escrits mentre el torn treballa (steer.go).
	steer       steerBox
	activity    *workshopActivity
	workshopSeq uint64
	active      *activeAgent
	activeSeq   int
	tokenBuf    string
	tokenAt     time.Time
	approvals   map[string]approvalReq
	apSeq       int
	// lastPrompt: tokens de l'última crida al model (amb sistema, eines i el que
	// han llegit); convo només guarda els missatges i la mesura quedava curta.
	lastPrompt atomic.Int64
	// questions pendents de resposta triable (eina question): clau → canal
	// amb l'opció triada (label) o text lliure amb prefix "text:".
	questions map[string]questionReq
	// remembers guarda «sempre» (àmbit "web"): a la memòria de la sessió i,
	// per al projecte del torn, al disc (permisos_projecte.go). Canviar de
	// conversa neteja la memòria; el del projecte queda fins que l'oblides.
	remembers *agent.Remember
	// projecteTorn: la carpeta del torn de Codi en curs (la del client
	// delegat o la de la sessió), nil fora d'un torn. El «sempre» durable
	// es desa al projecte on es treballa (projecteActual).
	projecteTorn atomic.Pointer[string]
	// permissive: mode permissiu (l'agent tira sense demanar; deny
	// continua bloquejant). Només sessió: es perd en reiniciar.
	// Es llegeix/escriu amb s.mu.
	permissive bool
	// autoReview: mode de permís auto-review (un model revisor decideix les
	// crides que demanen permís; agent/autoreview.go). Exclusiu amb
	// permissive. Arrenca amb permissions.mode del config. Amb s.mu.
	autoReview bool
	// actMode és l'últim mode d'Actua (code, autonomous o debug): tornar a
	// Actua des de Pregunta o Planifica recupera el permís triat. Buit =
	// el del config, o code. Amb s.mu.
	actMode string
	// jobs programa butlletins i recerques desateses (nil = desactivats).
	jobs *jobs.Store
	mcp  *mcp.Manager
	// jobRunning marca una execució programada en curs (el worker és únic).
	jobRunning bool
	// planRunning marca una exploració /api/plan en curs (el worker és únic).
	planRunning bool
	// planProg és el pas a pas de l'exploració de pla en curs (planprogress.go).
	planProg *planProgress
	// planHist i planTask són l'última exploració de pla, per poder-la
	// continuar quan ha acabat parcial (/api/plan {"continue": true}).
	planHist []llm.Message
	planTask string
	// flowRunning marca un graf en execució: comparteix treballador amb
	// l'agent i amb els jobs perquè tots tres escriuen al mateix disc.
	flowRunning bool
	// todo és la checklist d'AQUESTA sessió (todowrite/todoread). Global no
	// pot ser: amb dues pestanyes se la trepitjaven.
	todo []tools.TodoItem

	// hub, id, title i createdAt identifiquen la sessió dins del Hub
	// (G1). Amb un sol client i sense id, tot això és la sessió "default"
	// i el comportament és el de sempre. `wire` és l'id que el client ha
	// enviat (pot diferir de `id` quan la clau interna porta el hash
	// del principal): els endpoints que retornen un id de sessió han
	// de tornar aquest, no la clau interna.
	hub       *Hub
	id        string
	wire      string
	title     string
	createdAt time.Time
	// activeRun és l'ID del torn en execució a la cua compartida
	// (POST /api/agent/cancel i POST /api/v2/runs/{id}/cancel). Es llegeix
	// i s'escriu amb s.mu. 0 = cap torn en marxa.
	activeRun int64
	// runCancel és el mecanisme legacy de cancel·lació, encara usat pel
	// bucle de mode goal, que no passa per la cua.
	runCancel context.CancelFunc
	// teamCancel atura el torn d'equip en curs de la sessió. Propi, no
	// compartit amb runCancel: així aturar l'agent no mata l'equip per
	// accident ni a l'inrevés, però stopRun els talla tots dos.
	teamCancel context.CancelFunc

	// Token buit = sense auth (ús local). Amb token, /api/* exigeix
	// Authorization: Bearer *** per exposar-ho a la LAN/mòbil).
	Token string

	// users valida contrasenyes i resol tokens a usuaris; user és qui ha
	// fet la petició en curs (nil en mode local, sense autenticació).
	// Conviuen amb Token: el token únic de sempre val com a admin i tot
	// queda com abans d'haver afegit usuaris.
	users *Users
	user  *User
	// instanceID identifica aquesta instància del servei per als clients.
	// No és un secret: només serveix per detectar que el port apunta a un
	// procés diferent després d'un reinici o un canvi de perfil.
	instanceID string
}

// APIProtocol és el contracte de capacitats que comparteixen els clients.
// Les rutes antigues continuen existint; aquest valor permet rebutjar un
// backend massa antic abans de començar una sessió compartida.
const APIProtocol = "gregal.v1"

func New(cfg *config.Config, cfgPath string) *Server {
	cwd, _ := os.Getwd()
	if cwd == "" {
		cwd = "."
	}
	// Si el disc falla, jobs queda a nil i l'API ho diu (no tomba el servidor).
	js, _ := jobs.New("")
	cl := llm.New()
	cfg.ConfigureClient(cl)
	agent.SetPostEditHook(cfg.Hooks.PostEdit)
	agent.SetDiagMode(cfg.Hooks.Diag)
	agent.SetLifecycleHooks(cfg.Hooks)
	agent.SetupPrices(cfg)
	agent.SetupDelegate(cfg, cl)
	agent.SetupBacklogReview(cfg, cl)
	s := &Server{
		cfg:               cfg,
		cfgPath:           cfgPath,
		goalDir:           goalDirFor(cfgPath),
		winds:             companion.NewWindStore(goalDirFor(cfgPath)),
		rotllanes:         NewRotllanaStore(goalDirFor(cfgPath)),
		windActiveSession: map[string]string{},
		client:            cl,
		policy:            agent.PolicyFromConfig(cfg, cwd),
		remembers:         agent.NewRemember(),
		jobs:              js,
		mcp:               currentMCP(),
		cwd:               cwd,
		role:              cfg.InitialRole(),
		mode:              cfg.Mode,
		autoReview:        cfg.Permissions.AutoReview(),
		modelOverride:     map[string]string{},
		unavailableModels: map[string]string{},
		modelCheckedAt:    map[string]time.Time{},
		approvals:         map[string]approvalReq{},
		questions:         map[string]questionReq{},
		users:             NewUsers(cfg, cfgPath),
		instanceID:        newInstanceID(),
	}
	s.modelOverride = s.defaultModelOverrides()
	s.lligaPermisosRecordats()
	s.registerRemindTool()
	s.registerRutinaTeachTool()
	s.registerRoutineTool()
	s.registerRespWatchTool()
	s.registerCalaixTool()
	s.registerImageTool()
	// Enviar fitxers al xat: l'eina viu a les eines i el servidor web és qui sap
	// on publicar-los (enllaç amb clau pròpia, sense sessió).
	tools.PublicarFitxer = s.publicaFitxer
	// La carpeta de projectes dels vents és feina seva: send_file en pot
	// enviar sense preguntar (la resta de camins demanen permís).
	tools.ArrelsEnviables = func() []string { return []string{projectesDir()} }
	if js != nil {
		var owners func(string) []string
		if s.users.Actiu() {
			owners = s.windOwners
		}
		migrateWindJobs(js, owners)
	}
	return s
}

func newInstanceID() string {
	b := make([]byte, 16)
	if _, err := cryptorand.Read(b); err == nil {
		return "inst-" + fmt.Sprintf("%x", b)
	}
	return fmt.Sprintf("inst-%x", time.Now().UnixNano())
}

// SetToken fixa el token únic de tota la vida i el fa valdre com a admin
// dels usuaris: qui l'ha fet servir fins ara no ha de canviar res.
func (s *Server) SetToken(tok string) {
	s.Token = tok
	if s.users != nil {
		s.users.SetLegacyToken(tok)
	}
}

// InstanceID és la identitat estable durant la vida d'aquest procés.
func (s *Server) InstanceID() string { return s.instanceID }

func (s *Server) roleRef() (config.Provider, config.Role) {
	return s.roleRefFor(s.role)
}

// roleRefFor resol provider i rol amb el model i el nivell de raonament que
// l'usuari ha triat a la UI.
func (s *Server) roleRefFor(name string) (config.Provider, config.Role) {
	p, r := s.roleRefBase(name)
	return p, s.withThinkLevel(name, r)
}

// El model que la persona ha triat val per a tots els rols de text.
func (s *Server) roleRefBase(name string) (config.Provider, config.Role) {
	r := s.cfg.Roles[name]
	if key, ov := s.chosenModel(); ov != "" && config.IsTextRole(name) {
		p, m, ok := splitModel(ov)
		if _, known := s.cfg.Providers[p]; !ok || !known {
			// Tria antiga, sense provider: és el del rol on es va desar.
			p, m = s.cfg.Roles[key].Provider, ov
		}
		if prov, ok := s.cfg.Providers[p]; ok {
			r = r.UseModel(p, m)
			// Una finestra fixa del config que ve d'un model anterior no ha
			// de tancar un model remot que el catàleg sap més gran (el
			// 122880 de Halogen tancava DeepSeek V4.1 Flash a 1M).
			if remoteModelContext(prov, p, m) > r.ContextWindow {
				r.ContextWindow = 0
			}
			return prov, r
		}
	}
	return s.cfg.Providers[r.Provider], r
}

// remoteModelContext torna la finestra coneguda pel catàleg o pel mateix
// proveïdor per a un model remot; 0 si no se sap o si el proveïdor és local
// (on la finestra configurada al rol sí que mana).
func remoteModelContext(prov config.Provider, provider, model string) int {
	base := strings.TrimRight(strings.TrimSpace(prov.BaseURL), "/")
	if base == "" || strings.Contains(base, "localhost") || strings.Contains(base, "127.0.0.1") ||
		strings.Contains(strings.ToLower(provider), "local") || model == "" {
		return 0
	}
	if n, ok := agent.KnownWindow(base, model); ok && n > 0 {
		return n
	}
	if m, _, ok := catalog.Lookup(base, model); ok && m.Context > 0 {
		return m.Context
	}
	return 0
}

func splitModel(ov string) (string, string, bool) {
	if i := strings.Index(ov, "/"); i > 0 {
		return ov[:i], ov[i+1:], true
	}
	return "", "", false
}

// --- HTTP ---

// Run arrenca l'HTTP a addr (p. ex. "127.0.0.1:8090") amb aquest servidor
// com a sessió default del Hub.
func (s *Server) Run(addr string) error { return s.Hub().Run(addr) }

// Run arrenca l'HTTP del Hub: les rutes de conversa es reparteixen per
// sessió i les d'aplicació (providers, models, jobs, office) van sempre a
// la default.
func (h *Hub) Run(addr string) error {
	s := h.def
	if err := validateListenAuth(addr, s.Token != "" || (s.users != nil && s.users.Actiu())); err != nil {
		return err
	}
	// La feina de fons de Gregal només la fa el servidor de Gregal (vegeu
	// SetGregalBackground); els plugins dels productes arrenquen igualment.
	bg := gregalBackground()
	if bg {
		go s.jobLoop(context.Background())
		go s.newsLoop(context.Background())
		go s.maintLoop(context.Background())
		go s.monitorLoop(context.Background())
	}
	h.startPlugins(context.Background())
	if bg {
		// Una colla que va quedar a mig fer en reiniciar-se el servidor ha
		// de dir-ho al fil ara, no quedar en silenci amb el debat plegat.
		go s.crewRecoverInterrupted()
		// I els encàrrecs dels vents que treballaven continuen (winds_encarrec.go).
		go s.recoverEncarrecs()
		// Els recorreguts de Drassana que corrien es reprenen sols.
		go s.drassanaResumeAll()
		// Les apps gestionades que corrien tornen a arrencar (apps.go).
		go appsMgr.autostart()
	}
	if _, p, err := net.SplitHostPort(addr); err == nil {
		gregalListenPort, _ = strconv.Atoi(p)
	}
	// La regla d'ingress comodí de les webs amb nom (publish.tunnel).
	setWebIngress(h.def.publishDomain(), h.def.publishTunnel())
	if bg {
		// I els túnels de Cloudflare que eren oberts (tunnels.go).
		go tunnelsMgr.autostart()
	}
	return newHTTPServer(addr, h.Handler()).ListenAndServe()
}

// newHTTPServer posa límits que importen quan el servidor és a internet:
// capçaleres que arriben a poc a poc (slowloris) i connexions inactives.
// Sense WriteTimeout: els fluxos SSE dels vents i de l'agent duren minuts.
func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
}

// ambCapcaleresSegures afegeix les capçaleres de seguretat bàsiques a totes
// les respostes. L'HSTS el posa el proxy HTTPS (Caddy), que és qui sap si
// la connexió és xifrada.
func ambCapcaleresSegures(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if h.Get("X-Frame-Options") == "" {
			h.Set("X-Frame-Options", "SAMEORIGIN")
		}
		// Topall global: cap petició d'escriptura passa de 256 MB (els límits més
		// estrictes de cada ruta continuen manant); un servidor 24 h exposat no es
		// pot quedar sense memòria per un cos gegant.
		if r.Body != nil && (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch) {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		}
		next.ServeHTTP(w, r)
	})
}

const maxRequestBody = 256 << 20

// Handler is the same authenticated API and UI used by every HTTP client.
func (s *Server) Handler() http.Handler { return s.Hub().Handler() }

func (h *Hub) Handler() http.Handler {
	s := h.def
	mux := h.mux()
	var handler http.Handler = mux
	// Amb token únic o amb usuaris, /api/* queda tancat: la diferència és
	// que amb usuaris cadascú entra amb el seu nom i veu les seves coses.
	ambAuth := s.Token != "" || (s.users != nil && s.users.Actiu())
	if ambAuth {
		handler = s.requireUser(mux)
	}
	// Les webs amb nom (per Host o /w/<nom>/) van abans de l'autenticació
	// de l'API: no en fan servir cap token (webs_serve.go). La guarda d'origen
	// va per fora de tot: una pàgina d'un altre lloc no ha d'arribar ni al
	// login ni a cap handler (origin_guard.go).
	return ambCapcaleresSegures(h.ambGuardaOrigen(h.webHosts(handler), !ambAuth))
}

// HandlerWithIdentity delegates authentication to an embedding application's
// verified identity provider. The callback must never trust unverified headers.
func (s *Server) HandlerWithIdentity(auth func(*http.Request) (*User, error)) http.Handler {
	mux := s.Hub().mux()
	// La identitat que verifica l'aplicació de fora pot ser ambiental (una
	// galeta de sessió): la guarda d'origen és el que para el CSRF.
	return s.Hub().ambGuardaOrigen(s.Hub().webHosts(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != mcp.OAuthCallbackPath && r.URL.Path != githubWebhookPath {
			u, err := auth(r)
			if err != nil || u == nil || u.Name == "" {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, u))
		}
		mux.ServeHTTP(w, r)
	})), false)
}

// StartBackground starts the scheduler and returns a channel closed when it
// has stopped. Cancellation asks an active scheduled job to unwind through
// the shared run queue; callers may bound how long they wait for completion.
func (s *Server) StartBackground(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Hub().startPlugins(ctx)
		if gregalBackground() {
			go s.maintLoop(ctx)
			go s.newsLoop(ctx)
			go s.monitorLoop(ctx)
			s.jobLoop(ctx)
		} else {
			<-ctx.Done()
		}
	}()
	// Una colla que va quedar a mig fer en reiniciar-se el servidor ha de
	// dir-ho al fil ara, no quedar en silenci.
	if gregalBackground() {
		s.crewRecoverInterrupted()
		s.recoverEncarrecs()
		s.ensureNightJobs()
	}
	return done
}

// Stop cancels active and queued work before the embedding process shuts down.
func (s *Server) Stop() {
	h := s.Hub()
	h.mu.RLock()
	sessions := make([]*Server, 0, len(h.sess))
	for _, session := range h.sess {
		sessions = append(sessions, session)
	}
	h.mu.RUnlock()
	for _, session := range sessions {
		h.Queue().CancelSession(session.id)
		session.stopRun()
	}
	kanbanStopAll()
	drassanaStopAll()
}

func validateListenAuth(addr string, authenticated bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if !authenticated && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("remote access requires a token or configured users")
	}
	return nil
}

// mux construeix el router. Separat de Run perquè els tests el puguin
// inspeccionar sense obrir cap port.
func (h *Hub) mux() *http.ServeMux {
	s := h.def
	// Les rutes /api d'aquesta construcció: el test del contracte les
	// compara amb docs/api-contract.md (Hub.APIRoutes). Abans era una
	// variable global que dos hubs construint-se alhora es trepitjaven.
	var routes []string
	defer func() { h.setAPIRoutes(routes) }()
	mux := http.NewServeMux()
	handle := func(path string, fn http.HandlerFunc) {
		if strings.HasPrefix(path, "/api/") {
			routes = append(routes, path)
		}
		mux.HandleFunc(path, fn)
	}
	_ = s
	// La web (pàgines i mòduls) és la mateixa que exporta --export-ui (ui_export.go).
	ui := newUIBuild()
	versioAssets, versiona, html, htmlVents := ui.version, ui.versiona, ui.html, ui.vents
	// Els productes de fora (Gregal Jocs a /jocs/, product.go): la mateixa
	// web amb el seu data-product i el seu HTML. Sense Gregal Jocs, /jocs/
	// diu que els jocs són una app a part.
	type pagina struct{ path, html, tag string }
	var pagines []pagina
	for _, p := range products() {
		if p.Path != "" {
			pagines = append(pagines, pagina{p.Path, versiona(productPage(string(indexHTML), p)), versioAssets + "-" + p.ID})
		}
	}
	if productAt("/jocs") == nil {
		pagines = append(pagines, pagina{"/jocs", jocsApart, versioAssets + "-jocs-apart"})
	}
	handle("/", func(w http.ResponseWriter, r *http.Request) {
		// Una /api/ que no existeix (p. ex. /api/arena en un Gregal sense
		// els jocs) és un 404 en JSON, no la pàgina.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		page, tag := html, versioAssets
		if r.URL.Path == "/vents" || strings.HasPrefix(r.URL.Path, "/vents/") {
			page, tag = htmlVents, versioAssets+"-vents"
		}
		for _, pg := range pagines {
			if r.URL.Path == pg.path || strings.HasPrefix(r.URL.Path, pg.path+"/") {
				page, tag = pg.html, pg.tag
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		etag := `"` + tag + `"`
		w.Header().Set("Cache-Control", "no-cache, s-maxage=0, must-revalidate, proxy-revalidate")
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Write([]byte(page))
	})
	// Mòduls de la UI (app/*.js). Sense token: són estàtics i no toquen
	// dades; el que demana Bearer és /api/*.
	handle("/app/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		raw, err := ui.asset(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		// Quan el fitxer porta la versió completa d'aquesta web, canviar
		// d'espai no demana de nou tots els mòduls. L'HTML, les peticions
		// sense versió i les d'una pàgina antiga es revaliden sempre.
		etag := `"` + fmt.Sprintf("%x", md5.Sum(raw)) + `"`
		if r.URL.RawQuery == "fgv="+versioAssets && linkedUI() != "" {
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache, s-maxage=0, must-revalidate, proxy-revalidate")
		}
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if ct := uiContentType(name); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		w.Write(raw)
	})
	handle("/api/state", h.route((*Server).handleState))
	handle("/api/health", h.global((*Server).handleHealth))
	// El Chrome de l'usuari, a través de l'extensió (browser_ext.go).
	handle(browserExtensionPath, h.handleBrowserExtension)
	handle(browserExtensionPath+"/status", h.global((*Server).handleBrowserExtensionStatus))
	// Funcions opcionals (Racó, Partits, Arena…): cada plugin hi posa les
	// seves rutes (plugin_*.go) i /api/plugins les encén o apaga.
	handle("/api/plugins", h.handlePlugins)
	h.pluginRoutes(handle)
	// Rutes pròpies dels productes registrats (product.go), sempre enceses.
	for _, p := range products() {
		if p.Routes != nil {
			p.Routes(h, handle)
		}
	}
	handle("/api/active", h.route((*Server).handleActive))
	handle("/api/v2/events", h.route((*Server).handleEvents))
	// Stream durable d'events v2: reprodueix el que falta i queda escoltant.
	// La ruta JSON de dalt continua sent el polling compatible amb clients antics.
	handle("/api/v2/events/stream", h.route((*Server).handleEventsStream))
	// Cua d'execucions compartida (v2): encuar, consultar i cancel·lar
	// torns identificats. El TUI delegat i el web passen pel mateix lloc.
	handle("/api/v2/runs", h.route((*Server).handleV2Runs))
	handle("/api/steer", h.route((*Server).handleSteer))
	handle("/api/v2/runs/{id}", h.route((*Server).handleV2Run))
	handle("/api/v2/runs/{id}/cancel", h.route((*Server).handleV2RunCancel))
	handle("/api/chat", h.route((*Server).handleChat))
	handle("/api/vscode/completion", h.route((*Server).handleInlineCompletion))
	handle("/api/parallel", h.route((*Server).handleParallel))
	handle("/api/v2/team/run", h.route((*Server).handleTeamRun))
	handle("/api/agent", h.route((*Server).handleAgent))
	handle("/api/approve", h.route((*Server).handleApprove))
	handle("/api/permissions/remembered", h.route((*Server).handlePermisosRecordats))
	handle("/api/question", h.route((*Server).handleQuestion))
	handle("/api/permissive", h.route((*Server).handlePermissive))
	handle("/api/access", h.route((*Server).handleAccess))
	handle("/api/mode", h.route((*Server).handleMode))
	handle("/api/goal", h.route((*Server).handleGoal))
	// Llista de feina del projecte (backlog_api.go, internal/backlog).
	handle("/api/backlog", h.route((*Server).handleBacklog))
	// Documents vius del projecte (docs_api.go, internal/gdocs).
	handle("/api/docs", h.route((*Server).handleDocs))
	handle("/api/docs/theme", h.global((*Server).handleDocTheme))
	handle("/api/docs/import", h.route((*Server).handleDocImport))
	handle("/api/docs/library", h.route((*Server).handleDocLibrary))
	handle("/api/docs/trash", h.route((*Server).handleDocTrash))
	handle("/api/docs/{id}", h.route((*Server).handleDoc))
	handle("/api/docs/{id}/duplicate", h.route((*Server).handleDocDuplicate))
	handle("/api/docs/{id}/recover", h.route((*Server).handleDocRecover))
	handle("/api/docs/{id}/versions", h.route((*Server).handleDocVersions))
	handle("/api/docs/{id}/rephrase", h.route((*Server).handleDocRephrase))
	handle("/api/docs/{id}/suggestions", h.route((*Server).handleDocSuggestions))
	handle("/api/docs/{id}/comments", h.route((*Server).handleDocComments))
	handle("/api/docs/{id}/paper", h.route((*Server).handleDocPaper))
	handle("/api/docs/{id}/move", h.route((*Server).handleDocMove))
	handle("/api/docs/{id}/grid", h.route((*Server).handleDocGrid))
	handle("/api/docs/{id}/text", h.route((*Server).handleDocText))
	handle("/api/docs/{id}/stream", h.route((*Server).handleDocStream))
	handle("/api/docs/{id}/export", h.route((*Server).handleDocExport))
	// L'assistent del costat del document a Gregal Docs (docs_ask.go).
	handle("/api/docs/{id}/ask", h.route((*Server).handleDocAsk))
	handle("/api/docs/{id}/undo", h.route((*Server).handleDocUndo))
	handle("/api/docs/{id}/theme", h.route((*Server).handleDocSetTheme))
	handle("/api/doc-themes", h.global((*Server).handleDocThemes))
	handle("/api/doc-themes/{name}", h.global((*Server).handleDocThemeItem))
	handle("/api/doc-themes/{name}/thmx", h.global((*Server).handleDocThemeThmx))
	handle("/api/docs/{id}/blocks", h.route((*Server).handleDocBlocks))
	handle("/api/docs/{id}/blocks/{block}", h.route((*Server).handleDocBlock))
	handle("/api/docs/{id}/photos", h.route((*Server).handleDocPhotos))
	handle("/api/docs/{id}/images", h.route((*Server).handleDocImages))
	handle("/api/docs/{id}/images/{name}", h.route((*Server).handleDocImage))
	handle("/app/doc/{id}", h.handleDocPage)
	handle("/api/verify", h.route((*Server).handleVerify))
	handle("/api/lang", h.global((*Server).handleLang))
	// Brandings: paquets de colors, tipus de lletra i logo (internal/brand).
	handle("/api/brands", h.global((*Server).handleBrands))
	handle("/api/brands/preview", h.global((*Server).handleBrandPreview))
	handle("/api/brands/active", h.global((*Server).handleBrandActive))
	handle("/api/brands/", h.global((*Server).handleBrandItem))
	handle("/api/role", h.route((*Server).handleRole))
	handle("/api/model", h.route((*Server).handleModel))
	handle("/api/sessions", h.global((*Server).handleSessions))
	handle("/api/sessions/pin", h.global((*Server).handlePinSession))
	// Exportar i compartir converses (export.go, share.go).
	handle("/api/sessions/{name}/export", h.global((*Server).handleExportSaved))
	handle("/api/export", h.route((*Server).handleExportCurrent))
	handle("/api/shares", h.route((*Server).handleShares))
	handle("/api/shares/{id}", h.route((*Server).handleShareDelete))
	handle("GET /share/{id}", handleSharePage)
	handle("/api/shares/site", h.route((*Server).handleShareSite))
	handle("GET /share/{id}/{path...}", handleShareSitePage)
	// Webs amb nom (webs*.go): registre, versions, visibilitat i comprovació.
	registerWebsRoutes(h, handle)
	handle("/api/save", h.route((*Server).handleSave))
	handle("/api/new", h.route((*Server).handleNew))
	handle("/api/verify-approve", h.route((*Server).handleVerifyApprove))
	handle("/api/resume", h.route((*Server).handleResume))
	handle("/api/providers", h.route(adminWrites((*Server).handleProviders)))
	handle("/api/skills", h.global(adminOnly((*Server).handleSkills)))
	handle("/api/github", h.global(adminOnly((*Server).handleGitHub)))
	handle("/api/office/upload", h.global((*Server).handleOfficeUpload))
	handle("/api/office/read", h.global((*Server).handleOfficeRead))
	handle("/api/office/edit", h.global((*Server).handleOfficeEdit))
	handle("/api/office/download", h.global((*Server).handleOfficeDownload))
	handle("/api/office/open", h.global((*Server).handleOfficeOpen))
	handle("/api/office/render", h.global((*Server).handleOfficeRender))
	handle("/api/models", h.route((*Server).handleModels))
	handle("/api/rewind", h.route((*Server).handleRewind))
	handle("/api/rewind-to", h.route((*Server).handleRewindTo))
	handle("/api/checkpoints", h.route((*Server).handleCheckpoints))
	// Worktrees per sessió, commit i PR (gitflow.go).
	handle("/api/worktrees", h.route((*Server).handleWorktrees))
	handle("/api/worktrees/apply", h.route((*Server).handleWorktreeApply))
	handle("/api/git/commit", h.route((*Server).handleGitCommit))
	handle("/api/git/pr", h.route((*Server).handleGitPR))
	handle("/api/git/suggest", h.route((*Server).handleGitSuggest))
	handle("/api/plan", h.route((*Server).handlePlan))
	handle("/api/plan/progress", h.route((*Server).handlePlanProgress))
	registerCapsRoutes(h, handle) // calibració i best-of (caps.go)
	// Coneixement: col·leccions, fonts, notes, cerca i memòries (knowledge_api.go).
	registerKnowledgeRoutes(h, handle)
	handle("/api/jobs", h.global(adminOnly((*Server).handleJobs)))
	handle("/api/jobs/save", h.global(adminOnly((*Server).handleJobSave)))
	handle("/api/jobs/delete", h.global(adminOnly((*Server).handleJobDelete)))
	handle("/api/jobs/run", h.global(adminOnly((*Server).handleJobRun)))
	handle("/api/jobs/runs", h.global(adminOnly((*Server).handleJobRuns)))
	handle("/api/mcp", h.global((*Server).handleMCP))
	// Connectors: OAuth, afegir i treure servidors (mcp_web.go). El callback
	// no porta token (ve del servidor d'autorització): l'autentica el state.
	handle("/api/mcp/connect", h.global(adminOnly((*Server).handleMCPConnect)))
	handle("/api/mcp/disconnect", h.global(adminOnly((*Server).handleMCPDisconnect)))
	handle("/api/mcp/servers", h.global(adminOnly((*Server).handleMCPServers)))
	handle("/api/mcp/prompt", h.global((*Server).handleMCPPrompt))
	handle(mcp.OAuthCallbackPath, h.global((*Server).handleMCPOAuthCallback))
	// G1: sessions vives i cancel·lació del torn.
	handle("/api/sessions/live", h.handleLiveSessions)
	handle("/api/sessions/open", h.handleOpenSession)
	handle("/api/sessions/close", h.handleCloseSession)
	// Qui és qui: la porta (/api/login) és l'única /api que no demana
	// token; la resta han d'anar identificades.
	handle("/api/login", h.global((*Server).handleLogin))
	// La pàgina de l'enllaç d'invitació (invite_link.go): sense token, el codi és al fragment.
	handle(invitePath, handleInvitePage)
	if s.phone != nil {
		handle("/phone", s.phone.landing)
		handle("/phone-pair", s.phone.exchange)
	}
	handle("/api/logout", h.route((*Server).handleLogout))
	handle("/api/me", h.route((*Server).handleMe))
	handle("/api/agent/cancel", h.route((*Server).handleCancel))
	handle("/api/md", h.route((*Server).handleMarkdown))
	// G2: workspaces (directori de treball per sessió).
	handle("/api/workspaces", h.route((*Server).handleWorkspaces))
	// Icona real del projecte per a la barra lateral i el selector
	// (projecticon.go): només lectura, dins d'un projecte autoritzat.
	handle("/api/project-icon", h.route((*Server).handleProjectIcon))
	// Previsualitzar la carpeta de treball: la web que el vent acaba de fer,
	// oberta al mòbil sense engegar cap servidor efímer.
	handle(previewPrefix, func(w http.ResponseWriter, r *http.Request) { h.def.handlePreview(w, r) })
	// Fitxers enviats al xat (enllaç amb clau pròpia, sense sessió).
	handle(fitxersPrefix, func(w http.ResponseWriter, r *http.Request) { h.def.handleFitxer(w, r) })
	handle("/api/preview", h.route((*Server).handlePreviewInfo))
	// Apps gestionades (apps.go): el que necessita servidor, engegat i
	// vigilat pel Gregal, a /apps/<id>/ sense token (id no endevinable).
	handle(appPrefix, handleAppProxy)
	handle("/api/apps", h.route((*Server).handleApps))
	// Registre d'especialitats dels vents (winds_specialists.go).
	handle("/api/winds/specialists", h.route((*Server).handleWindSpecialists))
	handle("/api/winds/suggest-other", h.route((*Server).handleWindSuggestOther))
	// Models d'«A fons» (winds_tempesta_models.go).
	handle("/api/winds/tempesta/models", h.route((*Server).handleTempestaModels))
	handle("/api/winds/gabinet/models", h.route((*Server).handleGabinetModels))
	handle("/api/dirs", h.route((*Server).handleDirs))
	handle("/api/dirs/create", h.route((*Server).handleNewFolder))
	// G3: arbre, fitxers i diffs del workspace.
	handle("/api/tree", h.route((*Server).handleTree))
	handle("/api/file", h.route((*Server).handleFile))
	// Maleta: fitxers que l'usuari s'envia a si mateix des de l'app (un APK,
	// un document…) sense cap servei extern. Per usuari i autenticat.
	handle("/api/maleta", h.global((*Server).handleMaleta))
	handle("/api/maleta/", h.global((*Server).handleMaletaFile))
	handle("/api/plots", h.route((*Server).handlePlots))
	// #retro: canal de debrief per torn acabat (retro.go).
	handle("/api/retro", h.route((*Server).handleRetro))
	handle("/api/retro/start", h.route((*Server).handleRetroStart))
	handle("/api/retro/message", h.route((*Server).handleRetroMessage))
	handle("/api/retro/react", h.route((*Server).handleRetroReact))
	handle("/api/retro/rewrite", h.route((*Server).handleRetroRewrite))
	handle("/api/retro/fix", h.route((*Server).handleRetroFix))
	// Repetició de torns a la sala i Gregal Wrapped (replay.go, stats.go).
	handle("/api/replay", h.route((*Server).handleReplay))
	handle("/api/stats", h.route((*Server).handleStats))
	handle("/api/diff", h.route((*Server).handleDiff))
	handle("/api/diff/discard", h.route((*Server).handleDiffDiscard))
	// Grafs: procediments desats a .gregal/flows del projecte de la sessió.
	handle("/api/flows", h.route((*Server).handleFlows))
	handle("/api/flows/load", h.route((*Server).handleFlowLoad))
	handle("/api/flows/save", h.route((*Server).handleFlowSave))
	handle("/api/flows/delete", h.route((*Server).handleFlowDelete))
	handle("/api/flows/run", h.route((*Server).handleFlowRun))
	// G8: processos en segon pla (terminal i bash_background).
	// Mode Kanban (experimental): targetes amb un TUI viu cadascuna (kanban.go).
	// Drassana: el mode de llarg recorregut sobre GitHub/Gitea (drassana_api.go).
	handle("/api/drassana", h.route((*Server).handleDrassana))
	handle("/api/kanban", h.global((*Server).handleKanban))
	handle("/api/kanban/card", h.global((*Server).handleKanbanCard))
	handle("/api/kanban/input", h.global((*Server).handleKanbanInput))
	handle("/api/kanban/resize", h.global((*Server).handleKanbanResize))
	handle("/api/kanban/stream", h.global((*Server).handleKanbanStream))
	handle("/api/exec", h.route((*Server).handleExec))
	handle("/api/exec/output", h.route((*Server).handleExecOutput))
	handle("/api/exec/stream", h.route((*Server).handleExecStream))
	handle("/api/exec/kill", h.route((*Server).handleExecKill))
	handle("/api/terminal", h.route((*Server).handleTerminal))
	handle("/api/terminal/input", h.route((*Server).handleTerminalInput))
	handle("/api/terminal/stream", h.route((*Server).handleTerminalStream))
	// Subagents definits, /btw, /recap i memòria automàtica (extras.go).
	h.extraRoutes(handle)
	return mux
}

// SetupMCP arrenca els servidors MCP del config (com el TUI/headless).
func SetupMCP(cfg *config.Config) {
	manager := mcp.NewManager(mcp.FromConfig(cfg.MCP), mcp.Options{})
	mcpMu.Lock()
	activeMCP = manager
	mcpMu.Unlock()
	// Connecta cada servidor MCP en segon pla perquè el servidor HTTP arrenqui
	// a l'instant sense esperar els timeouts d'MCP.
	for _, name := range manager.Connecting() {
		go func(name string) { _ = manager.ConnectServer(name) }(name)
	}
}

var (
	mcpMu     sync.RWMutex
	activeMCP *mcp.Manager
)

func currentMCP() *mcp.Manager {
	mcpMu.RLock()
	defer mcpMu.RUnlock()
	return activeMCP
}

// handleMCP exposes safe connector diagnostics for the desktop. Commands,
// arguments and environment variables stay server-side.
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	m := s.mcp
	if m == nil {
		m = currentMCP()
	}
	if m == nil {
		writeJSON(w, map[string]any{"summary": s.tr("inactiu", "inactive"), "servers": []any{}, "tools": []any{}})
		return
	}
	snapshot := m.ToolsSnapshot()
	tools := make([]string, 0, len(snapshot))
	for _, tool := range snapshot {
		tools = append(tools, tool.Spec.Name)
	}

	sort.Strings(tools)
	status := m.Status()
	writeJSON(w, map[string]any{"summary": s.mcpSummary(m, status, len(tools)), "servers": status, "tools": tools, "prompts": mcpPromptRows(m)})
}

// mcpSummary és el Summary del gestor (en català, el que mostra el TUI)
// en l'idioma de la UI, comptat a partir del mateix estat que s'envia.
func (s *Server) mcpSummary(m *mcp.Manager, status []map[string]any, tools int) string {
	if s.tr("ca", "en") == "ca" {
		return m.Summary()
	}
	connected, failed := 0, 0
	for _, row := range status {
		switch row["status"] {
		case "connected":
			connected++
		case "error":
			failed++
		}
	}
	if connected == 0 && failed == 0 {
		return "inactive"
	}
	count := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + many
	}
	out := count(connected, "server", "servers") + ", " + count(tools, "tool", "tools")
	if failed > 0 {
		out += " (" + count(failed, "error", "errors") + ")"
	}
	return out
}

// Open obre l'URL al navegador (Linux: xdg-open).
func Open(url string) {
	if runtime.GOOS != "linux" {
		return
	}
	_ = exec.Command("xdg-open", url).Start()
}

// windowForState és la finestra que es mostra. Si encara no se sap (un model
// que no s'ha fet servir mai), la demana al proveïdor en segon pla: el proper
// refresc de l'estat ja la té, en lloc del defecte fins al primer torn.
func (s *Server) windowForState(role config.Role) int {
	n, src := agent.WindowSource(s.cfg, role)
	if src == "defecte" && role.ContextWindow == 0 {
		cfg := s.cfg
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			agent.DetectRoleWindows(ctx, cfg, role)
		}()
	}
	return n
}
