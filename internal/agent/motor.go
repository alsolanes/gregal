package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// El motor del torn d'agent: una sola màquina d'estats per a tots els
// clients.
//
// Fins ara n'hi havia dues. La del headless vivia a run.go com un bucle
// `for`; la del TUI estava escampada per `Update` entre agentStepMsg,
// agentExecMsg, agentAskAdvanceMsg, agentExtensioMsg, agentCompactMsg i
// startAskFlow, amb tretze comptadors al Model que startAgent havia de
// recordar de posar a zero. Feien la mateixa feina i anaven divergint:
// els reintents d'error de servidor eren dos en una i un a l'altra, els
// topalls del mode autònom només hi eren en una, i la decisió de permisos
// estava escrita dues vegades. Cada arranjament s'havia de fer dos cops i
// se n'oblidava un.
//
// Aquí la màquina no fa E/S: rep resultats i diu què s'ha de fer després.
// Això la fa provable sense xarxa ni disc, i deixa que cada client posi
// la seva manera de cridar el model, executar eines i demanar permisos.
// El TUI hi encaixa perquè bubbletea ja funciona així (missatge → estat
// nou → ordre), i el headless només ha de fer un bucle al voltant de
// Seguent().

// Ordre és el que el motor demana al conductor.
type Ordre int

const (
	// OrdreRes: res a fer ara (s'espera una resposta de l'usuari).
	OrdreRes Ordre = iota
	// OrdrePasModel: demana un pas al model amb eines (Hist).
	OrdrePasModel
	// OrdreCompacta: fes lloc a l'historial fins a Budget tokens.
	OrdreCompacta
	// OrdreExecuta: executa Calls (lectures en paral·lel).
	OrdreExecuta
	// OrdreAprova: demana permís a l'usuari per a Call.
	OrdreAprova
	// OrdrePregunta: pregunta seleccionable del model (Call).
	OrdrePregunta
	// OrdreAmplia: pregunta al model si val la pena continuar (Hist).
	OrdreAmplia
	// OrdreSintesi: resposta final sense eines (Hist).
	OrdreSintesi
	// OrdreCheckpoint: comprovacions del mode autònom.
	OrdreCheckpoint
	// OrdreAcaba: torn acabat; Text és la resposta final.
	OrdreAcaba
	// OrdreError: torn mort; Text és el motiu.
	OrdreError
)

// Pas és una ordre amb el que cal per complir-la.
type Pas struct {
	Ordre          Ordre
	Hist           []llm.Message
	Calls          []llm.ToolCall
	Call           llm.ToolCall
	Text           string
	Budget         int
	promptSize     int // latest single-call usage plus the new observations
	toolSession    string
	browserReviews map[string]tools.BrowserReview
	// Passos i Limit són per a la línia d'estat («agent 7/40»).
	Passos int
	Limit  int
	// Mecanic: aquest pas de model ve després d'una feina que ha anat bé
	// (una edició aplicada, una comprovació verda) i el següent moviment
	// sol ser obvi (córrer el test, respondre). Amb think: auto, el client
	// hi apaga el raonament (ThinkPerPas).
	Mecanic bool
	// Revisio és la decisió del revisor automàtic (mode auto-review) sobre
	// Call (OrdreAprova: ha dit «ask») o sobre Calls[0] (OrdreExecuta: l'ha
	// aprovada). Nil = cap revisió.
	Revisio *ReviewDecision
	// Events s'han de pintar abans de complir l'ordre (p. ex. una crida que
	// el revisor ha denegat). Ja són aplicats a l'historial.
	Events []Event
}

// TipusEvent diu com s'ha de pintar un event.
type TipusEvent int

const (
	// EvNota: línia de sistema, apagada.
	EvNota TipusEvent = iota
	// EvAvis: alguna cosa que cal mirar (ambre).
	EvAvis
	// EvError: el torn ha anat malament (vermell).
	EvError
	// EvCrida: l'agent crida una eina (Eina, EinaArgs).
	EvCrida
	// EvResultat: el que ha tornat (Eina, Text, Fallada).
	EvResultat
	// EvResposta: la resposta final, per pintar com a markdown.
	EvResposta
	// EvDiff: el canvi d'una escriptura, ja pintat pel client (Text).
	// Va a part d'EvNota perquè el client el posi dins del rail de la
	// feina, sota la fila de l'eina, i no com una nota solta.
	EvDiff
)

// Event és una cosa que ha passat i que el client hauria de pintar.
// Clau és una clau de traducció (i Args el seu Sprintf); amb Clau buida
// mana Text. Així el motor no depèn de la i18n de cap client.
type Event struct {
	Tipus    TipusEvent
	Clau     string
	Args     []any
	Text     string
	Eina     string
	EinaArgs string
	Fallada  bool
	// ID és l'id de la crida (EvCrida i EvResultat). La web aparella cada
	// targeta d'eina amb el seu resultat per l'ordre d'arribada, i amb l'id
	// pot emetre la crida just abans del resultat; el headless hi aparella
	// el trace.
	ID string
	// Executada: el resultat és d'una execució real (RepExecucions), que el
	// conductor ja té i pot haver pintat pel seu compte (la web emet el
	// tool_result en executar). Fals = el motor l'ha resolt sense executar
	// (bloquejada, repetida, ajornada).
	Executada bool
	// Revisio és la decisió del revisor automàtic que acompanya l'event.
	Revisio *ReviewDecision
	// Aposta és la predicció resolta d'una comprovació (bets.go).
	Aposta *Aposta
}

func nota(text string) Event  { return Event{Tipus: EvNota, Text: text} }
func avis(text string) Event  { return Event{Tipus: EvAvis, Text: text} }
func errEv(text string) Event { return Event{Tipus: EvError, Text: text} }
func notaClau(clau string, args ...any) Event {
	return Event{Tipus: EvNota, Clau: clau, Args: args}
}
func avisClau(clau string, args ...any) Event {
	return Event{Tipus: EvAvis, Clau: clau, Args: args}
}

// Execucio és el resultat d'haver executat una crida.
type Execucio struct {
	Call    llm.ToolCall
	Sortida string
	Imatges []string
	// DeviceInput and DeviceCapture describe observed, successful device
	// operations. They do not prove a specific visible effect.
	DeviceInput, DeviceCapture bool
	DeviceBefore               bool // first attached frame precedes the single device gesture
	DeviceSample               int  // index of a changed post-input frame, zero if none selected
	DeviceSplit                int  // nonzero index of first frame following a second gesture
	DeviceReload               bool // explicit pair immediately before and after a matched app restart
	// Diff és la vista del canvi (write/edit/patch), ja pintada pel
	// client. El motor en compta els canvis diferents per valorar el progrés.
	Diff string
}

// OpcionsTorn és el que el motor necessita saber del seu entorn.
type OpcionsTorn struct {
	Cfg      *config.Config
	Pol      *Policy
	Mode     string
	Tasca    string
	MaxSteps int
	// LocalCode enables automatic effort for mechanical batches on
	// self-hosted coding models. It grants no visual or tool permissions.
	LocalCode bool
	// LocalVisual reduces reprocessing of screenshots in multimodal projects.
	LocalVisual bool
	// GameContinuation preserves the review checks for a short follow-up.
	GameContinuation bool
	// Hist és l'historial inicial (conversa + tasca), sense el system.
	Hist []llm.Message
	// SysPrompt i Finestra els aporta el client perquè depenen del rol
	// actiu, que pot canviar a mitja sessió.
	SysPrompt func() string
	Finestra  func() (win, budget int)
	Rol       func() (provider, model string)
	// Recordat diu si l'usuari ja ha aprovat aquesta crida per la sessió.
	Recordat func(name, argsJSON string) bool
	// AutoAprova salta els «ask»: ho decideix el frontend. El bot de
	// Telegram l'activa en mode autònom (que ja neix filtrat per
	// mayRunUnattended: qui hi entra és qui ha decidit confiar-hi);
	// el TUI i la web, amb el seu mode permissiu. Nil o fals: els ask
	// esperen confirmació interactiva, també en mode autònom.
	AutoAprova func() bool
	// Revisor decideix les crides que demanen permís en mode auto-review
	// (autoreview.go). Una decisió buida o «ask» les torna a la persona;
	// «deny» les bloqueja amb el motiu per al model. No s'aplica en mode
	// autònom, que continua demanant confirmació interactiva.
	Revisor ReviewFunc
	// PortaDura diu si una crida s'ha de confirmar sí o sí encara que la
	// política la deixi passar (la web: la primera publicació pública d'una
	// web). Com les accions irreversibles del navegador, no es pot recordar
	// ni aprovar automàticament. Opcional.
	PortaDura func(name, argsJSON string) (reason string, ask bool)
	// Todos és la checklist del client quan no és la global del procés:
	// a la web cada pestanya té la seva, i amb la global dues sessions es
	// trepitjaven. Nil = la global.
	Todos func() []tools.TodoItem
	// AprenFinestra rep la finestra real quan el proveïdor la diu en un
	// error de context, perquè el client l'apliqui al seu rol (la web la
	// desa al config de la sessió). Opcional.
	AprenFinestra func(finestra int)
	// Usage és el comptador de tokens reals que el client posa al context
	// de les crides (llm.WithUsage): el topall de cost autònom el fa servir
	// en comptes de l'estimació. Opcional.
	Usage *llm.UsageMeter
	// SenseAmpliacions fa de MaxSteps un topall dur: en arribar-hi no es
	// demana «CONTINUA/FINAL», es fa la síntesi. El headless l'activa quan
	// l'usuari passa --max-steps explícitament (un límit és un límit).
	SenseAmpliacions bool
	// SenseCaptura indica que aquest torn no ofereix cap eina per veure'n el resultat.
	SenseCaptura bool
	// NavegadorLocal és la sessió del navegador d'un torn que ningú no mira:
	// només hi pot obrir i provar pàgines locals.
	NavegadorLocal string
	// RespondreAl: si és més gran que zero, en començar el pas següent a
	// aquest nombre de passos el model rep un sol cop AvisRespondre. És per
	// a les preguntes que ja porten l'informe de l'explorador (explore.go):
	// al banc, el coordinador hi responia en 1-3 passos, però de tant en
	// tant se n'anava 10 passos darrere d'un detall secundari.
	RespondreAl int
	// Ctx, Sessio i Workspace són per als hooks del cicle de vida
	// (lifecycle.go): hi pengen (cancel·lar el torn els mata) i els reben
	// com a GREGAL_SESSION/GREGAL_WORKSPACE. Opcionals.
	Ctx       context.Context
	Sessio    string
	Workspace string
	// Aposta és un ganxo opcional (motor_caps.go): la predicció lateral
	// d'una comprovació sense «bet».
	Aposta ApostaFunc
	// Decisio és el pas de decisió de disseny d'una tasca autònoma en un
	// projecte nou (decisio.go).
	Decisio DecisioFunc
}

