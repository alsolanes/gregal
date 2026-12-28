package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/redaction"
	"gregal/internal/tools"
)

// Preguntes i aprovacions dels vents (decisions durables, B4).
//
// Un torn de vent que necessita una decisió (permís per a una acció o una
// pregunta amb opcions) l'emet com a approve_request / question_request pel
// flux de la conversa (/api/winds/chat/stream i /api/winds/rotllana/stream)
// i la desa a disc, a la carpeta d'estat de l'usuari (windStateDir). Des
// d'aquí, /api/winds/pending la torna encara que el servidor s'hagi
// reiniciat, i /api/winds/answer la resol.
//
// L'espera no reté el torn tota la nit:
//
//   - Durant windAskLive el torn espera en directe (la persona sol tenir el
//     xat obert i respon de seguida).
//   - Passat aquest temps, un xat de vent s'aparca en el punt segur (totes
//     les crides del pas decidides, cap executada): queda desat l'historial
//     fins a la crida pendent, el torn passa a waiting_user i el goroutine
//     acaba. La decisió espera fins a windDecisionTTL.
//   - Quan arriba la resposta, el torn es reprèn com un run de la cua
//     compartida (mateix runId), revalidant el permís amb la política
//     d'ara, i el resultat s'afegeix al mateix fil.
//
// L'aprovació és de l'efecte concret (eina + arguments): proposedEffect.hash.
// Una petició nova del mateix fil per a la mateixa eina i tipus substitueix
// la pendent (superseded) i en puja la revisió; respondre la vella ja no
// fa res. Resoldre dues vegades una decisió només produeix un efecte.
//
// Els torns sense lloc on reprendre's (rotllanes, colles) fan com abans:
// esperen en directe fins a windAskMax i, sense resposta, l'acció no es fa.

// windAskMax és el màxim que un torn no aparcable espera una resposta.
const windAskMax = 20 * time.Minute

// windAskLive és quant espera en directe un torn aparcable abans d'alliberar
// el goroutine. Els tests el redueixen.
var windAskLive = 3 * time.Minute

// windDecisionTTL és quant temps espera una decisió aparcada: tota la nit i
// el cap de setmana. Passat, caduca (expired) i el torn no es reprèn.
var windDecisionTTL = 72 * time.Hour

// windProc identifica aquest procés: una decisió sense punt de represa que
// va néixer en un altre procés ja no té ningú esperant-la.
var windProc = newMessageID()

type windAskOpt struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// windEffect és l'efecte concret que es demana aprovar.
type windEffect struct {
	Type    string `json:"type"`           // tool_call | question
	Tool    string `json:"tool,omitempty"` // l'eina
	Kind    string `json:"kind,omitempty"` // install | download | delete | system | other
	Summary string `json:"summary"`        // l'ordre o la pregunta, curta
	// Hash lliga l'aprovació a l'eina i els arguments exactes: si canvien,
	// cal una decisió nova.
	Hash string `json:"hash"`
}

