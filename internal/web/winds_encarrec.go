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
//     de cada lot de crides: agent.Loop.Lot i DespresLot), al costat de les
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
	Hist   []llm.Message `json:"hist,omitempty"`
	Steps  int           `json:"steps"`
	Active time.Duration `json:"active_ns"`
	Legs   int           `json:"legs"`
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
	Checks int `json:"checks,omitempty"`
	// Nudged: ja se li ha demanat un cop que canviï d'enfocament perquè no
	// avançava. Si torna a avançar, es pot tornar a demanar.
	Nudged bool `json:"nudged,omitempty"`
}

// windEncarrec és un encàrrec viu en aquest procés.
type windEncarrec struct {
	s  *Server
	mu sync.Mutex
	r  *windEncarrecRec
	// pending: missatges que la persona ha escrit quan encara no hi havia
	// bústia (entre el torn en directe i el run de fons).
	pending []string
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
	if !encarrecIDRe.MatchString(id) {
		return nil
	}
	encarrecFileMu.Lock()
	raw, err := os.ReadFile(s.encarrecPath(id))
	encarrecFileMu.Unlock()
	var rec windEncarrecRec
	if err != nil || json.Unmarshal(raw, &rec) != nil || rec.ID != id {
		return nil
	}
	return &rec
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

// checkpoint desa el punt segur (cada pas del bucle).
func (e *windEncarrec) checkpoint(h []llm.Message) {
	if e == nil || len(h) == 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.r.Hist = h
	if err := e.s.saveEncarrec(e.r); err != nil {
		log.Printf("encàrrec %s: no s'ha pogut desar el pas: %s", e.r.ID, redactError(err))
	}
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
	cp.Hist = append([]llm.Message(nil), e.r.Hist...)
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

// encarrecMaxChecks: quantes vegades es torna a la feina per falta de proves.
var encarrecMaxChecks = 2

// encarrecCheckPrompt torna el vent a la feina quan vol acabar sense haver
// comprovat el que ha canviat.
const encarrecCheckPrompt = "[TASK MODE] The last file changes still need a confirmed check. Check the tool results after the last edit. If a custom check was not recognized, use the project test runner or a standalone test file with assertions and a conventional test name. Run the check separately from edits. For failing tests, read the first failing assertion and the actual value, isolate its cause and try a different fix. Never weaken a test or repeat a denied action. Run the relevant tests now (for a website, open it and test the requested interactions), fix any failures and verify again. Preserve the requested visibility. Never publish without an explicit request or republish unchanged files. Use the existing verified link, if any. Report the result and any limits in two or three short sentences."

// encarrecEdits: eines que canvien fitxers del projecte.
var encarrecEdits = map[string]bool{"write": true, "edit": true, "patch": true}

// encarrecProse: fitxers de text que no cal construir ni provar.
var encarrecProse = map[string]bool{".md": true, ".txt": true, ".rst": true, ".adoc": true}

// encarrecChecks: eines que comproven el que s'ha fet. Una ordre (build,
// tests) i també fer-la servir de debò: obrir-la al navegador, clicar-hi,
// mirar-ne una captura. Abans només comptava la shell: una web provada al
// navegador després de l'últim retoc es donava per no comprovada, el torn
// acabat passava a segon pla («Encara no està») just després de dir «Fet»,
// i el missatge següent s'hi quedava enganxat.
var encarrecChecks = map[string]bool{"browser": true, "screenshot": true, "app": true}

var windTestCommand = regexp.MustCompile(`(?i)(?:^|[\s:])(?:test(?:[a-z0-9]*unittest)?|pytest|unittest|jest|vitest)(?:\s|$)|(?:(?:test|prova|prueba)[\w.-]*|[\w.-]+[._-](?:test|spec))\.(?:py|[cm]?js)\b`)

// Distinguish suites, including the Gradle --tests selector. Prefixes and
// log redirections can change between reruns of the same suite.
var gradleSuite = regexp.MustCompile(`(?i)(?:^|\s)((?::[\w-]+:)?test\w*UnitTest)\b(?:\s+--tests[ =](\S+))?`)

func outstandingWindTests(outcomes []agent.ToolOutcome) bool {
	failed := map[string]int{}
	for _, o := range outcomes {
		if !o.IsCheck() {
			continue
		}
		key := encarrecCommandKey(o.Call)
		if !windTestCommand.MatchString(key) {
			continue
		}
		if m := gradleSuite.FindStringSubmatch(key); m != nil {
			key = m[1] + " " + m[2]
		}
		if o.Failed() {
			failed[key] = o.Batch
		} else if b, ok := failed[key]; ok && b < o.Batch && o.HasResult() {
			delete(failed, key)
		}
	}
	return len(failed) > 0
}

// encarrecUnchecked diu si l'historial té canvis de fitxers sense res que
// els comprovi després (encarrecChecks): la feina no s'ha comprovat. Les
// notes i els textos (.md, .txt) no compten.
func encarrecUnchecked(h []llm.Message) bool {
	// A check in the same parallel batch may have seen the old file.
	edit, check := -1, -1
	outcomes := agent.ToolOutcomes(h)
	for _, outcome := range outcomes {
		c := outcome.Call
		name := c.Function.Name
		switch {
		case encarrecEdits[name]:
			if outcome.HasResult() && !encarrecProse[strings.ToLower(filepath.Ext(agent.ToolPath(name, c.Function.Arguments)))] {
				edit = outcome.Batch
			}
		case outcome.IsCheck() || encarrecChecks[name]:
			if outcome.HasResult() {
				check = outcome.Batch
			}
			if outcome.Failed() {
				check = -1
			}
		}
	}
	return (edit >= 0 && check <= edit) || outstandingWindTests(outcomes)
}

// One targeted recovery per task, only when the checkpoint contains
// an unresolved test. Never blindly replay a blocked command.
func (e *windEncarrec) recoverFailedTest() bool {
	if e == nil {
		return false
	}
	snap := e.snapshot()
	if snap.Checks != 0 || !outstandingWindTests(agent.ToolOutcomes(snap.Hist)) {
		return false
	}
	if e.update(func(r *windEncarrecRec) { r.Checks++ }) != nil {
		return false
	}
	e.addPending(encarrecCheckPrompt)
	return true
}

// needsCheck: el vent vol acabar sense haver provat el que ha canviat. Si
// encara queden intents, desa el punt, hi afegeix l'ordre de provar-ho i
// torna true: l'encàrrec continua en lloc d'acabar.
func (e *windEncarrec) needsCheck(h []llm.Message, reply string) bool {
	if e == nil || strings.HasPrefix(strings.TrimSpace(reply), "BLOCKED:") || !encarrecUnchecked(h) {
		return false
	}
	e.mu.Lock()
	over := e.r.Checks >= encarrecMaxChecks
	e.mu.Unlock()
	if over {
		return false
	}
	e.update(func(r *windEncarrecRec) { r.Checks++ })
	e.checkpoint(h)
	e.addPending(encarrecCheckPrompt)
	return true
}

func (e *windEncarrec) addPending(text string) {
	e.mu.Lock()
	e.pending = append(e.pending, text)
	e.mu.Unlock()
}

func (e *windEncarrec) takePending() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := e.pending
	e.pending = nil
	return out
}

// windWantsEncarrec: el missatge demana una feina de fer (construir, crear),
// no una pregunta. Són els mateixos senyals que treuen un torn de la Tempesta.
func windWantsEncarrec(intent, msg string) bool {
	return intent == "work" || tempestaWantsWork(msg) || windWantsSiteEdit(msg)
}

// windEscalateKey porta, en un torn que no ha començat com a encàrrec, la
// manera de fer-ne un si la feina no hi cap (plan.go, abans de l'última ronda).
type windEscalateKey struct{}

func withWindEscalate(ctx context.Context, f func(hist []llm.Message) *windEncarrec) context.Context {
	return context.WithValue(ctx, windEscalateKey{}, f)
}

func windEscalateOf(ctx context.Context) func(hist []llm.Message) *windEncarrec {
	f, _ := ctx.Value(windEscalateKey{}).(func(hist []llm.Message) *windEncarrec)
	return f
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
func (s *Server) newWindEncarrec(ctx context.Context, wind companion.Wind, thread, goal string, prompt []llm.Message, model, think string, committed bool) *windEncarrec {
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
	}
	return &windEncarrec{s: s, r: rec}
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

// encarrecBrief va al final del missatge de la persona en un torn de feina:
// pot treballar hores, primer comprova les eines de construir i lliura el
// resultat. No va al system perquè no trenqui la cache entre torns.
func encarrecBrief(ca bool) string {
	env := serverEnv()
	var have, missing []string
	for _, t := range []string{"java", "gradle", "sdkmanager", "adb", "node", "npm", "python3", "git", "docker"} {
		if env.Tools[t] {
			have = append(have, t)
		} else {
			missing = append(missing, t)
		}
	}
	sdk := env.AndroidSDK
	if sdk == "" {
		sdk = "not found"
	}
	var b strings.Builder
	b.WriteString("\n\n[TASK MODE] This is a task you carry out on your own: you can work for hours, it survives server restarts and the user may have closed the app. Keep going until it is done and checked; never stop to ask whether to continue.")
	fmt.Fprintf(&b, "\n- TOOLCHAIN FIRST: this machine has %s; missing: %s; Android SDK: %s. Before writing code, check what the build needs (versions too). If anything is missing, ask for ALL the installs at once, now, in a single command at user level (no sudo), saying what and how big: never halfway through the work.", listOr(have, "none of the usual build tools"), listOr(missing, "nothing"), sdk)
	b.WriteString(androidBrief(env.AndroidSDK, env.Tools["java"]))
	b.WriteString("\n- PLAN: for a job with several parts, keep its milestones in todowrite (one working at a time). If the work moves to the background, the user is told the current and next steps from that list.")
	b.WriteString("\n- DONE MEANS CHECKED: build it and run its tests or checks after your last change, fix what fails and repeat until it passes; a final answer after edits with no build or test run sends you back to work.")
	b.WriteString("\n- DELIVER: when it works, use send_file for a requested APK, ZIP or PDF. The chat previews websites automatically. Only publish when explicitly requested, using exactly the requested visibility. Include the confirmed link once.")
	b.WriteString("\n- If you cannot go on without the user (a decision, an account, a payment), end with a short final answer that starts with BLOCKED: and says exactly what you need.")
	if ca {
		b.WriteString(" Answer in Catalan.")
	}
	return b.String()
}

func listOr(xs []string, empty string) string {
	if len(xs) == 0 {
		return empty
	}
	return strings.Join(xs, ", ")
}

// encarrecContinuePrompt és el missatge amb què comença cada tram de fons.
const encarrecContinuePrompt = "[TASK MODE] Continue the task from the last step with a fresh step budget. Do not repeat completed work or checks. Follow the latest instructions. Before declaring success check the latest result of every relevant failing test. If a check fails, diagnose and repair it without asking the user to debug it. When finished and checked, deliver the requested result now. For a routine update give the user two or three sentences in their language. Lead with what they can use now and any outstanding limitation. Leave implementation details in the activity view unless requested. Never publish unless explicitly requested. Preserve the requested visibility and report only confirmed links. If you need the user, start the final answer with BLOCKED:."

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
			Content: "INTERRUPTED: the server restarted or the round ran out of time while this call was pending; it is not known whether it ran. Check the state before repeating it."})
	}
	return h
}