// Torn és l'estat d'un torn d'agent.
type Torn struct {
	o OpcionsTorn

	// Hist és l'historial viu del torn (sense el system prompt).
	Hist []llm.Message

	passos int
	extres int

	ampliacions int
	execs       int
	execsSnap   int
	evidence    evidenceWindow
	oldWrites   writeView

	// ratxa compta comprovacions que han fallat SEGUIDES des de l'última
	// que ha passat: és el detector del bucle «corro el test, el retoco,
	// corro el test». Cada execució és nova (l'avenç de potAmpliar cedia)
	// però cap verifica res. Una comprovació verda la posa a zero; una
	// edició que triomfa no la toca, que és exactament el cas que s'ha de
	// caçar.
	ratxa RatxaVermella

	focus      discovery
	stopReason string
	doom       DoomTracker
	doomStalls int
	// blocStalls: passos seguits en què tot el que proposa el model queda
	// bloquejat per la política (no repetit).
	blocStalls int
	// ultimBloc: les crides del darrer pas en què tot va quedar bloquejat.
	ultimBloc string

	serverRetries int
	// stallRetries: passos tornats a demanar després d'un tall per
	// inactivitat (ModelStallError), com a molt un de seguit: un pas que
	// respon el torna a zero. Per torn, una tirada de dues hores moria al
	// segon tall encara que entremig hagués fet cent passos bons.
	stallRetries int
	// cridesWeb: crides web (cerca i lectura) del torn; avisRecerca: ja
	// s'ha donat la guia del pressupost (research_budget.go).
	cridesWeb   int
	avisRecerca bool
	// reasoningRetries: el 400 «reasoning_content must be passed back»
	// s'ha reintentat (una vegada com a molt).
	reasoningRetries int
	// streamRetries: passos tornats a demanar perquè el stream s'ha tallat
	// abans del senyal final (llm.StreamInterruptedError), dos de seguits.
	streamRetries int
	// cridaTallada: passos seguits on la crida d'eina ha quedat tallada per
	// max_tokens després de totes les continuacions (llm.CallTruncatedError).
	cridaTallada int
	// textRetries: crides d'eina escrites com a text SEGUIDES (un pas amb
	// crides estructurades el torna a zero, pel mateix motiu que stallRetries).
	textRetries  int
	todosRetries int
	verifRetries int
	// anunciRetries: torns tancats amb un anunci sense acció que s'han guiat.
	anunciRetries int
	// canvis: edicions aplicades en aquest torn; canviSenseComprovar: n'hi
	// ha hagut després d'una comprovació vermella i encara no s'ha tornat
	// a comprovar.
	canvis              int
	canviSenseComprovar bool
	// edicionsFallides: edicions seguides que no s'han aplicat.
	edicionsFallides int
	// visualDemanat: ja s'ha demanat mirar el resultat (visual_gate.go).
	visualDemanat  bool
	visual         visualReview
	compactatAlPas int
	execsSenseTodo int
	// Calibratge de tokens (P14): estimació del prompt del pas en curs i
	// el comptador real abans de demanar-lo.
	estPas        int
	usPas         llm.Usage
	usAmbPas      int
	calibratPas   bool
	lastStepUsage stepUsage
	usageMessages int
	// Recitació del checklist (P18): pas de l'última, i si cal després
	// d'una compactació.
	recitatAlPas  int
	recitaPendent bool
	ultSortida    string
	// lecturesSoles: passos seguits amb una sola lectura (recordatori de
	// demanar-les juntes); avisosLectures: quants cops s'ha recordat.
	lecturesSoles  int
	avisosLectures int
	// mecanic: l'últim lot d'eines ha estat feina que ha anat bé i no
	// informació nova per pensar (Pas.Mecanic). Qualsevol altra cosa —
	// lectures, un vermell, una negativa, una pregunta— el torna a fals.
	mecanic bool

	perExecutar    []llm.ToolCall
	pendents       []llm.ToolCall
	browserReviews map[string]tools.BrowserReview
	// motius: per què cada crida pendent demana permís (per al revisor).
	motius map[string]string
	// forcats: crides que l'usuari ha de confirmar sí o sí (accions
	// irreversibles del navegador, el seu Chrome, PortaDura): ni l'aprovació
	// automàtica ni el revisor les deixen passar.
	forcats  map[string]bool
	actual   llm.ToolCall
	teActual bool
	pregunta *llm.ToolCall
	// decisio: una crida decide triada sense raó, mentre es demana el
	// per què (ownership.go).
	decisio *decisioPendent
	// guies són els avisos per al model (missatges d'usuari) que han sorgit
	// mentre el lot d'eines encara no estava complet. Un missatge d'usuari
	// entre els tool results d'un mateix assistant trenca el protocol i els
	// proveïdors estrictes responen 400: s'afegeixen quan totes les crides
	// del lot ja tenen resultat (buidaGuies a Seguent).
	guies []string
	// evsInici són events del començament del torn (la decisió de
	// disseny) que es pinten amb el primer pas.
	evsInici []Event

	autoInici          time.Time
	autoCheckpoint     int
	autoNextCheckpoint int
	checkpointPendent  bool
	longRunChecked     bool

	sintesiDemanada bool
	// esgotat: la síntesi l'ha forçada el motor (pressupost, model encallat
	// repetint, topall autònom, FINAL a l'ampliació), no una resposta del
	// model. El client ho diu abans del resum perquè una feina tallada no
	// sembli una feina acabada.
	esgotat bool
	// sintesiReintent: la síntesi ja s'ha reintentat un cop per context.
	sintesiReintent bool
	// interromput és l'error que ha tallat el torn a mig camí (timeout,
	// proveïdor caigut, context que no hi cap) quan ja s'havia fet feina:
	// en comptes de morir, el torn tanca amb síntesi i ho diu. "" = no.
	interromput string
	// avisPassosAl és el límit per al qual ja s'ha avisat el model que
	// li queden pocs passos (AvisPassosRestants), per no repetir-ho.
	avisPassosAl int
	// avisatRespondre: AvisRespondre ja s'ha donat (OpcionsTorn.RespondreAl).
	avisatRespondre bool
	// sintesiEinaReintent: la síntesi ha tornat només una crida d'eina i
	// s'ha tornat a demanar dient que no n'hi ha (una vegada).
	sintesiEinaReintent bool
	// recuperacions de context seguides: el topall evita un bucle si el
	// proveïdor continua dient que no hi cap per molt que es retalli.
	recuperacions int
	acabat        bool
	// fallit distingeix «el torn s'ha acabat» de «el torn s'ha mort».
	// Sense això, qui condueix no pot saber si ha de donar error.
	fallit   bool
	motiu    string
	resposta string

	// Hooks del cicle de vida (lifecycle_motor.go).
	hooksIniciats bool
	hookBloqueig  string
	stopContinues int

	// caps: debug gate, apostes i crític del pla (motor_caps.go).
	caps capsTorn

	// notaDocs és el que la persona ha canviat als documents de la sessió
	// (notaDocs a doc_tool.go). Va al model a cada pas però no a Hist, que
	// és el que es desa i es pinta.
	notaDocs string
	// marcaDocs apunta la nota com a vista; es crida al primer pas del
	// model que respon (RepPasRaonat).
	marcaDocs func()
}

// NouTorn arrenca un torn.
func NouTorn(o OpcionsTorn) *Torn {
	if o.MaxSteps <= 0 {
		o.MaxSteps = 40
	}
	t := &Torn{o: o, Hist: append([]llm.Message{}, o.Hist...)}
	task := VisualTaskText(o.Tasca)
	t.focus.enabled = (o.Mode == ModeCode || o.Mode == ModeAutonomous) && (changeUI.MatchString(task) || FocusHint(o.Mode, o.Tasca, false) != "")
	t.visual.game = !o.SenseCaptura && (o.Mode == ModeCode || o.Mode == ModeAutonomous || o.Mode == ModeDebug) && (o.GameContinuation || gameRequest.MatchString(task))
	t.autoInici = time.Now()
	if o.Cfg != nil {
		t.autoNextCheckpoint = o.Cfg.AutonomousConfig().CheckpointEvery
	}
	return t
}

// dirProjecte és el directori de feina del torn: el workspace o, si no n'hi
// ha, el projecte de la política.
func (t *Torn) dirProjecte() string {
	if t.o.Workspace != "" {
		return t.o.Workspace
	}
	if t.o.Pol != nil {
		return t.o.Pol.ProjectDir
	}
	return ""
}

// Tasca és la tasca del torn (el revisor automàtic la llegeix).
func (t *Torn) Tasca() string { return t.o.Tasca }

// Passos i Limit són per a la línia d'estat.
func (t *Torn) Passos() int { return t.passos }
func (t *Torn) Limit() int  { return t.o.MaxSteps + t.extres }

// FinalChunk lets drivers reserve review time without increasing the budget.
func (t *Torn) FinalChunk() bool { return t.ultimTros() }

// Execucions són les eines executades de debò en aquest torn.
func (t *Torn) Execucions() int { return t.execs }

// Acabat diu si el torn ja no demanarà res més.
func (t *Torn) Acabat() bool { return t.acabat }

// Fallit diu si el torn s'ha mort (error) en comptes d'acabar.
func (t *Torn) Fallit() bool { return t.fallit }

// Interromput és l'error que ha tallat el torn quan ja hi havia feina
// feta ("" si no n'hi ha hagut): la resposta és una síntesi parcial.
func (t *Torn) Interromput() string { return t.interromput }

// Esgotat diu si la síntesi final l'ha forçada el motor en comptes de
// ser la resposta del model (pressupost exhaurit, encallat, topall).
func (t *Torn) Esgotat() bool { return t.esgotat }

// Resposta és el text final (buit si encara no n'hi ha).
func (t *Torn) Resposta() string { return t.resposta }

