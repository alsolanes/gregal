package tui

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gregal/internal/agent"
	serviceclient "gregal/internal/client"
	"gregal/internal/config"
	"gregal/internal/googlelocal"
	"gregal/internal/llm"
	"gregal/internal/mcp"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// Model és l'estat del TUI.
type Model struct {
	wrapMemo *wrapMemo
	// mdFont recorda el markdown de cada resposta pintada (clau: el
	// text pintat) per tornar-la a pintar si la finestra canvia d'amplada.
	mdFont map[string]string

	cfg     *config.Config
	cfgPath string
	client  *llm.Client
	version string
	cwd     string

	vp    viewport.Model
	input textarea.Model

	lines []string
	convo []llm.Message
	// compacted és el resum de la conversa ja compactada (vegeu /compact).
	// El model el rep com a primer missatge de convo (agent.MissatgeResum),
	// no al system prompt; aquí es guarda per desar-lo i per a /stats.
	compacted string
	// prefix congela el system prompt de la sessió (agent.PrefixEstable):
	// punter perquè les còpies del Model el comparteixin.
	prefix *agent.PrefixEstable

	role            string
	mouseOn         bool     // ratolí capturat (roda scroll; desactiu = selecció nativa)
	sel             seleccio // selecció amb el ratolí dins de la conversa (seleccio.go)
	rolePinned      bool     // cert si l'usuari ha fixat el rol (/role)
	agentRole       string   // rol rutejat del torn actiu ("" = rol de sessió)
	busy            bool
	status          string
	ready           bool
	cancel          context.CancelFunc // cancel·la la crida de model activa
	cancelRequested bool               // cancel·lació voluntària, no error del model
	pendingKeyFor   string             // provider esperant clau: la següent línia (no ordre) es menja com a secret
	// keyBuf és la clau que s'està escrivint. No passa pel textarea:
	// així no apareix mai en clar a la pantalla, ni queda al buffer
	// d'edició ni a cap desfer. Es pinta com a rodonetes.
	keyBuf     string
	permissive bool // mode permissiu: les ask s'aproven soles (deny continua bloquejant)
	// autoReview: mode auto-review; un model revisor decideix les ask
	// (agent/autoreview.go). Exclusiu amb permissive.
	autoReview bool
	// actMode és l'últim mode d'Actua (code, autonomous o debug): tornar a
	// Actua recupera el permís triat (modes.go).
	actMode     string
	journalBase int // Seq del journal a l'inici del torn: verificar només si ha fet coses reals

	stream      *streamer
	streamLine  int
	streamShown string
	// streamRender és quan s'ha repintat el text en viu per últim cop.
	// El markdown es refa cada intervalViu, no a cada tick de 60 ms:
	// glamour costa uns mil·lisegons i a 60 ms es notava.
	streamRender time.Time

	pending *pendingOp
	// pendingSeen/pendingAt diuen quan ha aparegut el diàleg d'aprovació
	// actual: les tecles que l'usuari ja estava escrivint no l'aproven.
	pendingSeen *pendingOp
	pendingAt   time.Time
	// quitArmedAt és quan s'ha premut Ctrl+C sense feina en marxa: només un
	// segon Ctrl+C poc després surt (a Windows, Ctrl+C és «copiar»).
	quitArmedAt time.Time
	// confirmIdx és el botó ressaltat del diàleg d'aprovació.
	confirmIdx int // 0=permet, 1=denega

	writing   bool
	writePath string
	writeBuf  []string

	agentActive bool
	// torn és la màquina d'estats del torn en marxa (nil = cap).
	// Abans aquí hi havia tretze comptadors (passos, reintents de tota
	// mena, ampliacions, execucions, checkpoints…) que startAgent havia
	// de recordar de posar a zero un per un, i la lògica que els movia
	// estava escampada per sis casos d'Update. Ara tot és a
	// internal/agent/motor.go, que es prova sense terminal ni xarxa.
	torn *agent.Torn
	// pasMecanic és el Pas.Mecanic del pas de model en curs (think: auto).
	pasMecanic bool
	// seedTodos és el checklist inicial del proper torn (passos d'un
	// /plan aprovat); startAgent el publica després de netejar l'anterior.
	seedTodos []tools.TodoItem
	// pendingQ és una pregunta seleccionable del model (AskUserQuestion).
	pendingQ *questionPending
	// queued són missatges escrits mentre l'agent treballa: s'envien en
	// acabar el torn (estil Claude) en comptes de perdre's.
	queued []string
	// lastPrompt és l'últim text enviat (per /retry quan el model torna
	// buit o l'usuari vol reintentar sense reescriure).
	lastPrompt string
	// showTodos mostra la checklist (Ctrl+T, com Claude Code).
	showTodos bool
	// timeline conserva una vista estructurada de la feina del torn. El
	// transcript continua sent la font de veritat de la sessió, però aquesta
	// vista permet inspeccionar eines i resultats sense buscar-los fent scroll.
	timeline      []timelineEvent
	timelineOpen  bool
	timelineSel   int
	lastFind      string
	findLine      int
	reducedMotion bool
	asciiMode     bool
	// animacions: mar, mascota i marea del mesurador. Apagades si no es
	// demanen. No té res a veure amb reducedMotion, que congela també el
	// spinner (accessibilitat).
	animacions bool
	// cockpit: la columna de la dreta (tasca, canvis, cua, context,
	// validació) quan el terminal fa 120 columnes o més. Ve del config
	// i Ctrl+T la commuta i ho desa. Per sota de 120, Ctrl+T commuta la
	// caixa de sempre (showTodos), que no es desa.
	cockpit bool
	// ample i alt són la mida del terminal, per recalcular el viewport
	// quan es commuta la columna sense esperar un WindowSizeMsg.
	ample, alt int

	// benvingudaN són les línies inicials (targeta de benvinguda i pista
	// de sessions) que ocupen mitja pantalla i no marxaven mai. Al primer
	// missatge es treuen: a partir d'aquí el que importa és la conversa.
	benvingudaN int

	// retallades compta les línies velles tretes de la pantalla pel sostre
	// de MaxLinies. Vegeu retallaSiCal.
	retallades int

	planning bool // exploració de pla en marxa (read-only)
	// flow és el graf que s'està executant (nil si cap) i flowCancel el
	// talla. Vegeu flow.go.
	flow        *flowRun
	flowCancel  context.CancelFunc
	planSteps   int           // passos d'exploració consumits
	planRetries int           // reintents d'error de servidor del pla
	planHist    []llm.Message // historial de l'exploració
	pendingPlan string        // pla pendent d'aprovar ([e]/[d])
	// planFinal: s'ha demanat la resposta final sense eines (pressupost
	// exhaurit o error); planParcial: el pla pendent és aquesta resposta i
	// es pot continuar ([c]); planMotiu: per què (agent.MotiuPassos o error).
	planFinal   bool
	planParcial bool
	planMotiu   string

	policy    *agent.Policy
	remembers *agent.Remember

	mcp *mcp.Manager // servidors MCP (nil si inactiu)
	// google són els comptes de Google locals (/google, eina connector).
	google *googlelocal.Accounts
	// serviceClient és la connexió negociada amb el backend compartit. Amb
	// ell connectat, els torns es deleguen al servei: el TUI encua i pinta
	// events, i l'executor local queda en pausa.
	serviceClient     *serviceclient.Client
	serviceStatus     string
	serviceCursor     uint64
	serviceSession    string
	serviceStream     bool
	serviceGeneration uint64
	// serviceRunID és l'execució delegada en curs (0 = cap) i serviceTurn
	// marca que el torn que es pinta és del servei, no local.
	serviceRunID int64
	serviceTurn  bool

	mode string // "code" (total) o "chat" (només lectura)

	lastGoalID string  // últim objectiu creat o executat
	deferred   tea.Cmd // feina asíncrona demanada des d'un menú

	// sessDir és el directori llistat per l'últim /sessions: clicar una
	// fila numerada ("  N · ...") reprèn la N (buit = directori per defecte).
	sessDir string
	// sessionFile identifica la conversa actual; evita el «autosave» global.
	sessionFile string
	// pinned marca la conversa actual a la barra lateral del desktop/TUI.
	pinned bool

	spin   int    // frame del spinner
	branch string // branca git precalculada; View mai fa I/O

	// intencio és la darrera frase amb què el model ha dit què fa (el text
	// que escriu abans de cridar eines): el panell «ara» la mostra mentre
	// treballa, perquè en una tasca llarga se sàpiga què pretén.
	intencio string
	// turnStart és quan ha començat el torn en curs (zero si no n'hi ha).
	// El porta el tick i no els vint llocs que posen busy=true: així no hi
	// ha cap camí que se'l deixi i mostri un rellotge parat.
	turnStart time.Time

	usedTokens int
	tokUp      int
	tokDown    int
	tokCached  int
	promptEst  int

	histEntries []string
	histIdx     int
	// histCerca és la cerca a l'historial (Ctrl+R). nil = tancada.
	histCerca *histCerca
	// ajuda: el diàleg de tecles (?) és obert. Qualsevol tecla el tanca.
	ajuda     bool
	histDraft string
	menu      *menuState
	suggIdx   int
	lastInput string

	editing   bool
	editPath  string
	editStart int
	editEnd   int
	editBuf   []string
}

