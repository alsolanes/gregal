// Package web és la webapp local del gregal (`gregal serve`): xat amb
// streaming + agent amb aprovacions, mateix motor que el TUI.
package web

import (
	"bytes"
	"context"
	"crypto/md5"
	cryptorand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/goal"
	"gregal/internal/jobs"
	"gregal/internal/llm"
	"gregal/internal/mcp"
	"gregal/internal/runs"
	"gregal/internal/sandbox"
	"gregal/internal/session"
	"gregal/internal/tools"
	"gregal/internal/verify"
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

func (s *Server) roleRefBase(name string) (config.Provider, config.Role) {
	r := s.cfg.Roles[name]
	if ov, ok := s.modelOverride[name]; ok && s.unavailableModels[name] != ov {
		if p, m, ok := splitModel(ov); ok {
			if prov, ok := s.cfg.Providers[p]; ok {
				r.Provider, r.Model = p, m
				return prov, r
			}
		}
		if p, ok := s.cfg.Providers[r.Provider]; ok {
			r.Model = ov
			return p, r
		}
	}
	return s.cfg.Providers[r.Provider], r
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

// handleGitHub ofereix la mateixa superfície read-only que l'agent per a la
// web: issues, PRs, diff i checks. La UI no accepta una ordre gh arbitrària;
// tools.GitHub tradueix l'acció a arguments tancats.
func (s *Server) handleGitHub(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		_, err := exec.LookPath("gh")
		writeJSON(w, map[string]any{"available": err == nil, "cwd": s.cwd})
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Tool   string `json:"tool"`
		Action string `json:"action"`
		Number int    `json:"number"`
		Query  string `json:"query"`
		Repo   string `json:"repo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "json invàlid", http.StatusBadRequest)
		return
	}
	tool := strings.ToLower(strings.TrimSpace(req.Tool))
	if tool != "gh_issue" && tool != "gh_pr" {
		http.Error(w, "tool GitHub invàlida", http.StatusBadRequest)
		return
	}
	args, _ := json.Marshal(map[string]any{"action": req.Action, "number": req.Number, "query": req.Query, "repo": req.Repo})
	out, err := tools.GitHubCtx(r.Context(), tool, string(args))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]string{"tool": tool, "action": req.Action, "output": out})
}

// requireToken exigeix el token a /api/* només per capçalera Bearer.
// El ?token= a la query ja no s'accepta (queda als logs i a l'historial).
// L'única excepció és l'arrencada de la pàgina (/): el JS llegeix ?token=
// un sol cop, el desa a localStorage i el neteja de la barra.
// --- qui és qui ---

// ctxKeyUser és la clau del context on viatja l'usuari resolt.
type ctxKeyUser struct{}

// userFrom treu l'usuari de la petició (nil en mode local, sense auth).
func userFrom(r *http.Request) *User {
	u, _ := r.Context().Value(ctxKeyUser{}).(*User)
	return u
}

// requireUser resol qui fa la petició: el token únic de sempre (admin) o un
// token de sessió emès per /api/login. Sense cap dels dos, 401.
//
// /api/login queda obert perquè és la porta. Si no hi ha ni token ni
// usuaris, aquest middleware no s'instal·la i tot queda com abans.
func (s *Server) requireUser(next http.Handler) http.Handler {
	senseAuth := strings.TrimSpace(s.Token) == "" && (s.users == nil || !s.users.Actiu())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// L'extensió de Chrome s'autentica al primer missatge del websocket.
		if senseAuth || !strings.HasPrefix(r.URL.Path, "/api/") || (r.URL.Path == "/api/login" || r.URL.Path == "/api/register") || r.URL.Path == mcp.OAuthCallbackPath || r.URL.Path == browserExtensionPath || r.URL.Path == githubWebhookPath {
			next.ServeHTTP(w, r)
			return
		}
		// Convidats d'un producte (l'espectador de l'Arena a Gregal Jocs):
		// només el que el producte deixa veure, amb la clau de l'enllaç.
		if productGuest(s, r) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyGuest{}, true)))
			return
		}
		got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		var (
			u  *User
			ok bool
		)
		if s.users != nil {
			u, ok = s.users.Resolve(got)
		}
		// El token fixat a mà (tests, desktops) també val: es tracta com
		// l'admin, amb les arrels que li doni el config si en té.
		if !ok && s.Token != "" && !subtleCompare(s.Token, got) {
			u, ok = s.legacyAdmin(), true
		}
		if !ok {
			http.Error(w, `{"error":"cal token"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, u)))
	})
}

// legacyAdmin és el qui entra amb el token únic quan ningú no l'ha
// registrat a Users (tests, arrencades a mà).
func (s *Server) legacyAdmin() *User {
	if s.users != nil {
		return s.users.legacyUser
	}
	return &User{Name: "local", Admin: true, Tothom: true}
}

// usuari és el nom de qui fa la petició (buit en mode local).
// windUserName és el nom de la persona per als vents: el del compte si és un
// nom de debò. «local» (sense comptes) i el compte compartit no són noms, i
// un vent no ha de dir-li així a ningú.
func (s *Server) windUserName() string {
	if s == nil || s.user == nil || s.user.Tothom {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(s.user.Name)) {
	case "", "local", "tothom", "admin", "default", "user", "usuari":
		return ""
	}
	return s.user.Name
}

func (s *Server) usuari() string {
	if s == nil || s.user == nil {
		return ""
	}
	return s.user.Name
}

// userSkillsDirs són els directoris de skills propis de l'usuari de la
// sessió: users/<nom>/skills. Sense usuari, cap (les globals ja hi són).
func (s *Server) userSkillsDirs() []string {
	if s.user == nil || s.user.Tothom {
		return nil
	}
	dir := userStateDir(s.cfgPath, s.user.Name)
	return []string{filepath.Join(dir, "skills")}
}

// sessDir és la carpeta de converses de l'usuari d'aquesta sessió.
// Els principals compartits (mode local: cap usuari, o Tothom amb token
// únic) usen la carpeta compartida de sempre, perquè la conversa és la
// mateixa des de qualsevol client.
func (s *Server) sessDir() string {
	name := ""
	if s.user != nil && !s.user.Tothom {
		name = s.user.Name
	}
	return session.DirFor(name)
}

// handleLogin bescanvia usuari i contrasenya per un token de sessió.
//
// Els intents fallits es compten per adreça: una contrasenya de debò no es
// pot anar provant. La resposta d'error és sempre la mateixa, tant si el
// nom no existeix com si la contrasenya no hi és.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "cal POST", http.StatusMethodNotAllowed)
		return
	}
	if s.users == nil || !s.users.Actiu() {
		http.Error(w, `{"error":"aquest servidor no té usuaris: fes servir el token"}`, http.StatusBadRequest)
		return
	}
	var req struct {
		User     string `json:"user"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"cos invàlid"}`, http.StatusBadRequest)
		return
	}
	ip := clientIP(r)
	if !s.users.Permes(ip) {
		http.Error(w, `{"error":"massa intents fallits; espera uns minuts"}`, http.StatusTooManyRequests)
		return
	}
	tok, u, err := s.users.Login(req.User, req.Password)
	if err != nil {
		s.users.Fallit(ip)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	s.users.Encertat(ip)
	writeJSON(w, map[string]any{
		"token": tok, "user": u.Name, "roots": u.Arrels(), "admin": u.Admin,
	})
}

// handleLogout oblida el token de qui el demana.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	tok := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if s.users != nil {
		s.users.Logout(tok)
	}
	writeJSON(w, map[string]any{"ok": true})
}

// handleMe diu qui ets i on pots treballar (l'app ho fa servir per saber si
// ha de mostrar la pantalla d'entrada i quines carpetes oferir).
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u == nil {
		writeJSON(w, map[string]any{"local": true, "user": "", "roots": []string{}, "admin": true, "photo": s.profilePhotoURL()})
		return
	}
	quants := 0
	if s.users != nil {
		quants = len(s.users.Noms())
	}
	writeJSON(w, map[string]any{
		"user": u.Name, "roots": u.Arrels(), "admin": u.Admin,
		"home": u.Home, "usuaris": quants, "local": false, "photo": s.profilePhotoURL(),
	})
}

// clientIP treu l'adreça del client per al límit d'intents d'entrada.
//
// X-Forwarded-For només es creu si la connexió ve d'un proxy de la mateixa
// màquina (Caddy, nginx al davant), i aleshores se n'agafa l'última adreça:
// és la que hi ha afegit el proxy. Les anteriors les pot escriure qualsevol.
// Abans s'agafava la primera sempre: amb el servidor obert a internet, un
// atacant canviava aquella capçalera a cada intent i el límit no
// l'aturava mai.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return host
	}
	xf := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if xf == "" {
		return host
	}
	parts := strings.Split(xf, ",")
	if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
		return last
	}
	return host
}

// subtleCompare compara en temps constant (true = no coincideix).
func subtleCompare(want, got string) bool {
	if len(got) != len(want) {
		return true
	}
	bad := 0
	for i := range want {
		bad |= int(got[i]) ^ int(want[i])
	}
	return bad != 0
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// sse obre un stream SSE i retorna l'emissor (segur per a concurrència).
func sse(w http.ResponseWriter) func(ev string, v any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fl, _ := w.(http.Flusher)
	var mu sync.Mutex
	return func(ev string, v any) {
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev, b)
		if fl != nil {
			fl.Flush()
		}
	}
}

// sseWithHeartbeat manté la connexió oberta enviant un ping periòdic
// si el canal està en silenci (crucial durant la inferència de models locals i eines llargues).
func sseWithHeartbeat(w http.ResponseWriter, ctx context.Context, interval time.Duration) (func(ev string, v any), func()) {
	emit := sse(w)
	if interval <= 0 {
		interval = 15 * time.Second
	}
	hbCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				emit("ping", map[string]any{})
			}
		}
	}()
	return emit, cancel
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	conversation := r.URL.Query().Get("conversation") == "1"
	transcriptLimit := 50
	if conversation {
		transcriptLimit = 0
	}
	queued := s.queueHasActiveTurn()
	s.mu.Lock()
	p, role := s.roleRef()
	cwd := s.cwd
	roles := []string{}
	for _, n := range []string{"chat", "think", "code", "reviewer"} {
		if _, ok := s.cfg.Roles[n]; ok {
			roles = append(roles, n)
		}
	}
	out := map[string]any{
		"shared_chats": s.sharedMe() != "",
		"role":         roles, "current_role": s.role, "role_pinned": s.rolePinned, "mode": s.mode, "lang": s.cfg.Lang(),
		"model": role.Model, "provider": pName(p, role),
		"verify":     s.cfg.Verify.Mode,
		"agent_busy": queued || s.agentBusy || s.planRunning, "cwd": cwd, "project": projectName(cwd),
		"permissive":  s.permissive, // handleState ja té s.mu; no usar permissiveNow() aquí (deadlock)
		"auto_review": s.autoReview,
		// El que mostren els selectors (agent/access.go): ask|plan|act i,
		// per a Actua, ask|edits|full.
		"ui_mode": agent.UIMode(s.mode),
		"access":  agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()),
		// Permisos per eina del config (permissions.tools): la UI avisa quan
		// «Edicions automàtiques» no ho és perquè el config força edit: ask.
		"tool_perms": s.cfg.Permissions.Tools,
		"sandbox":    sandbox.Current(),
		// Estimació del context ocupat, per al mesurador de la UI (J4). El TUI
		// ho compta al client; la web no tenia res i pintava un percentatge
		// que no existia. context_window 0 = el rol no el declara.
		// El resum de compactació és el primer missatge de convo: ja hi
		// compta.
		"think":           s.thinkLevel(role),
		"think_options":   thinkOptionsFor(role.Model),
		"model_name":      modelDisplayName(role.Model),
		"think_effective": role.Think,
		"used_tokens":     max(llm.EstimateTokens(s.convo), int(s.lastPrompt.Load())),
		"context_window":  s.windowForState(role),
		// Transcript curt perquè canviar de pestanya no perdi l'historial
		// visible (abans switchTo buidava el fil i només deia "Sessió · id").
		"transcript":         transcriptView(s.convo, transcriptLimit),
		"transcript_version": fmt.Sprintf("%s:%d:%d", s.convoFile, s.currentRunID, len(s.convo)),
	}
	s.mu.Unlock()
	// Opening a conversation must not wait for Git processes or a busy disk.
	// Ordinary state refreshes still provide workspace metadata.
	if conversation {
		writeJSON(w, out)
		return
	}
	// Git pot haver d'esperar un procés o un disc ocupat. No mantenim el
	// mutex de la sessió mentre el consultem: l'agent ha de poder emetre
	// events i rebre cancel·lacions fins i tot durant aquesta lectura.
	branch := tools.GitBranch(cwd)
	out["branch"] = branch
	// Perquè la UI digui clarament on treballa: si és un repo git (una
	// branca buida pot ser HEAD separat) i si és un worktree aïllat de
	// gregal, amb el repo d'on surt.
	out["git"] = branch != "" || tools.InGitRepo(cwd)
	if wt := tools.WorktreeNameOf(cwd); wt != "" {
		out["worktree"] = wt
		out["worktree_repo"] = tools.WorktreeRepoOf(cwd)
	}
	writeJSON(w, out)
}