// EsperaUsuari diu si el motor està aturat esperant una persona (permís
// o pregunta). Serveix al client per no encuar-hi feina a sobre.
func (t *Torn) EsperaUsuari() bool { return t.pregunta != nil || t.teActual }

// autonom diu si el torn corre en mode autònom.
func (t *Torn) autonom() bool { return t.o.Mode == ModeAutonomous }

// potEscriure diu si el torn té eines per canviar fitxers: en un mode de
// només lectura, anunciar no deixa cap feina a mitges.
func (t *Torn) potEscriure() bool { return !ReadOnlyMode(t.o.Mode) }

// histAmbSys posa el system prompt al davant i garanteix que l'històric
// sigui enviable: si el torn ha quedat amb crides d'eina sense resposta
// (pregunta ajornada, cancel·lació a mig pas), els proveïdors estrictes
// responen 400 a cada intent posterior. SanitizeHist aplan aquelles
// crides abans que surtin pel cable.
func (t *Torn) histAmbSys() []llm.Message {
	sys := ""
	if t.o.SysPrompt != nil {
		sys = t.o.SysPrompt()
	}
	if t.visual.game {
		sys = strings.TrimSpace(sys + "\n\n" + gameBrief)
	}
	if t.notaDocs != "" {
		sys = strings.TrimSpace(sys + "\n\n" + t.notaDocs)
	}
	// Les imatges d'eines més velles no es tornen a enviar. Les
	// sortides d'eina velles no es retallen aquí: fer-ho a cada pas movia la
	// frontera del retall a cada crida i trencava la caché de prefix (zen,
	// DeepSeek, llama.cpp) a cada pas, i el model tornava a cridar les eines
	// per recuperar el que s'havia arxivat. Les emmascara histcompact, per
	// blocs i amb histèresi, quan l'historial passa el llindar.
	limit := 0
	if t.o.LocalVisual {
		limit = 4 // two viewports, before and after
	}
	base := t.oldWrites.view(dropSeenToolImages(llm.SanitizeHist(t.Hist), limit))
	if sys == "" {
		return append([]llm.Message{}, base...)
	}
	return append([]llm.Message{{Role: "system", Content: sys}}, base...)
}

// Seguent diu què cal fer ara. No té efectes secundaris més enllà de
// consumir la feina que entrega (les crides a executar, l'aprovació en
// curs): cridar-lo dues vegades seguides sense alimentar-lo no torna la
// mateixa ordre per sempre.
func (t *Torn) Seguent() Pas {
	if t.autonom() && !t.longRunChecked {
		t.longRunChecked = true
		if t.o.Cfg != nil && t.o.Rol != nil {
			provider, model := t.o.Rol()
			if !t.o.Cfg.LongRunsAllowed(provider, model) {
				t.acabat, t.fallit = true, true
				t.motiu = "el model " + provider + "/" + model + " no està habilitat per a tirades llargues"
				return Pas{Ordre: OrdreError, Text: t.motiu, Passos: t.passos, Limit: t.Limit()}
			}
		}
	}
	if !t.hooksIniciats && !t.acabat {
		t.hooksIniciats = true
		t.hooksInici()
		t.capsInici()
		if !t.acabat {
			t.decisioInici()
		}
		if dir := t.dirTorn(); dir != "" {
			t.notaDocs, t.marcaDocs = notaDocs(dir, firstOf(t.o.Sessio, procSession))
		}
	}
	if t.acabat {
		if t.fallit {
			return Pas{Ordre: OrdreError, Text: t.motiu, Passos: t.passos, Limit: t.Limit()}
		}
		return Pas{Ordre: OrdreAcaba, Text: t.resposta, Passos: t.passos, Limit: t.Limit()}
	}
	if t.pregunta != nil {
		return t.pas(Pas{Ordre: OrdrePregunta, Call: *t.pregunta})
	}
	if len(t.perExecutar) > 0 {
		calls := t.perExecutar
		t.perExecutar = nil
		return t.pas(Pas{Ordre: OrdreExecuta, Calls: calls})
	}
	if len(t.pendents) > 0 {
		t.actual, t.pendents = t.pendents[0], t.pendents[1:]
		t.teActual = true
		if t.o.AutoAprova != nil && t.o.AutoAprova() && !t.forcats[t.actual.ID] {
			// Aprovació automàtica: no es molesta ningú, però la crida
			// passa pel mateix camí (i pel mateix comptador).
			t.teActual = false
			return t.pas(Pas{Ordre: OrdreExecuta, Calls: []llm.ToolCall{t.actual}})
		}
		if !t.autonom() && t.o.Revisor != nil && !t.forcats[t.actual.ID] {
			return t.revisa()
		}
		return t.pas(Pas{Ordre: OrdreAprova, Call: t.actual})
	}
	// A partir d'aquí totes les crides del lot tenen resultat: ja es poden
	// afegir els avisos i el checkpoint (tots dos són missatges d'usuari).
	t.buidaGuies()
	if t.checkpointPendent {
		t.checkpointPendent = false
		return t.pas(Pas{Ordre: OrdreCheckpoint})
	}
	// Historial curt però pesant (tres lectures grosses al primer pas): no
	// hi ha res a resumir, i abans s'enviava sencer fins que el proveïdor el
	// rebutjava o, pitjor, en truncava el principi en silenci. S'emmascaren
	// les sortides d'eina més antigues fins que hi cap; les dues més noves
	// es queden senceres.
	if t.o.Finestra != nil && len(t.Hist) > 0 && len(t.Hist) <= KeepRecentOnCompact+1 && t.compactatAlPas != t.passos+1 {
		window, budget := t.o.Finestra()
		if h := t.histAmbSys(); budget > 0 && NeedsCompact(t.estima(h), budget) && !t.keepMeasuredHistory(h, window) {
			t.compactatAlPas = t.passos + 1
			sys := ""
			if t.o.SysPrompt != nil {
				sys = t.o.SysPrompt()
			}
			fits := func(h []llm.Message) bool {
				if sys != "" {
					h = append([]llm.Message{{Role: "system", Content: sys}}, h...)
				}
				return !NeedsCompact(t.estima(h), budget)
			}
			if podat, n := PruneToolOutputsUntil(t.Hist, fits); n > 0 {
				t.Hist = podat
			}
		}
	}
	// Fer lloc també abans d'ampliar o sintetitzar: una tasca llarga pot
	// haver cabut a cada pas i, tot i així, desbordar el context al resum.
	if t.o.Finestra != nil && len(t.Hist) > KeepRecentOnCompact+1 && t.compactatAlPas != t.passos+1 {
		window, budget := t.o.Finestra()
		if h := t.histAmbSys(); budget > 0 && NeedsCompact(t.estima(h), budget) && !t.keepMeasuredHistory(h, window) && !t.fitWrittenCode(h, budget) {
			t.compactatAlPas = t.passos + 1
			return t.pas(Pas{Ordre: OrdreCompacta, Budget: budget, Hist: t.histAmbSys()})
		}
	}
	// Síntesi ja decidida (el model ha dit FINAL, o s'ha encallat
	// repetint): es tanca amb resum encara que quedin passos. Va abans
	// del pressupost perquè la decisió no depèn del comptador.
	if t.sintesiDemanada {
		return t.pas(Pas{Ordre: OrdreSintesi, Hist: append(t.histAmbSys(), llm.Message{Role: "user", Content: t.finalPrompt()})})
	}
	// Amb avenços no es pregunta: el model ja tanca quan respon sense eines.
	// Cada pregunta era una crida de més que tallava feina a mitges
	// («CONTINUE 1» i s'ha acabat) o feia passar per esgotada una d'acabada.
	// Els topalls són els de potAmpliar.
	if t.passos >= t.Limit() && t.avenca() && t.potAmpliar() {
		t.amplia(ChunkAmpliacio)
	}
	// Pressupost exhaurit sense resultats nous: es pregunta al model si val
	// la pena continuar; si no, síntesi final. Mai un torn buit. Quan el torn
	// s'ha fet llarg (ampliacions gastades o ratxa de vermelles), la
	// síntesi demana l'estat real del verd i del vermell: és el
	// checkpoint amb l'usuari que abans ningú feia mai.
	if t.passos >= t.Limit() {
		if t.potAmpliar() {
			return t.pas(Pas{Ordre: OrdreAmplia, Hist: append(t.histAmbSys(), llm.Message{Role: "user", Content: t.ambIdioma(t.preguntaAmplia())})})
		}
		t.sintesiDemanada = true
		t.esgotat = true
		return t.pas(Pas{Ordre: OrdreSintesi, Hist: append(t.histAmbSys(), llm.Message{Role: "user", Content: t.finalPrompt()})})
	}
	// Últims passos de l'últim tros: el model ho sap i pot tancar amb
	// resposta pròpia en comptes de topar amb el límit a mitja lectura.
	if t.passos > 0 && t.Limit()-t.passos == PassosAvis && t.avisPassosAl != t.Limit() && t.ultimTros() {
		t.avisPassosAl = t.Limit()
		t.Hist = AfegeixUsuari(t.Hist, AvisPassosRestants(PassosAvis))
	}
	if t.o.RespondreAl > 0 && t.passos == t.o.RespondreAl && !t.avisatRespondre {
		t.avisatRespondre = true
		t.Hist = AfegeixUsuari(t.Hist, AvisRespondre)
	}
	t.passos++
	hist := t.histAmbSys()
	t.preparaCalibratge(hist)
	predicted := t.nextPromptSize(hist, t.estPas, t.passos)
	return t.pas(Pas{Ordre: OrdrePasModel, Hist: hist, Mecanic: t.mecanic, promptSize: predicted})
}

// model és el model del rol de l'agent ("" si el client no ho diu).
func (t *Torn) model() string {
	if t.o.Rol == nil {
		return ""
	}
	_, m := t.o.Rol()
	return m
}

// estima és la mida d'un historial amb el calibratge del model (P14).
func (t *Torn) estima(h []llm.Message) int { return EstimaCalibrat(t.model(), h) }

// preparaCalibratge apunta l'estimació del prompt que surt ara i com
// estava el comptador real, per comparar-los quan torni la resposta.
func (t *Torn) preparaCalibratge(hist []llm.Message) {
	t.usageMessages = len(hist)
	t.estPas = llm.EstimateTokens(hist)
	t.calibratPas = false
	t.usPas, t.usAmbPas = llm.Usage{}, 0
	if t.o.Usage != nil {
		t.usPas, _, t.usAmbPas = t.o.Usage.Total()
	}
}

