package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/runs"
	"gregal/internal/tools"
)

// Encàrrecs dels vents: feina llarga que continua sola (docs/vents-encarrecs.ca.md).
//
// «Fes-me una app» des del mòbil és una feina d'hores: abans un torn de vent
// tenia unes 60 passes, 15 minuts per ronda i un sostre de 2 hores, i si el
// servidor es reiniciava la feina es perdia. Ara un torn de feina (construir,
// fer, crear) és un encàrrec:
//
//   - Mentre treballa en directe, cada pas queda desat a disc (abans i després
//     de cada lot de crides: agent.Loop.Checkpoint), al costat de les
//     decisions aparcades (windStateDir/encarrecs/<id>.json).
//   - Si s'acaben les rondes o el temps de la ronda amb feina a mitges, el torn
//     no tanca amb «Continua»: diu «segueixo en segon pla» i continua com un
//     run de la cua, tram a tram, fins que acaba, es bloqueja o arriba al
//     pressupost (encarrecMaxActive, encarrecMaxSteps).
//   - Si el servidor es reinicia, en arrencar es reprèn des de l'últim punt
//     desat. Les crides que estaven a mig executar no es repeteixen: el model
//     rep «interrompuda» i ho comprova.
//   - Una aprovació que ningú no respon aparca l'encàrrec amb el mecanisme de
//     sempre (winds_ask.go). Quan es respon, l'encàrrec es reprèn.
//   - En acabar avisa pel canal on es va demanar (avui l'app: novetat i push)
//     i lliura sol els fitxers que ha construït (APK…) si no els ha enviat.
//
// Mentre corre en segon pla, l'encàrrec és el torn del vent: el mòbil el veu
// ocupat (busy), «Atura» l'atura i el que li escrius li arriba al moment
// (steer) en lloc d'esperar hores.

// Pressupost d'un encàrrec sense que la persona hi digui res. Les esperes
// d'aprovació no compten. Els tests els redueixen.
var (
	encarrecMaxActive = 8 * time.Hour
	encarrecMaxSteps  = 400
	// encarrecStuckLegs trams seguits sense escriure res: encallat.
	encarrecStuckLegs = 3
	// encarrecRetries i encarrecRetryWait: errors passatgers del proveïdor.
	encarrecRetries   = 5
	encarrecRetryWait = time.Minute
	// encarrecKeep: quant es conserva un encàrrec acabat (per a la llista).
	encarrecKeep = 7 * 24 * time.Hour
)

// Estats d'un encàrrec.
const (
	encLive    = "live"    // torn en directe que es desa a cada pas
	encRunning = "running" // continua en segon pla
	encWaiting = "waiting" // espera una decisió de la persona
	encDone    = "done"
	encBlocked = "blocked" // necessita la persona (o s'ha encallat / pressupost)
	encStopped = "stopped"
	encFailed  = "failed"
)

func encarrecTerminal(state string) bool {
	switch state {
	case encDone, encBlocked, encStopped, encFailed:
		return true
	}
	return false
}