// windAskReq és la decisió pública: el que tornen /api/winds/pending i els
// events approve_request / question_request. Els camps de sempre (key, type,
// query, options, name, kind, what, reason, at, expires) no canvien de
// sentit; la resta són del contracte de decisió i són opcionals per als
// clients antics.
type windAskReq struct {
	Key     string       `json:"key"`
	Type    string       `json:"type"`
	Query   string       `json:"query,omitempty"`
	Options []windAskOpt `json:"options,omitempty"`
	Name    string       `json:"name,omitempty"` // l'eina
	Kind    string       `json:"kind,omitempty"` // install | download | delete | system | other
	What    string       `json:"what,omitempty"` // l'ordre o l'acció, curta
	// Detail: l'ordre o els arguments sencers, per a «Veure l'ordre» (What és
	// la part que importa; aquí hi ha tot el que s'executarà).
	Detail  string `json:"detail,omitempty"`
	Reason  string `json:"reason,omitempty"` // per què es pregunta
	At      int64  `json:"at"`
	Expires int64  `json:"expires"`
	// Handoff (B3): la pàgina (origen + camí, sense query) i el lloc on la
	// persona ha d'iniciar sessió des del visor.
	Page string `json:"page,omitempty"`
	Site string `json:"site,omitempty"`
	// CanRemember: es pot permetre «sempre en aquest projecte» (una aprovació
	// d'una eina dins d'un projecte, mai una porta dura com publicar per
	// primer cop o obrir un túnel).
	CanRemember bool `json:"canRemember,omitempty"`

	// Contracte de decisió (docs/assistant-contract.ca.md).
	ID    string `json:"id"`
	Owner string `json:"owner,omitempty"`
	Wind  string `json:"wind,omitempty"`
	// Thread és la conversa on el torn espera: la notificació i la barra
	// porten allà, i el fil només ensenya les decisions que són seves.
	Thread         string      `json:"thread,omitempty"`
	RunID          int64       `json:"runId,omitempty"`
	MessageID      string      `json:"messageId,omitempty"`
	ProposedEffect *windEffect `json:"proposedEffect,omitempty"`
	Revision       int         `json:"revision"`
	State          string      `json:"state"` // decisioStates
	ExpiresAt      string      `json:"expiresAt,omitempty"`
	ResolvedAt     int64       `json:"resolvedAt,omitempty"`
	// StateReason diu per què ha caducat: timeout, cancelled, restart.
	StateReason  string `json:"stateReason,omitempty"`
	SupersededBy string `json:"supersededBy,omitempty"`
}

type windAnswer struct {
	Approve bool   `json:"approve"`
	Answer  string `json:"answer,omitempty"`
}

// windDecisionRec és el que es desa a disc: la decisió pública i el que
// cal per reprendre el torn, que mai no surt per l'API.
type windDecisionRec struct {
	windAskReq
	Session string      `json:"session,omitempty"` // clau interna de la sessió
	Slot    string      `json:"slot,omitempty"`    // fil + eina + tipus: una pendent per slot
	Proc    string      `json:"proc,omitempty"`
	Answer  *windAnswer `json:"answer,omitempty"`
	// Applied: la resposta, també un rebuig, s'ha consumit en el seu lot.
	Applied bool        `json:"applied,omitempty"`
	Resume  *windResume `json:"resume,omitempty"`
	// Notice: l'avís (novetat «torn») que diu que el vent t'espera; s'esborra
	// quan la decisió deixa d'estar pendent.
	Notice string `json:"notice,omitempty"`
	// RememberSig i Project: el que es desa si la persona respon «sempre en
	// aquest projecte» (agent.Sig de la crida i la carpeta del torn).
	RememberSig string `json:"rememberSig,omitempty"`
	Project     string `json:"project,omitempty"`
}

// windAskNoRemember: aprovacions que es pregunten sempre, encara que
// abans s'hagin permès. Es comprova també en respondre targetes antigues.
var windAskNoRemember = map[string]bool{
	"interrupted": true, "skill_save": true,
	"publish_public": true, "public": true, "push": true, "discard": true, "external": true, "rule": true, "credential": true,
	windSudoKind: true, "download": true, "install": true, "delete": true, "system": true,
}

func (r *windDecisionRec) mayRemember() bool {
	if r.Type != "approve" || !r.CanRemember || windAskNoRemember[r.Kind] || tools.EsMCP(r.Name) || r.RememberSig == "" || r.Project == "" {
		return false
	}
	switch r.Name {
	case "browser", "connector", "gh_pr_create", "publish", "send_file", "tunnel", "app", "screenshot":
		return false
	}
	return true
}

func (r *windDecisionRec) public() windAskReq { return r.windAskReq }

// windAskOutcome és com acaba una espera.
type windAskOutcome int

const (
	askNone     windAskOutcome = iota // sense resposta: no es fa res
	askAnswered                       // resposta (aprovada, rebutjada o text)
	askParked                         // torn aparcat: continuarà quan es respongui
)

// errWindParked atura el bucle en el punt segur quan una decisió s'ha
// aparcat. No és un error del torn.
var errWindParked = errors.New("torn aparcat esperant una decisió")

// Esperes en directe: id de decisió → canal. Global del procés perquè la
// resposta pot entrar per una altra sessió del mateix usuari (mòbil i
// escriptori); l'id és aleatori i la propietat la garanteix el directori.
var windLiveAsks = struct {
	sync.Mutex
	m map[string]chan windAnswer
}{m: map[string]chan windAnswer{}}