// handleHealth és una resposta petita i estable per descobrir el servei.
// Els clients la poden consultar abans de carregar l'estat de conversa i
// detectar un procés diferent encara que el port s'hagi reutilitzat.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "només GET", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	id := s.instanceID
	s.mu.Unlock()
	// products: els productes de fora registrats en aquest binari (["jocs"]
	// a Gregal Jocs). L'app Gregal Jocs no s'enganxa a un servidor sense.
	prods := []string{}
	for _, p := range products() {
		prods = append(prods, p.ID)
	}
	writeJSON(w, map[string]any{
		"status":      "ok",
		"protocol":    APIProtocol,
		"version":     BuildVersion,
		"instance_id": id,
		"products":    prods,
		// net: com arribar-hi des de fora i des de casa (l'app en tria una).
		"net": selfNet(),
		"capabilities": map[string]bool{
			"sessions":           true,
			"runs":               true,
			"events":             s.hub == nil || s.hub.eventError() == nil,
			"durable_events":     s.hub != nil && s.hub.eventError() == nil,
			"event_stream":       s.hub != nil && s.hub.eventError() == nil,
			"interactive_events": s.hub != nil && s.hub.eventError() == nil,
			"inline_completion":  true,
			"jobs":               s.jobs != nil,
			"mcp":                s.mcp != nil,
		},
	})
}

func pName(p config.Provider, r config.Role) string { return r.Provider }

// handleActive exposa la sessió que ocupa l'únic worker web. És només de
// lectura: reprendre-la mentre executa canviaria la conversa compartida.
func (s *Server) handleActive(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		writeJSON(w, map[string]any{"active": nil})
		return
	}
	out := *s.active
	out.Events = append([]liveEvent(nil), s.active.Events...)
	pending := make([]string, 0, len(s.approvals)+len(s.questions))
	for key := range s.approvals {
		pending = append(pending, key)
	}
	for key := range s.questions {
		pending = append(pending, key)
	}
	writeJSON(w, map[string]any{"active": out, "pending_interactions": pending})
}

// handleEvents retorna events persistents amb un cursor monotònic. El client
// pot fer polling amb after i continuar des d'on ho havia deixat després d'un
// reinici o una desconnexió de xarxa.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	after := uint64(0)
	if raw := strings.TrimSpace(r.URL.Query().Get("after")); raw != "" {
		if n, err := strconv.ParseUint(raw, 10, 64); err == nil {
			after = n
		} else {
			http.Error(w, "cursor invàlid", http.StatusBadRequest)
			return
		}
	}
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		} else {
			http.Error(w, "límit invàlid", http.StatusBadRequest)
			return
		}
	}
	if limit < 1 || limit > 500 {
		http.Error(w, "límit fora de rang", http.StatusBadRequest)
		return
	}
	if s.hub == nil || s.hub.eventError() != nil {
		http.Error(w, "registre d'events no disponible", http.StatusServiceUnavailable)
		return
	}
	scope := strings.TrimSpace(r.URL.Query().Get("session"))
	if scope == "" {
		// L'id curt (el que coneix el client), no la clau interna: la d'un
		// compte porta el hash del nom davant (72 caràcters) i no passava
		// sessIDRe, i keyFor l'hauria prefixat dos cops.
		scope = s.wireID()
	}
	if scope != "" && !sessIDRe.MatchString(scope) {
		http.Error(w, "sessió invàlida", http.StatusBadRequest)
		return
	}
	// Els usuaris tenen una clau interna prefijada (`nom-id`), però el fil
	// HTTP només coneix l'id curt que envia al client.
	if s.hub != nil {
		scope = s.hub.keyFor(s.user, scope)
	}
	if userWideScope(r) {
		scope = ""
	}
	var got []events.Event
	var err error
	if raw := r.URL.Query().Get("run_id"); raw != "" {
		runID, parseErr := strconv.Atoi(raw)
		if parseErr != nil || runID <= 0 {
			http.Error(w, "torn invàlid", http.StatusBadRequest)
			return
		}
		got, err = s.hub.eventStore.AfterRun(after, limit, runID, s.usuari(), scope)
	} else {
		got, err = s.hub.eventStore.AfterScope(after, limit, s.usuari(), scope)
	}
	if err != nil {
		http.Error(w, "no es poden llegir els events", http.StatusInternalServerError)
		return
	}
	next := after
	if len(got) > 0 {
		next = got[len(got)-1].ID
	}
	// El cursor avança amb tot el llegit, encara que el filtre de tipus
	// n'amagui una part: el client no torna a demanar el mateix tros.
	got = filterEventKinds(got, eventKinds(r))
	writeJSON(w, map[string]any{"events": got, "cursor": after, "next": next})
}

const (
	// El registre és append-only i no té un canal de notificació propi: el
	// stream consulta periòdicament el cursor. És prou curt per a una UI en
	// viu sense mantenir un goroutine per cada append.
	durableEventsPollInterval      = 100 * time.Millisecond
	durableEventsHeartbeatInterval = 15 * time.Second
)

// handleEventsStream és la variant SSE durable d'handleEvents. Primer
// reprodueix tots els events posteriors al cursor i després espera els nous;
// si la connexió cau, el client pot reconnectar amb l'últim id SSE o amb
// ?after= i no perd ni duplica cap event del registre.
//
// El middleware requireUser embolcalla el mux sencer, de manera que aquesta
// ruta té exactament la mateixa autenticació que /api/v2/events.
func (s *Server) handleEventsStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "només GET", http.StatusMethodNotAllowed)
		return
	}

	after, err := eventCursor(r)
	if err != nil {
		http.Error(w, "cursor invàlid", http.StatusBadRequest)
		return
	}
	limit, err := eventLimit(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.hub == nil || s.hub.eventError() != nil {
		http.Error(w, "registre d'events no disponible", http.StatusServiceUnavailable)
		return
	}
	scope, err := eventScope(s, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	kinds := eventKinds(r)

	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE no disponible", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Connection", "keep-alive")
	// Evita que proxies que entenen aquesta capçalera bufferitzin el stream.
	w.Header().Set("X-Accel-Buffering", "no")
	// Indica al client quan pot provar la reconnexió automàtica si el procés
	// tanca la connexió. El cursor real sempre és l'id de cada event.
	if _, err := fmt.Fprint(w, "retry: 1000\n\n"); err != nil {
		return
	}
	fl.Flush()

	poll := time.NewTicker(durableEventsPollInterval)
	defer poll.Stop()
	heartbeat := time.NewTicker(durableEventsHeartbeatInterval)
	defer heartbeat.Stop()

	for {
		got, err := s.hub.eventStore.AfterScope(after, limit, s.usuari(), scope)
		if err != nil {
			// Un error de lectura posterior a les capçaleres no es pot convertir
			// en un status HTTP; un event SSE explícit permet al client tancar i
			// reprendre o mostrar el problema.
			_ = writeEventSSE(w, fl, events.Event{Kind: "error", Text: "no es poden llegir els events"})
			return
		}
		for _, e := range got {
			if kinds == nil || kinds[e.Kind] {
				if err := writeEventSSE(w, fl, e); err != nil {
					return
				}
			}
			after = e.ID
		}
		if len(got) > 0 {
			continue
		}

		select {
		case <-r.Context().Done():
			return
		case <-poll.C:
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

// eventCursor accepta ?after= com a opció explícita i Last-Event-ID com a
// fallback estàndard d'SSE. Un ?after= buit conserva el comportament de
// començar des de zero; només un valor no buit invàlid és un error.
func eventCursor(r *http.Request) (uint64, error) {
	raw, present := r.URL.Query()["after"]
	value := ""
	if present && len(raw) > 0 {
		value = strings.TrimSpace(raw[0])
	} else {
		value = strings.TrimSpace(r.Header.Get("Last-Event-ID"))
	}
	if value == "" {
		return 0, nil
	}
	return strconv.ParseUint(value, 10, 64)
}

func eventLimit(r *http.Request) (int, error) {
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return 0, errors.New("límit invàlid")
		}
		limit = n
	}
	if limit < 1 || limit > 500 {
		return 0, errors.New("límit fora de rang")
	}
	return limit, nil
}

func eventScope(s *Server, r *http.Request) (string, error) {
	scope := strings.TrimSpace(r.URL.Query().Get("session"))
	if scope == "" {
		// L'id curt (el que coneix el client), no la clau interna: la d'un
		// compte porta el hash del nom davant (72 caràcters) i no passava
		// sessIDRe, i keyFor l'hauria prefixat dos cops.
		scope = s.wireID()
	}
	if scope != "" && !sessIDRe.MatchString(scope) {
		return "", errors.New("sessió invàlida")
	}
	if s.hub != nil {
		scope = s.hub.keyFor(s.user, scope)
	}
	if userWideScope(r) {
		return "", nil
	}
	return scope, nil
}

// userWideScope: ?scope=user llegeix tots els events del compte, no només
// els d'una sessió. És el que fa servir l'app per a les novetats (B7), que
// no pertanyen a cap pestanya. El filtre per usuari continua igual.
func userWideScope(r *http.Request) bool {
	return strings.TrimSpace(r.URL.Query().Get("scope")) == "user"
}

// eventKinds llegeix ?kinds=a,b. Nil vol dir tots.
func eventKinds(r *http.Request) map[string]bool {
	raw := strings.TrimSpace(r.URL.Query().Get("kinds"))
	if raw == "" {
		return nil
	}
	out := map[string]bool{}
	for _, k := range strings.Split(raw, ",") {
		if k = strings.TrimSpace(k); k != "" {
			out[k] = true
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func filterEventKinds(in []events.Event, kinds map[string]bool) []events.Event {
	if kinds == nil {
		return in
	}
	out := make([]events.Event, 0, len(in))
	for _, e := range in {
		if kinds[e.Kind] {
			out = append(out, e)
		}
	}
	return out
}

func writeEventSSE(w http.ResponseWriter, fl http.Flusher, e events.Event) error {
	kind := strings.TrimSpace(e.Kind)
	if kind == "" {
		kind = "message"
	}
	// Els kinds actuals són constants del backend; no permetem igualment que
	// una dada futura injecti capçalera SSE amb un salt de línia.
	kind = strings.NewReplacer("\r", "", "\n", "").Replace(kind)
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", e.ID, kind, b); err != nil {
		return err
	}
	fl.Flush()
	return nil
}

// appendRunEvent deixa al registre durable el cicle de vida del torn
// (encuat, iniciat, fi): qualsevol client amb el cursor el llegeix, i si el
// procés moren els events ja escrits no es perden.
func (s *Server) appendRunEvent(run runs.Run, kind, text string) {
	_ = s.Hub().appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: kind, Text: text,
	})
}

// CloseOrphanRuns tanca al registre els torns que un procés anterior va
// deixar a mitges (el van matar abans d'acabar). La cua és en memòria i no
// els reprendrà mai: sense un run_failed, el client que els seguia (el
// mòbil, la web en reconnectar) esperava el final per sempre. Només l'ha de
// cridar qui té el lock del servei, perquè no hi ha cap altre procés viu
// que pugui estar executant-los.
func (s *Server) CloseOrphanRuns() int {
	h := s.Hub()
	if h.eventStore == nil {
		return 0
	}
	orphans := h.eventStore.Unfinished()
	for _, e := range orphans {
		_ = h.appendEvent(events.Event{
			SessionID: e.SessionID, User: e.User, RunID: e.RunID, Kind: "run_failed",
			Text: "torn fallit: interrupted, the server restarted before it finished",
		})
	}
	return len(orphans)
}

// watchRun tanca el cicle de vida al registre: quan la cua acaba el torn hi
// deixa el resultat. Un torn que mai no arriba a executar-se (cancel·lat en
// cua) també queda tancat: el watcher no depèn de l'executor.
func (s *Server) watchRun(run runs.Run) {
	q := s.Hub().Queue()
	go func() {
		// Done sempre es tanca: la cua tanca el canal a la fi de cada
		// execució, i un ID desconegut retorna un canal ja tancat.
		<-q.Done(run.ID)
		fin, ok := q.Get(run.ID)
		if !ok {
			return
		}
		kind, text := "run_completed", "torn completat"
		switch fin.State {
		case runs.WaitingUser:
			// Aparcat esperant una decisió: no ha acabat. Qui el reprengui
			// tornarà a cridar watchRun.
			s.appendRunEvent(fin, events.RunWaitingUser, "esperant una decisió")
			return
		case runs.WaitingComputer:
			// Aparcat esperant que l'ordinador arrenqui (B6): qui el reprengui
			// tornarà a cridar watchRun.
			s.appendRunEvent(fin, events.RunWaitingComputer, "esperant l'ordinador")
			return
		case runs.Failed:
			kind, text = "run_failed", "torn fallit: "+fin.Err
		case runs.Cancelled:
			kind, text = "run_cancelled", "torn cancel·lat"
		}
		s.appendRunEvent(fin, kind, text)
		if kind == "run_failed" || kind == "run_cancelled" {
			s.recoverLiveSessionRun(run.ID)
		}
	}()
}

// runOwned comprova que el torn demanat pertany a aquesta sessió. La clau
// de sessió ja incorpora l'usuari: ningú no pot veure ni cancel·lar els
// torns d'un altre.
func (s *Server) runOwned(id int64) (runs.Run, bool) {
	run, ok := s.Hub().Queue().Get(id)
	if !ok {
		// Un torn aparcat d'abans d'un reinici: la cua no el coneix, però
		// la decisió que espera sí.
		return s.parkedDecisionRun(id)
	}
	if run.Session != s.id {
		return runs.Run{}, false
	}
	return run, true
}

// handleV2Runs reparteix el recurs de col·lecció: POST encua, GET llista.
func (s *Server) handleV2Runs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleV2RunCreate(w, r)
	case http.MethodGet:
		s.handleV2RunList(w, r)
	default:
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
	}
}