// New crea el model inicial (rol actiu: chat). cfgPath és on es desa (/providers).
func New(cfg *config.Config, cfgPath string, c *llm.Client, v string) Model {
	// L'idioma es fixa aquí i no canvia: el TUI és un procés amb una sessió.
	SetIdioma(cfg.Lang())
	// El tema, abans de construir res: els estils es calculen aquí i tot
	// el que es pinti després els fa servir.
	SetTema(cfg.Tema())
	ti := textarea.New()
	ti.Placeholder = T("composer.placeholder")
	ti.CharLimit = 4000
	ti.ShowLineNumbers = false
	ti.SetHeight(1)
	ti.Prompt = "❯ "
	ti.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(escuma).Bold(true)
	ti.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(slate)
	// La fila del cursor del textarea porta un fons propi per defecte, que
	// dins del composer (que ja té el seu) es veia com una franja d'un
	// altre color davant del text. El fons és el del composer i prou.
	ti.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ti.BlurredStyle.CursorLine = lipgloss.NewStyle()
	ti.FocusedStyle.Base = lipgloss.NewStyle()
	ti.BlurredStyle.Base = lipgloss.NewStyle()
	ti.Focus()
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}
	role := initialRole(cfg)
	m := Model{wrapMemo: &wrapMemo{}, mdFont: map[string]string{}, cfg: cfg, cfgPath: cfgPath, client: c, version: v, cwd: cwd, input: ti, role: role, status: T("barra.llest"), mode: cfg.Mode,
		// Sense connectar: Init ho fa en segon pla perquè un servidor MCP
		// lent o penjat no deixi el TUI en blanc fins a 30 s.
		mcp:         mcp.NewManager(toMCPServers(cfg), mcp.Options{}),
		policy:      agent.PolicyFromConfig(cfg, cwd),
		remembers:   agent.NewRemember(),
		histEntries: session.LoadHistory(), histIdx: -1,
		mouseOn: cfg.MouseOn(), autoReview: cfg.Permissions.AutoReview() && cfg.Mode != agent.ModeAutonomous,
		// L'Autonomia total no pregunta res (modes.go).
		permissive: cfg.Mode == agent.ModeAutonomous} // el programa arrenca amb WithMouseCellMotion
	m.reducedMotion = strings.TrimSpace(os.Getenv("GREGAL_REDUCED_MOTION")) != ""
	m.animacions = cfg.AnimacionsOn() && !m.reducedMotion
	m.cockpit = cfg.CockpitOn()
	m.asciiMode = strings.TrimSpace(os.Getenv("GREGAL_ASCII")) != ""
	agent.SetPostEditHook(cfg.Hooks.PostEdit)
	agent.SetDiagMode(cfg.Hooks.Diag)
	agent.SetLifecycleHooks(cfg.Hooks)
	agent.SetupPrices(cfg)
	agent.SetupDelegate(cfg, c)
	agent.SetupBacklogReview(cfg, c)
	// L'eina connector al TUI: els comptes de Google del mateix registre que
	// l'app (/google connecta, permet accions i desconnecta).
	m.google = googlelocal.Open(cfg, cfgPath)
	agent.SetLocalConnector(m.google.RunConnector)
	m.prefix = &agent.PrefixEstable{}
	m.refreshGitBranch()
	return m
}