// windEncarrecRec és el que es desa a disc.
type windEncarrecRec struct {
	ID      string `json:"id"`
	Owner   string `json:"owner,omitempty"`
	Session string `json:"session,omitempty"`
	Wind    string `json:"wind"`
	Thread  string `json:"thread"`
	Goal    string `json:"goal"`
	// Origin és el canal per on es va demanar: s'avisa per aquest mateix.
	Origin    string `json:"origin"`
	Workspace string `json:"workspace,omitempty"`
	LinkBase  string `json:"link_base,omitempty"`
	State     string `json:"state"`
	Reason    string `json:"reason,omitempty"`
	// Committed: el missatge de la persona ja és al fil.
	Committed bool `json:"committed,omitempty"`
	// Hist és el punt segur: el bucle continua des d'aquí.
	Hist []llm.Message `json:"hist,omitempty"`
	// Corrections received between turns and internal reminders for the
	// next leg. Their consumption is committed with the updated history.
	Pending []string      `json:"pending,omitempty"`
	Steps   int           `json:"steps"`
	Active  time.Duration `json:"active_ns"`
	Legs    int           `json:"legs"`
	// Model: el que la persona va triar al compositor («provider/model»).
	Model     string    `json:"model,omitempty"`
	Think     string    `json:"think,omitempty"`
	Stuck     int       `json:"stuck,omitempty"`
	Retries   int       `json:"retries,omitempty"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
	MessageID string    `json:"message_id,omitempty"`
	// Delivered: fitxers ja enviats (no es tornen a lliurar).
	Delivered []string `json:"delivered,omitempty"`
	// Checks: quantes vegades s'ha tornat a la feina perquè volia acabar
	// sense haver construït ni provat el que havia canviat.
	Checks int  `json:"checks,omitempty"`
	Polled bool `json:"polled,omitempty"`
	// A correction can itself run in the background. Keep its confirmation
	// separate without extending the budget for edits or test executions.
	RepairPolled bool `json:"repair_polled,omitempty"`
	// Nudged: ja se li ha demanat un cop que canviï d'enfocament perquè no
	// avançava. Si torna a avançar, es pot tornar a demanar.
	Nudged bool `json:"nudged,omitempty"`
	// Made: folders of the sites this job has created (winds_browser_project.go).
	Made []string `json:"made,omitempty"`
}

// windEncarrec és un encàrrec viu en aquest procés.
type windEncarrec struct {
	s  *Server
	mu sync.Mutex
	r  *windEncarrecRec
	// A correction can arrive through the old live handle just as ownership
	// moves to the background run. Redirect that writer to its successor.
	successor *windEncarrec
	// Only the loop consumes messages. New ones may arrive during the
	// permission check, so acknowledge just the prefix seen at this step.
	stepPending int
	closing     bool
}

var encarrecFileMu sync.Mutex

// windEncarrecsLive: encàrrecs vius per vent (scope + vent).
var windEncarrecsLive sync.Map

func (s *Server) encarrecsDir() string { return filepath.Join(s.windStateDir(), "encarrecs") }

var encarrecIDRe = regexp.MustCompile(`^enc-[0-9a-z-]{4,64}$`)

func (s *Server) encarrecPath(id string) string {
	return filepath.Join(s.encarrecsDir(), id+".json")
}

func (s *Server) loadEncarrec(id string) *windEncarrecRec {
	encarrecFileMu.Lock()
	defer encarrecFileMu.Unlock()
	return s.readEncarrecLocked(id)
}

// readEncarrecLocked és loadEncarrec amb encarrecFileMu ja agafat.
func (s *Server) readEncarrecLocked(id string) *windEncarrecRec {
	if !encarrecIDRe.MatchString(id) {
		return nil
	}
	raw, err := os.ReadFile(s.encarrecPath(id))
	var rec windEncarrecRec
	if err != nil || json.Unmarshal(raw, &rec) != nil || rec.ID != id {
		return nil
	}
	return &rec
}

// changeEncarrec llegeix l'encàrrec i el torna a desar sense deixar anar el
// fitxer entremig: dos aparells que el reprenen, l'aturen o l'eliminen alhora
// no es trepitgen. Si change diu false, no es desa res i torna el que hi ha.
func (s *Server) changeEncarrec(id string, change func(*windEncarrecRec) bool) (rec *windEncarrecRec, changed bool, err error) {
	encarrecFileMu.Lock()
	defer encarrecFileMu.Unlock()
	if rec = s.readEncarrecLocked(id); rec == nil || !change(rec) {
		return rec, false, nil
	}
	rec.Updated = time.Now().UTC()
	return rec, true, writeWindJSON(s.encarrecPath(id), rec)
}

func (s *Server) saveEncarrec(rec *windEncarrecRec) error {
	rec.Updated = time.Now().UTC()
	encarrecFileMu.Lock()
	defer encarrecFileMu.Unlock()
	return writeWindJSON(s.encarrecPath(rec.ID), rec)
}

func (s *Server) listEncarrecs() []*windEncarrecRec {
	paths, _ := filepath.Glob(filepath.Join(s.encarrecsDir(), "enc-*.json"))
	var out []*windEncarrecRec
	for _, p := range paths {
		id := strings.TrimSuffix(filepath.Base(p), ".json")
		rec := s.loadEncarrec(id)
		if rec == nil {
			continue
		}
		if encarrecTerminal(rec.State) && time.Since(rec.Updated) > encarrecKeep {
			encarrecFileMu.Lock()
			_ = os.Remove(p)
			encarrecFileMu.Unlock()
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

func encarrecLiveKey(s *Server, wind string) string { return s.sessDir() + "\x00" + wind }

// runningEncarrecFor: l'encàrrec que ara treballa en segon pla per a aquest vent.
func (s *Server) runningEncarrecFor(wind string) *windEncarrec {
	v, ok := windEncarrecsLive.Load(encarrecLiveKey(s, wind))
	if !ok {
		return nil
	}
	e := v.(*windEncarrec)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.r.State != encRunning {
		return nil
	}
	return e
}

type windEncarrecKey struct{}

func withWindEncarrec(ctx context.Context, e *windEncarrec) context.Context {
	return context.WithValue(ctx, windEncarrecKey{}, e)
}

func windEncarrecOf(ctx context.Context) *windEncarrec {
	e, _ := ctx.Value(windEncarrecKey{}).(*windEncarrec)
	return e
}

func (e *windEncarrec) id() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.r.ID
}

var errWindCheckpoint = errors.New("wind checkpoint unavailable")

// Retain the latest results in memory if storage is unavailable. The loop
// stops before consuming any more permissions or issuing another request.
func (e *windEncarrec) checkpoint(h []llm.Message) error {
	if e == nil || len(h) == 0 {
		return nil
	}
	if e.update(func(r *windEncarrecRec) {
		r.Hist = h
		if e.stepPending > 0 {
			r.Pending = slices.Clone(r.Pending[e.stepPending:])
			e.stepPending = 0
		}
	}) != nil {
		return errWindCheckpoint
	}
	return nil
}

func (e *windEncarrec) update(fn func(r *windEncarrecRec)) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	fn(e.r)
	if err := e.s.saveEncarrec(e.r); err != nil {
		log.Printf("encàrrec %s: %s", e.r.ID, redactError(err))
		return err
	}
	return nil
}

func (e *windEncarrec) failDelivery(reason string) {
	_ = e.update(func(r *windEncarrecRec) { r.State, r.Reason, r.MessageID = encFailed, reason, "" })
}

// Keep the verified part of the summary and tell the user why the task
// paused. A loop without progress isn't a network error or a completed job.
func (s *Server) windStuckReply(reply string) string {
	note := s.tr("He aturat la repetició. La feina ha quedat en pausa.",
		"I stopped because the steps were repeating. The task is paused.")
	reply = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(reply), "BLOCKED:"))
	if reply == "" || esRespostaMecanica(reply) {
		return note
	}
	return reply + "\n\n" + note
}

func (e *windEncarrec) snapshot() windEncarrecRec {
	e.mu.Lock()
	defer e.mu.Unlock()
	cp := *e.r
	cp.Hist = slices.Clone(e.r.Hist)
	cp.Pending = slices.Clone(e.r.Pending)
	return cp
}

// encarrecLegRound és el temps actiu d'una ronda d'un tram de fons. Els 15
// minuts del torn en directe tallarien a cada tram un build llarg (Rust,
// Gradle) o un model local lent, i el tram següent el trobaria INTERRUPTED
// una vegada i una altra. En segon pla ningú no espera: el que limita
// l'encàrrec és el pressupost (encarrecMaxActive, encarrecMaxSteps).
var encarrecLegRound = time.Hour

// encarrecMaxWindow és el sostre de context d'un encàrrec (en tokens): per
// sobre, el bucle poda les sortides d'eina velles (agent.Loop.Finestra).
const encarrecMaxWindow = 240_000

// One targeted repair. If verification is still pending, preserve the
// checkpoint for the user rather than publishing an unverified result.
const encarrecMaxChecks = 1

// encarrecCheckPrompt torna el vent a la feina quan vol acabar amb una prova
// que ha fallat i no ha tornat a passar.
const encarrecCheckPrompt = "[TASK MODE] A test you ran failed and has not passed since. Read the first failing assertion and the actual value, fix the cause and run that test again with the same directory and selectors. Never weaken a test, repeat a denied action or publish without an explicit request. If it cannot pass, say so. Report the result in two or three short sentences."

// encarrecEdits: eines que canvien fitxers del projecte.
var encarrecEdits = map[string]bool{"write": true, "edit": true, "patch": true}

func outstandingWindTests(outcomes []agent.ToolOutcome) bool {
	return windTestIssue(outcomes) != ""
}

const awaitingTest = "test_pending"

func windTestIssue(outcomes []agent.ToolOutcome) string {
	failed, waiting := map[string]int{}, map[string]int{}
	for _, o := range outcomes {
		if !o.IsCheck() {
			continue
		}
		key := windSuite(o.Call)
		if key == "" {
			continue
		}
		switch {
		case o.AwaitingProcess():
			waiting[key] = o.Batch
		case o.Failed():
			failed[key] = o.Batch
		case o.HasResult():
			// A process may disappear on restart. A fresh, authorised
			// passing run of this same suite can then settle the question.
			for _, pending := range []map[string]int{failed, waiting} {
				if b, ok := pending[key]; ok && b < o.Batch {
					delete(pending, key)
				}
			}
		}
	}
	if len(waiting) > 0 {
		return awaitingTest
	}
	if len(failed) > 0 {
		return "tests"
	}
	return ""
}

// Collecting a pending result does not consume the one repair attempt.
// The model must use the normal tool and permission path to retrieve it.
const encarrecPollPrompt = "[TASK MODE] A test is in the background without a confirmed exit. Check the existing process with bash_output using its recorded id and wait=300. Do not start a duplicate, infer success from a partial log, or repeat a denied action. If the result remains unavailable, explain what is missing."

func (e *windEncarrec) recoverFailedTest() bool {
	return e != nil && e.needsCheck(e.snapshot().Hist, "")
}

func (e *windEncarrec) needsCheck(h []llm.Message, reply string) bool {
	if e == nil || strings.HasPrefix(strings.TrimSpace(reply), "BLOCKED:") {
		return false
	}
	issue := windTestIssue(agent.ToolOutcomes(h))
	if issue == "" {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	next := *e.r
	prompt := encarrecCheckPrompt
	if issue == awaitingTest {
		if next.Checks > 0 {
			if next.RepairPolled {
				return false
			}
			next.RepairPolled = true
		} else if next.Polled {
			return false
		}
		next.Polled, prompt = true, encarrecPollPrompt
	} else {
		if next.Checks >= encarrecMaxChecks {
			return false
		}
		next.Checks++
	}
	next.Hist = h
	next.Pending = append([]string{prompt}, next.Pending...)
	if err := e.s.saveEncarrec(&next); err != nil {
		log.Printf("encàrrec %s: %s", next.ID, redactError(err))
		return false
	}
	*e.r = next
	return true
}

func (e *windEncarrec) addPending(text string) error {
	e.mu.Lock()
	if next := e.successor; next != nil {
		e.mu.Unlock()
		return next.addPending(text)
	}
	defer e.mu.Unlock()
	if e.closing || encarrecTerminal(e.r.State) {
		return errWindCheckpoint
	}
	next := *e.r
	next.Pending = append(slices.Clone(next.Pending), text)
	if err := e.s.saveEncarrec(&next); err != nil {
		return errWindCheckpoint
	}
	*e.r = next
	return nil
}

// The live inbox borrows a snapshot. Its messages remain on disk until
// the loop checkpoints the resulting history before the next request.
func (e *windEncarrec) pendingAtStep() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stepPending = len(e.r.Pending)
	return slices.Clone(e.r.Pending)
}

// Reserve a final reply only if every acknowledged correction made it into
// a checkpoint. Do this before generating file links or publishing the text.
func (e *windEncarrec) reserveReply() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.r.Pending) != 0 {
		return false
	}
	e.closing = true
	return true
}

// Move the queue and history in one atomic write. A restart can therefore
// observe either the complete queue or the resulting prompt, never a gap.
func (e *windEncarrec) legPrompt() ([]llm.Message, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	start := encarrecLegPrompt(slices.Clone(e.r.Hist), e.r.Pending)
	if len(e.r.Pending) > 0 {
		next := *e.r
		next.Hist, next.Pending = slices.Clone(start), nil
		if err := e.s.saveEncarrec(&next); err != nil {
			return nil, errWindCheckpoint
		}
		*e.r = next
	}
	return start, nil
}

// windWantsEncarrec: el missatge demana una feina de fer (construir, crear),
// no una pregunta. Són els mateixos senyals que treuen un torn de la Tempesta.
func windWantsEncarrec(intent, msg string) bool {
	return intent == "work" || tempestaWantsWork(msg) || windWantsSiteEdit(msg)
}

// encarrecGoal és el títol de l'encàrrec. Normalment el missatge mateix; però
// un «Sí», «Fes-ho» o «Endavant» respon a una proposta del vent, i tres
// targetes que deien «Si», «Si» i «Fes» no deien de què eren. Llavors el títol
// és el que el vent proposava: l'última pregunta (o, si no n'hi ha, l'última
// frase) de la seva darrera resposta.
//
// Però si l'última resposta era un avís d'estat d'un encàrrec (segueix en segon pla, aturat, límit), un
// «acaba-ho» o «continua» parla de la feina d'abans: el títol és el que la persona havia demanat. Abans, una
// targeta deia «El que he fet fins ara és a la carpeta del projecte».
func encarrecGoal(msg string, previous []llm.Message) string {
	msg = strings.TrimSpace(msg)
	if len(strings.Fields(msg)) > 3 || len([]rune(msg)) > 24 {
		return msg
	}
	for i := len(previous) - 1; i >= 0; i-- {
		if previous[i].Role != "assistant" {
			continue
		}
		if encarrecStatusReply(previous[i].Content) {
			break
		}
		if p := proposalOf(previous[i].Content); p != "" {
			return p
		}
		return msg
	}
	for i := len(previous) - 1; i >= 0; i-- {
		if m := strings.TrimSpace(previous[i].Content); previous[i].Role == "user" && (len(strings.Fields(m)) > 3 || len([]rune(m)) > 24) {
			return oneLine(m, 200)
		}
	}
	return msg
}

// encarrecStatusMarks: trossos dels avisos que escriu l'encàrrec mateix (encarrecHandoffText, l'aturada i
// el límit). No proposen res: no fan de títol.
var encarrecStatusMarks = []string{
	"segueixo treballant-hi en segon pla", "I'm carrying on in the background",
	"El que he fet fins ara és a la carpeta", "What I did so far is in the project folder",
	"He arribat al límit d'aquest encàrrec", "I reached this task's limit",
	"He parat aquí perquè he arribat al límit", "I stopped here because I reached the task's limit",
}

func encarrecStatusReply(reply string) bool {
	reply = strings.ToLower(reply)
	for _, m := range encarrecStatusMarks {
		if strings.Contains(reply, strings.ToLower(m)) {
			return true
		}
	}
	return false
}

var proposalCleanRe = regexp.MustCompile("(?s)```.*?```|[*_`#>]+|\\[([^\\]]*)\\]\\([^)]*\\)")

// proposalOf: l'última frase amb «?» d'una resposta (o l'última frase), en
// text pla i curta, per fer de títol.
func proposalOf(reply string) string {
	text := proposalCleanRe.ReplaceAllStringFunc(reply, func(m string) string {
		if strings.HasPrefix(m, "[") {
			return m[1:strings.Index(m, "]")]
		}
		if strings.HasPrefix(m, "```") {
			return " "
		}
		return ""
	})
	var sentences []string
	start := 0
	for i, r := range text {
		if r == '.' || r == '?' || r == '!' || r == '\n' {
			if s := strings.TrimSpace(text[start : i+1]); len([]rune(s)) > 3 {
				sentences = append(sentences, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(text[start:]); len([]rune(s)) > 3 {
		sentences = append(sentences, s)
	}
	pick := ""
	for _, s := range sentences {
		if strings.HasSuffix(s, "?") {
			pick = s
		}
	}
	if pick == "" && len(sentences) > 0 {
		pick = sentences[len(sentences)-1]
	}
	return oneLine(strings.TrimRight(pick, ".!"), 90)
}

// newWindEncarrec crea l'encàrrec d'un torn en directe: el primer punt segur
// és el prompt sencer del torn.
func (s *Server) newWindEncarrec(ctx context.Context, wind companion.Wind, thread, goal string, prompt []llm.Message, model, think string, committed bool) (*windEncarrec, error) {
	s.Hub()
	rec := &windEncarrecRec{
		ID:        "enc-" + strings.TrimPrefix(newMessageID(), "m-"),
		Owner:     s.remindOwner(),
		Session:   s.id,
		Wind:      wind.ID,
		Thread:    thread,
		Goal:      goal,
		Model:     strings.TrimSpace(model),
		Think:     think,
		Committed: committed,
		Origin:    "app",
		LinkBase:  linkBaseOf(ctx),
		State:     encLive,
		Hist:      append([]llm.Message(nil), prompt...),
		Created:   time.Now().UTC(),
	}
	if scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope); ok {
		rec.Workspace = scope.workspace
	}
	if err := s.saveEncarrec(rec); err != nil {
		log.Printf("encàrrec: no s'ha pogut crear: %s", redactError(err))
		return nil, errWindCheckpoint
	}
	return &windEncarrec{s: s, r: rec}, nil
}

// forget esborra un encàrrec en directe que ha acabat bé com un torn normal:
// no cal guardar-lo.
func (e *windEncarrec) forget() {
	if e == nil {
		return
	}
	e.mu.Lock()
	id := e.r.ID
	e.mu.Unlock()
	encarrecFileMu.Lock()
	_ = os.Remove(e.s.encarrecPath(id))
	encarrecFileMu.Unlock()
}

// Task routing gives time to complete a request, never extra authority.
const encarrecBrief = "\n\n[TASK MODE] Complete the user's request within its original scope. A question calls for an answer. For changes, inspect the existing project and verify the result after the last edit. " +
	"Use available tools. Ask for installation only if essential and permitted. Deliver requested files with send_file. Publish only on explicit request with the requested visibility. " +
	"If blocked on a necessary user decision, start with BLOCKED: and state what you need."

// encarrecContinuePrompt és el missatge amb què comença cada tram de fons.
const encarrecContinuePrompt = "[TASK MODE] Continue the task from the last step with a fresh step budget. Do not repeat completed work or checks. Follow the latest instructions. Before declaring success check the latest result of every relevant failing test. If a check fails, diagnose and repair it without asking the user to debug it. When finished and checked, deliver the requested result now. For a routine update give the user two or three sentences in their language. Lead with what they can use now and any outstanding limitation. Leave implementation details in the activity view unless requested. Never publish unless explicitly requested. Preserve the requested visibility and report only confirmed links. If you need the user, start the final answer with BLOCKED:."

const windInterruptedResult = agent.InterruptedToolResult

// On a restart the receipt of a host action may be missing. Only use
// these signatures to require extra review, never to grant permission.
// Match IDs within their own batch because providers can reuse them.
func interruptedWindCalls(hist []llm.Message) map[string]bool {
	var batch []llm.ToolCall
	var pending map[string]bool
	for _, m := range hist {
		switch m.Role {
		case "assistant":
			batch = m.ToolCalls
		case "user":
			batch = nil
		case "tool":
			if m.Content != windInterruptedResult {
				continue
			}
			for _, c := range batch {
				name := c.Function.Name
				if c.ID != m.ToolCallID || name != m.Name || agent.IsReadOnlyTool(name) || name == "bash_output" {
					continue
				}
				if pending == nil {
					pending = map[string]bool{}
				}
				pending[agent.DoomSig(name, c.Function.Arguments)] = true
			}
		}
	}
	return pending
}

// encarrecInterrupted posa un resultat «interrompuda» a les crides que
// esperaven al punt segur: després d'un reinici no se sap si s'havien fet, i
// repetir-les a cegues (un rm, una baixada) no és segur.
func encarrecInterrupted(h []llm.Message) []llm.Message {
	h = append([]llm.Message(nil), h...)
	n := len(h)
	if n == 0 || h[n-1].Role != "assistant" || len(h[n-1].ToolCalls) == 0 {
		return h
	}
	for _, c := range h[n-1].ToolCalls {
		h = append(h, llm.Message{Role: "tool", ToolCallID: c.ID, Name: c.Function.Name,
			Content: windInterruptedResult})
	}
	return h
}

// encarrecLegPrompt és el punt de partida d'un tram: l'últim punt segur més
// el que la persona hagi escrit i, si cal, l'ordre de continuar.
func encarrecLegPrompt(h []llm.Message, steer []string) []llm.Message {
	h = encarrecInterrupted(h)
	for _, t := range steer {
		msg := llm.Message{Role: "user", Content: t}
		if t != encarrecCheckPrompt && t != encarrecNudgePrompt && t != encarrecPollPrompt {
			msg.Kind = "steer"
		}
		h = append(h, msg)
	}
	if n := len(h); n == 0 || h[n-1].Role != "user" {
		h = append(h, llm.Message{Role: "user", Content: encarrecContinuePrompt})
	}
	return h
}

// encarrecWrites: eines que deixen alguna cosa feta (per saber si un tram ha
// avançat o s'ha encallat).
var encarrecWrites = map[string]bool{
	"write": true, "edit": true, "patch": true, "git_commit": true, "publish": true, "send_file": true,
	"app": true, "office_create": true, "office_edit": true, "pdf_create": true, "pdf_edit": true, "doc": true,
}

// encarrecProgress diu si el tram ha avançat: ha escrit alguna cosa o ha
// executat alguna ordre que no havia executat mai en aquest encàrrec (un build
// nou, una instal·lació, els tests després d'un canvi fet amb bash…).
// Tornar a llegir o tornar a llançar la mateixa ordre no és avançar.
func encarrecProgress(prior, fresh []llm.Message) bool {
	seen := map[string]bool{}
	if confirmedEarlierTest(prior, fresh) {
		return true
	}
	for _, m := range prior {
		for _, c := range m.ToolCalls {
			if k := encarrecCommandKey(c); k != "" {
				seen[k] = true
			}
		}
	}
	for _, o := range agent.ToolOutcomes(fresh) {
		if !o.HasResult() {
			continue
		}
		if encarrecWrites[o.Call.Function.Name] {
			return true
		}
		if k := encarrecCommandKey(o.Call); k != "" && !seen[k] {
			return true
		}
	}
	return false
}

// A detached check can finish in a later leg. Only a new, successful
// completion tied to its exact launch is progress. Re-reading a completed
// job, a shell command with the same text or an unrelated poll is not.
func confirmedEarlierTest(prior, fresh []llm.Message) bool {
	if len(prior) == 0 || !hasOutputCall(fresh) {
		return false
	}
	before := agent.ToolOutcomes(prior)
	var after []agent.ToolOutcome
	for i, o := range before {
		if !o.IsCheck() || !o.AwaitingProcess() {
			continue
		}
		if after == nil {
			after = agent.ToolOutcomes(slices.Concat(prior, fresh))
		}
		if after[i].HasResult() && !after[i].AwaitingProcess() {
			return true
		}
	}
	return false
}

func hasOutputCall(messages []llm.Message) bool {
	for _, m := range messages {
		for _, call := range m.ToolCalls {
			if call.Function.Name == "bash_output" {
				return true
			}
		}
	}
	return false
}

// encarrecCommandKey: l'ordre d'una crida a bash, normalitzada ("" si no ho és).
func encarrecCommandKey(c llm.ToolCall) string {
	if c.Function.Name != "bash" && c.Function.Name != "bash_background" {
		return ""
	}
	var a struct {
		Command string `json:"command"`
	}
	if json.Unmarshal([]byte(c.Function.Arguments), &a) != nil {
		return ""
	}
	// A line break ends a command: written out, it survives the join.
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.TrimSpace(a.Command), "\n", " ; ")), " ")
}

// encarrecNudgePrompt: el que se li diu un cop abans de donar-lo per encallat.
const encarrecNudgePrompt = "[TASK MODE] The last rounds made no progress: no file changed and no new command ran. Stop repeating what you already tried. Say in one line what is blocking you, then take a different approach (another command, another file, a smaller step). If you cannot go on without the user, give the final answer starting with BLOCKED: and say what you need."

// El missatge de traspàs ja ha de ser al fil abans d'engegar la feina.
func (s *Server) encarrecHandoff(e *windEncarrec, pendingID string) error {
	if err := e.update(func(r *windEncarrecRec) {
		r.State = encRunning
		r.MessageID = pendingID
		r.Committed = true
	}); err != nil {
		e.failDelivery("save")
		return err
	}
	rec := e.snapshot()
	key := encarrecLiveKey(s, rec.Wind)
	windEncarrecsLive.Store(key, e)
	if err := s.submitEncarrec(rec.ID, ""); err != nil {
		windEncarrecsLive.CompareAndDelete(key, e)
		e.failDelivery("queue")
		return err
	}
	return nil
}

// encarrecHandoffText diu què farà en segon pla: el pas en marxa i els que
// queden del seu checklist (todowrite), o, si no en té, l'encàrrec. Abans era
// sempre «Pots tancar l'app, segueixo treballant-hi en segon pla», que no
// deia res de la feina. Ha de contenir encara la marca d'encarrecStatusMarks.
func (s *Server) encarrecHandoffText(checks bool, goal string, hist []llm.Message) string {
	var b strings.Builder
	if windTestIssue(agent.ToolOutcomes(hist)) == awaitingTest {
		b.WriteString(s.tr("Estic esperant el resultat d’una prova. ", "I’m waiting for a test result. "))
	} else if checks {
		b.WriteString(s.tr("Encara falla una prova. ", "A test is still failing. "))
	}
	now, next := encarrecPendingSteps(hist)
	switch {
	case now != "":
		b.WriteString(s.tr("Segueixo treballant-hi en segon pla. Ara: ", "I'm carrying on in the background. Now: ") + now + ".")
		if len(next) > 0 {
			b.WriteString(s.tr(" Després: ", " Then: ") + encarrecStepList(next, s.tr(" i ", " and "), s.tr("%d més", "%d more")) + ".")
		}
	case encarrecIntent(hist) != "":
		b.WriteString(s.tr("Segueixo treballant-hi en segon pla. ", "I'm carrying on in the background. ") + encarrecIntent(hist))
	case strings.TrimSpace(goal) != "" && !encarrecAskedAs(hist, goal):
		// L'encàrrec és una proposta seva que la persona ha acceptat («sí, fes-ho»):
		// el missatge de la persona no diu quina feina és.
		b.WriteString(s.tr("Segueixo treballant-hi en segon pla amb «", "I'm carrying on in the background with “") +
			oneLine(goal, 140) + s.tr("».", "”."))
	default:
		b.WriteString(s.tr("Segueixo treballant-hi en segon pla.", "I'm carrying on in the background."))
	}
	b.WriteString(s.tr(" T’avisaré quan acabi o si em cal la teva ajuda; pots tancar l’app.",
		" I'll let you know when I finish or need your help; you can close the app."))
	return b.String()
}

// encarrecPendingSteps llegeix l'últim todowrite de l'historial: el pas en
// marxa i els pendents, en ordre.
func encarrecPendingSteps(hist []llm.Message) (now string, next []string) {
	for i := len(hist) - 1; i >= 0; i-- {
		calls := hist[i].ToolCalls
		for j := len(calls) - 1; j >= 0; j-- {
			if calls[j].Function.Name != "todowrite" {
				continue
			}
			var tw struct {
				Items []tools.TodoItem `json:"items"`
			}
			if json.Unmarshal([]byte(calls[j].Function.Arguments), &tw) != nil {
				continue
			}
			for _, it := range tools.NetejaTodos(tw.Items) {
				title := strings.TrimRight(oneLine(it.Title, 90), ".")
				switch {
				case it.Status == "working" && now == "":
					now = title
				case it.Status != "done":
					next = append(next, title)
				}
			}
			return now, next
		}
	}
	return "", nil
}

// encarrecIntent: el que el vent ha dit que feia abans de les últimes eines
// («Ara compilo l'APK i la provo»). Una resposta sense eines no compta: al
// final d'un torn esgotat sol dir «Fet» abans d'haver-ho provat.
func encarrecIntent(hist []llm.Message) string {
	for i := len(hist) - 1; i >= 0; i-- {
		m := hist[i]
		if m.Role == "user" {
			return ""
		}
		if m.Role != "assistant" || len(m.ToolCalls) == 0 {
			continue
		}
		if t := strings.TrimSpace(stripQuoteTrim(m.Content)); t != "" {
			t = oneLine(t, 180)
			if !strings.HasSuffix(t, ".") && !strings.HasSuffix(t, "…") && !strings.HasSuffix(t, "!") {
				t += "."
			}
			return t
		}
	}
	return ""
}

// encarrecAskedAs diu si l'encàrrec és el missatge de la persona tal qual:
// llavors ja surt just a sobre i no cal repetir-lo.
func encarrecAskedAs(hist []llm.Message, goal string) bool {
	goal = strings.TrimSpace(goal)
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].Role == "user" {
			return strings.Contains(hist[i].Content, goal)
		}
	}
	return false
}