// CalibraPrompt dona al motor els prompt_tokens reals del pas que acaba
// de tornar, per als clients que no li passen el comptador (TUI). Un pas
// només calibra una vegada.
func (t *Torn) CalibraPrompt(promptTokens int) {
	if t.calibratPas || t.estPas <= 0 || promptTokens <= 0 {
		return
	}
	t.calibratPas = true
	CalibraTokens(t.model(), t.estPas, promptTokens)
	if t.o.Rol != nil {
		provider, model := t.o.Rol()
		t.lastStepUsage = stepUsage{provider: provider, model: model, step: t.passos, messages: t.usageMessages, estimate: t.estPas, prompt: promptTokens}
	}
}

// calibraDelComptador fa el mateix a partir del comptador del torn: si
// des de preparaCalibratge hi ha exactament una crida amb usage, els
// tokens de prompt que ha sumat són els d'aquest pas.
func (t *Torn) calibraDelComptador() {
	if t.o.Usage == nil || t.calibratPas {
		return
	}
	u, _, amb := t.o.Usage.Total()
	if amb != t.usAmbPas+1 {
		return
	}
	t.CalibraPrompt(u.PromptTokens - t.usPas.PromptTokens)
	if t.lastStepUsage.step == t.passos {
		t.lastStepUsage.completion = u.CompletionTokens - t.usPas.CompletionTokens
	}
}

// revisa passa la crida en curs pel revisor automàtic (mode auto-review).
func (t *Torn) revisa() Pas {
	c := t.actual
	ctx := t.o.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	dir := t.dirProjecte()
	d := t.o.Revisor(ctx, ReviewRequest{
		Task: t.o.Tasca, Mode: t.o.Mode, Dir: dir, Call: c,
		Reason: t.motius[c.ID], Recent: t.Hist,
	})
	// El motiu es conserva: si el revisor torna a l'usuari, la targeta de
	// permís el mostra (navegador: «actuar a botiga.cat»).
	if ctx.Err() != nil {
		// Torn cancel·lat mentre es revisava: que el conductor ho vegi.
		return t.pas(Pas{Ordre: OrdreAprova, Call: c})
	}
	switch d.Decision {
	case ReviewAllow:
		t.teActual = false
		ev := Event{Tipus: EvNota, Text: ReviewNote(d), Eina: c.Function.Name, ID: c.ID, Revisio: &d}
		return t.pas(Pas{Ordre: OrdreExecuta, Calls: []llm.ToolCall{c}, Revisio: &d, Events: []Event{ev}})
	case ReviewDeny:
		t.teActual = false
		t.Hist = append(t.Hist, ToolMsg(c, ReviewDeniedText(d)))
		t.mecanic = false
		ev := Event{Tipus: EvResultat, Eina: c.Function.Name, Text: "bloquejada: " + ReviewNote(d), Fallada: true, ID: c.ID, Revisio: &d}
		seg := t.Seguent()
		seg.Events = append([]Event{ev}, seg.Events...)
		return seg
	case ReviewAsk:
		ev := Event{Tipus: EvNota, Text: ReviewNote(d), Eina: c.Function.Name, ID: c.ID, Revisio: &d}
		return t.pas(Pas{Ordre: OrdreAprova, Call: c, Revisio: &d, Events: []Event{ev}})
	}
	return t.pas(Pas{Ordre: OrdreAprova, Call: c})
}

// pas omple els camps comuns.
func (t *Torn) pas(p Pas) Pas {
	p.Passos, p.Limit = t.passos, t.Limit()
	if p.Ordre == OrdreExecuta {
		p.toolSession, p.browserReviews = t.o.Sessio, t.browserReviews
	}
	if len(t.evsInici) > 0 {
		p.Events = append(t.evsInici, p.Events...)
		t.evsInici = nil
	}
	return p
}

// finalPrompt tria la síntesi (FinalPromptPer).
func (t *Torn) finalPrompt() string {
	p := synthesisEvidence(t.Hist) + FinalPromptPer(t.passos, t.ampliacions, t.ratxa)
	if t.esgotat {
		p += "\nPartial turn (" + t.StopReason() + "). Give a short handoff with completed work, exact file:symbol locations, the remaining change and next verification. Do not claim completion."
	}
	if gap := t.visual.gap(); gap != "" {
		p += "\n" + gap + "Only claim the checks actually completed."
	}
	if t.sintesiEinaReintent {
		p += "\n\n" + sintesiSenseEines
	}
	return t.ambIdioma(p)
}

// ambIdioma repeteix la directiva d'idioma de la sessió al final d'un
// prompt que va just abans de la resposta (síntesi, ampliació): és l'últim
// que llegeix el model, i sense això un model ràpid podia respondre en la
// llengua dels fitxers o de les eines.
func (t *Torn) ambIdioma(p string) string {
	lang := "en"
	if t.o.Cfg != nil {
		lang = t.o.Cfg.Lang()
	}
	return p + "\n\n" + config.LanguageDirective(lang)
}

// demanaSeguir fa continuar un torn que ja havia respost: la resposta nova
// substitueix l'anterior, i per això ha de ser sencera. Es diu que l'avís és automàtic: si semblava de
// l'usuari, el model passava a contestar en anglès, l'idioma de l'avís.
func (t *Torn) demanaSeguir(guia string) {
	t.Hist = append(t.Hist, llm.Message{Role: "user", Content: avisAutomatic + guia + respostaSencera})
}

// RequestRevision leaves the normal permission and step limits in force.
func (t *Torn) RequestRevision(note string) {
	if note != "" {
		t.demanaSeguir(note)
	}
}

// sintesiSenseEines s'afegeix a la síntesi quan el primer intent ha estat
// una crida d'eina en comptes d'una resposta.
const sintesiSenseEines = "Tools are disabled now. Do not write any tool call (no tool_call, DSML or function markup): answer in plain text with what you did, what you verified and what is still left."

// potAmpliar diu si val la pena demanar més pressupost: queden
// ampliacions, no s'està encallat repetint, i (si ja n'ha demanat) ha
// executat eines de noves des de l'última. La ratxa de comprovacions
// vermelles també ho bloqueja: l'incident de 2026-09-28 (146 passos per
// una tasca trivial) va viure d'ampliacions concedides a un model que
// només «avançava» tornant a correr la mateixa suite vermella.
func (t *Torn) potAmpliar() bool {
	if t.o.SenseAmpliacions {
		return false
	}
	if t.ampliacions >= t.maxAmpliacions() || t.doomStalls >= 2 {
		return false
	}
	if t.ratxa.BloquejaAmpliacio(t.autonom()) {
		return false
	}
	if t.ampliacions > 0 && t.execs <= t.execsSnap {
		return false
	}
	return true
}

// avenca diu si el tros que s'acaba ha donat prou per obrir-ne un altre sense
// preguntar. Una exploració que només llegeix sí que ho ha de justificar.
func (t *Torn) avenca() bool {
	done, _ := t.todoEstat()
	return t.autonom() || done > t.evidence.done || t.evidence.canExtend(t.ampliacions)
}

// minAmpliacio és el marge mínim d'un tros: amb «CONTINUE 1» el model feia la
// crida i el torn es tancava abans de poder respondre.
const minAmpliacio = 5

// amplia obre un tros més de n passos.
func (t *Torn) amplia(n int) {
	t.extres += n
	t.ampliacions++
	t.execsSnap = t.execs
	t.evidence.resetChunk()
	t.evidence.done, _ = t.todoEstat()
}

// maxAmpliacions és el topall d'ampliacions del torn segons el mode.
func (t *Torn) maxAmpliacions() int {
	if t.autonom() && t.o.Cfg != nil {
		a := t.o.Cfg.AutonomousConfig()
		return (a.MaxToolSteps + ChunkAmpliacio - 1) / ChunkAmpliacio
	} else if !t.autonom() {
		// Interactiu: hi ha una persona mirant la pantalla, i el
		// contracte és parlar-hi cada tres trossos, no dotze.
		return MaxAmpliacionsInteractiu
	}
	return MaxAmpliacions
}

// ultimTros diu si el tros de passos en curs és l'últim: en acabar-se no
// hi haurà ampliació possible (topall dur o ampliacions gastades).
func (t *Torn) ultimTros() bool {
	return t.o.SenseAmpliacions || t.ampliacions >= t.maxAmpliacions()
}

// lang és la llengua de la sessió ("en" sense config).
func (t *Torn) lang() string {
	if t.o.Cfg != nil {
		return t.o.Cfg.Lang()
	}
	return "en"
}

// Cancella tanca el torn per voluntat de l'usuari.
func (t *Torn) Cancella() []Event {
	t.acabat = true
	if t.decisio != nil {
		// La pregunta en curs és el «per què?»: el resultat va a la
		// crida decide original.
		orig := t.decisio.call
		t.pregunta, t.decisio = &orig, nil
	}
	if t.pregunta != nil {
		t.Hist = append(t.Hist, ToolMsg(*t.pregunta, NotExecutedResult))
	}
	t.pregunta = nil
	t.descartaPendents()
	return []Event{notaClau("est.agentCancel")}
}

// NotExecutedResult és el tool result de les crides que el torn ja no
// executarà (cancel·lat, topall, ratxa). Sense resultat, l'assistant amb
// tool_calls quedaria orfe i el proveïdor rebutjaria l'historial sencer.
const NotExecutedResult = "NOT EXECUTED: the turn stopped before this call ran."

// descartaPendents tanca les crides que ja no s'executaran amb un resultat
// explícit i les treu de la cua.
func (t *Torn) descartaPendents() {
	for _, c := range t.perExecutar {
		t.Hist = append(t.Hist, ToolMsg(c, NotExecutedResult))
	}
	if t.teActual {
		t.Hist = append(t.Hist, ToolMsg(t.actual, NotExecutedResult))
	}
	for _, c := range t.pendents {
		t.Hist = append(t.Hist, ToolMsg(c, NotExecutedResult))
	}
	t.perExecutar, t.pendents, t.teActual = nil, nil, false
}