// initialRole evita que una configuració amb mode code arrenqui per error amb
// el model de xat. Si una plantilla mínima no té think/code, conserva chat o
// el primer rol usable en lloc de fabricar una referència buida.
func initialRole(cfg *config.Config) string {
	return cfg.InitialRole()
}

// toMCPServers adapta el config al paquet mcp.
func toMCPServers(cfg *config.Config) map[string]mcp.Server {
	return mcp.FromConfig(cfg.MCP)
}

// Init anima el cursor (i apaga el ratolí si el config el vol desactivat;
// el programa arrenca amb captura activada).
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{textarea.Blink, tickIdle(), m.detectWindowsCmd()}
	if !m.mouseOn {
		cmds = append(cmds, tea.DisableMouse)
	}
	cmds = append(cmds, mcpSetupCmds(m.mcp)...)
	return tea.Batch(cmds...)
}

func tick() tea.Cmd {
	return tea.Tick(60*time.Millisecond, func(time.Time) tea.Msg { return streamTickMsg{} })
}

// tickIdle manté la mascota viva en repòs (mig segon; prou per veure-la
// respirar sense cremar CPU).
func tickIdle() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg { return streamTickMsg{} })
}

func (m Model) pollServiceEvents() tea.Cmd {
	if m.serviceClient == nil {
		return nil
	}
	c := m.serviceClient
	after, sessionID := m.serviceCursor, m.serviceSession
	generation := m.serviceGeneration
	return tea.Tick(750*time.Millisecond, func(time.Time) tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		page, err := c.Events(ctx, after, 100, sessionID)
		return serviceEventsMsg{page: page, err: err, generation: generation}
	})
}