// handleV2Run reparteix el recurs individual (GET consulta l'estat).
func (s *Server) handleV2Run(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	s.handleV2RunGet(w, r)
}

// handleV2RunCreate encua un torn per a la sessió i torna l'execució
// (202). Amb clau d'idempotència, reenviar el mateix missatge retorna
// l'execució ja existent (200) en comptes de crear-ne una altra.
func (s *Server) handleV2RunCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Task           string   `json:"task"`
		Images         []string `json:"images"`
		Mode           string   `json:"mode"`
		IdempotencyKey string   `json:"idempotency_key"`
		// Workspace és el directori on ha de córrer el torn (el del client
		// que delega). Buit = el de la sessió, com abans.
		Workspace string `json:"workspace"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Task) == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "tasca buida"})
		return
	}
	if len(req.Images) > 3 {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "màxim 3 imatges per torn"})
		return
	}
	s.mu.Lock()
	gated := s.gated
	s.mu.Unlock()
	if gated {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		w.Write([]byte(`{"gated":true,"error":"torn bloquejat: el revisor ha dit CAL REVISAR. Aprova'l o comença de nou."}`))
		return
	}
	imgs := make([]string, 0, len(req.Images))
	for i, u := range req.Images {
		n, err := tools.NormalizeDataURL(u, fmt.Sprintf("imatge %d", i+1))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		imgs = append(imgs, n)
	}
	// El client delegat (TUI) treballa en un altre directori que la sessió
	// del servei: sense això el torn actuaria al projecte equivocat.
	ws, code, msg := s.resolveWorkspace(req.Workspace)
	if code != 0 {
		w.WriteHeader(code)
		writeJSON(w, map[string]string{"error": msg})
		return
	}
	exec := s.turnExecutor(turnOpts{
		task: strings.TrimSpace(req.Task), imgs: imgs, mode: req.Mode,
		workspace: ws,
		emit:      func(event string, value any) { s.recordActive(event, value) },
	})
	cursor := uint64(0)
	if s.hub != nil && s.hub.eventStore != nil {
		cursor = s.hub.eventStore.Cursor()
	}
	run, existing, err := s.Hub().Queue().Submit(exec, runs.Run{
		Session: s.id, Workspace: runs.WorkspaceKey(ws),
		Priority: runs.PriorityInteractive, Key: req.IdempotencyKey,
	})
	if err != nil {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	if existing {
		writeJSON(w, map[string]any{"run": run, "cursor": 0})
		return
	}
	s.appendRunEvent(run, "run_queued", "torn encuat")
	s.watchRun(run)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	writeJSON(w, map[string]any{"run": run, "cursor": cursor})
}

// resolveWorkspace valida el workspace demanat per a un torn: buit = el de
// la sessió; si no, ha de ser absolut, existir com a directori i passar el
// guard de l'usuari. Torna el codi HTTP i el missatge quan no val (0 = bé).
func (s *Server) resolveWorkspace(req string) (string, int, string) {
	ws := strings.TrimSpace(req)
	if ws == "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.cwd, 0, ""
	}
	if !filepath.IsAbs(ws) {
		return "", http.StatusBadRequest, "workspace relatiu: cal ruta absoluta"
	}
	ws = filepath.Clean(ws)
	fi, err := os.Stat(ws)
	if err != nil || !fi.IsDir() {
		return "", http.StatusBadRequest, "workspace inexistent"
	}
	// El guard no filtra què hi ha a fora: el missatge és genèric a posta.
	if err := s.user.Allow(ws); err != nil {
		return "", http.StatusForbidden, err.Error()
	}
	return ws, 0, ""
}

// handleV2RunList torna les execucions de la sessió, de més nova a més vella.
func (s *Server) handleV2RunList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"runs": s.Hub().Queue().ListSession(s.id)})
}

// handleV2RunGet torna l'estat d'una execució de la sessió.
func (s *Server) handleV2RunGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invàlid", http.StatusBadRequest)
		return
	}
	run, ok := s.runOwned(id)
	if !ok {
		http.Error(w, "execució desconeguda", http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{"run": run})
}

// handleV2RunCancel cancel·la una execució identificada: en cua no s'executa
// mai; en marxa talla el context de l'executor.
func (s *Server) handleV2RunCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invàlid", http.StatusBadRequest)
		return
	}
	run, ok := s.runOwned(id)
	if !ok {
		http.Error(w, "execució desconeguda", http.StatusNotFound)
		return
	}
	cancelled := s.Hub().Queue().Cancel(id)
	if cancelled && run.State.Waiting() {
		// Aparcat: cap executor no tancarà el cicle. Les decisions que
		// esperava ja no tindran efecte.
		s.appendRunEvent(run, "run_cancelled", "torn cancel·lat")
		if run.State == runs.WaitingUser {
			s.cancelParkedDecisions(id)
		} else {
			forgetComputerWait(id)
		}
	}
	writeJSON(w, map[string]any{"ok": true, "cancelled": cancelled})
}

func (s *Server) recordActive(event string, value any) {
	if event == "token" {
		chunk, _ := value.(map[string]string)
		s.mu.Lock()
		if s.active != nil {
			firstChunk := s.tokenBuf == ""
			s.tokenBuf += chunk["text"]
			// El primer fragment surt de seguida: si el model s'atura un instant
			// després, no podem esperar un altre token per buidar el buffer.
			// Després agrupem les escriptures per no saturar registre i SSE.
			if firstChunk || len(s.tokenBuf) >= 512 || time.Since(s.tokenAt) >= 180*time.Millisecond {
				s.flushTokensLocked()
			}
		}
		s.mu.Unlock()
		return
	}
	if event == "progress" {
		s.recordProgress(value)
		return
	}
	b, _ := json.Marshal(value)
	var data map[string]string
	_ = json.Unmarshal(b, &data)
	text := ""
	kind := "activity"
	switch event {
	case "thinking":
		text = "💭 " + data["text"]
	case "delegate":
		kind = "delegate"
		text = data["status"] + ": " + data["task"]
	case "tool_call":
		text = "🔧 " + data["name"]
	case "tool_result":
		text = "↳ " + data["name"] + ": " + data["output"]
	case "blocked":
		text = "⛔️ " + data["reason"]
	case "review":
		text = "reviewer " + data["decision"] + ": " + data["name"] + " - " + data["reason"]
	case "verify":
		text = "✅ " + data["verdict"] + " " + data["detail"]
	case "assistant":
		kind, text = "text", data["text"]
	case "error":
		kind, text = "error", "⚠️ "+data["message"]
	case "done":
		kind, text = "done", data["reply"]
		if text == "" {
			text = "torn completat"
		}
	case "backlog_item":
		// La tasca sencera va al payload; al text, la nota d'una línia.
		kind = event
		if m, ok := value.(map[string]any); ok {
			text, _ = m["note"].(string)
		}
	default:
		kind = event
		text = data["text"]
		if text == "" {
			text = data["message"]
		}
		if text == "" {
			text = data["name"]
		}
		if text == "" {
			text = strings.TrimSpace(string(b))
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	// Les entrades d'activitat són resums. El text de l'assistent i la
	// resposta final han d'arribar sencers al transcript durable del desktop.
	if kind != "text" && kind != "done" && len([]rune(text)) > 900 {
		text = string([]rune(text)[:900]) + "…"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return
	}
	s.flushTokensLocked()
	// Els carrils i relleus de la sala són per a la sala i la repetició:
	// a la llista d'activitat de /api/active serien soroll.
	if event != "lane" && event != "handoff" {
		s.active.Events = append(s.active.Events, liveEvent{Kind: kind, Text: text})
		if len(s.active.Events) > 80 {
			s.active.Events = s.active.Events[len(s.active.Events)-80:]
		}
	}
	// Escrivim dins el mateix bloqueig de sessió perquè l'event queda lligat
	// al run que encara és visible a /api/active.
	runID := s.active.ID
	// Al registre durable, les eines i el text de treball conserven el seu
	// nom: la web (app/runs.js) hi pinta les targetes d'eina i hi tanca la
	// bombolla de cada pas. /api/active continua veient "activity".
	durable := kind
	switch event {
	case "thinking", "tool_call", "tool_result", "blocked", "review":
		durable = event
	}
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: runID, Kind: durable, Text: text,
		Payload: interactiveEventPayload(event, value),
	})
}

// recordProgress grava l'event `progress` (senyal de vida del torn) al
// registre durable amb el payload estructurat, perquè /api/v2/events i el
// seu stream el lliurin. No s'afegeix a la llista d'activitat de
// /api/active (80 entrades): allà només queda l'últim, a Progress. Hi
// arriben els canvis de fase i, durant una crida al model, com a molt una
// actualització cada intervalProgres (progres.go).
func (s *Server) recordProgress(value any) {
	payload := interactiveEventPayload("progress", value)
	if payload == nil {
		return
	}
	var snap map[string]string
	if err := json.Unmarshal(payload, &snap); err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return
	}
	s.active.Progress = snap
	// El text en viu pendent va abans: el registre conserva l'ordre real.
	s.flushTokensLocked()
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: s.active.ID,
		Kind: "progress", Text: textProgres(snap), Payload: payload,
	})
}

// flushTokensLocked envia un fragment de text en viu sense convertir cada
// token en una transacció del registre durable. Cal tenir s.mu.
func (s *Server) flushTokensLocked() {
	if s.active == nil || s.tokenBuf == "" {
		return
	}
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: s.active.ID,
		Kind: "token", Text: s.tokenBuf,
	})
	s.tokenBuf = ""
	s.tokenAt = time.Now()
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "missatge buit", 400)
		return
	}
	// Via ràpida també en mode objectiu: un "hola" no necessita el model.
	// Un «ok» a mitja conversa és una resposta, no cortesia (SmallTalkFor).
	if reply, ok := s.smallTalk(req.Message); ok {
		task := strings.TrimSpace(req.Message)
		s.mu.Lock()
		s.convo = append(s.convo, llm.Message{Role: "user", Content: task})
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
		tools.Active.MarkConvoFor(s.id, len(s.convo))
		s.mu.Unlock()
		emit := sse(w)
		emit("assistant", map[string]string{"text": reply})
		emit("done", map[string]string{"reply": reply})
		s.autosave()
		return
	}
	// Tot mode que promet eines passa per l'agent (mateix motiu que al TUI):
	// chat i consulta anaven per ChatStream, sense `tools`, amb un prompt que
	// deia "POTS llegir": DeepSeek escrivia la crida en DSML com a text. La
	// política de l'agent ja hi denega escriure. Només goal es queda parlant.
	s.mu.Lock()
	mode := s.mode
	s.mu.Unlock()
	if mode != agent.ModeGoal {
		body, _ := json.Marshal(map[string]string{"task": req.Message})
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.handleAgent(w, r)
		return
	}
	runCtx, endRun := s.runContext()
	defer endRun()
	emit, stopHeartbeat := sseWithHeartbeat(w, runCtx, 15*time.Second)
	defer stopHeartbeat()
	s.mu.Lock()
	roleName := s.role
	s.mu.Unlock()
	if selection, unavailable := s.refreshModelAvailability(roleName); unavailable {
		fallback := s.cfg.Roles[roleName]
		emit("status", map[string]string{"message": fmt.Sprintf(s.tr("Model %s no està disponible; faré servir %s/%s.", "Model %s is unavailable; using %s/%s instead."), selection, fallback.Provider, fallback.Model)})
	}
	s.mu.Lock()
	pComp, roleComp := s.roleRefFor(roleName)
	s.mu.Unlock()
	s.compactaSiCal(r.Context(), pComp, roleComp, emit)
	s.mu.Lock()
	content := s.expandMentions(req.Message, s.cwd)
	s.convo = append(s.convo, llm.Message{Role: "user", Content: content})
	p, role := s.roleRefFor(roleName)
	hist := append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(runCtx, 900*time.Second)
	defer cancel()
	ctx = llm.WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) {
		emit("status", map[string]string{"message": llm.RetryNote(attempt, total, wait, err)})
	})
	reply, err := s.client.ChatStream(ctx, p.BaseURL, p.APIKey, role.Model, hist, role.Temperature, role.MaxTokens,
		func(tok string) { emit("token", map[string]string{"text": tok}) }, nil)
	if err != nil {
		if exceeded, actualCtx := agent.ParseContextExceeded(err); exceeded {
			s.mu.Lock()
			if actualCtx > 0 {
				agent.LearnWindow(p.BaseURL, role.Model, actualCtx)
				role.ContextWindow = actualCtx
				unlockCfg := bloquejaConfig(s.cfg)
				if rcfg, ok := s.cfg.Roles[s.role]; ok {
					rcfg.ContextWindow = actualCtx
					s.cfg.Roles = ambClau(s.cfg.Roles, s.role, rcfg)
				}
				unlockCfg()
			}
			if len(s.convo) > 4 {
				abans := len(s.convo)
				s.convo = agent.TrimKeep(s.convo, 4)
				hist = append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
				s.mu.Unlock()
				emit("compact", map[string]int{"abans": abans, "despres": len(s.convo)})
				ctx2, cancel2 := context.WithTimeout(runCtx, 900*time.Second)
				defer cancel2()
				reply, err = s.client.ChatStream(ctx2, p.BaseURL, p.APIKey, role.Model, hist, role.Temperature, role.MaxTokens,
					func(tok string) { emit("token", map[string]string{"text": tok}) }, nil)
			} else {
				s.mu.Unlock()
			}
		}
	}
	if err != nil {
		emit("error", map[string]string{"message": s.keylessHint(p, role.Provider, err.Error())})
		return
	}
	s.mu.Lock()
	if strings.TrimSpace(reply) != "" {
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
	}
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	mode = s.mode
	s.mu.Unlock()
	if mode == agent.ModeGoal {
		s.emitGoal(emit, reply)
	}
	emit("done", map[string]string{"reply": reply})
	s.autosave()
	if s.autoVerify() {
		s.emitVerify(emit, s.cwd)
	}
}

type parallelWebResult struct {
	Role     string `json:"role"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Reply    string `json:"reply,omitempty"`
	Error    string `json:"error,omitempty"`
}