// loteComplet diu si totes les crides de l'últim assistant ja tenen
// resultat (cap per executar, cap esperant aprovació ni resposta).
func (t *Torn) loteComplet() bool {
	return len(t.perExecutar) == 0 && len(t.pendents) == 0 && !t.teActual && t.pregunta == nil
}

// buidaGuies afegeix a l'historial els avisos ajornats (vegeu guies).
func (t *Torn) buidaGuies() {
	for _, g := range t.guies {
		t.Hist = append(t.Hist, llm.Message{Role: "user", Content: g})
	}
	t.guies = nil
}

// mor tanca el torn amb un error.
func (t *Torn) mor(text string) []Event {
	t.acabat, t.fallit, t.motiu = true, true, text
	t.resposta = ""
	return []Event{errEv(text)}
}

// RepPas alimenta el motor amb la resposta del model a OrdrePasModel (o
// a OrdreSintesi: allà no hi ha eines i el text és la resposta final).
func (t *Torn) RepPas(content string, calls []llm.ToolCall, err error) []Event {
	return t.RepPasRaonat(content, "", calls, err)
}

// RepPasCapturat conserva la resposta del proveïdor només dins de la
// cadena en curs, també quan una guia allarga un pas que semblava final.
func (t *Torn) RepPasCapturat(content string, capture *llm.ReasoningCapture, calls []llm.ToolCall, err error) []Event {
	return t.repPas(content, "", capture, calls, err)
}

func (t *Torn) RepPasRaonat(content, reasoning string, calls []llm.ToolCall, err error) []Event {
	return t.repPas(content, reasoning, nil, calls, err)
}

func (t *Torn) repPas(content, reasoning string, capture *llm.ReasoningCapture, calls []llm.ToolCall, err error) []Event {
	if err != nil {
		return t.repError(err)
	}
	if t.marcaDocs != nil {
		t.marcaDocs()
		t.marcaDocs = nil
	}
	t.calibraDelComptador()
	t.serverRetries = 0
	t.reasoningRetries = 0
	t.stallRetries = 0
	t.streamRetries = 0
	t.recuperacions = 0
	t.mecanic = false // fins que RepExecucions digui el contrari
	msg := llm.Message{Role: "assistant", Content: content, ToolCalls: calls}
	if len(calls) > 0 {
		msg.ReasoningContent = reasoning
		capture.Attach(&msg)
		t.textRetries = 0
		t.cridaTallada = 0
	}
	t.Hist = append(t.Hist, msg)
	if len(calls) == 0 {
		i := len(t.Hist) - 1
		evs := t.repFinal(content)
		if !t.acabat && i < len(t.Hist) {
			capture.Attach(&t.Hist[i])
		}
		return evs
	}
	return t.repCrides(calls)
}

// repError decideix si es reintenta el pas o si el torn es dona per mort.
func (t *Torn) repError(err error) []Event {
	var budgetError *autonomousTimeLimitError
	if t.o.Mode == ModeAutonomous && errors.As(err, &budgetError) {
		t.stopReason = "time"
		t.sintesiDemanada, t.esgotat = true, true
		t.perExecutar, t.pendents, t.teActual = nil, nil, false
		return []Event{avisClau("app.autonomAturat", budgetError.Error())}
	}
	// Topall de recuperacions seguides: si el proveïdor continua dient que
	// no hi cap per molt que es retalli, és millor morir amb l'error que
	// fer voltes (la web el tenia a 5; el motor no en tenia cap).
	if ok, actual := ParseContextExceeded(err); ok && t.recuperacions < 5 {
		if evs, fet := t.retallaPerContext(actual); fet {
			t.recuperacions++
			// El pas no s'ha arribat a fer: no compta.
			if t.passos > 0 {
				t.passos--
			}
			return evs
		}
	}
	// 400 amb cos buit d'un endpoint que normalment explica (zen torna
	// {"model":"..."} quan l'upstream s'ofega): amb un històric gran és
	// context excedit encara que no ho digui. Es retalla i es torna a
	// provar; si no és això, la segona fallada ja dirà el motiu.
	if llm.Buit400(err) && t.recuperacions < 2 && llm.EstimateTokens(t.histAmbSys()) > 24_000 {
		if evs, fet := t.retallaPerContext(0); fet {
			t.recuperacions++
			if t.passos > 0 {
				t.passos--
			}
			return evs
		}
	}
	// Un upstream estricte ha rebutjat l'historial per un reasoning_content
	// que no hi era. El mateix historial sol passar al reintent (l'encaminador
	// tria un altre upstream): una vegada, sense guia i sense gastar pas.
	if llm.IsReasoningRoundTripError(err) && t.reasoningRetries < 1 {
		t.reasoningRetries++
		if t.passos > 0 {
			t.passos--
		}
		return []Event{notaClau("app.serverReintentCurt")}
	}
	// Pas tallat per inactivitat: el proveïdor no ha enviat res (una
	// petició encallada al servidor, vist el 2026-10-28: 12 minuts sense
	// cap byte; la mateixa ordre tornada a llançar va anar bé). Es torna a
	// demanar el mateix pas una vegada seguida, sense guia i sense gastar pas.
	if IsModelStall(err) && t.stallRetries < 1 && !t.cancellat(err) {
		t.stallRetries++
		if t.passos > 0 {
			t.passos--
		}
		return []Event{avisClau("app.reintentModel", "agent: "+err.Error())}
	}
	// Crida d'eina tallada per max_tokens fins i tot després de continuar-la:
	// no s'ha executat res. El model ha de saber per què i com fer-ho (per
	// parts); tornar-li a demanar el mateix la tallaria al mateix lloc. El pas
	// compta: s'ha gastat de debò.
	var tallada *llm.CallTruncatedError
	if errors.As(err, &tallada) && t.cridaTallada < 2 {
		t.cridaTallada++
		t.Hist = append(t.Hist, llm.Message{Role: "user", Content: GuiaCridaTallada(tallada.Tool)})
		return []Event{avis("agent: " + err.Error())}
	}
	// Stream tallat abans del senyal final (connexió caiguda a mitja
	// resposta): res d'aquell pas s'ha executat, es torna a demanar. El client
	// ja ho fa quan ningú ha vist el text; això cobreix els que el pinten en
	// directe, on abans una connexió caiguda tancava el torn amb un resum.
	var tall *llm.StreamInterruptedError
	if errors.As(err, &tall) && t.streamRetries < 2 && !t.cancellat(err) {
		t.streamRetries++
		if t.passos > 0 {
			t.passos--
		}
		return []Event{avisClau("app.reintentModel", "agent: "+err.Error())}
	}
	// Error de servidor a mig torn (un 5xx: la petició ha arribat al
	// proveïdor): es reintenta amb guia (sovint la crida era degenerada)
	// abans de donar la feina per perduda. Els errors de xarxa no: el client
	// ja ha fet els seus reintents, i guiar el model per una petició que no
	// li ha arribat no té sentit.
	if llm.IsServerError(err) && t.serverRetries < 2 {
		t.serverRetries++
		t.Hist = append(t.Hist, llm.Message{Role: "user", Content: GuiaErrorServidor(err)})
		if t.passos > 0 {
			t.passos--
		}
		return []Event{notaClau("app.serverReintentCurt")}
	}
	// Error que ja no es reintenta, però amb feina feta: no es llença.
	// Una crida final sense eines resumeix el que hi ha (si el proveïdor
	// tampoc respon, RepSintesi en fa el resum mecànic). Cancel·lar no
	// entra aquí: és l'usuari qui ha dit prou.
	if t.execs > 0 && t.interromput == "" && !t.cancellat(err) {
		t.interromput = err.Error()
		t.sintesiDemanada = true
		t.descartaPendents()
		return []Event{avis("agent: error: " + err.Error() + " — " + t.textInterromput())}
	}
	return t.mor("agent: error: " + err.Error())
}

// cancellat diu si l'error ve d'una cancel·lació de l'usuari (o del torn).
func (t *Torn) cancellat(err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	return t.o.Ctx != nil && errors.Is(t.o.Ctx.Err(), context.Canceled)
}

// textInterromput és la nota que acompanya la síntesi després d'un error.
func (t *Torn) textInterromput() string {
	if t.lang() == "ca" {
		return "resumeixo la feina feta fins ara"
	}
	return "summarising the work done so far"
}

// retallaPerContext fa lloc a l'historial quan el proveïdor diu que el
// prompt no hi cap (actual és la finestra que ha dit, 0 si no l'ha dit).
// Torna si ha pogut treure res.
func (t *Torn) retallaPerContext(actual int) ([]Event, bool) {
	if actual > 0 {
		if t.o.Rol != nil && t.o.Cfg != nil {
			prov, model := t.o.Rol()
			if p, hi := t.o.Cfg.Providers[prov]; hi {
				LearnWindow(p.BaseURL, model, actual)
			}
		}
		if t.o.AprenFinestra != nil {
			t.o.AprenFinestra(actual)
		}
	}
	if len(t.Hist) == 0 {
		return nil, false
	}
	abans := len(t.Hist)
	finestra := actual
	if finestra <= 0 && t.o.Finestra != nil {
		finestra, _ = t.o.Finestra()
	}
	if finestra <= 0 {
		finestra = DefaultWindow
	}
	fits := func(hist []llm.Message) bool {
		sys := ""
		if t.o.SysPrompt != nil {
			sys = t.o.SysPrompt()
		}
		if sys != "" {
			hist = append([]llm.Message{{Role: "system", Content: sys}}, hist...)
		}
		return !NeedsCompact(t.estima(hist), finestra)
	}
	podat, retallades := PruneToolOutputsUntil(t.Hist, fits)
	// La resposta exacta del proveïdor és autoritària: si retallar les
	// sortides no basta, reduïm la cua fins que el prompt torni a cabre.
	// TrimKeepSafe conserva la tasca en curs encara que haguem de treure
	// les crides d'eina i els resultats més recents.
	for keep := KeepRecentOnCompact; !fits(podat) && keep >= 0; keep-- {
		podat = TrimKeepSafe(podat, keep)
	}
	if len(podat) < len(t.Hist) || retallades > 0 {
		t.Hist = podat
		return []Event{notaClau("compact.fet", abans, len(t.Hist), 0)}, true
	}
	return nil, false
}