// encarrecStepList: «a, b i c», o «a, b, c i 2 més» si n'hi ha més de tres.
func encarrecStepList(steps []string, and, more string) string {
	if len(steps) > 3 {
		return strings.Join(steps[:3], ", ") + and + fmt.Sprintf(more, len(steps)-3)
	}
	if len(steps) == 1 {
		return steps[0]
	}
	return strings.Join(steps[:len(steps)-1], ", ") + and + steps[len(steps)-1]
}

// submitEncarrec posa l'encàrrec a la cua, en un carril propi: unes hores de
// feina no han de fer esperar Codi ni les altres converses.
func (s *Server) submitEncarrec(id, decision string) error {
	_, _, err := s.Hub().Queue().Submit(s.encarrecExec(id, decision), runs.Run{
		Session: "encarrec:" + id, Priority: runs.PriorityBackground,
	})
	if err != nil {
		log.Printf("encàrrec %s: no s'ha pogut encuar: %s", id, redactError(err))
	}
	return err
}

func (s *Server) encarrecExec(id, decision string) runs.Executor {
	return func(ctx context.Context, _ runs.Run) error {
		return s.runEncarrec(ctx, id, decision)
	}
}

// encarrecLoop és un tram del bucle del vent. Els tests el substitueixen.
var encarrecLoop = func(s *Server, ctx context.Context, p config.Provider, role config.Role, emit func(kind, text string), prev ...[]llm.Message) (exploracio, error) {
	return s.runReadOnlyLoopForRoleStream(ctx, "", windTurnSteps, p, role, emit, prev...)
}