func parallelRoleNamesWeb(cfg *config.Config, active string) []string {
	order := []string{active, "chat", "think", "reviewer", "code"}
	seenTarget, seenRole := map[string]bool{}, map[string]bool{}
	var out []string
	for _, name := range order {
		if name == "" || seenRole[name] {
			continue
		}
		r, ok := cfg.Roles[name]
		if !ok || strings.TrimSpace(r.Model) == "" {
			continue
		}
		seenRole[name] = true
		key := r.Provider + "\x00" + r.Model
		if seenTarget[key] {
			continue
		}
		seenTarget[key] = true
		out = append(out, name)
		if len(out) == 4 {
			break
		}
	}
	return out
}

// handleParallel compara explícitament els rols configurats. No s'activa en
// un torn normal: així el cloud només es factura quan l'usuari ho demana.
func (s *Server) handleParallel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "missatge buit", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if s.agentBusy {
		s.mu.Unlock()
		http.Error(w, "ja hi ha una feina en marxa", http.StatusConflict)
		return
	}
	s.agentBusy = true
	active := s.role
	hist := append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
	hist = append(hist, llm.Message{Role: "user", Content: strings.TrimSpace(req.Message)})
	names := parallelRoleNamesWeb(s.cfg, active)
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.agentBusy = false
		s.mu.Unlock()
	}()
	if len(names) < 2 {
		http.Error(w, "calen almenys dos rols amb models diferents", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 900*time.Second)
	defer cancel()
	results := make([]parallelWebResult, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			r := cfg.Roles[name]
			result := parallelWebResult{Role: name, Provider: r.Provider, Model: r.Model}
			p, ok := cfg.Providers[r.Provider]
			if !ok {
				result.Error = "provider desconegut: " + r.Provider
				results[i] = result
				return
			}
			answer, _, err := client.ChatFO(ctx, cfg.PrimTarget(p, r), cfg.FallbackTarget(r), hist, r.Temperature, r.MaxTokens, nil)
			if err != nil {
				result.Error = err.Error()
			} else {
				result.Reply = strings.TrimSpace(answer)
			}
			results[i] = result
		}(i, name)
	}
	wg.Wait()
	var combined strings.Builder
	for _, result := range results {
		if result.Error != "" {
			fmt.Fprintf(&combined, "%s (%s/%s): ERROR: %s\n\n", result.Role, result.Provider, result.Model, result.Error)
		} else {
			fmt.Fprintf(&combined, "%s (%s/%s):\n%s\n\n", result.Role, result.Provider, result.Model, result.Reply)
		}
	}
	s.mu.Lock()
	s.convo = append(s.convo, llm.Message{Role: "user", Content: strings.TrimSpace(req.Message)}, llm.Message{Role: "assistant", Content: strings.TrimSpace(combined.String())})
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	s.mu.Unlock()
	writeJSON(w, map[string]any{"results": results})
}

// mentionRe accepta rutes absolutes de Windows (C:\…): el ":" i la "\" hi
// són permesos; els signes de puntuació finals es treuen després.
//
// La primera alternativa és @"amb cometes": sense això, una ruta amb
// espais —que a Windows són la norma, no l'excepció— es tallava al primer
// espai i l'agent deia que el fitxer no existia.
var mentionRe = regexp.MustCompile(`@"([^"]+)"|@([A-Za-z0-9_./~\\:-][^\s,;'"]*)`)

// reAsset casa amb els src/href="/app/…" del HTML per versionar-los amb
// ?fgv=<hash del build> a l'hora de servir la pàgina (vegeu "/" handler).
var reAsset = regexp.MustCompile(`((?:src|href)="(/app/[^"?]+))`)

// reImportAbs versiona els imports amb ruta absoluta dels <script type="module">
// inline de la pàgina: import '/app/runs.js' → import '/app/runs.js?fgv=<hash>'.
var reImportAbs = regexp.MustCompile(`((?:import|from)\s+['"])(/app/[^'"?;]+\.js)`)

// reImport versiona els imports de mòduls relatius dins el JS servit:
// import './prefs.js' → import './prefs.js?fgv=<hash>'. Sense això la
// vora podia servir el mòdul importat vell sota el pare nou.
var reImport = regexp.MustCompile(`((?:import|from)\s+['"])(\.{1,2}/[^'"?]+\.js)`)

// refDeMencio treu la ruta de qualsevol de les dues formes.
func refDeMencio(m []string) string {
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// expandMentions adjunta fins a 200 línies per @fitxer (com el TUI).
func (s *Server) expandMentions(text, base string) string {
	var extra []string
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		ref := strings.TrimRight(refDeMencio(m), ".,;:")
		path := ref
		if strings.HasPrefix(path, "~") {
			if home, err := os.UserHomeDir(); err == nil {
				cleanHome := strings.TrimPrefix(path[1:], "/")
				cleanHome = strings.TrimPrefix(cleanHome, "\\")
				path = filepath.Join(home, filepath.FromSlash(cleanHome))
			}
		} else if !tools.IsRooted(path) && !filepath.IsAbs(path) {
			path = filepath.Join(base, ref)
		}
		var raw string
		var err error
		if tools.OfficeKind(path) != "" {
			// Un .docx/.xlsx/.pptx adjunt és el seu text, no el zip (com al TUI).
			raw, err = tools.OfficeRead(path)
		} else if tools.IsPDF(path) {
			// Un PDF és el seu text per pàgines; si és llarg, el model en
			// llegeix la resta (i les pàgines escanejades) amb pdf_read.
			raw, err = tools.PdfText(path)
			if len(raw) > 20000 {
				raw = raw[:20000] + "\n… (retallat: llegeix la resta amb pdf_read pages=\"N-M\")"
			}
		} else {
			raw, err = tools.Read(path, 1, 200)
		}
		if err != nil {
			extra = append(extra, fmt.Sprintf("[@%s: %s]", ref, err.Error()))
			continue
		}
		extra = append(extra, fmt.Sprintf("[@%s]\n%s", ref, raw))
	}
	if len(extra) == 0 {
		return text
	}
	return text + "\n\n" + strings.Join(extra, "\n\n")
}

// --- providers (mateixa lògica que /provider del TUI, via UI) ---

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
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func (s *Server) sysPrompt() string { return s.sysPromptAmb(s.mode, s.cwd) }

// sysPromptAmb és el system prompt per a un mode concret (un torn pot
// anar més restringit que la sessió: vegeu handleAgent). Rep el workspace
// efectiu del torn perquè el model vegi el projecte on realment treballa,
// no el de la sessió quan un client delega des d'un altre directori.
//
// El prompt queda congelat a la sessió (s.prefix): el resum de compactació
// viu a la conversa i els canvis de memòria o skills arriben com a nota
// amb la tasca següent (sysPromptNovetats), perquè el prefix que reaprofita
// la caché del model no canviï d'un torn a l'altre.
func (s *Server) sysPromptAmb(mode, workspace string) string {
	base, ctxProj, build := s.sysPromptParts(mode, workspace)
	return s.prefix.Sys(base, ctxProj, build)
}

// sysPromptNovetats és la nota per a la tasca nova si la memòria, les
// skills o el coneixement del projecte han canviat ("" si no).
func (s *Server) sysPromptNovetats(mode, workspace string) string {
	base, ctxProj, _ := s.sysPromptParts(mode, workspace)
	return s.prefix.Novetats(base, ctxProj)
}

// sysPromptParts separa el system prompt en la part que depèn del mode i
// del workspace (base), la dels fitxers del projecte (ctxProj) i com es
// munta.
func (s *Server) sysPromptParts(mode, workspace string) (base, ctxProj string, build func(string) string) {
	prompt := agent.AmbOwnership(agent.PromptForModel(s.cfg.SystemPrompt(), mode, s.cfg.CompactCode()), s.cfg, mode)
	project := filepath.Base(filepath.Clean(workspace))
	fets := fmt.Sprintf(`WORKSPACE FACTS (authoritative, do not infer them):
- Working directory: %q
- Current project: %q
- You have no implicit list of files, folders or other projects.

Do not invent project names, files, results or content. If you are asked
what is in the project, check it first with the available tools
(glob/read/grep) and cite what you checked. In chat mode, if you cannot
inspect the disk, say explicitly that you cannot know instead of making it up.`, workspace, project)
	// Les regles de gràfics (~2,3 KB) només van fixes al system del xat; a
	// la resta de modes arriben amb la tasca quan parla de gràfics
	// (plotNoteFor), perquè no inflin cada torn de codi.
	plot := ""
	if plotInSystem(mode) {
		plot = strings.TrimPrefix(plotPrompt, "\n\n")
	}
	// La comparació en fitxes és curta i va a tots els modes, com als vents:
	// el model ha de saber que la té abans que li demanin comparar.
	compare := "The Gregal web, desktop and Android chat render comparison cards: one short sentence, the fence, a NEW line with one JSON object, the closing fence. " + companion.CompareGuide
	// Fets i memòria del projecte van abans de la directiva d'idioma, que
	// ha de tancar el prompt (agent.AmbContext).
	build = func(c string) string { return agent.AmbContext(prompt, plot, compare, fets, c) }
	return prompt + "\x00" + plot + "\x00" + compare + "\x00" + fets, agent.ContextProjecteExtra(workspace, s.id, s.userSkillsDirs()...), build
}

// compactaSiCal resumeix la conversa quan l'estimació passa del llindar de
// la finestra i deixa només els darrers missatges. Es crida abans de cada
// torn: així el torn que ve ja hi cap, en comptes d'assabentar-nos que no
// hi cabia quan el model retalla o peta.
//
// Cal cridar-la SENSE el mutex: fa una crida al model. Si el resum falla no
// passa res —continuem amb la conversa llarga—, perquè quedar-se sense
// resum és molest i perdre el torn ho és molt més.
func (s *Server) compactaSiCal(ctx context.Context, p config.Provider, role config.Role, emet func(string, any)) {
	s.mu.Lock()
	convo := append([]llm.Message(nil), s.convo...)
	sys := s.sysPrompt()
	s.mu.Unlock()
	hist := append([]llm.Message{{Role: "system", Content: sys}}, convo...)
	if !agent.NeedsCompact(agent.EstimaCalibrat(role.Model, hist), agent.Budget(s.cfg, role)) {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 900*time.Second)
	defer cancel()
	// El resum anterior ja és el primer missatge de convo (MissatgeResum):
	// el nou l'incorpora.
	font := append([]llm.Message(nil), convo...)
	resum, err := agent.Summarize(cctx, s.client, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), font, s.cfg.Lang())
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// El torn està serialitzat, però si mentrestant la conversa s'ha
	// escurçat (un rewind) no la retallem més: el resum ja no la descriu.
	if len(s.convo) < len(convo) {
		return
	}
	abans := len(s.convo)
	// El resum nou ja incorpora l'anterior. Substituir-lo manté el prompt
	// acotat al llarg de centenars de tasques i en reprendre sessions.
	// 16.000 runes: hi cap un resum sencer de summarizeMaxTokens (4.096).
	if r := []rune(resum); len(r) > 16000 {
		resum = "[oldest part of the summary truncated]\n" + string(r[len(r)-16000:])
	}
	s.compacted = resum
	// Resum al davant com a missatge marcat i la cua sense mapes vells
	// (tots de cop: la compactació ja reescriu el principi), i el system
	// es refà amb el context del projecte d'ara.
	s.convo = agent.CompactaConvo(s.convo, resum, 4)
	s.lastPrompt.Store(0)
	s.prefix.Reset()
	if emet != nil {
		emet("compact", map[string]int{"abans": abans, "despres": len(s.convo)})
	}
}

