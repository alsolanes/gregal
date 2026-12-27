package tui

import (
	"context"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"gregal/internal/agent"
	serviceclient "gregal/internal/client"
	"gregal/internal/llm"
	"gregal/internal/verify"
)

type streamTickMsg struct{}

type serviceStatusMsg struct {
	client *serviceclient.Client
	health serviceclient.Health
	err    error
}

type serviceEventsMsg struct {
	page       serviceclient.EventsPage
	err        error
	generation uint64
	stream     bool
}

type serviceCancelMsg struct{ err error }

// serviceSubmitMsg és la resposta de la cua del servei a un enviament del
// TUI delegat: l'execució creada (o l'error de connexió).
type serviceSubmitMsg struct {
	run serviceclient.Run
	err error
}

type streamDoneMsg struct {
	reply string
	think int // caràcters de raonament intern (0 = cap)
	// promptTokens és el consum real declarat pel proveïdor (0 = no el
	// declara): si hi és, val més que l'heurístic per al mesurador.
	promptTokens int
	cachedTokens int
	err          error
}

type parallelResult struct {
	role     string
	provider string
	model    string
	reply    string
	err      error
}

type parallelDoneMsg struct {
	prompt  string
	results []parallelResult
}

type bashDoneMsg struct {
	cmd string
	out string
	err error
}

type opDoneMsg struct {
	desc string
	out  string
	err  error
	next func(out string, err error) tea.Msg
}

type verifyDoneMsg struct {
	verdict verify.Verdict
	raw     string
	err     error
}

type agentStepMsg struct {
	content string
	calls   []llm.ToolCall
	err     error
	fb      string // model fallback que ha respost ("" = primari)
	// raonament és el reasoning_content del pas: torna al proveïdor amb les
	// crides d'eina (els models que l'exigeixen rebutjaven l'historial).
	raonament *llm.ReasoningCapture
	// promptTokens és el consum real declarat pel proveïdor (0 = no el
	// declara): si hi és, val més que l'heurístic per al mesurador.
	promptTokens int
	cachedTokens int
}

type toolRes struct {
	call llm.ToolCall
	out  string
	diff string
	imgs []string
}

type agentExecMsg struct {
	results []toolRes
}

type autonomousCheckpointMsg struct {
	checks  []agent.AutonomousCheck
	verdict string
	err     error
}

// agentExtensioMsg és la resposta del model a si cal continuar (CONTINUA
// <n> o FINAL) en esgotar el pressupost de passos.
type agentExtensioMsg struct {
	resp string
	err  error
}

// agentCompactMsg arriba quan s'ha fet lloc a l'historial de l'agent a
// mig torn (retall de sortides velles + resum dels passos anteriors).
type agentCompactMsg struct {
	room agent.RoomResult
}

// pendingOp és una acció pendent de confirmació [s/n].
// next, si no és nil, continua el flux (p. ex. reprendre l'agent).
type pendingOp struct {
	desc string
	// agent marca les aprovacions que venen del motor: allà l'eina no
	// l'executa el diàleg sinó el camí normal d'execució del torn.
	agent bool
	// preview és el canvi que s'aprova, ja pintat (diff d'un edit, cos
	// d'un fitxer nou). Abans només es veia el JSON dels arguments
	// retallat a 300 caràcters i el diff arribava DESPRÉS d'aprovar:
	// un write d'un fitxer sencer s'aprovava a cegues.
	preview string
	// run rep el context del torn: cancel·lar-lo (Esc, Ctrl+C) atura la
	// comanda o l'eina a mitges en comptes de deixar-la corrent mentre
	// el TUI ja ha donat el torn per mort.
	run  func(ctx context.Context) (string, error)
	next func(out string, err error) tea.Msg
}

// streamer acumula tokens d'un stream per pintar-los en viu.
type streamer struct {
	mu    sync.Mutex
	text  string
	think string
	done  bool
	// note és l'avís de reintent del client («proveïdor HTTP 502 ·
	// reintent 2/6 d'aquí a 4 s»): es pinta al bloc de feina mentre no
	// arriba text, perquè l'espera no sigui muda.
	note string
	// inici i ultim: quan ha començat aquest pas i quan ha arribat l'últim
	// byte. L'avís de «proveïdor mut» es compta des d'aquí i no des de
	// l'inici del torn: en un torn de deu passos, el primer segon de cada
	// pas nou deia «no ha respost en 4 minuts» mentre el model escrivia.
	inici time.Time
	ultim time.Time
}

// nouStreamer engega el rellotge del pas.
func nouStreamer() *streamer {
	ara := time.Now()
	return &streamer{inici: ara, ultim: ara}
}

// silenci és quant fa que no arriba res en aquest pas.
func (s *streamer) silenci() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ultim.IsZero() {
		return 0
	}
	return time.Since(s.ultim)
}

func (s *streamer) setNote(n string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.note = n
}

func (s *streamer) add(t string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.text += t
	s.ultim = time.Now()
}

func (s *streamer) finish() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done = true
}

func (s *streamer) addThink(t string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.think += t
	s.ultim = time.Now()
}

func (s *streamer) snapshot() (text, think string, done bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text, s.think, s.done
}

func (s *streamer) getNote() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.note
}

// ambAvisReintent adjunta al context el hook que porta els reintents del
// client al bloc de feina.
func ambAvisReintent(ctx context.Context, s *streamer) context.Context {
	ctx = llm.WithQueueNote(ctx, s.setNote)
	return llm.WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) {
		s.setNote(llm.RetryNote(attempt, total, wait, err))
	})
}

// esperaMuda és el temps sense cap byte del proveïdor a partir del qual
// el bloc de feina deixa de dir «escrivint…» i diu que s'està esperant.
const esperaMuda = 8 * time.Second

// tailRunes retorna els últims n runes (cua d'un text).
func tailRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return "…" + string(r[len(r)-n:])
}

// filesPensament és quantes files del pensament es veuen en directe.
const filesPensament = 4

// pensamentEnViu pinta el pensament del model com les últimes files d'un
// text embolcallat: es llegeix com un registre que avança. Abans era una
// cua de 120 caràcters que es reescrivia a cada tick, i no hi havia manera
// de seguir-la.
func pensamentEnViu(think string, width int) string {
	w := max(width-6, 20)
	files := strings.Split(ansi.Wrap(strings.TrimSpace(think), w, ""), "\n")
	if len(files) > filesPensament {
		files = files[len(files)-filesPensament:]
	}
	for i, f := range files {
		marca := "  "
		if i == 0 {
			marca = "◌ "
		}
		files[i] = dimStyle.Render(marca + f)
	}
	return strings.Join(files, "\n")
}
