package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/llm"
	"gregal/internal/runs"
	"gregal/internal/tools"
)

// Magatzem durable de decisions i represa dels torns aparcats (B4).
//
// Cada decisió és un fitxer <id>.json a <windStateDir>/decisions: la carpeta
// és la de l'usuari, així que un usuari mai no llegeix les d'un altre (i
// cada lectura torna a comprovar owner). Els canvis d'estat surten pel
// registre d'events de sempre (kind "decision"), amb cursor i replay.

// windResume és el punt segur d'un torn aparcat.
type windResume struct {
	Wind    string `json:"wind"`
	Thread  string `json:"thread"`
	UserMsg string `json:"user_msg,omitempty"`
	// Committed: el missatge de la persona i l'avís d'espera ja són al fil.
	Committed bool `json:"committed,omitempty"`
	// Hist acaba amb el missatge de l'assistent que demana les crides del
	// lot pendent, sense cap resultat: Loop.Repren el continua.
	Hist []llm.Message `json:"hist"`
	// Respostes anteriors del MATEIX lot. Encara no s'ha executat cap
	// crida. Es tornen a verificar en reprendre, inclosos els rebuigs.
	Prior []string `json:"prior,omitempty"`
	// Workspace és la carpeta on treballava el torn (la de la conversa, p. ex.
	// ~/gregal/projectes): la represa hi torna, encara que la sessió del
	// navegador hagi canviat de projecte (anar a Codi) mentrestant.
	Workspace string `json:"workspace,omitempty"`
	// Encarrec: el torn era un encàrrec (winds_encarrec.go); en respondre,
	// continua com a encàrrec de fons i no com una represa d'un sol torn.
	Encarrec string `json:"encarrec,omitempty"`
}

// decisionDir és la vista bloquejada de la carpeta de decisions d'un usuari.
type decisionDir struct{ dir string }

var decisionLocks sync.Map // dir → *sync.Mutex

func (s *Server) decisionsPath() string { return filepath.Join(s.windStateDir(), "decisions") }