func (s *Server) autoVerify() bool {
	return s.cfg.Verify.Mode == "auto" || s.cfg.Verify.Mode == "both" || s.cfg.Verify.Mode == "strict"
}

func (s *Server) transcriptTail(n int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	msgs := s.convo
	if len(msgs) > n {
		msgs = msgs[len(msgs)-n:]
	}
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Role + ": " + m.Content + "\n")
	}
	return b.String()
}

// transcriptView retorna els últims n missatges de conversa i eines per
// reconstruir tant el fil com el flux de treball en canviar de pestanya.
// Notes que tanquen un torn que no ha acabat. Són per al model (que no el
// reprengui pel seu compte): a la conversa que es pinta no hi han de sortir,
// i en reprendre-la al mòbil semblava que Gregal les hagués dit.
const (
	turnFailedNote  = "[This request did not finish: it failed with an error. Do not resume it unless the user asks again.]"
	turnStoppedNote = "[Stopped by the user before finishing. Do not continue this request unless the user asks for it again.]"
)

// esNotaDeTorn diu si el missatge és una d'aquestes notes.
func esNotaDeTorn(m llm.Message) bool {
	if m.Role != "assistant" {
		return false
	}
	c := strings.TrimSpace(m.Content)
	return c == turnFailedNote || c == turnStoppedNote
}

func transcriptView(convo []llm.Message, n int) []map[string]any {
	if n > 0 && len(convo) > n {
		convo = convo[len(convo)-n:]
	}
	out := make([]map[string]any, 0, len(convo))
	for _, m := range convo {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "tool" {
			continue
		}
		if agent.EsResum(m) || esNotaDeTorn(m) {
			continue
		}
		if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls) == 0 {
			continue
		}
		// El mapa del projecte és per al model: a la bombolla, el que va
		// escriure la persona.
		content := m.Content
		switch m.Role {
		case "user":
			content = agent.SenseMapa(content)
		case "tool":
			// La marca de contingut extern és per al model (agent/extern.go).
			content = agent.SenseMarcaExterna(content)
		}
		item := map[string]any{"role": m.Role, "content": content}
		if len(m.ToolCalls) > 0 {
			item["tool_calls"] = m.ToolCalls
		}
		if m.ToolCallID != "" {
			item["tool_call_id"] = m.ToolCallID
		}
		if m.Name != "" {
			item["name"] = m.Name
		}
		out = append(out, item)
	}
	return out
}

// resumeTranscript és la conversa desada tal com la veuen els clients en
// reprendre-la: el mateix format de missatge (Android el llegeix cru), però
// sense el mapa del projecte enganxat a les tasques, que és per al model i
// a la bombolla sortia com si l'hagués escrit la persona.
func resumeTranscript(convo []llm.Message) []llm.Message {
	out := make([]llm.Message, 0, len(convo))
	for _, m := range convo {
		if agent.EsResum(m) || esNotaDeTorn(m) {
			// El resum de compactació i les notes de torn són per al model.
			continue
		}
		switch m.Role {
		case "user":
			m.Content = agent.SenseMapa(m.Content)
		case "tool":
			m.Content = agent.SenseMarcaExterna(m.Content)
		}
		out = append(out, m)
	}
	return out
}

func (s *Server) emitVerify(emit func(string, any), workspace string) string {
	emit("verify_start", map[string]string{})
	r := s.cfg.Roles["reviewer"]
	p := s.cfg.Providers[r.Provider]
	// El que veurà el revisor es prepara ABANS d'engegar el seu rellotge: el
	// diff es calculava dins de la crida, quan el termini ja corria, i un git
	// lent el consumia sencer (el revisor fallava amb «context deadline
	// exceeded» sense haver arribat a preguntar res).
	transcript, diff := s.transcriptTail(6), tools.GitDiff(workspace)
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Second)
	defer cancel()
	// El veredicte és una línia i uns punts: sense «think» al rol revisor,
	// sense raonament llarg (els models que pensen per defecte hi gastaven
	// segons a cada torn amb canvis). Un think explícit al rol es respecta.
	think := r.Think
	if think == "" {
		think = "no"
	}
	ctx = llm.WithThink(ctx, think)
	v, raw, err := verify.Run(ctx, s.client, p, r, transcript, diff, s.cfg.Lang())
	if err != nil {
		emit("verify", map[string]string{"verdict": "error", "detail": err.Error()})
		return "error"
	}
	vs := verdictStr(v)
	emit("verify", map[string]string{"verdict": vs, "detail": raw})
	return vs
}

// feinaDeVeritat diu si un torn ha canviat alguna cosa: escriptures al
// journal o un diff git diferent del d'abans del torn. Comparar amb el
// diff d'abans (i no només mirar si n'hi ha) fa que en un repo amb canvis
// pendents una pregunta no dispari el revisor.
func feinaDeVeritat(journalAbans, journalAra int, diffAbans, diffAra string) bool {
	return journalAra > journalAbans || diffAra != diffAbans
}

// verdictStr resumeix el veredicte per la UI.
func verdictStr(v verify.Verdict) string {
	if v.Approved {
		return "APROVAT: " + v.Summary
	}
	return "CAL REVISAR: " + v.Summary
}

// --- agent ---

func (s *Server) handleAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Task   string   `json:"task"`
		Images []string `json:"images"`
		// Mode, opcional, pot restringir el torn (chat/inspect) o activar el
		// contracte autònom. Office continua enviant inspect explícitament.
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Task) == "" {
		http.Error(w, "tasca buida", 400)
		return
	}
	if len(req.Images) > 3 {
		http.Error(w, "màxim 3 imatges per torn", 400)
		return
	}
	s.mu.Lock()
	gated := s.gated
	s.mu.Unlock()
	if gated {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		w.Write([]byte(`{"gated":true,"error":"torn bloquejat: el revisor ha dit CAL REVISAR. Aprova'l o comença de nou (/nova)."}`))
		return
	}
	imgs := make([]string, 0, len(req.Images))
	for i, u := range req.Images {
		n, err := tools.NormalizeDataURL(u, fmt.Sprintf("imatge %d", i+1))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		imgs = append(imgs, n)
	}
	// Cortesia pura ("hola") es respon sense worker ni model: no ocupa el
	// torn, no fa 409 i no crema passos. L'add-in també hi passa.
	if reply, ok := s.smallTalk(req.Task); ok && len(imgs) == 0 {
		task := strings.TrimSpace(req.Task)
		s.mu.Lock()
		s.convo = append(s.convo, llm.Message{Role: "user", Content: task})
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
		tools.Active.MarkConvoFor(s.id, len(s.convo))
		s.mu.Unlock()
		emit := sse(w)
		emit("assistant", map[string]string{"text": reply})
		emit("done", map[string]string{"reply": reply})
		s.autosave()
		return
	}
	// El torn passa per la cua compartida del servei: si la sessió ja
	// treballa, la petició espera el seu torn amb l'SSE en pausa (el
	// heartbeat manté la connexió viva) en comptes de rebre un 409. Tancar
	// el navegador mentre s'encua cancel·la només l'espera del missatge,
	// mai el torn que un altre client està seguint.
	rawEmit, stopHeartbeat := sseWithHeartbeat(w, r.Context(), 15*time.Second)
	defer stopHeartbeat()
	emit := func(event string, value any) {
		s.recordActive(event, value)
		rawEmit(event, value)
	}
	started := make(chan struct{})
	exec := s.turnExecutor(turnOpts{
		task: strings.TrimSpace(req.Task), imgs: imgs, mode: req.Mode,
		emit: emit, rawEmit: rawEmit,
		onStart: func() { close(started) },
	})
	run, _, err := s.Hub().Queue().Submit(exec, runs.Run{
		Session: s.id, Workspace: runs.WorkspaceKey(s.cwd),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	done := s.Hub().Queue().Done(run.ID)
	s.appendRunEvent(run, "run_queued", "torn encuat")
	s.watchRun(run)
	select {
	case <-started:
	case <-r.Context().Done():
		s.Hub().Queue().Cancel(run.ID)
		return
	}
	<-done
}

// turnOpts és el torn que la cua ha d'executar: les dades de la petició i
// per on han de sortir els events.
type turnOpts struct {
	task string
	imgs []string
	mode string
	// workspace és el directori on corre el torn (eines, mapa, verificació).
	// Buit = el de la sessió en engegar el torn.
	workspace string
	// emit grava a la sessió (i al registre durable via recordActive).
	emit func(string, any)
	// rawEmit és la sortida SSE nua per als events de negociació (compacta)
	// que no han de quedar a l'activitat.
	rawEmit func(string, any)
	onStart func()
}

// turnExecutor embolcalla el bucle d'agent perquè el worker de la cua l'executi:
// marca la sessió com a ocupada, registra el torn perquè la cancel·lació el
// trobi, i tradueix pànic i cancel·lació a l'estat de la cua.
func (s *Server) turnExecutor(o turnOpts) func(ctx context.Context, run runs.Run) error {
	return func(ctx context.Context, run runs.Run) error {
		if o.onStart != nil {
			o.onStart()
		}
		if err := s.persistRunInput(run.ID, o.task, o.imgs); err != nil {
			return fmt.Errorf("could not save the task before starting it: %w", err)
		}
		// La tasca va al payload: el #retro hi llegeix de què anava el torn
		// (la conversa carregada pot ser una altra).
		payload, _ := json.Marshal(map[string]string{"task": agent.SenseMapa(o.task)})
		_ = s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "run_started", Text: "torn iniciat", Payload: payload})
		// Cortesia pura ("hola"): resposta local, sense model ni eines. A la
		// via SSE antiga es resol abans d'encuar; aquí el torn ja és a la cua
		// i simplement no gasta passos ni crides.
		if reply, ok := s.smallTalk(o.task); ok && len(o.imgs) == 0 {
			s.mu.Lock()
			s.convo = append(s.convo, llm.Message{Role: "user", Content: o.task})
			s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
			tools.Active.MarkConvoFor(s.id, len(s.convo))
			s.mu.Unlock()
			s.autosave()
			s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "text", Text: reply})
			s.Hub().appendEvent(events.Event{SessionID: s.id, User: s.usuari(), RunID: int(run.ID), Kind: "done", Text: reply})
			return nil
		}
		// El workspace es resol en engegar el torn, no en encuar-lo: la
		// sessió pot haver canviat de projecte mentre esperava a la cua.
		// Buit = el de la sessió (el cas de la web i del handler antic).
		s.mu.Lock()
		ws := o.workspace
		if ws == "" {
			ws = s.cwd
		}
		s.mu.Unlock()
		// Vista /api/active i busy de sessió: mateix contracte que abans de
		// la cua, però ara el fixa el worker i no el handler HTTP.
		// Bústia dels missatges escrits mentre treballa (steer.go): oberta
		// tot el torn, també durant el scout, abans del bucle principal.
		endSteer := s.steerBegin()
		s.mu.Lock()
		s.agentBusy = true
		s.todo = nil
		s.active = &activeAgent{
			ID: int(run.ID), Task: o.task, StartedAt: time.Now(),
			Role: s.role, Mode: s.mode, Project: filepath.Base(ws),
		}
		s.tokenBuf = ""
		s.tokenAt = time.Now()
		s.mu.Unlock()
		s.setActiveRun(run.ID)
		var execErr error
		func() {
			defer func() {
				// Un pànic al torn (eina, provider, JSON) no tomba el servidor
				// ni deixa el worker encallat: s'emet error i queda failed.
				if rec := recover(); rec != nil {
					o.emit("error", map[string]string{"message": fmt.Sprintf(s.tr("torn interromput: %v", "turn interrupted: %v"), rec)})
					o.emit("done", map[string]string{"reply": "El torn s'ha interromput per un error intern. Pots tornar-ho a provar."})
					execErr = fmt.Errorf("torn interromput: %v", rec)
				}
			}()
			// La resposta ja ha sortit per emit dins el bucle: aquí només
			// interessa l'error, que marca l'execució com a fallida.
			_, execErr = s.runTurn(ctx, o.task, o.imgs, o.mode, ws, o.emit, o.rawEmit)
		}()
		// Els que no han arribat a entrar (el torn ha acabat o fallat abans)
		// tornen al client perquè els enviï com a missatge nou.
		if left := endSteer(); len(left) > 0 && o.emit != nil {
			o.emit("steer_unread", map[string]any{"texts": left})
		}
		s.mu.Lock()
		if s.active != nil && s.active.ID == int(run.ID) {
			s.flushTokensLocked()
			s.active = nil
		}
		s.agentBusy = false
		s.mu.Unlock()
		s.setActiveRun(0)
		// La cancel·lació mana sobre qualsevol error del bucle: el client que
		// ha premut Atura no ha de veure «fallit».
		if ctx.Err() != nil {
			return runs.ErrCancelled
		}
		return execErr
	}
}