func (m Model) serviceEventsCmd() tea.Cmd {
	if m.serviceClient == nil {
		return nil
	}
	if !m.serviceStream {
		return m.pollServiceEvents()
	}
	c := m.serviceClient
	after, sessionID := m.serviceCursor, m.serviceSession
	generation := m.serviceGeneration
	return tea.Tick(1*time.Millisecond, func(time.Time) tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		page, err := c.EventsStream(ctx, after, 100, sessionID)
		return serviceEventsMsg{page: page, err: err, generation: generation, stream: true}
	})
}

// pushServiceEvent tradueix un event durable del servei a línies del TUI.
// El text final es pinta com a resposta de l'agent; la resta, com a
// activitat; el done allibera el torn delegat.
func (m *Model) pushServiceEvent(e serviceclient.Event) {
	text := strings.TrimSpace(e.Text)
	switch e.Kind {
	case "text":
		m.push(m.md(text))
	case "done":
		m.serviceTurn = false
		m.serviceRunID = 0
		m.status = T("barra.llest")
		m.push(dimStyle.Render("✓ " + T("est.serveiAcabat")))
	case "error":
		m.push(warnStyle.Render(text))
	case "progress":
		// Senyal de vida (fase del torn, cada pocs segons): a la barra
		// d'estat, no com a línia del transcript.
		if m.serviceTurn && text != "" {
			m.status = T("app.servei") + " · " + text
		}
	default:
		// activity, tool_call, tool_result, status, route, budget,
		// run_queued/started/completed...: activitat, no transcript.
		m.push(dimStyle.Render(T("app.servei") + " · " + text))
	}
}

// mascotFrames adapta Ventet al terminal: dues cues i els dos ulls.
// bressolen mentre l'agent espera o treballa. En repòs avança un frame a cada tickIdle (500 ms)
var mascotFrames = []string{"≋‹••›", "≈‹••›", "∼‹––›", "≈‹••›"}

// Injectable només per provar que View no dispara processos externs.
var gitBranchFn = tools.GitBranch

// refreshGitBranch consulta Git només en esdeveniments, mai des de View.
func (m *Model) refreshGitBranch() { m.branch = gitBranchFn(m.cwd) }

// cmdHint és una ordre amb descripció per l'autocomplete.
type cmdHint struct {
	name string
	desc string
}