// encarrecRun és un encàrrec que corre en segon pla en aquest procés.
type encarrecRun struct {
	failed     bool   // el missatge final és un avís d'error, no una resposta
	waitID     string // avís de la decisió que reprèn aquest tram
	s          *Server
	e          *windEncarrec
	wind       companion.Wind
	hist       *windHistoryEntry
	ctx, tctx  context.Context
	p          config.Provider
	role       config.Role
	doneTurn   func()
	unregister func()
}

// encarrecLegOut és el resultat d'un tram.
type encarrecLegOut struct {
	res      exploracio
	err      error
	deadline bool
	fresh    []llm.Message
	prior    []llm.Message // el punt de partida del tram
	spot     *windParkSpot
	shots    *tools.TurnShots
	lctx     context.Context
}

// runEncarrec fa córrer l'encàrrec tram a tram fins que acaba, es bloqueja,
// s'atura o s'aparca. decision és la decisió resolta que el reprèn (o "").
func (s *Server) runEncarrec(ctx context.Context, id, decision string) error {
	run := s.startEncarrecRun(ctx, id, decision)
	if run == nil {
		if ctx.Err() != nil {
			return runs.ErrCancelled
		}
		return nil
	}
	defer run.doneTurn()
	defer run.unregister()
	for {
		if done, err := run.overBudget(); done {
			return err
		}
		leg := run.leg(decision)
		decision = ""
		if done, err := run.outcome(leg); done {
			return err
		}
	}
}

// dropUnloadableEncarrec: l'encàrrec que acaba de passar a segon pla no es
// pot llegir del disc. Abans el vent quedava marcat «treballant» per sempre i
// responia «apuntat» a cada missatge sense fer res: ara se'n treu la marca i
// el fil diu que no ha pogut continuar.
func (s *Server) dropUnloadableEncarrec(id string) {
	windEncarrecsLive.Range(func(k, v any) bool {
		e := v.(*windEncarrec)
		if e.id() != id || !windEncarrecsLive.CompareAndDelete(k, e) {
			return true
		}
		cur := e.snapshot()
		log.Printf("encàrrec %s: no s'ha pogut llegir del disc; s'allibera el vent %s", id, cur.Wind)
		if wind, ok := s.winds.ByID(cur.Wind); ok {
			_ = s.appendWindThread(wind, windHistoryFor(s, cur.Thread), llm.Message{
				Role: "assistant", Kind: turnErrorKind, ID: newMessageID(), Ts: time.Now().Unix(),
				Content: s.tr("No he pogut continuar l'encàrrec en segon pla. Torna-m'ho a demanar i el reprenc.",
					"I couldn't carry on with the task in the background. Ask me again and I'll pick it up."),
			})
		}
		return false
	})
}

