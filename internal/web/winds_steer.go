package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Steer dels vents: missatges escrits mentre el torn treballa, com fa el
// motor amb /api/steer (steer.go) però per als torns dels vents, rotllanes
// i colles. Cada torn viu té una bústia (la clau és la mateixa que el
// registre de torns: sessió + kind + id). El bucle la buida abans de cada
// pas i injecta els missatges com a guies (agent.GuiaInterjeccio): el model
// els té en compte al pas següent sense aturar les eines que corren.
//
// POST /api/winds/steer {kind: "wind"|"rotllana", id, text, interrupt?}.
// 200 si el torn el rebrà; 409 si no n'hi ha cap de viu (el client l'ha
// d'enviar llavors com a missatge nou).

type windSteerBox struct {
	mu     sync.Mutex
	thread string
	closed bool
	inbox  []string
	task   *windEncarrec // background turns keep corrections in the task's checkpoint
	// taken: els que el model ja ha llegit i encara no s'han desat al fil
	// (windSteerTaken). Sense això, en acabar el torn desapareixien.
	taken []llm.Message
	// A batch can have several passive process waits. Never cancel a
	// shell command, a side effect or an entire turn on a correction.
	stops map[context.Context]context.CancelFunc
	abort bool
}

var windSteerRegistry = struct {
	sync.Mutex
	boxes map[turnKey]*windSteerBox
}{boxes: map[turnKey]*windSteerBox{}}

// windSteerBegin registra la bústia del torn que comença; el que torna s'ha
// de cridar en acabar i retorna els missatges no lliurats.
func windSteerBegin(key turnKey) func() []string {
	return windSteerBeginFor(key, "")
}

func windSteerBeginFor(key turnKey, thread string) func() []string {
	return windSteerBeginTask(key, thread, nil)
}

func windSteerBeginTask(key turnKey, thread string, task *windEncarrec) func() []string {
	b := &windSteerBox{thread: thread, task: task}
	windSteerRegistry.Lock()
	windSteerRegistry.boxes[key] = b
	windSteerRegistry.Unlock()
	return func() []string {
		windSteerRegistry.Lock()
		if windSteerRegistry.boxes[key] == b {
			delete(windSteerRegistry.boxes, key)
		}
		windSteerRegistry.Unlock()
		b.mu.Lock()
		defer b.mu.Unlock()
		left := b.inbox
		b.closed = true
		b.inbox, b.stops, b.abort = nil, nil, false
		return left
	}
}

// windSteerQueue deixa un missatge per al torn en curs. false si no n'hi ha.
func windSteerQueue(key turnKey, text string, interrupt bool) bool {
	return windSteerPost(key, "", text, interrupt)
}

func windSteerBoxFor(key turnKey) *windSteerBox {
	windSteerRegistry.Lock()
	defer windSteerRegistry.Unlock()
	return windSteerRegistry.boxes[key]
}

func windSteerPost(key turnKey, thread, text string, interrupt bool) bool {
	b := windSteerBoxFor(key)
	if b == nil {
		return false
	}
	if b.task == nil {
		return b.post(thread, text, interrupt)
	}
	s := b.task.s
	turn := windDirectTurn(s, key.id)
	turn.Lock()
	defer turn.Unlock()
	if !b.post(thread, text, interrupt) {
		return false
	}
	// Background requests don't have a foreground stream to append the
	// user's message. Keep the durable task and the visible chat in sync.
	if w, ok := s.winds.ByID(key.id); ok {
		s.appendWindUserMessages(w, windHistoryFor(s, b.thread), []string{text})
	}
	return true
}

func (b *windSteerBox) post(thread, text string, interrupt bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || thread != "" && b.thread != thread {
		return false
	}
	if b.task != nil {
		if err := b.task.addPending(text); err != nil {
			return false
		}
	} else {
		b.inbox = append(b.inbox, text)
	}
	if interrupt {
		b.abort = true
		for _, stop := range b.stops {
			stop()
		}
	}
	return true
}

func (b *windSteerBox) superseded() bool {
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.abort
}