func windEffectHash(name, args string) string {
	h := sha256.Sum256([]byte(name + "\x00" + strings.TrimSpace(args)))
	return hex.EncodeToString(h[:12])
}

// windAskWait publica la decisió, la desa i n'espera la resposta. Si el torn
// és aparcable i ningú no respon en windAskLive, l'aparca (askParked).
// args són els arguments de la crida: lliguen l'aprovació a l'efecte exacte.
func (s *Server) windAskWait(ctx context.Context, emit func(kind, text string), r *windAskReq, args string) (windAnswer, windAskOutcome) {
	if ctx.Err() != nil {
		return windAnswer{}, askNone
	}
	// El temps que la persona triga a respondre no és temps de la ronda, ni
	// temps de feina d'un encàrrec (active_s).
	defer windClockPause(ctx)()
	defer turnLogFrom(ctx).waiting()()
	if enc := windEncarrecOf(ctx); enc != nil {
		defer encarrecLiveFor(enc.id()).pause()()
	}
	effect := &windEffect{Type: "tool_call", Tool: r.Name, Kind: r.Kind, Summary: r.What}
	if r.Type == "question" {
		effect = &windEffect{Type: "question", Tool: "question", Summary: r.Query}
	}
	if r.Type == "handoff" {
		effect = &windEffect{Type: "handoff", Tool: "browser", Kind: "login", Summary: r.What}
	}
	if r.Type == "connection" {
		// B5: la feina espera que la persona connecti un compte (waiting_connection).
		effect = &windEffect{Type: "connection", Tool: "connector", Kind: "connect", Summary: r.What}
	}
	effect.Hash = windEffectHash(effect.Tool, firstNonEmpty(args, effect.Summary))

	spot := windParkOf(ctx)
	// La contrasenya de sudo només arriba a un torn que l'espera en directe:
	// no s'aparca ni es reprèn (no hi ha res desat per reprendre).
	if r.Type == "secret" && r.Kind == windSudoKind {
		spot = nil
	}
	if spot != nil {
		if id, ans := s.resumedWindAnswer(ctx, r, effect); id != "" {
			return s.acceptWindAnswer(spot, id, ans)
		}
	}
	now := time.Now()
	rec := &windDecisionRec{windAskReq: *r}
	rec.ID = "wa-" + strings.TrimPrefix(newMessageID(), "m-")
	rec.Key = rec.ID
	rec.Owner = s.remindOwner()
	rec.ProposedEffect = effect
	rec.Revision = 1
	rec.State = "pending"
	rec.At = now.UnixMilli()
	s.Hub() // garanteix l'id de sessió
	rec.Session = s.id
	rec.Proc = windProc
	ttl := windAskMax
	if spot != nil {
		ttl = windDecisionTTL
		if r.Type == "handoff" {
			ttl = windHandoffTTL
		}
		rec.Wind = spot.wind
		rec.Thread = spot.thread
		rec.RunID = spot.runID
		rec.Slot = spot.wind + "|" + spot.thread + "|" + effect.Tool + "|" + effect.Kind
		rec.Resume = &windResume{Wind: spot.wind, Thread: spot.thread, UserMsg: spot.userMsg, Committed: spot.committed, Hist: spot.snapshot(), Prior: spot.answerIDs()}
		if scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope); ok {
			rec.Resume.Workspace = scope.workspace
		}
		if enc := windEncarrecOf(ctx); enc != nil {
			rec.Resume.Encarrec = enc.id()
		}
	}
	if scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope); ok && r.Type == "approve" &&
		r.Name != "" && strings.TrimSpace(scope.workspace) != "" && !windAskNoRemember[r.Kind] &&
		!windRuleHardGate(r.Name, args, scope.workspace) {
		rec.RememberSig = agent.Sig(r.Name, args)
		rec.Project = scope.workspace
		rec.CanRemember = true
	}
	rec.Expires = now.Add(ttl).UnixMilli()
	rec.ExpiresAt = now.Add(ttl).UTC().Format(time.RFC3339)

	// Avís: amb l'app tancada o en segon pla, un vent que espera el teu permís
	// o la teva resposta ha de sonar (com el xat principal). Amb l'app oberta,
	// pushNovetat no molesta.
	// L'avís porta al xat del vent que espera, no al de Gregal.
	lloc := s.windLloc(rec.Wind)
	lloc.Session = rec.Thread
	text := tornNecessitaText(firstNonEmpty(r.What, r.Name))
	if r.Type == "secret" || (r.Type == "approve" && (windStructuredApproval(r.Name) || r.Kind == "external" || r.Kind == "credential" || r.Kind == windSudoKind || usesWindSecret(r.Name, args))) {
		// Recipients, account labels and commands belong inside the app.
		text = s.tr("Espero el teu permís. Obre el xat per revisar l'acció.", "Waiting for your approval. Open the chat to review the action.")
	}
	if r.Type == "question" {
		text = "Tinc una pregunta per tu: «" + firstNonEmpty(r.Query, r.What) + "». Obre l'app i contesta-la."
	}
	notice := s.newTornNotice(lloc, text)
	rec.Notice = notice.ID

	ch := make(chan windAnswer, 1)
	var superseded []*windDecisionRec
	err := s.withDecisions(func(st *decisionDir) error {
		var createErr error
		superseded, createErr = st.create(rec)
		if createErr != nil {
			return createErr
		}
		windLiveAsks.Lock()
		windLiveAsks.m[rec.ID] = ch
		windLiveAsks.Unlock()
		// El mòbil pot llegir /pending tan bon punt rep l'avís. Cal
		// haver desat la targeta i estar a punt per rebre la resposta.
		s.publishTorn(notice)
		return nil
	})
	for _, old := range superseded {
		s.afterDecisionChange(old)
	}
	if err != nil {
		// Sense disc no hi ha decisió durable; la persona no ho pot aprovar.
		return windAnswer{}, askNone
	}
	s.emitDecision(rec)
	*r = rec.public()
	if b, err := json.Marshal(r); err == nil && emit != nil {
		ev := r.Type + "_request"
		if r.Type == "handoff" || r.Type == "connection" || r.Type == "secret" {
			// Els clients que encara no coneixen handoff hi veuen una
			// aprovació (Permet = ja està, Rebutja = cancel·la).
			ev = "approve_request"
		}
		emit(ev, string(b))
	}

	live := ttl
	if spot != nil && windAskLive < live {
		live = windAskLive
	}
	timer := time.NewTimer(live)
	defer timer.Stop()
	resolved := func(answered bool) {
		if emit != nil {
			b, _ := json.Marshal(map[string]any{"key": rec.Key, "answered": answered})
			emit("ask_resolved", string(b))
		}
	}
	select {
	case ans := <-ch:
		resolved(true)
		s.forgetTorn(rec.Notice)
		return s.acceptWindAnswer(spot, rec.ID, ans)
	case <-ctx.Done():
	case <-timer.C:
	}
	// Ja no s'espera en directe. Dins el bloqueig: una resposta que hagi
	// arribat just ara és al canal i es fa servir.
	var out windAskOutcome
	var ans windAnswer
	var changed *windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		windLiveAsks.Lock()
		delete(windLiveAsks.m, rec.ID)
		windLiveAsks.Unlock()
		select {
		case ans = <-ch:
			out = askAnswered
			return nil
		default:
		}
		cur, err := st.load(rec.ID)
		if err != nil || cur.State != "pending" {
			return nil
		}
		switch {
		case ctx.Err() != nil:
			cur.State, cur.StateReason = "expired", "cancelled"
		case spot != nil:
			// Aparcar: el torn acaba i el run passa a waiting_user.
			if cur.RunID == 0 {
				cur.RunID = s.parkWindRun(cur)
			}
			if err := st.save(cur); err != nil {
				return err
			}
			spot.park(cur)
			out = askParked
			changed = cur
			return nil
		default:
			cur.State, cur.StateReason = "expired", "timeout"
		}
		cur.ResolvedAt = time.Now().UnixMilli()
		changed = cur
		return st.save(cur)
	})
	if changed != nil {
		s.emitDecision(changed)
	}
	switch out {
	case askAnswered:
		resolved(true)
		ans, out = s.acceptWindAnswer(spot, rec.ID, ans)
	case askNone:
		resolved(false)
	}
	if out != askParked {
		s.forgetTorn(rec.Notice)
	}
	return ans, out
}