// startEncarrecRun carrega l'encàrrec i el fa el torn del vent. nil si no
// s'ha de córrer (acabat, d'un altre compte, vent esborrat).
func (s *Server) startEncarrecRun(ctx context.Context, id, decision string) *encarrecRun {
	rec := s.loadEncarrec(id)
	if rec == nil {
		s.dropUnloadableEncarrec(id)
		return nil
	}
	if encarrecTerminal(rec.State) || rec.Owner != s.remindOwner() {
		return nil
	}
	windID := rec.Wind
	unqueue := s.windTurnQueued("wind", windID)
	defer unqueue()
	unlock, err := s.lockIdleWind(ctx, windID)
	if err != nil {
		return nil
	}
	defer unlock()
	// Mentre esperava es podia haver aturat o completat. No publiquem
	// res al registre de l'encàrrec que encara està treballant.
	rec = s.loadEncarrec(id)
	if rec == nil || rec.Wind != windID || rec.Owner != s.remindOwner() || encarrecTerminal(rec.State) {
		return nil
	}
	return s.beginEncarrecRun(ctx, rec, decision)
}

func (s *Server) beginEncarrecRun(ctx context.Context, rec *windEncarrecRec, decision string) *encarrecRun {
	waitID := rec.MessageID
	if decision != "" {
		dr := s.encarrecDecision(rec, decision)
		if rec.State != encWaiting || dr == nil {
			return nil
		}
		waitID = dr.MessageID
	} else if rec.State != encRunning && rec.State != encLive {
		return nil
	}
	wind, ok := s.winds.ByID(rec.Wind)
	if !ok {
		rec.State, rec.Reason = encFailed, "wind deleted"
		_ = s.saveEncarrec(rec)
		return nil
	}
	return s.registerEncarrec(ctx, rec, wind, waitID)
}

func (e *windEncarrec) registerFrom(prior *windEncarrec) error {
	if prior != nil {
		prior.mu.Lock()
		defer prior.mu.Unlock()
		if prior.r.ID == e.r.ID {
			e.r.Pending = slices.Clone(prior.r.Pending)
			// Preserve reasoning that was intentionally omitted from disk.
			if len(prior.r.Hist) == len(e.r.Hist) {
				e.r.Hist = slices.Clone(prior.r.Hist)
			}
		} else {
			prior = nil
		}
	}
	if err := e.update(func(r *windEncarrecRec) { r.State = encRunning }); err != nil {
		return err
	}
	if prior != nil {
		prior.successor = e
	}
	return nil
}

func (s *Server) registerEncarrec(ctx context.Context, rec *windEncarrecRec, wind companion.Wind, waitID string) *encarrecRun {
	id := rec.ID
	e := &windEncarrec{s: s, r: rec}
	key := encarrecLiveKey(s, wind.ID)
	previous, _ := windEncarrecsLive.Load(key)
	prior, _ := previous.(*windEncarrec)
	if err := e.registerFrom(prior); err != nil {
		if prior != nil && prior.id() == id {
			windEncarrecsLive.CompareAndDelete(key, prior)
		}
		return nil
	}
	windEncarrecsLive.Store(key, e)

	// El registre i la bústia canvien junts, abans d'alliberar el fil.
	tctx, doneTurn := s.beginWindThreadTask("wind", wind.ID, rec.Thread, ctx, e)

	run := &encarrecRun{s: s, e: e, wind: wind, hist: windHistoryFor(s, rec.Thread), waitID: waitID, ctx: ctx, tctx: tctx, doneTurn: doneTurn,
		unregister: func() { windEncarrecsLive.CompareAndDelete(key, e) }}
	if !rec.Committed && strings.TrimSpace(rec.Goal) != "" {
		err := s.appendWindThread(wind, run.hist, llm.Message{Role: "user", Content: rec.Goal, Ts: rec.Created.Unix(), ID: newMessageID()})
		if err == nil {
			err = e.update(func(r *windEncarrecRec) { r.Committed = true })
		}
		if err != nil {
			e.failDelivery("save")
			run.unregister()
			run.doneTurn()
			return nil
		}
	}
	run.p, run.role, _ = s.windRouteRole(rec.Goal)
	if rec.Model != "" {
		if pk, err := s.windTurnModel(rec.Model); err == nil {
			run.p, run.role = pk.p, pk.role
			if rec.Think != "" {
				run.role.Think = rec.Think
			}
		}
	}
	return run
}

// encarrecFailedNote: per què s'ha aturat l'encàrrec, en una frase i sense
// res intern, i que el punt segur es conserva.
func (s *Server) encarrecFailedNote(err error) string {
	why := ""
	if err != nil {
		why = agent.MotiuAmablePub(err.Error(), s.cfg.Lang())
	}
	if why == "" {
		return s.tr("No he pogut continuar l'encàrrec. El que hi ha fet es conserva.",
			"I could not carry on with the task. What is done is kept.")
	}
	return s.tr("No he pogut continuar l'encàrrec: ", "I could not carry on with the task: ") + why +
		s.tr(". El que hi ha fet es conserva.", ". What is done is kept.")
}

// post desa un missatge del vent al fil de l'encàrrec.
func (run *encarrecRun) post(text, kind string, shots *tools.TurnShots) (string, error) {
	msgID := newMessageID()
	msg := llm.Message{Role: "assistant", Kind: kind, Content: text, Ts: time.Now().Unix(), ID: msgID}
	if run.failed {
		msg.Kind = turnErrorKind
	}
	if shots != nil {
		msg.Shots = run.s.turnShotsFor(shots)
	}
	if err := run.s.appendWindThreadSettling(run.wind, run.hist, run.waitID, msg); err != nil {
		log.Printf("encàrrec %s: no s'ha pogut desar al fil: %s", run.e.id(), redactError(err))
		return "", err
	}
	return msgID, nil
}

// end tanca l'encàrrec: el missatge al fil, l'estat i l'avís. Si no s'ha
// acabat (bloquejat, aturat, fallat), el punt segur es conserva: «Reprèn» el
// continua des d'allà.
func (run *encarrecRun) end(state, reason, text string, shots *tools.TurnShots) (bool, error) {
	msgID, err := run.post(text, "", shots)
	defer forgetEncarrecLive(run.e.id())
	if err != nil {
		// Conserva el punt segur i no enviïs un enllaç inexistent.
		run.e.failDelivery("save")
		return true, err
	}
	if err := run.e.finish(state, reason, msgID); err != nil {
		return true, err
	}
	run.s.notifyEncarrec(run.e.snapshot(), run.wind, msgID, text)
	return true, nil
}

// Commit the terminal state before notifying anyone or dropping results.
func (e *windEncarrec) finish(state, reason, msgID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := *e.r
	next.State, next.Reason, next.MessageID = state, reason, msgID
	if state == encDone {
		next.Hist, next.Pending = nil, nil
	}
	if err := e.s.saveEncarrec(&next); err != nil {
		e.r.State, e.r.Reason, e.r.MessageID = encFailed, "save", ""
		log.Printf("encàrrec %s: %s", e.r.ID, redactError(err))
		return errWindCheckpoint
	}
	*e.r = next
	return nil
}

func (run *encarrecRun) overBudget() (bool, error) {
	cur := run.e.snapshot()
	if cur.Steps < encarrecMaxSteps && cur.Active < encarrecMaxActive {
		return false, nil
	}
	// Ja es va dir: un encàrrec que es reprèn (un reinici, una decisió) amb
	// el límit passat tornava a escriure el mateix avís amb un altre informe.
	if cur.Reason == "budget" {
		return true, nil
	}
	s := run.s
	return run.end(encBlocked, "budget", run.closing("budget", s.tr(
		fmt.Sprintf("He arribat al límit d'aquest encàrrec (%d passos, %s de feina) sense acabar-lo. El que hi ha fet és a la carpeta del projecte. Digues-me si continuo.", cur.Steps, cur.Active.Round(time.Minute)),
		fmt.Sprintf("I reached this task's limit (%d steps, %s of work) without finishing it. What is done is in the project folder. Tell me whether to carry on.", cur.Steps, cur.Active.Round(time.Minute)))), nil)
}

// legCtx és el context d'un tram: el del torn del vent, amb el rellotge de
// sempre i la carpeta, l'enllaç i les eines de quan es va demanar.
func (run *encarrecRun) legCtx(cur windEncarrecRec, spot *windParkSpot, shots *tools.TurnShots) (context.Context, context.CancelFunc) {
	s := run.s
	lctx, cancel := withWindRoundClock(run.tctx, encarrecLegRound)
	lctx = s.interactiveWindCtx(s.withWindSteerKey(lctx, "wind", run.wind.ID))
	if ws := strings.TrimSpace(cur.Workspace); ws != "" {
		lctx = withWindWorkspaceScope(lctx, ws)
	}
	if cur.LinkBase != "" {
		lctx = context.WithValue(lctx, linkBaseKey{}, cur.LinkBase)
	}
	lctx = s.windDocsCtx(agentSkills(lctx, s, run.wind.ID))
	lctx = withWindEncarrec(withWindPark(lctx, spot), run.e)
	// El rastre (winds_trace.go) va a encarrecLive: qui obre el xat veu els
	// passos i les crides a eines encara que el torn sigui de fons.
	lctx = withWindTrace(lctx)
	return tools.WithTurnShots(lctx, shots), cancel
}