// encarrecLegPrompt és el punt de partida d'un tram: l'últim punt segur més
// el que la persona hagi escrit i, si cal, l'ordre de continuar.
func encarrecLegPrompt(h []llm.Message, steer []string) []llm.Message {
	h = encarrecInterrupted(h)
	for _, t := range steer {
		msg := llm.Message{Role: "user", Content: t}
		if t != encarrecCheckPrompt && t != encarrecNudgePrompt {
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
	for _, m := range prior {
		for _, c := range m.ToolCalls {
			if k := encarrecCommandKey(c); k != "" {
				seen[k] = true
			}
		}
	}
	for _, m := range fresh {
		for _, c := range m.ToolCalls {
			if encarrecWrites[c.Function.Name] {
				return true
			}
			if k := encarrecCommandKey(c); k != "" && !seen[k] {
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
	return strings.Join(strings.Fields(a.Command), " ")
}

// encarrecNudgePrompt: el que se li diu un cop abans de donar-lo per encallat.
const encarrecNudgePrompt = "[TASK MODE] The last rounds made no progress: no file changed and no new command ran. Stop repeating what you already tried. Say in one line what is blocking you, then take a different approach (another command, another file, a smaller step). If you cannot go on without the user, give the final answer starting with BLOCKED: and say what you need."

// El missatge de traspàs ja ha de ser al fil abans d'engegar la feina.
func (s *Server) encarrecHandoff(e *windEncarrec) error {
	if err := e.update(func(r *windEncarrecRec) {
		r.State = encRunning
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
	if checks {
		b.WriteString(s.tr("Falta comprovar els canvis. ", "I still need to check the changes. "))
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
	var waitID string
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

func (s *Server) registerEncarrec(ctx context.Context, rec *windEncarrecRec, wind companion.Wind, waitID string) *encarrecRun {
	id := rec.ID
	e := &windEncarrec{s: s, r: rec}
	key := encarrecLiveKey(s, wind.ID)
	previous, _ := windEncarrecsLive.Load(key)
	prior, _ := previous.(*windEncarrec)
	if err := e.update(func(r *windEncarrecRec) { r.State = encRunning }); err != nil {
		if prior != nil && prior.id() == id {
			windEncarrecsLive.CompareAndDelete(key, prior)
		}
		return nil
	}
	if prior != nil && prior.id() == id {
		// El mateix encàrrec que acaba de passar a segon pla: conserva el
		// que la persona hi hagi escrit mentrestant.
		e.pending = prior.takePending()
	}
	windEncarrecsLive.Store(key, e)

	// El registre i la bústia canvien junts, abans d'alliberar el fil.
	tctx, doneTurn := s.beginWindThreadTurn("wind", wind.ID, rec.Thread, ctx)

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
	run.e.update(func(r *windEncarrecRec) {
		r.State, r.Reason, r.MessageID = state, reason, msgID
		if state == encDone {
			r.Hist = nil
		}
	})
	run.s.notifyEncarrec(run.e.snapshot(), run.wind, msgID, text)
	return true, nil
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
	lctx = s.windDocsCtx(agent.WithSkillsDirs(lctx, s.windSkillsDir(run.wind.ID)))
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
		start = encarrecLegPrompt(cur.Hist, run.e.takePending())
		out.res, out.err = encarrecLoop(run.s, withWindPrompt(lctx, start), run.p, run.role, emit)
	}
	out.deadline = errors.Is(lctx.Err(), context.DeadlineExceeded)
	cancel()
	out.prior = start
	if len(out.res.hist) > len(start) {
		out.fresh = out.res.hist[len(start):]
	}
	run.e.update(func(r *windEncarrecRec) {
		r.Steps += out.res.temps.passos
		r.Active += max(time.Since(legStart)-live.waitedNow(), 0)
		r.Legs++
	})
	return out
}

// retry espera abans de tornar-ho a provar després d'un error passatger.
// false si ja no queden intents.
func (run *encarrecRun) retry() bool {
	if run.e.snapshot().Retries >= encarrecRetries {
		return false
	}
	run.e.update(func(r *windEncarrecRec) { r.Retries++ })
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
	if reply == s.windMissingAction() {
		return run.end(encBlocked, "unverified", reply, leg.shots)
	}
	if run.e.needsCheck(res.hist, reply) {
		// Vol acabar sense haver provat el que ha canviat: un altre tram.
		return false, nil
	}
	if rest, ok := strings.CutPrefix(strings.TrimSpace(reply), "BLOCKED:"); ok {
		return run.end(encBlocked, "", capitalized(rest), leg.shots)
	}
	if encarrecUnchecked(res.hist) {
		return run.end(encBlocked, "unverified", s.tr("He desat el progrés, però encara falten proves per confirmar el resultat. En reprendre la feina, cal revisar les proves pendents.", "Progress is saved but the result is still unverified. Resume to review the outstanding checks."), leg.shots)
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
	if stuck >= encarrecStuckLegs && !nudged {
		run.e.update(func(r *windEncarrecRec) { r.Stuck, r.Retries, r.Nudged = encarrecStuckLegs-1, 0, true })
		run.e.addPending(encarrecNudgePrompt)
		return false, nil
	}
	run.e.update(func(r *windEncarrecRec) { r.Stuck, r.Retries, r.Nudged = stuck, 0, nudged })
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
	if !encarrecResumable(rec) {
		http.Error(w, "this task cannot be resumed", http.StatusConflict)
		return
	}
	if s.runningEncarrecFor(rec.Wind) != nil {
		http.Error(w, "the wind is already working on a task", http.StatusConflict)
		return
	}
	rec.State, rec.Reason, rec.MessageID = encRunning, "", ""
	rec.Nudged = false
	rec.Steps, rec.Active, rec.Stuck, rec.Retries, rec.Checks = 0, 0, 0, 0, 0
	if err := s.saveEncarrec(rec); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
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
	rec.State, rec.Reason = encStopped, "stopped"
	if err := s.saveEncarrec(rec); err != nil {
		return "", err
	}
	return rec.State, nil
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
		if o.HasResult() && (encarrecWrites[name] || name == "bash" || name == "bash_output" || name == "browser" || name == "delegate") {
			return true
		}
	}
	return false
}

func (s *Server) windMissingAction() string {
	return s.tr("No he pogut confirmar cap canvi en aquest torn.", "I could not confirm any changes in this turn.")
}