// windApprove demana permís per a una acció i bloqueja el torn fins que la
// persona respon. Torna el text per al model si no es fa.
func (s *Server) windApprove(ctx context.Context, emit func(kind, text string), name, kind, what, reason string) (bool, string) {
	return s.windApproveCall(ctx, emit, name, "", kind, what, reason)
}

// windApproveCall és windApprove amb els arguments de la crida, que lliguen
// l'aprovació a l'efecte exacte.
func (s *Server) windApproveCall(ctx context.Context, emit func(kind, text string), name, args, kind, what, reason string) (bool, string) {
	detail := windAskArgsFull(args)
	if windStructuredApproval(name) {
		var ok bool
		if detail, ok = s.externalActionDetail(args); !ok {
			return false, "NOT RUN: cannot show the full action safely. Remove credentials, use a connected account and keep the request short enough for review."
		}
	}
	if name == "bash" || name == "bash_background" {
		var cmd struct{ Command string }
		if json.Unmarshal([]byte(args), &cmd) == nil && cmd.Command != "" {
			if len(cmd.Command) > 32<<10 || redaction.ForConfig(s.cfg).ContainsCredential(cmd.Command) {
				return false, "NOT RUN: cannot show the full command safely. Use a short command and reference credentials with the secret tool."
			}
			detail = cmd.Command
		}
	}
	return s.windApproveDetails(ctx, emit, name, args, kind, what, reason, detail)
}