// repFinal tracta un torn que acaba sense cridar cap eina.
func (t *Torn) repFinal(content string) []Event {
	var evs []Event
	final := strings.TrimSpace(content)
	// Alguns models escriuen la crida d'eina al cos del missatge quan
	// l'estructurada no els surt. El text mai s'executa: es guia el model
	// perquè la refaci, amb topall.
	_, hiEra := SenseEinaText(final)
	if hiEra && t.textRetries < 2 {
		t.textRetries++
		t.Hist = append(t.Hist, llm.Message{Role: "user", Content: GuiaEinaText})
		return append(evs, nota(AvisEinaText))
	}
	if hiEra {
		// Tercera vegada: aquest model no en sap. El que queda fora de la
		// crida és el preàmbul («Let me edit it.»), no la resposta: abans
		// sortia com a final d'un torn acabat bé. Síntesi honesta del que
		// hi ha fet, i el torn queda com a no acabat.
		t.stopReason = "invalid_tool"
		t.sintesiDemanada, t.esgotat = true, true
		return append(evs, nota(AvisEinaText))
	}
	if final == "" {
		// Resposta buida (el proveïdor tanca sense contingut, o el model
		// només ha pensat): un cop, síntesi sense eines, com feia la web.
		// Si la síntesi també surt buida, RepSintesi avisa amb tornBuit.
		if !t.sintesiDemanada {
			t.sintesiDemanada = true
			return evs
		}
		t.acabat = true
		return append(evs, notaClau("app.tornBuit", t.passos, t.Limit()))
	}
	// Torn tancat amb passos pendents al checklist: típic del model que
	// anuncia què farà i s'atura. Es guia i continua, amb topall.
	if fets, total := t.todoEstat(); total > 0 && fets < total && t.todosRetries < 2 {
		t.todosRetries++
		t.demanaSeguir(GuiaTodosPendents)
		return append(evs, notaClau("app.todosPendents", fets, total))
	}
	// Tasca de reparació amb l'última eina en vermell: sense això el
	// model afirma èxit igualment (mesurat en local).
	repairFailure := TascaDeReparacio(t.o.Tasca) && SemblaFracas(t.ultSortida)
	if t.ratxa.missingOnly && t.verifRetries == 0 && (repairFailure || t.canviSenseComprovar) {
		t.verifRetries++
		t.demanaSeguir(missingCheckGuidance)
		msg := "A check could not run. Reviewing alternative evidence…"
		if t.o.Cfg != nil && t.o.Cfg.Lang() == "ca" {
			msg = "No he pogut executar una comprovació. Reviso les proves alternatives…"
		}
		return append(evs, nota(msg))
	}
	if repairFailure && !t.ratxa.missingOnly && t.verifRetries < 2 {
		t.verifRetries++
		t.demanaSeguir(GuiaVerificacioFallida)
		return append(evs, notaClau("app.verifReintent"))
	}
	// Comprovació vermella, fitxers canviats després i «fet» sense tornar a
	// comprovar: l'última eina és una edició verda i la porta d'abans no
	// ho veia.
	if t.canviSenseComprovar && !t.ratxa.missingOnly && t.verifRetries < 2 {
		t.verifRetries++
		t.demanaSeguir(GuiaCanviSenseComprovar)
		return append(evs, notaClau("app.verifReintent"))
	}
	// Anunci sense acció: diu què farà i tanca sense haver canviat res.
	if t.anunciRetries < 1 && t.canvis == 0 && t.potEscriure() && SemblaAnunci(final) {
		t.anunciRetries++
		t.Hist = append(t.Hist, llm.Message{Role: "user", Content: GuiaAnunciSenseFer})
		return append(evs, notaClau("app.anunciSenseFer"))
	}
	// Fitxers d'interfície tocats sense mirar mai com queden: una vegada.
	if evsVis := t.visualGate(); evsVis != nil {
		return append(evs, evsVis...)
	}
	// Mode debug: la instrumentació GREGAL-DEBUG s'ha de treure abans de
	// tancar (motor_caps.go).
	if evsDebug, segueix := t.debugGate(); segueix {
		return append(evs, evsDebug...)
	} else {
		evs = append(evs, evsDebug...)
	}
	// Hook stop: pot demanar que l'agent continuï abans de tancar.
	if evsStop, segueix := t.hookStop(final); segueix {
		return append(evs, evsStop...)
	} else {
		evs = append(evs, evsStop...)
	}
	t.acabat = true
	t.resposta = final
	return append(evs, Event{Tipus: EvResposta, Text: final})
}

// maxBlocStalls: passos seguits amb totes les crides bloquejades per la
// política abans de tancar la tasca.
const maxBlocStalls = 4

// repCrides aplica permisos i repeticions a les crides d'un pas.
func (t *Torn) repCrides(calls []llm.ToolCall) []Event {
	var evs []Event
	// Decisió en mode autònom: ningú no la pot prendre ara. Queda
	// provisional (crida + ADR) i la resta del pas continua.
	if di := indexDecisio(calls); di >= 0 && t.autonom() {
		evs = t.decideSenseNingu(calls[di])
		resta := append(append([]llm.ToolCall{}, calls[:di]...), calls[di+1:]...)
		if len(resta) == 0 {
			return evs
		}
		return append(evs, t.repCrides(resta)...)
	}
	// Pregunta seleccionable: bloqueja el pas. La resta de crides del
	// mateix pas queden ajornades amb el seu tool_result, perquè cap
	// crida no es quedi sense resposta.
	if qi := IndexPregunta(calls); qi >= 0 {
		return t.repPregunta(calls, qi)
	}
	t.browserReviews = nil
	plans := PlanCalls(t.o.Pol, t.o.Mode, &t.doom, calls)
	t.focus.filter(t.Hist, calls, plans)
	nomesRepetides := true
	var noves []llm.ToolCall
	for i, c := range calls {
		if plans[i].Fixed == "" {
			noves = append(noves, c)
		}
	}
	tallades := t.recercaTallada(noves)
	var executables []llm.ToolCall
	// Give the model one chance to check the product before any files
	// leave the workspace. A verification call in this same batch has
	// no result yet. A retry still goes through the full policy.
	gap := t.visual.deliveryGap(noves)
	deferred := false
	for i, c := range calls {
		evs = append(evs, Event{Tipus: EvCrida, Eina: c.Function.Name, EinaArgs: c.Function.Arguments, ID: c.ID})
		pl := plans[i]
		if gap != "" && pl.Fixed == "" && isGameDelivery(c) {
			msg := "DEFERRED: this delivery was not executed. " + gap + reviewPlayerPath + " Then request delivery again only if authorized."
			t.Hist = append(t.Hist, ToolMsg(c, msg))
			evs = append(evs, Event{Tipus: EvResultat, Eina: c.Function.Name, Text: msg, Fallada: true, ID: c.ID})
			t.visual.asked, deferred = true, true
			continue
		}
		// Pending confirmations also reserve a slot. The next step can
		// propose the rest without prompting for an action we cannot run.
		if pl.Fixed == "" && len(executables)+len(t.pendents) >= MaxCridesPerPas {
			msg := deferredToolCall()
			t.Hist = append(t.Hist, ToolMsg(c, msg))
			evs = append(evs, Event{Tipus: EvResultat, Eina: c.Function.Name, Text: msg, Fallada: true, ID: c.ID})
			continue
		}
		motiuPersona := pl.Reason
		if c.Function.Name == "browser" && pl.Fixed == "" {
			t.browserGate(c, &pl)
		}
		if pl.Fixed == "" && t.o.PortaDura != nil {
			if reason, ask := t.o.PortaDura(c.Function.Name, c.Function.Arguments); ask {
				t.forcaPregunta(c.ID, &pl, reason)
			}
		}
		if tallades[c.ID] {
			text := RecercaEsgotada(t.cridesWeb)
			t.Hist = append(t.Hist, ToolMsg(c, text))
			evs = append(evs, Event{Tipus: EvResultat, Eina: c.Function.Name, Text: text, Fallada: true, ID: c.ID})
			continue
		}
		if pl.Fixed == "" {
			evs = append(evs, t.hookPreTool(c, &pl)...)
		}
		// Una credencial de la persona la confirma ella: ni la porta del
		// navegador ni un hook «allow» la deixen passar sola, i després
		// tampoc l'aprovació automàtica ni el revisor (forcats).
		if pl.Persona && pl.Fixed == "" {
			t.forcaPregunta(c.ID, &pl, motiuPersona)
		}
		if pl.Fixed != "" {
			vista := "bloquejada: " + pl.Reason
			if pl.Reason == "repetida" {
				vista = ""
			} else {
				nomesRepetides = false
			}
			ev := Event{Tipus: EvResultat, Eina: c.Function.Name, Text: vista, Fallada: true, ID: c.ID}
			if vista == "" {
				ev.Clau = "app.repetida"
			}
			evs = append(evs, ev)
			t.Hist = append(t.Hist, ToolMsg(c, pl.Fixed))
			continue
		}
		// Aposta de confiança (motor_caps.go): abans de saber si demana permís.
		t.preparaAposta(c)
		if pl.Ask && (pl.ForceAsk || !(t.o.Recordat != nil && t.o.Recordat(c.Function.Name, c.Function.Arguments))) {
			t.pendents = append(t.pendents, c)
			if t.motius == nil {
				t.motius = map[string]string{}
			}
			t.motius[c.ID] = pl.Reason
			continue
		}
		executables = append(executables, c)
	}
	if len(executables) > 0 || len(t.pendents) > 0 || deferred {
		t.doomStalls, t.blocStalls, t.ultimBloc = 0, 0, ""
		t.perExecutar = executables
		return evs
	}
	// Les mateixes crides bloquejades que al pas anterior són una repetició
	// (les denegades no passen pel detector de repeticions).
	var clau strings.Builder
	for _, c := range calls {
		clau.WriteString(c.Function.Name + "\x00" + c.Function.Arguments + "\x00")
	}
	if clau.String() == t.ultimBloc {
		nomesRepetides = true
	}
	t.ultimBloc = clau.String()
	// Totes repetides: dues passes així i es tanca. Si alguna és una ordre
	// diferent que la política bloqueja, el model està buscant una altra
	// manera de fer-ho i té més marge (maxBlocStalls): abans, dues ordres
	// bloquejades seguides tancaven una tasca autònoma de dues hores al
	// minut 15 (un «shutdown» dins d'un JSON de prova, 2026-12-04).
	if !nomesRepetides {
		t.blocStalls++
		if t.blocStalls < maxBlocStalls {
			return evs
		}
	}
	t.doomStalls++
	if t.doomStalls >= 2 || t.blocStalls >= maxBlocStalls {
		t.sintesiDemanada = true
		t.stopReason = "repeated"
		if !nomesRepetides {
			t.stopReason = "blocked"
		}
		t.esgotat = true
		evs = append(evs, avisClau("app.senseAccionsNoves"))
	}
	return evs
}