// runTurn és el bucle model→eines del torn. Viu al worker de la cua: emet
// per emit (activitat de sessió, i SSE si el client és del web) i amb
// rawEmit per als events que no han de quedar gravats. Torna l'última
// resposta i l'error que marca l'execució com a fallida a la cua (error del
// proveïdor a mig torn, cancel·lació).
func (s *Server) runTurn(runCtx context.Context, task string, imgs []string, reqMode, workspace string, emit, rawEmit func(string, any)) (reply string, runErr error) {
	generation := s.beginWorkshop(task, "", 0)
	runCtx = context.WithValue(runCtx, workshopRunKey{}, generation)
	turnStarted := logTurnStarted(s.id, reqMode, task)
	defer func() {
		if recovered := recover(); recovered != nil {
			s.finishWorkshop(generation, fmt.Errorf("turn interrupted: %v", recovered))
			panic(recovered)
		}
		err := runErr
		if runCtx.Err() != nil {
			err = runCtx.Err()
		}
		s.finishWorkshop(generation, err)
		log.Printf("turn %s session=%s after %s", turnOutcome(err), s.id, time.Since(turnStarted).Round(time.Second))
	}()
	s.mu.Lock()
	roleName := s.role
	pinned := s.rolePinned
	mode := s.mode
	// El workspace del torn mana sobre el de la sessió: és el directori
	// que el client delegat ha demanat (validat al submit) o el de la
	// sessió. La política es copia amb el ProjectDir del torn perquè les
	// escriptures dins del projecte passin igual que en un torn local.
	ws := workspace
	if ws == "" {
		ws = s.cwd
	}
	defer s.obreProjecteTorn(ws)()
	var pol *agent.Policy
	if s.policy != nil {
		cp := *s.policy
		cp.ProjectDir = ws
		// El permís d'Actua és del config (/api/access): una altra pestanya
		// el pot haver canviat.
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		pol = &cp
	}
	s.mu.Unlock()
	if reqMode == agent.ModeChat || reqMode == agent.ModeInspect || reqMode == agent.ModeAutonomous || reqMode == agent.ModeDebug || reqMode == agent.ModePlan {
		mode = reqMode
	}
	roleWhy := ""
	if !pinned {
		if routed, why := s.cfg.Route(task, len(imgs) > 0, roleName); routed != roleName {
			roleName, roleWhy = routed, why
		}
	}
	if roleWhy != "" {
		emit("route", map[string]string{"message": roleWhy, "role": roleName})
	}
	if selection, unavailable := s.refreshModelAvailability(roleName); unavailable {
		fallback := s.cfg.Roles[roleName]
		emit("status", map[string]string{"message": fmt.Sprintf(s.tr("Model %s no està disponible; faré servir %s/%s.", "Model %s is unavailable; using %s/%s instead."), selection, fallback.Provider, fallback.Model)})
	}
	s.mu.Lock()
	pComp, roleComp := s.roleRefFor(roleName)
	s.mu.Unlock()
	if mode == agent.ModeAutonomous && !roleComp.LongRunsAllowed() {
		msg := fmt.Sprintf(s.tr("el model %s/%s no està habilitat per a tirades llargues; activa «long_run» al perfil del rol",
			"model %s/%s is not enabled for long runs; enable “long_run” in the role profile"), roleComp.Provider, roleComp.Model)
		emit("error", map[string]string{"message": msg})
		return "", errors.New(msg)
	}
	s.compactaSiCal(runCtx, pComp, roleComp, rawEmit)
	// Mapa del projecte (fitxers, git, fitxers que la tasca anomena): el
	// model no ha de gastar les primeres voltes a orientar-se. Fora del
	// mutex: executa git, i la UI consulta la sessió cada cinc segons.
	// Historial on només s'afegeix: els mapes dels torns anteriors no es
	// toquen (reescriure'ls invalidava la caché de prefix del model) i el
	// nou només diu què ha canviat des de l'últim (agent.MapaProjecte).
	// Foto git d'inici de torn (després de compactar: la llargada de la
	// conversa ha de ser la que quedarà). Vegeu agent/gitcheckpoint.go.
	s.mu.Lock()
	convoAbans := len(s.convo)
	cwdMapa, convoMapa := ws, append([]llm.Message(nil), s.convo...)
	s.mu.Unlock()
	// La foto git, el mapa i el sondeig de la finestra del model no depenen
	// l'un de l'altre i abans anaven en fila abans del primer pas (foto
	// ~0,4 s + mapa 0,1-0,6 s + sondeig fins a 5 s). La foto treballa amb
	// un índex temporal i no toca el de l'usuari que llegeix el git status
	// del mapa. Finestra del model: cache de deu minuts i, per als remots,
	// d'un dia al disc (agent/window_disk.go).
	var prep sync.WaitGroup
	prep.Add(2)
	// Verificació automàtica: només si el torn fa feina de debò (com al
	// TUI). Abans el revisor corria després de cada torn, també dels que
	// només responien una pregunta: una crida de model de més i el torn no
	// s'acabava fins que tornava. S'apunta el journal i el diff d'abans.
	verifica := s.autoVerify()
	journalAbans, diffAbans := tools.Active.Seq(), ""
	go func() {
		defer prep.Done()
		if verifica {
			diffAbans = tools.GitDiff(ws)
		}
		if err := agent.CheckpointTorn(s.id, ws, mode, convoAbans); err != nil {
			log.Printf("checkpoint git session=%s: %v", s.id, err)
		}
	}()
	go func() {
		defer prep.Done()
		dctx, dcancel := context.WithTimeout(runCtx, 5*time.Second)
		agent.DetectRoleWindows(dctx, s.cfg, roleComp)
		dcancel()
	}()
	// En mode xat el mapa no s'envia: abans es calculava igualment.
	mapa := ""
	if mode != agent.ModeChat {
		mapa = agent.MapaProjecte(cwdMapa, task, convoMapa)
	}
	novetats := s.sysPromptNovetats(mode, ws)
	prep.Wait()
	s.mu.Lock()
	p, role := s.roleRefFor(roleName)
	maxSteps := s.cfg.Agent.MaxSteps
	content := s.expandMentions(task, ws)
	if mapa != "" {
		content += "\n\n" + mapa
	}
	content = agent.AmbNovetats(content, novetats)
	content += plotNoteFor(mode, task)
	s.convo = append(s.convo, llm.Message{Role: "user", Content: content, Images: imgs})
	// La tasca apareix a Converses de seguida, fins i tot si dura hores o
	// l'usuari canvia de pestanya abans de la resposta final.
	s.autosaveLocked()
	s.mu.Unlock()

	// El bucle viu al motor compartit (agent.Torn), com al TUI, Telegram
	// i el headless: conduirTorn (motor_web.go) només en fa l'E/S.
	tl := startTurnLog("agent", mode, role)
	lastReply, hist, err := s.conduirTorn(tl.withUsage(runCtx), task, mode, roleName, p, role, maxSteps, ws, pol, tl.emitter(emit))
	tl.finish(err, err != nil && runCtx.Err() != nil, false, nil)
	if err != nil {
		// Sense rastre, la petició aturada quedava oberta a la conversa i
		// el torn següent la continuava (vist el 2026-10-14: «quant fa
		// 3+3?» responia «sis» i seguia explicant els fitxers del torn
		// aturat). Una nota de l'assistent la tanca.
		note := turnFailedNote
		if runCtx.Err() != nil {
			note = turnStoppedNote
		}
		s.mu.Lock()
		if n := len(s.convo); n > 0 && s.convo[n-1].Role == "user" {
			s.convo = append(s.convo, llm.Message{Role: "assistant", Content: note})
		}
		s.mu.Unlock()
		s.autosave()
		return "", err
	}
	s.mu.Lock()
	if strings.TrimSpace(lastReply) != "" {
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: lastReply})
	}
	s.mu.Unlock()
	if mode == agent.ModeGoal {
		s.emitGoal(emit, goal.TurnReply(hist, lastReply))
	}
	// Primer es desa: el nom de la conversa viatja al «done» i a l'avís, i
	// tocar l'avís al mòbil obre aquesta conversa (abans, el xat de Gregal).
	s.autosave()
	conversa := s.conversaDesada()
	emit("done", map[string]string{"reply": lastReply, "conversation": conversa})
	// El torn s'ha acabat: si el mòbil és fora de l'app, ha de saber-ho. Va
	// per les novetats (push + sondeig + dedupe de l'app), no per un camí nou.
	s.recordTornAcabat(lastReply, conversa)
	verdict := ""
	if verifica && feinaDeVeritat(journalAbans, tools.Active.Seq(), diffAbans, tools.GitDiff(ws)) {
		// A la sala, la verificació és feina del revisor.
		rev, ho := s.beginLane(generation, 0, laneInfo{Role: roleReviewer, Kind: "verify"}, "")
		if ho != nil {
			emit("handoff", handoffPayload(*ho))
		}
		if rev.Seq > 0 {
			emit("lane", lanePayload(rev))
		}
		verdict = s.emitVerify(emit, ws)
		revResult := "ok"
		if !strings.HasPrefix(verdict, "APROVAT") {
			revResult = "fail"
		}
		if done, ok := s.endLane(generation, rev.Seq, revResult); ok {
			emit("lane", lanePayload(done))
		}
	}
	s.mu.Lock()
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	s.mu.Unlock()
	s.trackTurnCost(emit, hist, roleName, role)
	s.trackVerdict(emit, verdict, roleName)
	return lastReply, nil
}

// trackTurnCost suma el cost del torn al pressupost de sessió i avisa una
// sola vegada en superar budget.session_usd. Sense preu al config no hi ha
// res a sumar (mai s'inventa).
func (s *Server) trackTurnCost(emit func(string, any), hist []llm.Message, roleName string, role config.Role) {
	up, down, usd, ok := agent.HistCost(hist, role.Provider, role.Model)
	s.recordUsage(role, up, down, usd, ok)
	if !ok {
		return
	}
	limit := s.cfg.Budget.SessionUSD
	s.mu.Lock()
	s.sessCost += usd
	s.sessCostKnown = true
	total, warned := s.sessCost, s.budgetWarned
	if limit > 0 && total >= limit {
		s.budgetWarned = true
	}
	s.mu.Unlock()
	if limit > 0 && total >= limit && !warned {
		emit("budget", map[string]string{
			"total": agent.FmtCost(total), "limit": agent.FmtCost(limit),
			"message": s.tr("Pressupost de sessió superat ("+agent.FmtCost(total)+" ≥ "+agent.FmtCost(limit)+"). La feina continua: és un avís, no un bloqueig.",
				"Session budget exceeded ("+agent.FmtCost(total)+" ≥ "+agent.FmtCost(limit)+"). Work continues: this is a warning, not a block."),
		})
	}
}

// trackVerdict compta CAL REVISAR seguits i escala al rol fort quan toca.
// APROVAT trenca la ratxa; errors del revisor no compten.
func (s *Server) trackVerdict(emit func(string, any), verdict, roleName string) {
	if verdict == "" || verdict == "error" {
		return
	}
	s.mu.Lock()
	if strings.HasPrefix(verdict, "APROVAT") {
		s.streak = 0
		s.mu.Unlock()
		return
	}
	s.streak++
	if s.cfg.Verify.Mode == "strict" {
		s.gated = true
	}
	target, ok := s.cfg.EscalateTarget(s.streak, s.rolePinned, roleName)
	if ok {
		s.role = target
		s.streak = 0
	}
	s.mu.Unlock()
	if s.cfg.Verify.Mode == "strict" && strings.HasPrefix(verdict, "CAL REVISAR") {
		emit("gated", map[string]string{
			"message": s.tr("Revisor insatisfet: el pròxim torn d'agent queda bloquejat fins que l'aprovis.",
				"Reviewer not satisfied: the next agent turn is blocked until you approve it.")})
	}
	if ok {
		emit("escalate", map[string]string{"from": roleName, "to": target,
			"message": s.tr("Revisor insatisfet repetidament: el pròxim torn usa el rol "+target+".",
				"Reviewer repeatedly not satisfied: the next turn uses the "+target+" role.")})
	}
}