// withDecisions executa fn amb la carpeta de decisions bloquejada.
func (s *Server) withDecisions(fn func(*decisionDir) error) error {
	dir := s.decisionsPath()
	mu, _ := decisionLocks.LoadOrStore(dir, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	defer mu.(*sync.Mutex).Unlock()
	return fn(&decisionDir{dir: dir})
}

func validDecisionID(id string) bool {
	if !strings.HasPrefix(id, "wa-") || len(id) > 64 {
		return false
	}
	for _, r := range id[3:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}

func (d *decisionDir) load(id string) (*windDecisionRec, error) {
	if !validDecisionID(id) {
		return nil, os.ErrNotExist
	}
	raw, err := os.ReadFile(filepath.Join(d.dir, id+".json"))
	if err != nil {
		return nil, err
	}
	var rec windDecisionRec
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (d *decisionDir) save(rec *windDecisionRec) error {
	if err := os.MkdirAll(d.dir, 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(d.dir, rec.ID+".json"), b)
}

func (d *decisionDir) list() []*windDecisionRec {
	ents, _ := os.ReadDir(d.dir)
	out := []*windDecisionRec{}
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		if rec, err := d.load(strings.TrimSuffix(name, ".json")); err == nil {
			out = append(out, rec)
		}
	}
	return out
}

// create saves the replacement before invalidating an older pending card.
// If the disk is unavailable the old decision must remain answerable.
func (d *decisionDir) create(rec *windDecisionRec) ([]*windDecisionRec, error) {
	if rec.Slot == "" {
		return nil, d.save(rec)
	}
	var out []*windDecisionRec
	for _, old := range d.list() {
		if old.State != "pending" || old.Slot != rec.Slot || old.Owner != rec.Owner || old.ID == rec.ID {
			continue
		}
		if old.Revision >= rec.Revision {
			rec.Revision = old.Revision + 1
		}
		out = append(out, old)
	}
	if err := d.save(rec); err != nil {
		return nil, err
	}
	var changed []*windDecisionRec
	for _, old := range out {
		old.State, old.SupersededBy, old.ResolvedAt = "superseded", rec.ID, time.Now().UnixMilli()
		if err := d.save(old); err != nil {
			// The new card must not be usable alongside a previous one.
			rec.State, rec.StateReason = "expired", "save"
			_ = d.save(rec)
			return changed, err
		}
		changed = append(changed, old)
	}
	return changed, nil
}

// sweep caduca una pendent que ja no pot tenir efecte: ha passat l'hora, o
// va néixer en un altre procés sense punt de represa (ningú no l'espera).
// Torna cert si l'ha canviat (i desat).
func (d *decisionDir) sweep(rec *windDecisionRec) bool {
	if rec.State != "pending" {
		return false
	}
	now := time.Now()
	switch {
	case rec.Expires > 0 && now.UnixMilli() > rec.Expires:
		rec.StateReason = "timeout"
	case rec.Resume == nil && rec.Proc != windProc:
		rec.StateReason = "restart"
	default:
		return false
	}
	rec.State, rec.ResolvedAt = "expired", now.UnixMilli()
	_ = d.save(rec)
	return true
}

// emitDecision deixa el canvi d'estat al registre d'events (kind decision,
// payload = la decisió pública). Els clients deduplicuen per id+revision+state.
func (s *Server) emitDecision(rec *windDecisionRec) {
	if rec == nil {
		return
	}
	b, _ := json.Marshal(rec.public())
	_ = s.Hub().appendEvent(events.Event{
		SessionID: rec.Session, User: s.usuari(), RunID: int(rec.RunID),
		Kind: events.Decision, Text: rec.State, Payload: b,
	})
}

// afterDecisionChange publica una decisió que ha deixat d'estar pendent sense
// resposta (caducada, substituïda) i atura el run aparcat que l'esperava.
func (s *Server) afterDecisionChange(rec *windDecisionRec) {
	s.emitDecision(rec)
	// Una decisió aparcada que ja s'ha contestat o ha caducat: l'avís fora.
	if rec.State != "pending" && rec.Notice != "" {
		s.forgetTorn(rec.Notice)
	}
	if rec.RunID <= 0 || (rec.State != "expired" && rec.State != "superseded") {
		return
	}
	q := s.Hub().Queue()
	run, ok := q.Get(rec.RunID)
	if !ok {
		run = q.Park(runs.Run{ID: rec.RunID, Session: rec.Session, Priority: runs.PriorityBackground})
	}
	if run.State == runs.WaitingUser && q.Cancel(rec.RunID) {
		_ = s.Hub().appendEvent(events.Event{SessionID: rec.Session, User: s.usuari(), RunID: int(rec.RunID), Kind: "run_cancelled", Text: "torn cancel·lat: decisió " + rec.State})
	}
}

// claimWindAnswers reserva les aprovacions abans d'executar res. Si el
// disc falla o alguna ja s'ha fet servir, el lot sencer queda aturat.
func (s *Server) claimWindAnswers(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.withDecisions(func(st *decisionDir) error {
		var pending []*windDecisionRec
		seen := map[string]bool{}
		for _, id := range ids {
			rec, err := st.load(id)
			if err != nil || seen[id] || rec.Owner != s.remindOwner() || rec.Answer == nil ||
				(rec.State != "approved" && rec.State != "rejected") || rec.Applied {
				return errors.New("no es pot confirmar la decisió pendent")
			}
			seen[id] = true
			// A rejection also settles this batch. Replaying a rejected
			// decision must not run the other calls a second time.
			pending = append(pending, rec)
		}
		for _, rec := range pending {
			rec.Applied = true
			if err := st.save(rec); err != nil {
				return err
			}
		}
		return nil
	})
}

// Torn aparcable: on viu (vent i fil) i, un cop aparcat, la decisió.
type windParkKey struct{}

type windParkSpot struct {
	wind, thread, userMsg string
	runID                 int64
	// committed: el missatge de la persona ja és al fil (startWindTurn).
	committed bool

	mu      sync.Mutex
	hist    []llm.Message
	parked  *windDecisionRec
	answers []string
}

func withWindPark(ctx context.Context, p *windParkSpot) context.Context {
	return context.WithValue(ctx, windParkKey{}, p)
}

func windParkOf(ctx context.Context) *windParkSpot {
	p, _ := ctx.Value(windParkKey{}).(*windParkSpot)
	return p
}

func (p *windParkSpot) setHist(h []llm.Message) {
	p.mu.Lock()
	p.hist = h
	p.answers = nil
	p.mu.Unlock()
}

func (p *windParkSpot) answerIDs() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.answers...)
}