func (s *Server) windApproveDetails(ctx context.Context, emit func(kind, text string), name, args, kind, what, reason, detail string) (bool, string) {
	ans, out := s.windAskWait(ctx, emit, &windAskReq{Type: "approve", Name: name, Kind: kind, What: what, Detail: detail, Reason: reason}, args)
	switch {
	case out == askParked:
		return false, "NOT RUN YET: waiting for the user's decision."
	case out == askNone:
		return false, "NOT RUN: the user did not answer in time. Do not retry it; say what you needed and ask again in your reply."
	case !ans.Approve:
		return false, windDeclined
	}
	return true, ""
}

const windDeclined = "NOT RUN: the user tapped Decline on your request (the server did not block it on its own). Do not retry it or look for a way around it. Carry on without it or say plainly that you did not do it because they declined."

// windQuestion fa la pregunta del vent i torna el text de la resposta per al model.
func (s *Server) windQuestion(ctx context.Context, emit func(kind, text string), query string, opts []tools.QuestionOption) string {
	ans, _ := s.windQuestionCall(ctx, emit, query, opts, "")
	return ans
}

// windQuestionCall: la pregunta lligada als arguments de la crida. parked diu
// que el torn s'ha aparcat i la resposta arribarà en reprendre'l.
func (s *Server) windQuestionCall(ctx context.Context, emit func(kind, text string), query string, opts []tools.QuestionOption, args string) (string, bool) {
	req := &windAskReq{Type: "question", Query: query}
	for _, o := range opts {
		req.Options = append(req.Options, windAskOpt{Label: o.Label, Description: o.Description})
	}
	ans, out := s.windAskWait(ctx, emit, req, args)
	if out == askParked {
		return "", true
	}
	if out != askAnswered || strings.TrimSpace(ans.Answer) == "" {
		return "The user did not answer in time. Do not assume an answer: say what you need to know and carry on with what does not depend on it.", false
	}
	return "The user answered: " + strings.TrimSpace(ans.Answer), false
}

// forwardWindAsk passa al client les peticions que surten del bucle del vent
// i l'avís d'un document viu que ha canviat (windDocExec).
func forwardWindAsk(emit func(string, any), kind, text string) bool {
	switch kind {
	case "approve_request", "question_request", "ask_resolved", "doc_changed":
		emit(kind, json.RawMessage(text))
		return true
	}
	return false
}