// handleVerifyApprove obre la porta tancada per strict (C2b).
// approve=true: continua; false: també desbloqueja (l'usuari assumeix la
// revisió manualment). En tots dos casos queda registrat a l'activitat via
// l'event corresponent del frontend.
func (s *Server) handleVerifyApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Approve bool `json:"approve"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	was := s.gated
	s.gated = false
	s.mu.Unlock()
	if !was {
		writeJSON(w, map[string]string{"unlocked": "false", "note": s.tr("no hi havia cap bloqueig", "there was no block")})
		return
	}
	if req.Approve {
		writeJSON(w, map[string]string{"unlocked": "true", "note": s.tr("revisió aprovada: pots continuar", "review approved: you can continue")})
	} else {
		writeJSON(w, map[string]string{"unlocked": "true", "note": s.tr("bloqueig aixecat sense aprovar: revisa-ho tu", "block lifted without approval: review it yourself")})
	}
}

// truncConvoWeb retalla l'historial a n (E2b; -1 = sense info).
func truncConvoWeb(convo []llm.Message, n int) []llm.Message {
	if n < 0 || n > len(convo) {
		return convo
	}
	return convo[:n]
}

func toolMsg(c llm.ToolCall, out string, images ...string) llm.Message {
	return agent.ToolMsg(c, out, images...)
}

// webRememberScope és l'àmbit dels "sempre en aquesta sessió" del servidor
// (un sol worker: la sessió activa).
const webRememberScope = "web"

// approvalReq és una aprovació pendent: canal de resposta + signatura per
// poder-la recordar ("sempre en aquesta sessió").
type approvalReq struct {
	ch  chan bool
	sig string
	// noRemember: una pregunta forçada (navegador) o d'un torn autònom no es
	// pot recordar, ni que un client enviï remember (el «sempre» és al disc).
	noRemember bool
}

// fetsSessio llegeix els fets del checklist propi de la sessió (amb
// mutex): el global no serveix amb diverses pestanyes.
func (s *Server) fetsSessio() (done, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return tools.StatsTodos(s.todo)
}

// execTool és execToolCtx sense torn al darrere (proves i crides soltes).
func (s *Server) execTool(c llm.ToolCall) (string, []string) {
	s.mu.Lock()
	ws := s.cwd
	s.mu.Unlock()
	return s.execToolCtx(context.Background(), c, ws)
}

// execToolCtx executa una eina amb el context del torn: aturar el torn
// atura també l'eina a mitges (un go test de dos minuts), no només la
// crida següent al model.
func (s *Server) execToolCtx(ctx context.Context, c llm.ToolCall, workspace string) (string, []string) {
	if err := ctx.Err(); err != nil {
		return "ERROR: " + err.Error(), nil
	}
	// La checklist és de la SESSIÓ, no del procés. El magatzem de tools és
	// un de sol i amb dues pestanyes es trepitjaven: la que començava un
	// torn esborrava la llista de la que estava treballant, i un todoread
	// podia tornar la checklist de l'altra conversa.
	switch c.Function.Name {
	case "todowrite":
		var tw struct {
			Items []tools.TodoItem `json:"items"`
		}
		if err := json.Unmarshal([]byte(c.Function.Arguments), &tw); err != nil {
			return "ERROR: " + err.Error(), nil
		}
		nets := tools.NetejaTodos(tw.Items)
		s.mu.Lock()
		s.todo = nets
		s.mu.Unlock()
		return tools.RenderTodos(nets), nil
	case "dashboard_save":
		out, err := s.dashboardSave(c.Function.Arguments)
		if err != nil {
			return "ERROR: " + err.Error(), nil
		}
		return out, nil
	case "app", "publish", "wind", "tunnel", "calendar", "mail", "notes", "connector":
		out, err := s.runServerTool(ctx, workspace, c.Function.Name, c.Function.Arguments)
		if err != nil {
			return "ERROR: " + err.Error(), nil
		}
		return out, nil
	case "todoread":
		s.mu.Lock()
		llista := append([]tools.TodoItem(nil), s.todo...)
		s.mu.Unlock()
		return tools.RenderTodos(llista), nil
	}
	// Amb l'id de la sessió: així els processos de segon pla surten al
	// Terminal d'aquesta pestanya i es maten quan es tanca.
	out, imgs, err := agent.ExecCtx(agent.WithSkillsDirs(ctx, s.userSkillsDirs()...), s.id, workspace, c.Function.Name, c.Function.Arguments)
	if err != nil {
		// El que la comanda havia escrit abans del timeout també hi va.
		return agent.ErrorAmbSortida(err, out), nil
	}
	return out, imgs
}

// smallTalk és la via ràpida de cortesia amb la llengua de la sessió i
// sabent si ja hi ha conversa (un «ok» a mitja conversa és una resposta).
func (s *Server) smallTalk(text string) (string, bool) {
	s.mu.Lock()
	lang, enConversa := s.cfg.Lang(), agent.TeConversa(s.convo)
	s.mu.Unlock()
	return agent.SmallTalkFor(text, lang, enConversa, !s.cfg.SalutacioLocal())
}

// esperaResposta és el temporitzador d'una aprovació o pregunta: el canal
// no dispara mai si no hi ha límit (config agent.approval_timeout_s).
func (s *Server) esperaResposta() (<-chan time.Time, func(), int) {
	d := s.cfg.ApprovalTimeout()
	if d <= 0 {
		return nil, func() {}, 0
	}
	t := time.NewTimer(d)
	return t.C, func() { t.Stop() }, int(d / time.Second)
}

// argsPerAprovar treu dels arguments que veu la persona a la targeta
// d'aprovació els camps interns del model: «bet» és l'aposta de confiança
// de bash (agent/bets.go), que es llegeix dels arguments originals i surt a
// part com a event «bet»; a la targeta era soroll («bet: 95»). La signatura
// i l'execució fan servir els arguments sencers.
func argsPerAprovar(args string) string {
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(args), &m) != nil {
		return args
	}
	if _, ok := m["bet"]; !ok {
		return args
	}
	delete(m, "bet")
	b, err := json.Marshal(m)
	if err != nil {
		return args
	}
	return string(b)
}

// waitApproval demana permís a la UI. Torna (permès, timeout): si l'usuari
// no respon a temps es denega PERÒ s'emet approve_timeout perquè la UI ho
// mostri ("no has respost", no "ho has denegat"). Aturar el torn també la
// talla: abans el torn cancel·lat quedava penjat fins al límit.
func (s *Server) waitApproval(ctx context.Context, emit func(string, any), id, name, args, sig string, autoApproveAllowed bool, extra ...map[string]any) (bool, bool) {
	// Porta dura (instal·lar, baixar, esborrar fora del projecte, serveis del
	// sistema): pregunta cada cop, com als vents. Ni «sempre en aquest
	// projecte» (ara queda al disc) ni l'aprovació automàtica del client.
	if autoApproveAllowed && s.portaDuraCodi(name, args) {
		autoApproveAllowed = false
	}
	s.mu.Lock()
	s.apSeq++
	key := fmt.Sprintf("%d", s.apSeq)
	ch := make(chan bool, 1)
	s.approvals[key] = approvalReq{ch: ch, sig: sig, noRemember: !autoApproveAllowed}
	s.mu.Unlock()
	limit, para, segons := s.esperaResposta()
	defer para()
	// timeout_s és el nombre de segons (0 = sense límit); auto_approve_allowed
	// és booleà perquè el client només aprovi automàticament quan el
	// servidor ho autoritza.
	conversa := s.conversaDesada()
	req := map[string]any{"key": key, "call_id": id, "name": name, "args": argsPerAprovar(args), "timeout_s": segons, "auto_approve_allowed": autoApproveAllowed, "conversation": conversa}
	// reason/forced: per què es pregunta (navegador: «actuar a botiga.cat»,
	// «acció irreversible») i si és una pregunta que no es pot recordar.
	for _, e := range extra {
		for k, v := range e {
			req[k] = v
		}
	}
	defer turnLogFrom(ctx).waiting()()
	emit("approve_request", req)
	// El torn es quedarà esperant: si l'app és fora, ho ha de saber. Amb l'app
	// oberta no notifica (ella mateixa ho veu a la pantalla).
	avís := s.recordTornNecessita(tornLloc{Conversa: conversa}, name)
	oblida := func() {
		s.mu.Lock()
		delete(s.approvals, key)
		s.mu.Unlock()
		// Contestat o caducat: l'avís d'espera ja no té sentit.
		s.forgetTorn(avís)
	}
	select {
	case ok := <-ch:
		oblida()
		// Els altres clients (el mòbil, una altra pestanya) tanquen el diàleg:
		// sense això, qui es reconnectava hi tornava a veure una pregunta ja
		// contestada i, en respondre-la, rebia «caducada».
		emit("approve_resolved", map[string]any{"key": key, "call_id": id, "approved": ok})
		return ok, false
	case <-ctx.Done():
		oblida()
		return false, false
	case <-limit:
		oblida()
		emit("approve_timeout", map[string]string{"call_id": id, "name": name})
		return false, true
	}
}

func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key      string `json:"key"`
		Approve  bool   `json:"approve"`
		Remember bool   `json:"remember"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	ar, ok := s.approvals[req.Key]
	if ok {
		delete(s.approvals, req.Key)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "aprovació caducada o inexistent", 404)
		return
	}
	if req.Remember && req.Approve && !ar.noRemember && ar.sig != "" {
		s.remembers.Allow(webRememberScope, ar.sig)
	}
	ar.ch <- req.Approve
	writeJSON(w, map[string]bool{"ok": true})
}

// questionReq és una pregunta seleccionable pendent (eina question).
type questionReq struct {
	ch chan string
}

// waitQuestion emet la pregunta a la UI i espera la tria (el mateix límit
// que les aprovacions). Torna (resposta, timeout): resposta és el label
// triat o "text:<lliure>".
func (s *Server) waitQuestion(ctx context.Context, emit func(string, any), id, query string, opts []tools.QuestionOption) (string, bool) {
	s.mu.Lock()
	s.apSeq++
	key := fmt.Sprintf("q%d", s.apSeq)
	ch := make(chan string, 1)
	s.questions[key] = questionReq{ch: ch}
	s.mu.Unlock()
	labels := make([]map[string]string, 0, len(opts))
	for _, o := range opts {
		labels = append(labels, map[string]string{"label": o.Label, "description": o.Description})
	}
	limit, para, segons := s.esperaResposta()
	defer para()
	defer turnLogFrom(ctx).waiting()()
	conversa := s.conversaDesada()
	emit("question_request", map[string]any{"key": key, "call_id": id, "query": query, "options": labels, "timeout_s": segons, "conversation": conversa})
	// Igual que amb el permís: una pregunta sense contestar atura el torn.
	avís := s.recordTornNecessita(tornLloc{Conversa: conversa}, query)
	oblida := func() {
		s.mu.Lock()
		delete(s.questions, key)
		s.mu.Unlock()
		s.forgetTorn(avís)
	}
	select {
	case ans := <-ch:
		oblida()
		emit("question_resolved", map[string]any{"key": key, "call_id": id})
		return ans, false
	case <-ctx.Done():
		oblida()
		return "", false
	case <-limit:
		oblida()
		emit("question_timeout", map[string]string{"call_id": id})
		return "", true
	}
}

func (s *Server) handleQuestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key    string `json:"key"`
		Answer string `json:"answer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Key) == "" {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	qr, ok := s.questions[req.Key]
	if ok {
		delete(s.questions, req.Key)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "pregunta caducada o inexistent", 404)
		return
	}
	qr.ch <- req.Answer
	writeJSON(w, map[string]bool{"ok": true})
}

// permissiveNow llegeix el mode permissiu (amb mutex).
func (s *Server) permissiveNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.permissive
}

// autoReviewNow llegeix el mode auto-review (amb mutex).
func (s *Server) autoReviewNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.autoReview
}

// handlePermissive: GET → {on, review}; POST {on} → activa/desactiva el
// mode permissiu (l'agent tira sense demanar; deny continua bloquejant);
// POST {review: true} → mode auto-review (el revisor decideix; exclusiu amb
// permissiu). Només sessió: es perd en reiniciar el servidor.
func (s *Server) handlePermissive(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		s.mu.Lock()
		on, review := s.permissive, s.autoReview
		s.mu.Unlock()
		writeJSON(w, map[string]bool{"on": on, "review": review})
		return
	}
	var req struct {
		On     bool `json:"on"`
		Review bool `json:"review"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	s.autoReview = req.Review
	s.permissive = req.On && !req.Review
	on := s.permissive
	s.mu.Unlock()
	writeJSON(w, map[string]bool{"on": on, "review": req.Review})
}

// --- controls ---

// currentActMode és el mode al qual torna Actua. Amb s.mu.
func (s *Server) currentActMode() string {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		return s.mode
	}
	if s.actMode != "" {
		return s.actMode
	}
	if agent.UIMode(s.cfg.Mode) == agent.UIModeAct && s.cfg.Mode != "" {
		return s.cfg.Mode
	}
	return agent.ModeCode
}

// setModeLocked canvia el mode i el desa al config (sense escriure'l). El
// mode permissiu antic (aprova-ho tot) ara és part de l'Autonomia total:
// s'encén amb autonomous, perquè un torn en curs també deixi de preguntar,
// i s'apaga amb qualsevol altre mode. Amb s.mu.
func (s *Server) setModeLocked(mode string) {
	if agent.UIMode(s.mode) == agent.UIModeAct {
		s.actMode = s.mode
	}
	if agent.UIMode(mode) == agent.UIModeAct {
		s.actMode = mode
	}
	s.mode = mode
	s.cfg.Mode = mode
	s.permissive = mode == agent.ModeAutonomous
}