// Una resposta en directe i una de represa segueixen el mateix camí.
// Si després s'aparca una altra crida, l'aprovació no s'ha gastat.
func (s *Server) acceptWindAnswer(spot *windParkSpot, id string, ans windAnswer) (windAnswer, windAskOutcome) {
	if spot != nil {
		spot.mu.Lock()
		defer spot.mu.Unlock()
		if len(spot.hist) > 0 {
			spot.answers = append(spot.answers, id)
			return ans, askAnswered
		}
	}
	if err := s.claimWindAnswers([]string{id}); err != nil {
		return windAnswer{}, askNone
	}
	return ans, askAnswered
}

func (s *Server) beforeWindBatch(ctx context.Context, spot *windParkSpot) error {
	if spot.parkedRec() != nil {
		return errWindParked
	}
	ids := spot.answerIDs()
	if res := windResumeOf(ctx); res != nil {
		res.mu.Lock()
		if !res.closed && !res.used[res.id] {
			// The policy can now forbid the original action, or a connection
			// can already be live. The run is still consumed exactly once.
			ids = append(ids, res.id)
		}
		res.closed = true
		res.mu.Unlock()
	}
	return s.claimWindAnswers(ids)
}

func (p *windParkSpot) snapshot() []llm.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]llm.Message(nil), p.hist...)
}

func (p *windParkSpot) park(rec *windDecisionRec) {
	p.mu.Lock()
	if p.parked == nil {
		p.parked = rec
	}
	p.mu.Unlock()
}

func (p *windParkSpot) parkedRec() *windDecisionRec {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.parked
}

// Represa: la decisió resolta que ha reprès aquest torn.
type windResumeKey struct{}

type windResumeCtx struct {
	id     string
	mu     sync.Mutex
	used   map[string]bool
	closed bool
}

func withWindResume(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, windResumeKey{}, &windResumeCtx{id: id})
}

func windResumeOf(ctx context.Context) *windResumeCtx {
	r, _ := ctx.Value(windResumeKey{}).(*windResumeCtx)
	return r
}

// resumedWindAnswer torna només una resposta del lot que s'està
// reprenent. Tornem a comprovar l'efecte i l'abast sota la política
// actual. La reserva durable es fa a beforeWindBatch, abans de l'execució.
func (s *Server) resumedWindAnswer(ctx context.Context, req *windAskReq, effect *windEffect) (string, windAnswer) {
	return s.findWindAnswer(ctx, req, effect, false)
}

// Check refusals before checking new grants. Relaxing a workspace preference
// while the turn is parked cannot turn a previous "no" into an implicit "yes".
func (s *Server) declinedWindAction(ctx context.Context, name, args string) bool {
	if windResumeOf(ctx) == nil {
		return false
	}
	effect := &windEffect{Type: "tool_call", Tool: name, Hash: windEffectHash(name, args)}
	id, ans := s.findWindAnswer(ctx, &windAskReq{Type: "approve", Name: name}, effect, true)
	if id == "" {
		return false
	}
	s.acceptWindAnswer(windParkOf(ctx), id, ans)
	return true
}