// handleWindsPending: GET → les decisions pendents d'aquest usuari, de la més
// antiga a la més nova. Sobreviuen als reinicis.
func (s *Server) handleWindsPending(w http.ResponseWriter, r *http.Request) {
	var list []*windDecisionRec
	var changed []*windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		all := st.list()
		for _, rec := range all {
			if s.sweepWindDecision(st, rec) {
				changed = append(changed, rec)
			}
			if rec.State == "pending" && rec.Owner == s.remindOwner() {
				list = append(list, rec)
			}
		}
		return nil
	})
	for _, c := range changed {
		s.afterDecisionChange(c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].At < list[j].At })
	out := make([]windAskReq, 0, len(list))
	for _, rec := range list {
		out = append(out, rec.public())
	}
	writeJSON(w, map[string]any{"pending": out})
}

// handleWindsAnswer: POST {key, approve?, answer?, revision?} resol una
// decisió pendent. Si el torn espera en directe, continua al moment; si
// estava aparcat, es reprèn com un run. Respondre una decisió ja resolta amb
// la mateixa resposta no fa res (duplicate:true); amb una altra, 409.
func (s *Server) handleWindsAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key      string `json:"key"`
		Approve  bool   `json:"approve"`
		Answer   string `json:"answer"`
		Revision int    `json:"revision"`
		// Secret: el valor del formulari segur. Va directe al magatzem
		// xifrat; la decisió només guarda que s'ha donat.
		Secret string `json:"secret"`
		// Remember: «sempre en aquest projecte» (només si la decisió ho permet).
		Remember bool `json:"remember"`
	}
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if len([]rune(req.Answer)) > 2000 {
		req.Answer = string([]rune(req.Answer)[:2000])
	}
	if len(req.Secret) > 8192 {
		http.Error(w, "secret too long", http.StatusBadRequest)
		return
	}
	ans := windAnswer{Approve: req.Approve, Answer: req.Answer}
	rec, code := s.resolveWindDecision(strings.TrimSpace(req.Key), ans, req.Revision, req.Secret)
	req.Secret = ""
	switch code {
	case http.StatusNotFound:
		http.Error(w, "expired or unknown request", http.StatusNotFound)
		return
	case http.StatusOK:
		writeJSON(w, map[string]any{"ok": true, "duplicate": true, "state": rec.State, "id": rec.ID})
		return
	case http.StatusConflict:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "decision is no longer pending", "state": rec.State, "revision": rec.Revision, "supersededBy": rec.SupersededBy})
		return
	case http.StatusInternalServerError:
		http.Error(w, "could not save the decision", http.StatusInternalServerError)
		return
	}
	if req.Remember && req.Approve && rec.mayRemember() {
		if d := s.permisosDelProjecte(rec.Project); d != nil {
			d.Add(rec.RememberSig)
		}
	}
	writeJSON(w, map[string]any{"ok": true, "state": rec.State, "id": rec.ID, "runId": rec.RunID})
}

// answerDecision resol una decisió pendent d'aquest usuari i fa continuar el
// torn (en directe o reprenent l'aparcat). code: -1 = resolta ara; 200 = ja
// ho estava amb la mateixa resposta; 404, 409, 500. També el fa servir la
// connexió d'un compte (B5) per reprendre les feines que l'esperaven.
func (s *Server) answerDecision(id string, ans windAnswer, revision int) (*windDecisionRec, int) {
	return s.resolveWindDecision(id, ans, revision, "")
}

// Validate the exact card before storing credentials or dispatching a reply.
// A repeated answer is idempotent and never writes to the vault again.
func (r *windDecisionRec) checkWindAnswer(ans windAnswer, revision int, secret string) (windAnswer, int) {
	if secret != "" && r.Type != "secret" {
		return windAnswer{}, http.StatusNotFound
	}
	if revision != 0 && revision != r.Revision {
		return windAnswer{}, http.StatusConflict
	}
	if r.Type == "secret" {
		ans = windAnswer{Approve: secret != ""}
		if ans.Approve {
			ans.Answer = "saved"
			if r.Kind == windSudoKind {
				ans.Answer = "given"
			}
		}
	}
	if r.State == "pending" {
		return ans, 0
	}
	if r.Answer != nil && *r.Answer == ans && (r.State == "approved" || r.State == "rejected") {
		return ans, http.StatusOK
	}
	return windAnswer{}, http.StatusConflict
}