// handleAccess: GET → {access, mode}; POST {access: ask|edits|full} → el
// permís d'Actua (agent/access.go). ask i edits queden al config
// (permissions.access); full és el mode autònom. Triar-lo des de Pregunta
// o Planifica passa a Actua, que és on compta. Els noms antics del menú
// (manual, accept, auto, review) també valen.
func (s *Server) handleAccess(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.Lock()
		out := map[string]string{"access": agent.AccessOf(s.currentActMode(), s.cfg.Permissions.AskEdits()), "mode": s.mode}
		s.mu.Unlock()
		writeJSON(w, out)
		return
	}
	var req struct {
		Access string `json:"access"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	access := agent.AccessFromWord(req.Access)
	if access == "" || strings.TrimSpace(req.Access) == "" {
		http.Error(w, "access invàlid (ask|edits|full)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	// Amb «full» també cal treure un «ask» desat: els vents segueixen AskEdits.
	if access == agent.AccessAsk {
		s.cfg.Permissions.Access = config.AccessAsk
	} else {
		s.cfg.Permissions.Access = ""
	}
	mode := agent.ModeFor(agent.UIModeAct, access)
	if access != agent.AccessFull && s.currentActMode() == agent.ModeDebug {
		mode = agent.ModeDebug // la depuració és Actua: s'hi queda
	}
	s.setModeLocked(mode)
	if s.policy != nil {
		cp := *s.policy
		cp.AskEdits = s.cfg.Permissions.AskEdits()
		s.policy = &cp
	}
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "permís aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"access": access, "mode": mode})
}

func (s *Server) handleMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	// També accepta els noms que veu la persona (ask, plan, act…). «act»
	// torna a l'últim mode d'Actua, amb el seu permís.
	act := agent.IsActWord(req.Mode)
	if m := agent.ModeFromWord(req.Mode); m != "" {
		req.Mode = m
	}
	if !agent.ValidMode(req.Mode) {
		http.Error(w, "mode invàlid (chat|plan|code|autonomous|inspect|goal|debug)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	if act {
		req.Mode = s.currentActMode()
	}
	s.setModeLocked(req.Mode)
	err := s.cfg.Save(s.cfgPath)
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "mode aplicat però no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

// tr tria el text que la UI mostrarà tal qual segons l'idioma configurat
// (lang: ca|en), com fa el bot de Telegram. Sense config, anglès: és el
// valor per defecte de Lang().
func (s *Server) tr(ca, en string) string {
	if s != nil && s.cfg != nil && s.cfg.Lang() == "ca" {
		return ca
	}
	return en
}

// handleLang canvia l'idioma. És d'aplicació, no de sessió: decideix en
// quina llengua respon l'agent, i tenir dues pestanyes responent diferent
// seria més confusió que comoditat.
func (s *Server) handleLang(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	ok := false
	for _, l := range config.LangsSuportats {
		if req.Lang == l {
			ok = true
		}
	}
	if !ok {
		http.Error(w, "idioma invàlid ("+strings.Join(config.LangsSuportats, "|")+")", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Language
	s.cfg.Language = req.Lang
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Language = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "idioma no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "lang": req.Lang})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	switch req.Mode {
	case "off", "manual", "auto", "both", "strict":
	default:
		http.Error(w, "verify invàlid (off|manual|auto|both|strict)", 400)
		return
	}
	s.mu.Lock()
	unlockCfg := bloquejaConfig(s.cfg)
	old := s.cfg.Verify.Mode
	s.cfg.Verify.Mode = req.Mode
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		s.cfg.Verify.Mode = old
	}
	unlockCfg()
	s.mu.Unlock()
	if err != nil {
		http.Error(w, "verify no desat: "+err.Error(), 500)
		return
	}
	writeJSON(w, map[string]string{"mode": req.Mode})
}

func (s *Server) handleRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// "auto" torna la tria al router. Sense això, triar un rol una vegada
	// l'apagava per a la resta de la sessió i no hi havia manera de
	// desfer-ho: un camí d'anada sense tornada amagat dins d'un desplegable.
	if req.Role == "auto" {
		s.rolePinned = false
		s.role = s.cfg.InitialRole()
		writeJSON(w, map[string]any{"role": s.role, "pinned": false})
		return
	}
	if _, ok := s.cfg.Roles[req.Role]; !ok {
		http.Error(w, "rol desconegut", 400)
		return
	}
	s.role = req.Role
	s.rolePinned = true
	writeJSON(w, map[string]any{"role": req.Role, "pinned": true})
}

func (s *Server) handleModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
		Scope string `json:"scope"` // opcional: "vents" = model per defecte dels vents, no el de la feina
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Model) == "" {
		http.Error(w, "model buit", http.StatusBadRequest)
		return
	}

	// L'app només pot seleccionar un model que el provider anunciï ara. Això
	// impedeix guardar un override inventat que fallaria més tard al primer torn.
	raw := strings.TrimSpace(req.Model)
	scope := strings.TrimSpace(req.Scope)
	if scope != "" && scope != windsModelScope {
		http.Error(w, "àmbit de model desconegut", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	roleName := s.role
	role, ok := s.cfg.Roles[roleName]
	providerName, modelName := role.Provider, raw
	if p, m, hasProvider := splitModel(raw); hasProvider {
		providerName, modelName = p, m
	}
	if scope == windsModelScope {
		// Els vents tenen model propi, independent del de la feina: com que
		// "vents" no és un rol del config, el provider ha de venir explícit.
		roleName = windsModelScope
		p, m, hasProvider := splitModel(raw)
		if !hasProvider || strings.TrimSpace(m) == "" {
			s.mu.Unlock()
			http.Error(w, "cal provider/model per al model dels vents", http.StatusBadRequest)
			return
		}
		providerName, modelName = p, m
	}
	provider, found := s.cfg.Providers[providerName]
	previous := s.modelOverride[roleName]
	s.mu.Unlock()
	if !ok || !found || strings.TrimSpace(modelName) == "" {
		http.Error(w, "provider o model desconegut", http.StatusBadRequest)
		return
	}
	if !s.validateChatModel(w, providerName, provider, modelName) {
		return
	}
	selection := providerName + "/" + modelName
	s.mu.Lock()
	current, exists := s.cfg.Providers[providerName]
	if !exists || current.BaseURL != provider.BaseURL || current.APIKey != provider.APIKey ||
		(scope == "" && roleName != s.role) || s.modelOverride[roleName] != previous {
		s.mu.Unlock()
		http.Error(w, "La connexió o el rol ha canviat. Torna a triar el model.", http.StatusConflict)
		return
	}
	if r.Context().Err() != nil {
		s.mu.Unlock()
		return
	}
	if err := session.SaveModelDefault(s.usuari(), roleName, selection); err != nil {
		s.mu.Unlock()
		http.Error(w, "no puc desar la preferència de model: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.modelOverride[roleName] = selection
	delete(s.unavailableModels, roleName)
	// The live provider validation above also covers the first turn.
	if s.modelCheckedAt == nil {
		s.modelCheckedAt = make(map[string]time.Time)
	}
	s.modelCheckedAt[roleName] = time.Now()
	s.autosaveLocked()
	s.mu.Unlock()
	writeJSON(w, map[string]string{"provider": providerName, "model": modelName, "selection": selection})
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	type prov struct {
		name, base, key string
	}
	var provs []prov
	includeLocal := r.URL.Query().Get("include_local") == "1"
	configuredOnly := r.URL.Query().Get("configured_only") == "1" || strings.EqualFold(r.URL.Query().Get("configured_only"), "true")
	for n, p := range s.cfg.Providers {
		if configuredOnly && !p.HasAPIKey() && (!includeLocal || !keylessLocal(p)) {
			continue
		}
		provs = append(provs, prov{n, p.BaseURL, p.APIKey})
	}
	sort.Slice(provs, func(i, j int) bool { return provs[i].name < provs[j].name })
	s.mu.Unlock()

	// Llistat en paral·lel (cada provider té el seu timeout de 4 s). Una
	// sola petició per provider dona els IDs i la classe de cada model.
	type res struct {
		name  string
		infos []llm.ModelInfo
		err   string
	}
	out := make(chan res, len(provs))
	refresh := r.URL.Query().Get("refresh") == "1"
	for _, pr := range provs {
		go func(pr prov) {
			if strings.TrimSpace(pr.key) == "" {
				for _, preset := range config.Cataleg() {
					if !preset.Local && strings.TrimSuffix(pr.base, "/") == preset.BaseURL {
						out <- res{name: pr.name, err: "API key required"}
						return
					}
				}
			}
			infos, err := s.catalogues.list(pr.name, pr.base, pr.key, refresh)
			r := res{name: pr.name, infos: infos}
			if err != nil {
				r.err = err.Error()
			}
			out <- r
		}(pr)
	}
	models := map[string][]string{}
	errs := map[string]string{}
	// kinds i caps van per "provider/id": els clients que ja llegien models
	// no canvien, i els nous saben què és cada model sense endevinar-ho.
	kinds := map[string]string{}
	caps := map[string]modelCaps{}
	for range provs {
		r := <-out
		var ids []string
		if r.infos != nil {
			ids = make([]string, 0, len(r.infos))
		}
		for _, m := range r.infos {
			ids = append(ids, m.ID)
			key := r.name + "/" + m.ID
			kinds[key] = m.Kind
			if m.Vision || m.Reasoning || m.Context > 0 {
				caps[key] = modelCaps{Vision: m.Vision, Reasoning: m.Reasoning, Context: m.Context}
			}
		}
		// Mai nil: un proveïdor caigut ha de sortir com a llista buida (els clients
		// deserialitzen Map<String, List<String>> i un null trenca el JSON sencer).
		if ids == nil {
			ids = []string{}
		}
		models[r.name] = ids
		if r.err != "" {
			errs[r.name] = r.err
		}
	}
	s.mu.Lock()
	for _, pr := range provs {
		p, ok := s.cfg.Providers[pr.name]
		if !ok || p.BaseURL != pr.base || p.APIKey != pr.key {
			s.mu.Unlock()
			http.Error(w, "Els proveïdors han canviat. Actualitza la llista.", http.StatusConflict)
			return
		}
	}
	ov, hasOv := s.modelOverride[s.role]
	ventsSel := s.modelOverride[windsModelScope]
	role := s.role
	configuredRole, roleConfigured := s.cfg.Roles[role]
	unlimited := s.unlimitedProviders()
	s.mu.Unlock()
	cur := ""
	if roleConfigured {
		cur = configuredRole.Provider + "/" + configuredRole.Model
	}
	fallback := cur
	selected := ""
	var selectedAvailable *bool
	if hasOv {
		selected = ov
		cur = ov
		selectedProvider, _, validSelection := splitModel(ov)
		_, providerQueried := models[selectedProvider]
		if validSelection && providerQueried && errs[selectedProvider] == "" {
			available := kinds[ov] == llm.ModelKindChat
			selectedAvailable = &available
			s.mu.Lock()
			if s.modelOverride[role] == ov {
				if s.unavailableModels == nil {
					s.unavailableModels = map[string]string{}
				}
				if s.modelCheckedAt == nil {
					s.modelCheckedAt = map[string]time.Time{}
				}
				if available {
					delete(s.unavailableModels, role)
				} else {
					s.unavailableModels[role] = ov
				}
				s.modelCheckedAt[role] = time.Now()
			}
			s.mu.Unlock()
			if available {
				cur = ov
			} else {
				cur = fallback
			}
		} else if _, _, ok := splitModel(ov); ok {
			s.mu.Lock()
			knownUnavailable := s.unavailableModels[role] == ov
			s.mu.Unlock()
			if knownUnavailable {
				unavailable := false
				selectedAvailable = &unavailable
				cur = fallback
			}
		}
	}
	writeJSON(w, map[string]any{
		"models": models, "kinds": kinds, "caps": caps, "errors": errs, "current": cur, "role": role,
		"selected_override": selected, "selected_available": selectedAvailable,
		"fallback":       fallback,
		"vents_selected": ventsSel,
		"names":          modelNames(models),
		"unlimited":      unlimited,
	})
}

// unlimitedProviders són els proveïdors on iterar molt no costa per crida:
// locals, llama-server/Ollama propis o marcats amb unlimited: true. El mode
// autònom (que pot fer centenars de crides) els recomana.
func (s *Server) unlimitedProviders() []string {
	out := []string{}
	for name, p := range s.cfg.Providers {
		if p.Unlimited || llm.IsLocalBase(p.BaseURL) || llm.SelfHosted(p.BaseURL) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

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
		title := in.Title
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
	writeJSON(w, map[string]any{
		"msgs":       len(sess.Convo),
		"role":       sess.Role,
		"title":      sess.Title,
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