// A parked answer is valid only for this account, thread, workspace and task.
func (r *windDecisionRec) availableFor(owner string, spot *windParkSpot, workspace, task string) bool {
	return r != nil && r.Resume != nil && r.Owner == owner && !r.Applied &&
		(r.State == "approved" || r.State == "rejected") &&
		r.Resume.Wind == spot.wind && r.Resume.Thread == spot.thread &&
		r.Resume.Workspace == workspace && r.Resume.Encarrec == task
}

func (r *windDecisionRec) answersWindEffect(req *windAskReq, effect *windEffect, refusal bool) bool {
	proposed := r.ProposedEffect
	if r.Answer == nil || proposed == nil || r.Type != req.Type ||
		proposed.Hash != effect.Hash || proposed.Tool != effect.Tool || proposed.Type != effect.Type {
		return false
	}
	if refusal {
		return r.State == "rejected"
	}
	if proposed.Kind != effect.Kind || (req.Kind == "rule" && r.Reason != req.Reason) {
		return false
	}
	// The draft can be unchanged while someone edited the previous version.
	if req.Kind == "skill_save" {
		return r.What == req.What && r.Detail == req.Detail
	}
	// The same arguments may now refer to another account or page.
	if req.Type == "approve" && (req.Name == "browser" || req.Name == "connector") {
		return r.What == req.What
	}
	return true
}

func (s *Server) findWindAnswer(ctx context.Context, req *windAskReq, effect *windEffect, refusal bool) (string, windAnswer) {
	res, spot := windResumeOf(ctx), windParkOf(ctx)
	if res == nil || spot == nil {
		return "", windAnswer{}
	}
	res.mu.Lock()
	defer res.mu.Unlock()
	if res.closed {
		return "", windAnswer{}
	}
	scope, _ := ctx.Value(interactiveWindKey{}).(windTurnScope)
	encID := ""
	if enc := windEncarrecOf(ctx); enc != nil {
		encID = enc.id()
	}
	owner := s.remindOwner()
	base := s.decisionRec(res.id)
	if !base.availableFor(owner, spot, scope.workspace, encID) {
		return "", windAnswer{}
	}
	for _, id := range append(base.Resume.Prior, base.ID) {
		if res.used[id] {
			continue
		}
		rec := base
		if id != base.ID {
			rec = s.decisionRec(id)
		}
		if !rec.availableFor(owner, spot, scope.workspace, encID) || !rec.answersWindEffect(req, effect, refusal) {
			continue
		}
		ans := *rec.Answer
		if rec.State == "rejected" {
			ans.Approve = false
		}
		if res.used == nil {
			res.used = make(map[string]bool)
		}
		res.used[id] = true
		return id, ans
	}
	return "", windAnswer{}
}

// parkWindRun registra a la cua el run aparcat d'un xat en directe i ho
// deixa al registre (run_waiting_user). Torna l'ID.
func (s *Server) parkWindRun(rec *windDecisionRec) int64 {
	// La clau marca el run com a feina d'un vent: Codi no l'ensenya com una
	// sessió que treballa (queueHasActiveTurn).
	run := s.Hub().Queue().Park(runs.Run{Session: rec.Session, Priority: runs.PriorityBackground, Key: windDecisionRunKey + rec.ID})
	kind, text := events.RunWaitingUser, "esperant la decisió "+rec.ID
	if rec.Type == "connection" {
		// L'encàrrec espera una connexió (waiting_connection): la cua el té
		// aparcat igual, però els clients ho han de dir així.
		kind, text = "run_waiting_connection", "esperant la connexió "+rec.Site+" (decisió "+rec.ID+")"
	}
	_ = s.Hub().appendEvent(events.Event{SessionID: rec.Session, User: s.usuari(), RunID: int(run.ID), Kind: kind, Text: text})
	return run.ID
}