// repPregunta desa la pregunta i ajorna la resta de crides del pas.
func (t *Torn) repPregunta(calls []llm.ToolCall, qi int) []Event {
	var evs []Event
	qc := calls[qi]
	evs = append(evs, Event{Tipus: EvCrida, Eina: qc.Function.Name, EinaArgs: qc.Function.Arguments, ID: qc.ID})
	if err := validaPreguntaODecisio(qc); esDecisio(qc) && err != nil {
		evs = append(evs, Event{Tipus: EvResultat, Eina: qc.Function.Name, Text: "decisió malformada: " + err.Error(), Fallada: true, ID: qc.ID})
		t.Hist = append(t.Hist, ToolMsg(qc, "MALFORMED DECISION: "+err.Error()+". Call decide again with a question, 2-4 options with trade-offs and the recommended one."))
	} else if err != nil {
		evs = append(evs, Event{Tipus: EvResultat, Eina: qc.Function.Name, Text: "pregunta malformada: " + err.Error(), Fallada: true, ID: qc.ID})
		t.Hist = append(t.Hist, ToolMsg(qc, "MALFORMED QUESTION: "+err.Error()+". Ask again with a query and 1-4 options."))
	} else {
		q := qc
		t.pregunta = &q
	}
	for _, c := range calls {
		if c.ID == qc.ID {
			continue
		}
		evs = append(evs, Event{Tipus: EvCrida, Eina: c.Function.Name, EinaArgs: c.Function.Arguments, ID: c.ID})
		evs = append(evs, Event{Tipus: EvResultat, Eina: c.Function.Name, Text: "ajornada: primer la pregunta", Fallada: true, ID: c.ID})
		t.Hist = append(t.Hist, ToolMsg(c, "DEFERRED: the user is answering a question. Not executed; request it again afterwards if it is still needed."))
	}
	return evs
}

// RepPregunta alimenta la resposta de l'usuari a una pregunta del model.
func (t *Torn) RepPregunta(resposta string) []Event {
	q := t.pregunta
	t.pregunta = nil
	if q == nil {
		return nil
	}
	if esDecisio(*q) {
		orig, text, reprega := t.resolDecisio(*q, resposta)
		if reprega {
			return nil // ara es pregunta el per què
		}
		q, resposta = &orig, text
	}
	t.Hist = append(t.Hist, ToolMsg(*q, resposta))
	t.mecanic = false // la resposta d'una persona és per pensar-hi
	return nil
}

// RepAprovacio alimenta la decisió sobre l'aprovació en curs. Amb permes,
// la crida passa a executar-se; sense, es respon al model que s'ha
// rebutjat i s'avança a la següent. motiu canvia el text que veu el
// model (el headless hi diu que cal --auto-approve).
func (t *Torn) RepAprovacio(permes bool, motiu ...string) []Event {
	if !t.teActual {
		return nil
	}
	t.teActual = false
	c := t.actual
	if permes {
		t.perExecutar = []llm.ToolCall{c}
		return nil
	}
	text := "TOOL REJECTED by the user."
	if len(motiu) > 0 && strings.TrimSpace(motiu[0]) != "" {
		text = motiu[0]
	}
	t.Hist = append(t.Hist, ToolMsg(c, text))
	t.mecanic = false // una negativa obliga a replantejar
	return []Event{notaClau("est.cancellat")}
}

// RepExecucions alimenta els resultats de les eines executades.
func (t *Torn) RepExecucions(res []Execucio) []Event {
	var evs []Event
	hiHaTodo := false
	for _, r := range res {
		if r.Call.Function.Name == "todowrite" {
			hiHaTodo = true
		}
	}
	if hiHaTodo {
		t.execsSenseTodo = 0
	}
	t.mecanic = lotMecanic(res)
	guiaRatxa := false
	encallat := false
	for i, r := range res {
		sortida := r.Sortida + offlineBuildHint(r)
		if missingCheckRunner(r.Call, r.Sortida) {
			sortida += "\n" + missingCheckGuidance
		} else if r.Call.Function.Name == "bash" && emptyTestRun(r.Sortida) && esComprovacioCrida(r.Call) && !SemblaFracas(r.Sortida) {
			sortida += "\n[This test invocation executed no cases. Check discovery, the working directory or a named test module before claiming coverage. If no tests apply, report the gap alongside any other evidence.]"
		}
		t.visual.observe(r)
		t.execs++
		if !hiHaTodo {
			t.execsSenseTodo++
		}
		// Pla viu: el recordatori del checklist s'enganxa a l'últim
		// resultat del pas, mai com a missatge d'usuari.
		if i == len(res)-1 && !hiHaTodo {
			if n := RecordatoriTodos(t.todoLlista(), t.execsSenseTodo); n != "" {
				sortida += n
				t.execsSenseTodo = 0
			}
		}
		// Recitació (P18): el checklist sencer al final del context cada
		// TodoReciteEvery passos i després de compactar, on el model atén
		// més (lost-in-the-middle). Va al resultat, mai com a usuari.
		if i == len(res)-1 && !hiHaTodo && (t.recitaPendent || t.passos-t.recitatAlPas >= TodoReciteEvery) {
			if n := RecitaTodos(t.todoLlista()); n != "" {
				sortida += n
				t.recitatAlPas, t.recitaPendent = t.passos, false
			}
		}
		if i == len(res)-1 {
			sortida += t.recordatoriLectures(res)
			if !t.autonom() && t.evidence.observe(res) {
				sortida += "\nYour next reply must start with a short progress update for the user. Synthesize what the results and any researcher brief establish, what is missing and which single check could change the conclusion. Avoid repeating discovery. If nothing is missing, answer now. Prefer scoped grep/glob over recursive shell scans."
				evs = append(evs, nota(t.evidence.status(t.o.Cfg != nil && t.o.Cfg.Lang() == "ca")))
			}
		}
		t.ultSortida = r.Sortida
		t.Hist = append(t.Hist, ToolMsg(r.Call, sortida, r.Imatges...))
		evs = append(evs, Event{
			Tipus: EvResultat, Eina: r.Call.Function.Name, Text: SenseMarcaExterna(r.Sortida),
			Fallada: strings.HasPrefix(r.Sortida, "ERROR:"), ID: r.Call.ID, Executada: true,
		})
		if r.Diff != "" {
			evs = append(evs, Event{Tipus: EvDiff, Text: r.Diff})
		}
		// La mateixa crida amb la mateixa sortida tres cops seguits no és
		// progrés encara que l'eina corri. La guia s'ajorna fins que el lot
		// sencer té resultat (guies): enmig dels tool results trencava el
		// protocol i el proveïdor tornava 400.
		if t.doom.NoteOutCall(DoomSig(r.Call.Function.Name, r.Call.Function.Arguments), r.Sortida) {
			t.guies = append(t.guies, DoomGuide)
			evs = append(evs, Event{Tipus: EvResultat, Eina: r.Call.Function.Name, Text: DoomGuide, Fallada: true})
		}
		// Comprovacions (bash) que fallen seguides: el bucle del
		// «corre el test, retoqueja, corre el test» executa eines noves
		// a cada pas —l'antic criteri d'avenç sempre el concedia— però
		// no verifica res. Cada tres fracassos seguits, guia; una bash
		// verda, comptador a zero. Les edicions no el toquen: que un
		// write triomfi no vol dir que la comprovació passi.
		// Es mira la sortida crua (sense el recordatori del checklist) i
		// només les ordres que són comprovacions: un grep buit no és un
		// test vermell, ni un sed verd un test verd.
		// La guia va després de tots els resultats del pas: un missatge
		// d'usuari entre dos resultats d'eina trenca l'historial per als
		// proveïdors estrictes.
		if t.ratxa.Nota(r.Call, r.Sortida) {
			guiaRatxa = true
		}
		// Edicions: les aplicades després d'un vermell demanen tornar a
		// comprovar abans de dir «fet»; tres de fallades seguides, guia.
		switch r.Call.Function.Name {
		case "write", "edit", "patch":
			if strings.HasPrefix(r.Sortida, "ERROR:") {
				t.edicionsFallides++
				if t.edicionsFallides%3 == 0 {
					t.guies = append(t.guies, GuiaEdicioFallida)
					encallat = t.edicionsFallides >= 9
				}
			} else {
				t.edicionsFallides = 0
				t.canvis++
				if t.ratxa.N > 0 {
					t.canviSenseComprovar = true
				}
			}
		}
		if t.ratxa.N == 0 {
			t.canviSenseComprovar = false
		}
		if ev, ok := t.resolAposta(r); ok {
			evs = append(evs, ev)
		}
	}
	guide, stuck := t.doom.sequence.observe(len(res), func(i int) (llm.ToolCall, string, bool) {
		return res[i].Call, res[i].Sortida, len(res[i].Imatges) > 0
	})
	if guide != "" {
		t.guies = append(t.guies, guide)
		evs = append(evs, Event{Tipus: EvResultat, Eina: res[len(res)-1].Call.Function.Name, Text: guide, Fallada: true})
	}
	encallat = encallat || stuck
	// Guies ignorades (nou edicions fallides seguides, o el mateix lot sis
	// passos): prou. Síntesi honesta del que hi ha, i que decideixi la persona.
	if encallat && !t.sintesiDemanada {
		t.stopReason = "stalled"
		t.sintesiDemanada, t.esgotat = true, true
		t.descartaPendents()
		evs = append(evs, avisClau("app.senseAccionsNoves"))
	}
	if guiaRatxa {
		// Tres guies ignorades (nou vermelles seguides) en interactiu: prou.
		// Bloquejar l'ampliació no basta si el vermell no és de l'agent (un
		// entorn trencat al banc A/B: «could not import fmt» a cada go
		// test) i el tros base encara té passos: es cremaven fins al final.
		// Síntesi honesta, i que decideixi la persona. En autònom, que té
		// checkpoints propis, la ratxa continua sent només guia.
		if !t.autonom() && t.ratxa.N >= 9 {
			t.sintesiDemanada = true
			t.stopReason = "failed_checks"
			t.esgotat = true
			t.descartaPendents()
			evs = append(evs, avisClau("app.ratxaVermella", t.ratxa.N))
		} else {
			t.guies = append(t.guies, GuiaFracasRepetit)
			// A la pantalla, un avís curt: la guia és per al model.
			evs = append(evs, avisClau("app.ratxaVermella", t.ratxa.N))
		}
	}
	// Lot complet (cap crida esperant aprovació): els avisos ja poden anar a
	// l'historial. Si en queden, esperen a Seguent.
	if guide := t.focus.observe(res); guide != "" {
		t.guies = append(t.guies, guide)
	}
	if t.loteComplet() {
		t.buidaGuies()
	}
	// Topall autònom (temps, eines, cost): prou feina, però amb resum. Abans
	// el torn s'aturava en sec i el client es quedava sense resposta; la
	// web en feia síntesi pel seu compte i els altres no.
	if motiu := t.topall(); motiu != "" {
		t.sintesiDemanada = true
		t.stopReason = budgetStop(motiu)
		t.esgotat = true
		t.descartaPendents()
		return append(evs, avisClau("app.autonomAturat", motiu))
	}
	if t.autonom() && t.execs >= t.autoNextCheckpoint && t.o.Cfg != nil && len(t.o.Cfg.AutonomousConfig().Verify) > 0 {
		t.checkpointPendent = true
	}
	return evs
}