// Register only a proposal, a permission check or a passive wait. The correction stays in the
// inbox until the loop can apply it at the next safe step.
func (b *windSteerBox) interruptible(parent context.Context) (context.Context, func() bool) {
	if b == nil {
		return parent, func() bool { return false }
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return parent, func() bool { return false }
	}
	ctx, cancel := context.WithCancel(parent)
	if b.stops == nil {
		b.stops = make(map[context.Context]context.CancelFunc)
	}
	b.stops[ctx] = cancel
	if b.abort {
		cancel() // arrived between the last drain and this model call
	}
	return ctx, func() bool {
		b.mu.Lock()
		defer b.mu.Unlock()
		cancel()
		delete(b.stops, ctx)
		return b.abort && (b.task != nil || len(b.inbox) != 0) && parent.Err() == nil
	}
}

// windSteerDrain buida la bústia del torn (cridat pel bucle entre passos).
func windSteerDrain(key turnKey) []string {
	b := windSteerBoxFor(key)
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.inbox
	b.inbox = nil
	b.abort = false
	if b.task != nil {
		return b.task.pendingAtStep()
	}
	for _, m := range out {
		b.taken = append(b.taken, llm.Message{Role: "user", Content: m, Ts: time.Now().Unix()})
	}
	return out
}

// windSteerTaken torna (i oblida) els missatges que el torn ja ha llegit:
// qui desa el fil els hi posa abans de la resposta, que ja els ha tingut en
// compte.
func windSteerTaken(key turnKey) []llm.Message {
	windSteerRegistry.Lock()
	b := windSteerRegistry.boxes[key]
	windSteerRegistry.Unlock()
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.taken
	b.taken = nil
	return out
}

// windSteerLeft treu els missatges que han arribat massa tard (el model ja
// havia acabat): el client els envia com a missatge nou quan el torn acaba.
func windSteerLeft(key turnKey) []string {
	windSteerRegistry.Lock()
	b := windSteerRegistry.boxes[key]
	windSteerRegistry.Unlock()
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	out := b.inbox
	b.inbox = nil
	return out
}

// handleWindSteer: POST {kind, id, text, interrupt?}.
func (s *Server) handleWindSteer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Kind      string `json:"kind"`
		ID        string `json:"id"`
		Wind      string `json:"wind"` // àlies d'ID (kind=wind)
		Rotllana  string `json:"rotllana"`
		Text      string `json:"text"`
		Interrupt bool   `json:"interrupt"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	kind := strings.TrimSpace(req.Kind)
	id := strings.TrimSpace(req.ID)
	if kind == "wind" && id == "" {
		id = strings.TrimSpace(req.Wind)
	}
	if kind == "rotllana" && id == "" {
		id = strings.TrimSpace(req.Rotllana)
	}
	if kind == "" {
		// Compatibilitat: sense kind, wind o rotllana pel camp present.
		if req.Wind != "" {
			kind, id = "wind", strings.TrimSpace(req.Wind)
		} else if req.Rotllana != "" {
			kind, id = "rotllana", strings.TrimSpace(req.Rotllana)
		}
	}
	text := strings.TrimSpace(req.Text)
	if text == "" || id == "" || (kind != "wind" && kind != "rotllana") {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "cal kind (wind|rotllana), id i text"})
		return
	}
	if !windSteerPost(turnKey{scope: s.sessDir(), kind: kind, id: id}, r.URL.Query().Get("session"), text, req.Interrupt) {
		w.WriteHeader(http.StatusConflict)
		writeJSON(w, map[string]any{"ok": false, "error": "cap torn en curs; envia-ho com a missatge nou"})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "interrupt": req.Interrupt})
}

// injectaSteer buida la bústia del torn i afegeix les guies a l'historial.
// Torna l'historial ampliat (o el mateix si no hi ha res). És el punt
// segur: abans d'una crida al model, amb totes les eines del lot tancades.
func injectaSteer(key turnKey, hist []llm.Message) []llm.Message {
	for _, m := range windSteerDrain(key) {
		hist = append(hist, llm.Message{Role: "user", Kind: "steer", Content: agent.GuiaInterjeccio(m)})
	}
	return hist
}