// windDecisionRunKey prefixa la clau dels runs que reprenen una decisió d'un vent.
const windDecisionRunKey = "wind-decision:"

// decisionServer és la sessió on va néixer la decisió (la resposta pot
// entrar per una altra sessió del mateix usuari).
func (s *Server) decisionServer(session string) *Server {
	h := s.Hub()
	h.mu.RLock()
	defer h.mu.RUnlock()
	if t := h.sess[session]; t != nil && t.usuari() == s.usuari() {
		return t
	}
	return s
}

// resumeWindDecision torna a encuar el torn aparcat d'una decisió resolta.
// Només el crida qui ha fet la transició pending → resolta.
func (s *Server) resumeWindDecision(rec *windDecisionRec) {
	t := s.decisionServer(rec.Session)
	q := t.Hub().Queue()
	id := rec.RunID
	if id == 0 {
		// El procés va morir esperant en directe: el run neix ara.
		id = t.parkWindRun(rec)
		_ = t.withDecisions(func(st *decisionDir) error {
			cur, err := st.load(rec.ID)
			if err != nil {
				return err
			}
			cur.RunID = id
			rec.RunID = id
			return st.save(cur)
		})
	}
	run, ok := q.Get(id)
	if !ok {
		run = q.Park(runs.Run{ID: id, Session: rec.Session, Priority: runs.PriorityBackground})
	}
	resume := func() {
		r, ok := q.Resume(id, t.windResumeExec(rec.ID))
		if !ok {
			return
		}
		_ = t.Hub().appendEvent(events.Event{SessionID: r.Session, User: t.usuari(), RunID: int(r.ID), Kind: "run_queued", Text: "torn reprès: decisió " + rec.ID})
		t.watchRun(r)
	}
	if run.State == runs.Running || run.State == runs.Queued {
		// El torn encara s'està aparcant (la resposta ha arribat de seguida):
		// es reprèn quan deixi d'executar-se.
		goBackground(func() { <-q.Done(id); resume() })
		return
	}
	resume()
}

// windWaitingText és l'avís que queda al fil mentre el torn espera.
func (s *Server) windWaitingText(rec *windDecisionRec) string {
	if rec.Type == "question" {
		return s.tr("Necessito la teva resposta per continuar: ", "I need your answer to carry on: ") + rec.Query
	}
	if rec.Type == "connection" {
		return s.tr("Necessito que connectis «", "I need you to connect «") + rec.What + s.tr("» per continuar. Obre Connexions i toca «Connecta»; continuaré l'encàrrec tot sol.", "» to carry on. Open Connections and tap «Connect»; I will carry on with the task by myself.")
	}
	if rec.Type == "handoff" {
		return s.tr("Et toca a tu a l'ordinador: ", "Your turn on the computer: ") + rec.What +
			s.tr(" Obre l'ordinador, fes-ho tu i toca «Ja està»; continuaré l'encàrrec.", " Open the computer, do it yourself and tap «Done»; I will carry on with the task.")
	}
	return s.tr("Espero el teu permís per continuar: ", "Waiting for your permission to carry on: ") + firstNonEmpty(rec.What, rec.Name)
}

// noteParkedDecision lliga la decisió al missatge d'espera del fil.
func (s *Server) noteParkedDecision(id, messageID string) *windDecisionRec {
	var out *windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		rec, err := st.load(id)
		if err != nil {
			return err
		}
		rec.MessageID = messageID
		if rec.Resume != nil {
			rec.Resume.Committed = true
		}
		if err := st.save(rec); err != nil {
			return err
		}
		out = rec
		return nil
	})
	if out != nil {
		s.emitDecision(out)
	}
	return out
}

// A response can arrive after the thread was cleared, even after a restart.
// A waiting message already posted to the thread must still be there.
func (hist *windHistoryEntry) hasWindTarget(waitID string) bool {
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	return !hist.deleted && (waitID == "" || savedWindReply(hist.messages, waitID))
}