func (s *Server) storeWindAnswerSecret(r *windDecisionRec, secret string, live bool) int {
	if secret == "" {
		return 0
	}
	if r.Kind == windSudoKind {
		if !live {
			return http.StatusNotFound
		}
		return 0 // sudo stays in memory and is delivered after saving the decision
	}
	if r.Name == "" || secretID(r.Name) != r.Name {
		return http.StatusConflict
	}
	value := []byte(secret)
	defer wipeBytes(value)
	if err := s.secretVault().Put(r.Owner, secretRefPrefix+r.Name, value); err != nil {
		return http.StatusInternalServerError
	}
	return 0
}

// Called with the decision directory locked, after checking ownership,
// revision, current state and the waiting message in the original thread.
func (s *Server) commitWindAnswer(st *decisionDir, cur *windDecisionRec, ans windAnswer, secret string) (bool, int) {
	windLiveAsks.Lock()
	ch := windLiveAsks.m[cur.ID]
	windLiveAsks.Unlock()
	if code := s.storeWindAnswerSecret(cur, secret, ch != nil); code != 0 {
		return false, code
	}
	cur.State = "approved"
	switch cur.Type {
	case "approve", "handoff", "connection", "secret":
		if !ans.Approve {
			cur.State = "rejected"
		}
	}
	cur.Answer = &ans
	cur.ResolvedAt = time.Now().UnixMilli()
	if err := st.save(cur); err != nil {
		return false, http.StatusInternalServerError
	}
	if secret != "" && cur.Kind == windSudoKind {
		putSudoPassword(cur.ID, []byte(secret))
	}
	if ch != nil {
		windLiveAsks.Lock()
		delete(windLiveAsks.m, cur.ID)
		windLiveAsks.Unlock()
		ch <- ans
	}
	return ch == nil && cur.Resume != nil, -1
}

// La validació de la revisió, el tractament del formulari segur i la
// transició de la decisió comparteixen el mateix bloqueig. Una targeta
// antiga o una resposta duplicada no poden canviar el secret.
func (s *Server) resolveWindDecision(id string, ans windAnswer, revision int, secret string) (*windDecisionRec, int) {
	var rec *windDecisionRec
	var code int
	var resume, sweptNow bool
	err := s.withDecisions(func(st *decisionDir) error {
		cur, err := st.load(id)
		if err != nil || cur.Owner != s.remindOwner() {
			code = http.StatusNotFound
			return nil
		}
		rec = cur
		sweptNow = s.sweepWindDecision(st, cur)
		ans, code = cur.checkWindAnswer(ans, revision, secret)
		if code == 0 {
			resume, code = s.commitWindAnswer(st, cur, ans, secret)
		}
		return nil
	})
	if err != nil {
		return rec, http.StatusInternalServerError
	}
	if sweptNow && rec != nil {
		s.afterDecisionChange(rec)
	}
	if code != -1 {
		return rec, code
	}
	s.emitDecision(rec)
	if rec.Type == "handoff" {
		// «Ja està» o «Cancel·la»: el control torna a l'agent abans que el
		// torn es reprengui i comprovi la sessió.
		s.releaseHandoffControl(rec)
	}
	if resume {
		s.resumeWindDecision(rec)
	}
	return rec, code
}

// windAskArgsHint: una pista curta (camí, ordre, adreça) de la crida d'una eina,
// perquè l'aprovació digui de què va sense mostrar tots els arguments.
// windAskArgsFull és l'argument principal sencer (l'ordre de bash, el camí),
// amb un sostre de seguretat, per ensenyar-lo plegat a la targeta.
func windAskArgsFull(argsJSON string) string {
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil {
		return ""
	}
	for _, k := range []string{"command", "path", "file", "dir", "url", "target", "name", "action"} {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			v = strings.TrimSpace(v)
			if r := []rune(v); len(r) > 4000 {
				v = string(r[:4000]) + "…"
			}
			return v
		}
	}
	return ""
}

func windAskArgsHint(argsJSON string) string {
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil {
		return ""
	}
	for _, k := range []string{"command", "path", "file", "dir", "url", "target", "name", "action"} {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			v = strings.TrimSpace(v)
			if r := []rune(v); len(r) > 100 {
				v = string(r[:100]) + "…"
			}
			return v
		}
	}
	return ""
}