// Never fall back to restarting a task from its history if the requested
// decision is missing, belongs to another task or has already been used.
func (s *Server) encarrecDecision(cur *windEncarrecRec, id string) *windDecisionRec {
	dr := s.decisionRec(id)
	if dr == nil || dr.Resume == nil || dr.Applied || dr.Owner != s.remindOwner() || dr.Owner != cur.Owner ||
		(dr.State != "approved" && dr.State != "rejected") || dr.Resume.Encarrec != cur.ID ||
		dr.Resume.Wind != cur.Wind || dr.Resume.Thread != cur.Thread || dr.Resume.Workspace != cur.Workspace ||
		!s.windDecisionTarget(dr) {
		return nil
	}
	return dr
}

func (out encarrecLegOut) expired(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded) && (out.err != nil || out.res.parcial || out.res.esgotat || strings.TrimSpace(out.res.text) == "")
}

// leg fa un tram des de l'últim punt desat (o des de la decisió resolta).
func (run *encarrecRun) leg(decision string) encarrecLegOut {
	cur := run.e.snapshot()
	out := encarrecLegOut{spot: &windParkSpot{wind: run.wind.ID, thread: cur.Thread}, shots: &tools.TurnShots{}}
	legStart := time.Now()
	lctx, cancel := run.legCtx(cur, out.spot, out.shots)
	out.lctx = lctx
	live := encarrecLiveFor(cur.ID)
	defer live.endLeg(live.startLeg(cur.Steps))
	emit := live.emit
	var start []llm.Message
	if decision != "" {
		dr := run.s.encarrecDecision(&cur, decision)
		if dr == nil {
			cancel()
			out.err = runs.ErrCancelled
			return out
		}
		start = dr.Resume.Hist
		out.res, out.err = encarrecLoop(run.s, withWindResume(lctx, decision), run.p, run.role, emit, start)
	} else {
		start, out.err = run.e.legPrompt()
		if out.err != nil {
			cancel()
			return out
		}
		out.res, out.err = encarrecLoop(run.s, withWindPrompt(lctx, start), run.p, run.role, emit)
	}
	// An answer already received before the caller notices expiry still
	// goes through the normal evidence checks. Do not send it a second time.
	out.deadline = out.expired(lctx)
	cancel()
	out.prior = start
	if len(out.res.hist) > len(start) {
		out.fresh = out.res.hist[len(start):]
	}
	if err := run.e.update(func(r *windEncarrecRec) {
		r.Steps += out.res.temps.passos
		r.Active += max(time.Since(legStart)-live.waitedNow(), 0)
		r.Legs++
	}); err != nil {
		if errors.Is(out.err, errWindParked) {
			if parked := out.spot.parkedRec(); parked != nil {
				run.s.abandonWindDecision(parked.ID)
			}
		}
		out.err = errWindCheckpoint
	}
	return out
}

// retry espera abans de tornar-ho a provar després d'un error passatger.
// false si ja no queden intents.
func (run *encarrecRun) retry() bool {
	if run.e.snapshot().Retries >= encarrecRetries {
		return false
	}
	if run.e.update(func(r *windEncarrecRec) { r.Retries++ }) != nil {
		return false
	}
	select {
	case <-time.After(encarrecRetryWait):
	case <-run.tctx.Done():
	}
	return true
}

// outcome decideix què fa l'encàrrec després d'un tram: true si s'acaba aquí.
func (run *encarrecRun) outcome(leg encarrecLegOut) (bool, error) {
	s, res, err := run.s, leg.res, leg.err
	switch {
	case errors.Is(err, errWindParked):
		return run.park(leg)
	case run.ctx.Err() != nil:
		// El servidor s'atura: l'encàrrec queda «running» i es reprèn en arrencar.
		return true, runs.ErrCancelled
	case run.tctx.Err() != nil && !leg.deadline:
		return run.end(encStopped, "stopped", s.tr("Aturat. El que he fet fins ara és a la carpeta del projecte.", "Stopped. What I did so far is in the project folder."), leg.shots)
	case errors.Is(err, errWindCheckpoint):
		run.failed = true
		return run.end(encFailed, "save", s.windTurnFailedNote(err), leg.shots)
	case err != nil && !leg.deadline:
		if motiuPassatger(err.Error()) && run.retry() {
			return false, nil
		}
		// L'error cru (adreça del proveïdor, cos JSON de la resposta) va al
		// registre. Al xat hi va què ha passat, i marcat com a avís d'error
		// perquè no torni al model com una cosa que el vent ha dit.
		log.Printf("encàrrec %s: tram fallit: %s", run.e.id(), redactError(err))
		run.failed = true
		return run.end(encFailed, "error", s.encarrecFailedNote(err), leg.shots)
	case res.parcial && res.motiu == agent.MotiuEncallat:
		if run.e.recoverFailedTest() {
			return false, nil
		}
		return run.end(encBlocked, "stuck", s.windStuckReply(stripQuoteTrim(res.text)), leg.shots)
	case res.esgotat || leg.deadline || (res.parcial && strings.TrimSpace(res.text) == ""):
		return run.unfinished(leg)
	}
	return run.final(leg)
}

// final: el tram ha acabat amb una resposta (feta, bloquejada o parcial).
func (run *encarrecRun) final(leg encarrecLegOut) (bool, error) {
	s, res := run.s, leg.res
	reply := stripQuoteTrim(res.text)
	if res.parcial {
		// El proveïdor ha caigut a mig tram: el punt segur ja hi és.
		if motiuPassatger(res.motiu) && run.retry() {
			return false, nil
		}
		if esRespostaMecanica(reply) {
			reply = fraseTornAturat(res.motiu, s.cfg.Lang())
		}
		return run.end(encFailed, "error", reply, leg.shots)
	}
	// A side message holds the same turn gate while recording its reply.
	// An update received during the final request gets a new leg.
	turn := windDirectTurn(s, run.wind.ID)
	turn.Lock()
	defer turn.Unlock()
	if run.e.needsCheck(res.hist, reply) {
		// Vol acabar amb una prova fallida: un altre tram.
		return false, nil
	}
	if !run.e.reserveReply() {
		return false, nil
	}
	if rest, ok := strings.CutPrefix(strings.TrimSpace(reply), "BLOCKED:"); ok {
		return run.end(encBlocked, "", capitalized(rest), leg.shots)
	}
	if reason := windTestIssue(agent.ToolOutcomes(res.hist)); reason != "" {
		return run.end(encBlocked, reason, s.windTestPause(reason), leg.shots)
	}
	if reply == s.windMissingAction() {
		return run.end(encBlocked, "unverified", reply, leg.shots)
	}
	reply += s.encarrecDeliver(leg.lctx, run.e, run.wind.ID, reply)
	reply = s.windWebReply(run.e.snapshot().Created, reply, res.hist)
	return run.end(encDone, "", reply, leg.shots)
}

// park: el tram espera una decisió de la persona (winds_ask.go).
func (run *encarrecRun) park(leg encarrecLegOut) (bool, error) {
	next := leg.spot.parkedRec()
	if next == nil {
		return run.end(encFailed, "park", run.s.tr("No he pogut deixar l'encàrrec en espera.", "I could not put the task on hold."), nil)
	}
	msgID, err := run.post(run.s.windWaitingText(next), windPendingKind, leg.shots)
	if err == nil && run.s.noteParkedDecision(next.ID, msgID) == nil {
		err = errors.New("no s'ha pogut desar la decisió")
	}
	if err != nil {
		run.s.abandonWindDecision(next.ID)
		run.e.failDelivery("save")
		return true, err
	}
	err = run.e.update(func(r *windEncarrecRec) { r.State = encWaiting })
	return true, err
}

// unfinished: el tram s'ha quedat sense passos o sense temps. Continua, tret
// que faci encarrecStuckLegs trams que no escriu res.
// Abans de rendir-se, li demana un cop que canviï d'enfocament.
func (run *encarrecRun) unfinished(leg encarrecLegOut) (bool, error) {
	progress := encarrecProgress(leg.prior, leg.fresh)
	snap := run.e.snapshot()
	stuck, nudged := 0, snap.Nudged
	if !progress {
		stuck = snap.Stuck + 1
	} else {
		nudged = false
	}
	nudge := stuck >= encarrecStuckLegs && !nudged
	if nudge {
		stuck, nudged = encarrecStuckLegs-1, true
	}
	if run.e.update(func(r *windEncarrecRec) {
		r.Stuck, r.Retries, r.Nudged = stuck, 0, nudged
		if nudge {
			r.Pending = append([]string{encarrecNudgePrompt}, r.Pending...)
		}
	}) != nil {
		run.e.failDelivery("save")
		return true, errWindCheckpoint
	}
	if stuck < encarrecStuckLegs {
		return false, nil
	}
	s := run.s
	text := run.closing("stuck", s.tr(
		"He provat una altra via sense poder avançar. He desat el progrés per reprendre la feina.",
		"I tried another approach without making progress. I saved the work so it can be resumed."))
	return run.end(encBlocked, "stuck", text, leg.shots)
}