func (s *Server) windDecisionTarget(rec *windDecisionRec) bool {
	return rec.Resume == nil || windHistoryFor(s, rec.Resume.Thread).hasWindTarget(rec.MessageID)
}

func (s *Server) sweepWindDecision(st *decisionDir, rec *windDecisionRec) bool {
	if st.sweep(rec) {
		return true
	}
	if rec.State != "pending" || rec.Owner != s.remindOwner() || s.windDecisionTarget(rec) {
		return false
	}
	rec.State, rec.StateReason, rec.ResolvedAt = "expired", "thread", time.Now().UnixMilli()
	_ = st.save(rec)
	return true
}

// If the waiting message could not be committed, invalidate the card,
// including an answer racing the failed commit, before releasing the turn.
func (s *Server) abandonWindDecision(id string) {
	var changed *windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		rec, err := st.load(id)
		if err != nil || rec.Owner != s.remindOwner() || rec.Applied || rec.MessageID != "" {
			return err
		}
		rec.State, rec.StateReason, rec.ResolvedAt = "expired", "save", time.Now().UnixMilli()
		changed = rec
		return st.save(rec)
	})
	if changed != nil {
		s.afterDecisionChange(changed)
	}
}

// appendWindThread afegeix missatges al final del fil, encara que entremig
// hi hagi hagut altres torns (la represa arriba hores després).
func (s *Server) appendWindThread(wind companion.Wind, hist *windHistoryEntry, msgs ...llm.Message) error {
	return s.appendWindThreadSettling(wind, hist, "", msgs...)
}

// appendWindThreadSettling és appendWindThread que, a més, passa l'avís
// d'espera waitID («Espero el teu permís…») a nota de seguiment: un cop
// arriba la resposta ja no és el que el vent diu, i es llegia com si fos
// l'inici de la resposta.
func (s *Server) appendWindThreadSettling(wind companion.Wind, hist *windHistoryEntry, waitID string, msgs ...llm.Message) error {
	hist.mu.Lock()
	defer hist.mu.Unlock()
	if hist.deleted || (waitID != "" && !savedWindReply(hist.messages, waitID)) {
		return errors.New("session no longer exists")
	}
	history := append([]llm.Message(nil), hist.messages...)
	msgs = append([]llm.Message(nil), msgs...)
	for i := range history {
		if waitID != "" && history[i].ID == waitID && history[i].Role == "assistant" && (history[i].Kind == "" || history[i].Kind == windPendingKind) {
			history[i].Kind = windProgressKind
			// «Ha treballat 3 min · 1 pas» és del torn: passa a la resposta.
			if n := len(msgs) - 1; n >= 0 && msgs[n].Role == "assistant" && msgs[n].Work == nil {
				msgs[n].Work, history[i].Work = history[i].Work, nil
			}
		}
	}
	history = append(history, msgs...)
	if err := saveWindHistoryTo(s, wind, hist.name, history); err != nil {
		return err
	}
	hist.messages = podaHistorialVent(history)
	hist.gen++
	return nil
}