// RatxaVermella compta les comprovacions (bash de test, build, vet, lint)
// que han fallat SEGUIDES des de l'última que ha passat. La comparteixen el
// motor i el bucle propi de la web perquè el topall contra el «corre el
// test, retoqueja, corre el test» sigui el mateix a totes les pantalles.
type RatxaVermella struct {
	N           int
	missingOnly bool
}

// Nota registra el resultat d'una eina i diu si toca guiar el model
// (cada tres vermelles seguides). Les eines que no són comprovacions no hi
// fan res: ni una edició que triomfa ni un grep buit.
func (r *RatxaVermella) Nota(c llm.ToolCall, out string) bool {
	if c.Function.Name != "bash" || strings.TrimSpace(out) == "" || !esComprovacioCrida(c) || unfinishedCommand(out) || notExecuted(out) {
		return false
	}
	if strings.HasPrefix(out, "ERROR:") || SemblaFracas(out) {
		r.missingOnly = (r.N == 0 || r.missingOnly) && missingCheckRunner(c, out)
		r.N++
		return r.N%3 == 0
	}
	if !emptyTestRun(out) {
		*r = RatxaVermella{}
	}
	return false
}

// BloquejaAmpliacio diu si la ratxa ja no deixa demanar més pressupost.
// En autònom el TDD passa per vermells de debò i hi ha checkpoints
// propis: hi talla al doble (la guia ja s'ha ignorat dos cops).
func (r RatxaVermella) BloquejaAmpliacio(autonom bool) bool {
	if autonom {
		return r.N >= 6
	}
	return r.N >= 3
}

// FinalPromptPer tria la síntesi: la curta quan el torn s'ha tancat per la
// via ràpida, la llarga i honesta quan s'ha fet gran (ampliacions gastades
// o ratxa de vermelles) i l'usuari ha de decidir si continuar.
func FinalPromptPer(passos, ampliacions int, r RatxaVermella) string {
	if ampliacions >= 1 || r.N >= 3 {
		return FinalPromptLlarg(passos, r.N)
	}
	return FinalPrompt
}

// esComprovacioCrida llegeix l'ordre d'una crida bash i diu si és una
// comprovació (EsComprovacio).
func esComprovacioCrida(c llm.ToolCall) bool {
	var a struct {
		Command string `json:"command"`
	}
	if json.Unmarshal([]byte(c.Function.Arguments), &a) != nil {
		return false
	}
	return EsComprovacio(a.Command)
}

// topall retorna el motiu d'aturada del mode autònom ("" per continuar).
func (t *Torn) topall() string {
	if !t.autonom() {
		return ""
	}
	prov, model := "", ""
	if t.o.Rol != nil {
		prov, model = t.o.Rol()
	}
	return TopallAutonom(t.o.Cfg, EstatAutonom{
		Execs: t.execs, Inici: t.autoInici, Hist: t.Hist, Provider: prov, Model: model,
		Usage: t.o.Usage,
	})
}

// RepCheckpoint alimenta el resultat d'un checkpoint autònom.
func (t *Torn) RepCheckpoint(resum string) []Event {
	t.autoCheckpoint++
	if t.o.Cfg != nil {
		t.autoNextCheckpoint += t.o.Cfg.AutonomousConfig().CheckpointEvery
	}
	t.Hist = append(t.Hist, llm.Message{Role: "user", Content: resum})
	return []Event{notaClau("app.checkpoint", t.autoCheckpoint)}
}

// CheckpointNum és el número del checkpoint autònom en curs.
func (t *Torn) CheckpointNum() int { return t.autoCheckpoint }

// RepCompactacio alimenta l'historial ja compactat.
func (t *Torn) RepCompactacio(room RoomResult) []Event {
	var evs []Event
	if room.Summarized || room.Trimmed {
		t.oldWrites = nil
	}
	if room.Hist != nil {
		t.Hist = room.Hist
	}
	if room.Changed() {
		t.recitaPendent = true
	}
	if n := room.Note(); n != "" {
		evs = append(evs, nota(n))
	}
	if room.Err != nil {
		evs = append(evs, notaClau("compact.fallida", room.Err.Error()))
	}
	return evs
}

// RepAmpliacio alimenta la resposta del model a «CONTINUA <n> o FINAL».
func (t *Torn) RepAmpliacio(resp string, err error) []Event {
	if err == nil {
		if n, ok := ParseAmpliacio(resp); ok {
			n = max(n, minAmpliacio)
			t.amplia(n)
			evs := []Event{notaClau("app.ampliaSegueix", n, t.Limit())}
			if summary, decision, ok := strings.Cut(strings.TrimSpace(resp), "\n"); ok && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(decision)), "CONTINU") {
				evs = append(evs, nota(retallaText(summary, 320)))
				t.guies = append(t.guies, "Progress so far: "+retallaText(summary, 600)+"\nUse this and the researcher brief. Resolve the specific gap without restarting discovery.")
			}
			return evs
		}
	}
	// No s'ha entès (o la crida ha petat) i la checklist és a mitges: es
	// continua igualment. Tancar amb un resum perquè el model no ha dit la
	// paraula exacta és deixar la feina a mig fer per una formalitat; el
	// que protegeix del bucle etern és potAmpliar (execs noves des de
	// l'última), no la paraula.
	if fets, total := t.todoEstat(); total > 0 && fets < total && (err != nil || !strings.EqualFold(strings.TrimSpace(resp), "FINAL")) {
		t.amplia(ChunkAmpliacio)
		motiu := "error"
		if err == nil {
			motiu = "«" + retallaText(resp, 60) + "»"
		}
		return []Event{notaClau("app.ampliaPerChecklist", motiu, fets, total, ChunkAmpliacio, t.Limit())}
	}
	// FINAL amb el resum ja escrit: és la resposta. Demanar-ne una altra
	// amb la síntesi era una crida de més per tornar a escriure el mateix.
	if err == nil {
		if resum, ok := resumDeFinal(resp); ok {
			t.acabat = true
			t.esgotat = true
			t.resposta = resum
			t.Hist = append(t.Hist, llm.Message{Role: "assistant", Content: resum})
			return []Event{avisClau("app.passosEsgotats", t.Limit()), {Tipus: EvResposta, Text: resum}}
		}
	}
	// FINAL sol, buit o error: síntesi com sempre.
	t.sintesiDemanada = true
	t.esgotat = true
	return []Event{avisClau("app.passosEsgotats", t.Limit())}
}

// resumMinim és la mida a partir de la qual el text que acompanya un FINAL
// es pren per resposta (per sota sol ser «FINAL, ja està fet»).
const resumMinim = 80

// resumDeFinal extreu el resum d'una resposta «FINAL» a la pregunta
// d'ampliació: la marca ha d'anar a la primera o a l'última línia (o
// encapçalar el text) i el que queda ha de ser una resposta de debò, sense
// crides d'eina escrites al text.
func resumDeFinal(resp string) (string, bool) {
	text := strings.TrimSpace(resp)
	if text == "" {
		return "", false
	}
	esMarca := func(l string) bool {
		l = strings.Trim(strings.TrimSpace(l), "*#_`«»\"'.:!-— ")
		return strings.EqualFold(l, "FINAL")
	}
	lines := strings.Split(text, "\n")
	switch {
	case esMarca(lines[0]):
		text = strings.Join(lines[1:], "\n")
	case esMarca(lines[len(lines)-1]):
		text = strings.Join(lines[:len(lines)-1], "\n")
	default:
		up := strings.ToUpper(text)
		if !strings.HasPrefix(up, "FINAL") || len(text) == len("FINAL") {
			return "", false
		}
		next := text[len("FINAL")]
		if next != ' ' && next != '.' && next != ':' && next != ',' && next != '-' {
			return "", false
		}
		text = strings.TrimLeft(text[len("FINAL"):], " .:,-—")
	}
	text = strings.TrimSpace(text)
	if len([]rune(text)) < resumMinim {
		return "", false
	}
	if _, hiEra := SenseEinaText(text); hiEra {
		return "", false
	}
	return text, true
}

// retallaText deixa el text en una línia de n runes com a molt.
func retallaText(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// Aprovacio és la crida que espera permís ara mateix (zero si cap).
func (t *Torn) Aprovacio() llm.ToolCall {
	if !t.teActual {
		return llm.ToolCall{}
	}
	return t.actual
}

// Retalla fa lloc a l'historial en dur (sortides d'eina velles fora i
// només els missatges recents). Torna quants n'hi havia i quants en
// queden. És l'últim recurs quan el proveïdor diu que el context no hi
// cap i no hi ha temps de demanar un resum.
func (t *Torn) Retalla() (abans, ara int) {
	abans = len(t.Hist)
	podat, _ := PruneToolOutputs(t.Hist)
	t.Hist = TrimKeepSafe(podat, KeepRecentOnCompact)
	return abans, len(t.Hist)
}