// encarrecClosingPrompt: l'últim missatge d'un encàrrec que s'atura sense
// acabar. Sense eines: només explica com ho deixa.
const encarrecClosingPrompt = "[TASK CLOSING] This task stops here: %s. Do not call tools. Write your last message to the user, short and in the language of the conversation: lead with any unmet requirement and why, then state only verified progress. Do not claim completion if a test is failing. Skip filenames, commands and internal steps unless requested. Ask a question only for a specific decision or input the user must provide. Do not start with BLOCKED:."

// closing: l'avís final d'un encàrrec que s'atura sense acabar, escrit pel
// vent amb el que ha fet i el que no. Un «m'he encallat» sol amagava que la
// feina principal ja era feta. Si el model no respon, el text fix.
func (run *encarrecRun) closing(reason, fallback string) string {
	s := run.s
	cur := run.e.snapshot()
	if len(cur.Hist) == 0 {
		return fallback
	}
	why := map[string]string{
		"stuck":  "the last rounds made no progress, not even after trying another approach",
		"budget": "it used up its budget of time and steps",
	}[reason]
	h := append(encarrecInterrupted(cur.Hist), llm.Message{Role: "user", Content: fmt.Sprintf(encarrecClosingPrompt, why)})
	ctx, cancel := context.WithTimeout(run.tctx, agent.TimeoutDecisio)
	defer cancel()
	out, _, err := s.client.ChatFO(ctx, s.cfg.PrimTarget(run.p, run.role), s.cfg.FallbackTarget(run.role), h, run.role.Temperature, run.role.MaxTokens, nil)
	out = capitalized(strings.TrimPrefix(strings.TrimSpace(stripQuoteTrim(out)), "BLOCKED:"))
	if err != nil || out == "" || esRespostaMecanica(out) {
		return fallback
	}
	note := map[string][2]string{
		"stuck":  {"He parat aquí perquè feia una estona que no avançava. Digues-me per on tiro i continuo.", "I stopped here because I had not made progress for a while. Tell me which way to go and I will carry on."},
		"budget": {fmt.Sprintf("He parat aquí perquè he arribat al límit de l'encàrrec (%d passos, %s de feina). Digues-me si continuo.", cur.Steps, cur.Active.Round(time.Minute)), fmt.Sprintf("I stopped here because I reached the task's limit (%d steps, %s of work). Tell me whether to carry on.", cur.Steps, cur.Active.Round(time.Minute))},
	}[reason]
	return out + "\n\n" + s.tr(note[0], note[1])
}

// A direct correction already has a local acknowledgement and must not
// wait for an auxiliary model to paraphrase it.
func windSideQuestion(msg string) bool {
	if strings.ContainsAny(msg, "?？") {
		return true
	}
	q := respNormalize(msg) + " "
	for _, word := range strings.Fields("com què quan quant on quin quina qui pots explica’m digues estat progrés how what when why which who where can could status progress update cómo qué cuándo cuánto dónde quién puedes estado progreso") {
		if strings.HasPrefix(q, word+" ") {
			return true
		}
	}
	return strings.HasPrefix(q, "per què ") || strings.HasPrefix(q, "por qué ")
}

// Side questions only need status and recent narration. Never forward the
// checkpoint, private tool arguments, skill results or reasoning.
func windSideProgress(cur windEncarrecRec) string {
	var parts []string
	for i := len(cur.Hist) - 1; i >= 0 && len(parts) < 4; i-- {
		m := cur.Hist[i]
		if m.Role == "assistant" && strings.TrimSpace(m.Content) != "" {
			parts = append(parts, oneLine(redact(m.Content), 450))
		}
	}
	slices.Reverse(parts)
	return fmt.Sprintf("Task still running. Steps recorded: %d. Test issue: %q.\n%s", cur.Steps, windTestIssue(agent.ToolOutcomes(cur.Hist)), strings.Join(parts, "\n"))
}

func (s *Server) encarrecSideReply(ctx context.Context, cur windEncarrecRec, msg string) string {
	if len(cur.Hist) == 0 || !windSideQuestion(msg) {
		return ""
	}
	ctx, cancel := context.WithTimeout(llm.WithSideCall(ctx), agent.TimeoutDecisio)
	defer cancel()
	p, role := s.windRoleRef()
	out, err := agent.AnswerSide(ctx, s.client, s.cfg, p, role, msg, windSideProgress(cur))
	if out = strings.TrimSpace(stripQuoteTrim(out)); err != nil || esRespostaMecanica(out) {
		return ""
	}
	return out
}

// decisionRec llegeix una decisió desada.
func (s *Server) decisionRec(id string) *windDecisionRec {
	var rec *windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		rec, _ = st.load(id)
		return nil
	})
	return rec
}

// notifyEncarrec avisa pel canal on es va demanar l'encàrrec. Avui els vents
// només es poden demanar des de l'app: novetat (safata Avui) i push al mòbil.
func (s *Server) notifyEncarrec(rec windEncarrecRec, wind companion.Wind, msgID, text string) {
	switch rec.Origin {
	default: // "app"
		recordWindNotice(s, wind, windNovetat{Source: "feina:encarrec", MessageID: msgID, Text: text, Session: rec.Thread})
	}
}

// encarrecArtifactExt: el que es lliura sol si el vent l'ha construït i no
// l'ha enviat.
var encarrecArtifactExt = map[string]bool{".apk": true, ".aab": true, ".ipa": true, ".exe": true, ".msi": true, ".dmg": true, ".appimage": true, ".deb": true}

var encarrecSkipDirs = map[string]bool{".git": true, "node_modules": true, ".gradle": true, ".venv": true, "venv": true, "__pycache__": true, ".idea": true, "intermediates": true, "tmp": true}

// encarrecArtifacts busca a la carpeta del projecte els instal·lables fets
// des de since (un APK fet amb bash, que el prestatge no veu). Amb límit.
func encarrecArtifacts(root string, since time.Time) []string {
	if strings.TrimSpace(root) == "" {
		return nil
	}
	type found struct {
		path string
		mod  time.Time
	}
	var out []found
	seen := 0
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if seen++; seen > 50000 {
			return filepath.SkipAll
		}
		if d.IsDir() {
			if p != root && (encarrecSkipDirs[d.Name()] || strings.Count(strings.TrimPrefix(p, root), string(filepath.Separator)) > 10) {
				return filepath.SkipDir
			}
			return nil
		}
		if !encarrecArtifactExt[strings.ToLower(filepath.Ext(p))] {
			return nil
		}
		if fi, err := d.Info(); err == nil && fi.Mode().IsRegular() && fi.ModTime().After(since) && fi.Size() <= maxFitxerEnviat {
			out = append(out, found{p, fi.ModTime()})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].mod.After(out[j].mod) })
	var paths []string
	for i, f := range out {
		if i == 3 {
			break
		}
		paths = append(paths, f.path)
	}
	return paths
}

// encarrecDeliver lliura els instal·lables que el vent ha construït i no ha
// enviat: enllaç /f/ a la resposta i al prestatge del vent.
func (s *Server) encarrecDeliver(ctx context.Context, e *windEncarrec, wind, reply string) string {
	rec := e.snapshot()
	var lines []string
	for _, p := range encarrecArtifacts(rec.Workspace, rec.Created) {
		name := filepath.Base(p)
		if strings.Contains(reply, name) || containsStr(rec.Delivered, p) {
			continue
		}
		link, nom, size, err := s.publicaFitxer(ctx, p)
		if err != nil {
			continue
		}
		e.update(func(r *windEncarrecRec) { r.Delivered = append(r.Delivered, p) })
		s.noteWindOutputLink(wind, link)
		lines = append(lines, "["+nom+"]("+link+") ("+formatFileSize(size)+")")
	}
	if len(lines) == 0 {
		return ""
	}
	return "\n\n" + s.tr("Aquí ho tens:", "Here it is:") + "\n" + strings.Join(lines, "\n")
}

func formatFileSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d B", n)
}

// recoverEncarrecs reprèn en arrencar els encàrrecs que treballaven quan el
// servidor es va aturar (directe o de fons). Els que esperen una decisió es
// reprenen quan es respon.
func (s *Server) recoverEncarrecs() {
	s.recoverEncarrecsSession(s)
	if s.users == nil || !s.users.Actiu() {
		return
	}
	for _, name := range s.users.Noms() {
		u := s.users.Usuari(name)
		if u == nil || u.Tothom {
			continue
		}
		if sess := s.hub.SessionFor(u, "boot"); sess != nil {
			sess.recoverEncarrecsSession(sess)
		}
	}
}

func (s *Server) recoverEncarrecsSession(sess *Server) {
	for _, rec := range sess.listEncarrecs() {
		if rec.State != encLive && rec.State != encRunning {
			continue
		}
		if rec.Owner != sess.remindOwner() {
			continue
		}
		log.Printf("encàrrec %s (%s): es reprèn després del reinici", rec.ID, rec.Wind)
		sess.submitEncarrec(rec.ID, "")
	}
}