// windResumeExec és l'executor del run que reprèn un torn aparcat: refà el
// context del torn amb la política d'ara, continua el bucle des del punt
// segur i publica el resultat al mateix fil.
func (s *Server) windResumeExec(id string) runs.Executor {
	return func(ctx context.Context, run runs.Run) error {
		load := func() *windDecisionRec {
			var rec *windDecisionRec
			_ = s.withDecisions(func(st *decisionDir) error {
				rec, _ = st.load(id)
				return nil
			})
			return rec
		}
		rec := load()
		if rec == nil || rec.Resume == nil || rec.Owner != s.remindOwner() {
			return errors.New("decisió sense punt de represa")
		}
		wind, ok := s.winds.ByID(rec.Resume.Wind)
		if !ok {
			return fmt.Errorf("el vent %q ja no existeix", rec.Resume.Wind)
		}
		unqueue := s.windTurnQueued("wind", wind.ID)
		defer unqueue()
		unlock, err := s.lockIdleWind(ctx, wind.ID)
		if err != nil {
			return runs.ErrCancelled
		}
		defer unlock()
		if rec = load(); rec == nil || rec.Applied || rec.Resume == nil || rec.Resume.Wind != wind.ID || rec.Owner != s.remindOwner() ||
			(rec.State != "approved" && rec.State != "rejected") || !s.windDecisionTarget(rec) {
			return runs.ErrCancelled // substituïda o caducada mentrestant
		}
		if enc := rec.Resume.Encarrec; enc != "" {
			// L'encàrrec continua en el seu propi carril, amb aquesta decisió.
			return s.submitEncarrec(enc, rec.ID)
		}
		hist := windHistoryFor(s, rec.Resume.Thread)
		_ = s.Hub().appendEvent(events.Event{SessionID: run.Session, User: s.usuari(), RunID: int(run.ID), Kind: "run_started", Text: "torn reprès: decisió " + rec.ID})

		tctx, cancel := withWindTurnClock(ctx)
		defer cancel()
		tctx, doneTurn := s.beginWindThreadTurn("wind", wind.ID, hist.name, tctx)
		defer doneTurn()
		unqueue()
		tctx = s.interactiveWindCtx(s.withWindSteerKey(tctx, "wind", wind.ID))
		if ws := strings.TrimSpace(rec.Resume.Workspace); ws != "" {
			tctx = withWindWorkspaceScope(tctx, ws)
		}
		tctx = s.windDocsCtx(agentSkills(tctx, s, wind.ID))
		spot := &windParkSpot{wind: wind.ID, thread: rec.Resume.Thread, runID: run.ID}
		tctx = withWindResume(withWindPark(tctx, spot), rec.ID)
		turnShots := &tools.TurnShots{}
		tctx = tools.WithTurnShots(tctx, turnShots)
		emit := func(kind, text string) {
			switch kind {
			case "approve_request", "question_request", "ask_resolved":
				_ = s.Hub().appendEvent(events.Event{SessionID: run.Session, User: s.usuari(), RunID: int(run.ID), Kind: kind, Text: text, Payload: json.RawMessage(text)})
			}
		}
		var userMsgs []llm.Message
		if !rec.Resume.Committed && strings.TrimSpace(rec.Resume.UserMsg) != "" {
			userMsgs = append(userMsgs, llm.Message{Role: "user", Content: rec.Resume.UserMsg, Ts: time.Now().Unix(), ID: newMessageID()})
		}
		p, role := s.windRoleRef()
		res, err := windResumeLoop(s, tctx, p, role, emit, rec.Resume.Hist)
		steerKey, _ := windSteerKeyOf(tctx)
		defer func() {
			if left := windSteerLeft(steerKey); len(left) > 0 {
				s.appendWindUserMessages(wind, hist, left)
			}
		}()
		userMsgs = append(userMsgs, windSteerTaken(steerKey)...)
		if errors.Is(err, errWindParked) {
			next := spot.parkedRec()
			if next == nil {
				return err
			}
			msgID := newMessageID()
			msgs := append(userMsgs, llm.Message{Role: "assistant", Kind: windPendingKind, Content: s.windWaitingText(next), Ts: time.Now().Unix(), ID: msgID})
			if err := s.appendWindThreadSettling(wind, hist, rec.MessageID, msgs...); err != nil {
				s.abandonWindDecision(next.ID)
				return err
			}
			if s.noteParkedDecision(next.ID, msgID) == nil {
				s.abandonWindDecision(next.ID)
				return errors.New("no s'ha pogut desar la decisió")
			}
			return runs.ErrWaitingUser
		}
		if err != nil {
			if tornAturat(err) || ctx.Err() != nil {
				return runs.ErrCancelled
			}
			note := s.windTurnFailedNote(err)
			msgID := newMessageID()
			msgs := append(userMsgs, llm.Message{Role: "assistant", Kind: turnErrorKind, ID: msgID, Ts: time.Now().Unix(), Content: note})
			if saveErr := s.appendWindThreadSettling(wind, hist, rec.MessageID, msgs...); saveErr != nil {
				return saveErr
			}
			recordWindNotice(s, wind, windNovetat{Source: "feina:decisio", MessageID: msgID, Text: note, Session: hist.name})
			return err
		}
		reply := stripQuoteTrim(res.text)
		if res.parcial && esRespostaMecanica(reply) {
			reply = fraseTornAturat(res.motiu, s.cfg.Lang())
		}
		msgID := newMessageID()
		msgs := append(userMsgs, llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix(), ID: msgID, Shots: s.turnShotsFor(turnShots)})
		if err := s.appendWindThreadSettling(wind, hist, rec.MessageID, msgs...); err != nil {
			return err
		}
		_ = s.Hub().appendEvent(events.Event{SessionID: run.Session, User: s.usuari(), RunID: int(run.ID), Kind: "done", Text: reply})
		// Torna amb la feina feta: una novetat que apunta al missatge.
		recordWindNotice(s, wind, windNovetat{Source: "feina:decisio", MessageID: msgID, Text: reply, Session: hist.name})
		return nil
	}
}

// windResumeLoop continua el bucle del vent des del punt segur. Els tests el
// substitueixen.
var windResumeLoop = func(s *Server, ctx context.Context, p config.Provider, role config.Role, emit func(kind, text string), hist []llm.Message) (exploracio, error) {
	return s.runReadOnlyLoopForRoleStream(ctx, "", windTurnSteps, p, role, emit, hist)
}

// parkedDecisionRun recupera a la cua el run aparcat d'una decisió pendent
// d'aquesta sessió (després d'un reinici la cua en memòria no el coneix).
func (s *Server) parkedDecisionRun(id int64) (runs.Run, bool) {
	found := false
	_ = s.withDecisions(func(st *decisionDir) error {
		for _, rec := range st.list() {
			if rec.RunID == id && rec.State == "pending" && rec.Session == s.id && rec.Owner == s.remindOwner() {
				found = true
				return nil
			}
		}
		return nil
	})
	if !found {
		return runs.Run{}, false
	}
	return s.Hub().Queue().Park(runs.Run{ID: id, Session: s.id, Priority: runs.PriorityBackground}), true
}

// cancelParkedDecisions caduca (cancelled) les decisions pendents del run.
func (s *Server) cancelParkedDecisions(runID int64) {
	for _, rec := range s.expirePendingDecisions(func(rec *windDecisionRec) bool { return rec.RunID == runID }) {
		s.emitDecision(rec)
	}
}

// expireEncarrecDecisions retira el permís que esperava un encàrrec aturat o
// eliminat: aprovar-lo després no faria res.
func (s *Server) expireEncarrecDecisions(id string) {
	for _, rec := range s.expirePendingDecisions(func(rec *windDecisionRec) bool { return rec.Resume != nil && rec.Resume.Encarrec == id }) {
		s.afterDecisionChange(rec)
	}
}

func (s *Server) expirePendingDecisions(match func(*windDecisionRec) bool) []*windDecisionRec {
	var changed []*windDecisionRec
	_ = s.withDecisions(func(st *decisionDir) error {
		for _, rec := range st.list() {
			if rec.State == "pending" && rec.Owner == s.remindOwner() && match(rec) {
				rec.State, rec.StateReason, rec.ResolvedAt = "expired", "cancelled", time.Now().UnixMilli()
				if st.save(rec) == nil {
					changed = append(changed, rec)
				}
			}
		}
		return nil
	})
	return changed
}