// encarrecView és el que tornen /api/winds/encarrecs.
type encarrecView struct {
	ID   string `json:"id"`
	Wind string `json:"wind"`
	// Thread: el fil on va néixer; el client hi dibuixa el «treballant» del
	// torn en directe en lloc d'una targeta a part.
	Thread  string    `json:"thread,omitempty"`
	Goal    string    `json:"goal"`
	State   string    `json:"state"`
	Reason  string    `json:"reason,omitempty"`
	Steps   int       `json:"steps"`
	Legs    int       `json:"legs"`
	Active  int64     `json:"active_s"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	Message string    `json:"messageId,omitempty"`
	// Resumable: «Reprèn» el pot continuar (POST action:"resume").
	Resumable bool `json:"resumable,omitempty"`
	// El que fa ara (encarrecLive), mentre treballa: l'eina, sobre què
	// (l'ordre, el fitxer…) i des de quan. Sense eina, pensa (el model).
	NowTool string     `json:"now_tool,omitempty"`
	Now     string     `json:"now,omitempty"`
	NowAt   *time.Time `json:"now_at,omitempty"`
	// Trace: hi ha rastre a GET /api/winds/encarrecs/trace?id=.
	Trace bool `json:"trace,omitempty"`
}

// encarrecResumable: no s'ha acabat bé i en queda el punt segur.
func encarrecResumable(r *windEncarrecRec) bool {
	switch r.State {
	case encBlocked, encStopped, encFailed:
		return len(r.Hist) > 0 && r.Reason != "wind deleted"
	}
	return false
}

func encarrecViewOf(r *windEncarrecRec) encarrecView {
	v := encarrecView{ID: r.ID, Wind: r.Wind, Thread: r.Thread, Goal: oneLine(r.Goal, 200), State: r.State, Reason: r.Reason,
		Steps: r.Steps, Legs: r.Legs, Active: int64(r.Active.Seconds()), Created: r.Created, Updated: r.Updated, Message: r.MessageID,
		Resumable: encarrecResumable(r)}
	if l := encarrecLiveOf(r.ID); l != nil {
		v.Trace = true
		// El tram en curs encara no és al registre desat: s'hi suma.
		if st := l.state(); st.ok && !encarrecTerminal(r.State) {
			v.Steps += st.steps
			v.Active += int64(st.active.Seconds())
			v.NowTool, v.Now = st.nowTool, st.now
			if !st.nowAt.IsZero() {
				at := st.nowAt.UTC()
				v.NowAt = &at
			}
		}
	}
	return v
}

// handleWindEncarrecs: GET ?wind= llista; POST {"id","action":"stop"} atura i
// {"id","action":"resume"} reprèn un de bloquejat, aturat o fallat.
func (s *Server) handleWindEncarrecs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		wind := strings.TrimSpace(r.URL.Query().Get("wind"))
		items := []encarrecView{}
		for _, rec := range s.listEncarrecs() {
			if rec.Owner != s.remindOwner() || (wind != "" && rec.Wind != wind) {
				continue
			}
			items = append(items, encarrecViewOf(rec))
		}
		writeJSON(w, map[string]any{"items": items})
	case http.MethodPost:
		var req struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		rec := s.loadEncarrec(strings.TrimSpace(req.ID))
		if rec == nil || rec.Owner != s.remindOwner() {
			http.Error(w, "unknown task", http.StatusNotFound)
			return
		}
		if req.Action == "resume" {
			s.resumeEncarrecHTTP(w, rec)
			return
		}
		if req.Action != "stop" {
			http.Error(w, "unknown action", http.StatusBadRequest)
			return
		}
		if state, err := s.stopEncarrec(rec); err != nil {
			http.Error(w, "could not save", http.StatusInternalServerError)
		} else {
			writeJSON(w, map[string]any{"ok": true, "state": state})
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// resumeEncarrecHTTP torna a posar a treballar un encàrrec que no ha acabat,
// des del seu punt segur i amb el pressupost sencer: la persona ha dit que
// continuï. 409 si no es pot reprendre o si el vent ja té un encàrrec en marxa.
func (s *Server) resumeEncarrecHTTP(w http.ResponseWriter, rec *windEncarrecRec) {
	if s.runningEncarrecFor(rec.Wind) != nil {
		http.Error(w, "the wind is already working on a task", http.StatusConflict)
		return
	}
	rec, resumed, err := s.changeEncarrec(rec.ID, func(r *windEncarrecRec) bool {
		if !encarrecResumable(r) {
			return false
		}
		r.State, r.Reason, r.MessageID = encRunning, "", ""
		r.Nudged = false
		r.Steps, r.Active, r.Stuck, r.Retries, r.Checks = 0, 0, 0, 0, 0
		r.Polled, r.RepairPolled = false, false
		return true
	})
	switch {
	case err != nil:
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	case rec == nil:
		http.Error(w, "unknown task", http.StatusNotFound)
		return
	case !resumed:
		http.Error(w, "this task cannot be resumed", http.StatusConflict)
		return
	}
	if err := s.submitEncarrec(rec.ID, ""); err != nil {
		rec.State, rec.Reason = encFailed, "queue"
		_ = s.saveEncarrec(rec)
		http.Error(w, "could not queue", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "state": encRunning})
}

// stopEncarrec atura un encàrrec i en torna l'estat que veu el client.
func (s *Server) stopEncarrec(rec *windEncarrecRec) (string, error) {
	if encarrecTerminal(rec.State) {
		return rec.State, nil
	}
	if e := s.runningEncarrecFor(rec.Wind); e != nil && e.id() == rec.ID {
		// El run de fons acaba ell mateix amb «Aturat» al fil.
		s.cancelWindTurn("wind", rec.Wind)
		return encRunning, nil
	}
	// En directe, el torn del vent és aquest encàrrec: s'atura el torn (un
	// torn aturat no passa a segon pla i no deixa res desat). Desar-hi
	// «stopped» no l'aturava: el pas següent del torn ho sobreescrivia.
	if rec.State == encLive && s.cancelWindTurn("wind", rec.Wind) {
		return encStopped, nil
	}
	cur, _, err := s.changeEncarrec(rec.ID, func(r *windEncarrecRec) bool {
		if encarrecTerminal(r.State) {
			return false
		}
		r.State, r.Reason = encStopped, "stopped"
		return true
	})
	if err != nil {
		return "", err
	}
	s.expireEncarrecDecisions(rec.ID)
	if cur == nil {
		return encStopped, nil // eliminat mentrestant
	}
	return cur.State, nil
}

// Recognising a follow-up schedules verification. It grants no permissions.
var windAcceptance = regexp.MustCompile(`(?i)^(?:s[ií]|endavant|fes-ho|yes|go ahead|do it|adelante)(?:[.!, ]+(?:(?:anirem fent|fem|aplica|fes)(?: els| les| aquests| aquestes)? (?:canvis|modificacions)|fes-ho|endavant|go ahead|do it))?[.! ]*$`)
var windProposal = regexp.MustCompile(`(?i)^(?:vols que|quieres que|shall i|should i|would you like me to) .*?(?:canvis|modifi|apliqui|canviï|arregli|corregeixi|implementi|actualitzi|cambios|arregle|changes?|modify|implement|fix |update )`)

func acceptedWindChange(msg string, previous []llm.Message) string {
	if !windAcceptance.MatchString(strings.TrimSpace(msg)) || len(previous) == 0 {
		return ""
	}
	last := previous[len(previous)-1]
	if last.Role != "assistant" || last.Kind != "" {
		return ""
	}
	p := proposalOf(last.Content)
	if !strings.HasSuffix(p, "?") || !windProposal.MatchString(p) {
		return ""
	}
	return p
}

var windDoneClaim = regexp.MustCompile(`(?i)^(?:fet|llest|ja (?:està|ho he|és)|he (?:publicat|modificat|corregit|arreglat|canviat|aplicat|actualitzat|implementat)|hecho|listo|done|fixed|implemented|i(?:'ve| have) (?:published|fixed|changed|implemented|updated))(?:[^\pL]|$)`)

func windClaimsWork(text string) bool {
	return windDoneClaim.MatchString(strings.TrimLeft(text, " \t\r\n*_✅"))
}

func windActionEvidence(h []llm.Message) bool {
	for _, o := range agent.ToolOutcomes(h) {
		name := o.Call.Function.Name
		if o.HasResult() && (agent.IsSkillSave(name, o.Call.Function.Arguments) || encarrecWrites[name] || name == "bash" || name == "bash_output" || name == "browser" || name == "delegate") {
			return true
		}
	}
	return false
}

func (s *Server) windTestPause(reason string) string {
	if reason == awaitingTest {
		return s.tr("Encara no he rebut el resultat de la prova en segon pla. He posat la feina en pausa. Pots reprendre-la des d’Encàrrecs.", "I haven’t received the background test result yet. I paused the work. You can resume it from Tasks.")
	}
	return s.windTestsPending()
}

func (s *Server) windTestsPending() string {
	return s.tr("Una prova ha fallat i encara no he pogut confirmar que passi. He deixat la feina en pausa. Pots reprendre-la des d’Encàrrecs.", "A test failed and I have not verified a passing rerun. I paused the work. You can resume it from Tasks.")
}

func (s *Server) windMissingAction() string {
	return s.tr("No he pogut confirmar cap canvi en aquest torn.", "I could not confirm any changes in this turn.")
}
