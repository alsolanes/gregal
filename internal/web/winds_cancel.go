package web

import (
	"context"
	"net/http"
	"strings"
	"sync"
)

// Aturar un torn: igual que Esc a Claude Code o opencode.
//
// El torn d'un vent o d'una colla corre amb un context propi (no el de la
// petició HTTP): si el client tanca la connexió, la feina continua i es desa,
// que és el que vols al mòbil. Però quan la persona VEU que el vent s'ha
// encallat o ja no li cal la resposta, ha de poder parar-lo; sense això
// l'única sortida era esperar el límit dur (cinc minuts amb els passos nous).
//
// Cada torn en curs es registra per (tipus, id) amb el seu cancel·lador. Un
// torn nou sobre el mateix vent substitueix l'anterior. Cancel·lar no esborra
// res: el que ja s'ha fet queda fet i el torn acaba amb «aturat».

type turnKey struct{ scope, kind, id string }

var windTurnRegistry = struct {
	sync.Mutex
	turns map[turnKey]*turnHandle
	// queued compta els torns que esperen el torn d'un altre al mateix vent:
	// també «treballen». Si no, el mòbil que ha perdut el flux veu busy=false,
	// dona el missatge per fallat i el torn s'executa igualment després.
	queued map[turnKey]int
}{turns: map[turnKey]*turnHandle{}, queued: map[turnKey]int{}}

// windTurnQueued marca un torn que espera el seu lloc; la funció que torna
// el desmarca (quan ja té el lloc o si plega abans).
func (s *Server) windTurnQueued(kind, id string) func() {
	key := turnKey{scope: s.sessDir(), kind: kind, id: id}
	windTurnRegistry.Lock()
	windTurnRegistry.queued[key]++
	windTurnRegistry.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			windTurnRegistry.Lock()
			if windTurnRegistry.queued[key]--; windTurnRegistry.queued[key] <= 0 {
				delete(windTurnRegistry.queued, key)
			}
			windTurnRegistry.Unlock()
		})
	}
}

// turnHandle identifica un torn concret: tancar un torn vell no ha de
// desregistrar el que l'ha substituït (es compara el punter).
type turnHandle struct {
	cancel context.CancelFunc
	done   chan struct{}
	thread string
}

// Un encàrrec deixa lliure el bloqueig del fil perquè s'hi pugui escriure.
// Les represes i els altres encàrrecs s'esperen fora del bloqueig fins que
// acabi de desar. El context cancel·lat no vol dir que ja hagi acabat.
func (s *Server) lockIdleWind(ctx context.Context, id string) (func(), error) {
	gate := windDirectTurn(s, id)
	key := turnKey{scope: s.sessDir(), kind: "wind", id: id}
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case gate <- struct{}{}:
		}
		if err := ctx.Err(); err != nil {
			gate.Unlock()
			return nil, err
		}
		windTurnRegistry.Lock()
		h := windTurnRegistry.turns[key]
		windTurnRegistry.Unlock()
		if h == nil {
			return gate.Unlock, nil
		}
		gate.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-h.done:
		}
	}
}

// beginWindTurn registra el torn i en torna el context i el tancament.
func (s *Server) beginWindTurn(kind, id string, parent context.Context) (context.Context, func()) {
	return s.beginWindThreadTurn(kind, id, "", parent)
}

func (s *Server) beginWindThreadTurn(kind, id, thread string, parent context.Context) (context.Context, func()) {
	return s.beginWindThreadTask(kind, id, thread, parent, nil)
}

func (s *Server) beginWindThreadTask(kind, id, thread string, parent context.Context, task *windEncarrec) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	key := turnKey{scope: s.sessDir(), kind: kind, id: id}
	h := &turnHandle{cancel: cancel, done: make(chan struct{}), thread: thread}
	windTurnRegistry.Lock()
	prev := windTurnRegistry.turns[key]
	endSteer := windSteerBeginTask(key, thread, task)
	windTurnRegistry.turns[key] = h
	windTurnRegistry.Unlock()
	if prev != nil && prev != h {
		prev.cancel() // un torn nou sobre el mateix vent substitueix el vell
	}
	// Steer: la bústia de missatges escrits mentre aquest torn treballa
	// (winds_steer.go). Viu exactament el mateix temps que el torn.
	done := sync.OnceFunc(func() {
		cancel()
		endSteer()
		windTurnRegistry.Lock()
		if windTurnRegistry.turns[key] == h {
			delete(windTurnRegistry.turns, key)
		}
		close(h.done)
		windTurnRegistry.Unlock()
	})
	return ctx, done
}

// windTurnBusy diu si un vent o una rotllana té un torn en marxa. El mòbil ho
// mira quan ha perdut el fil del flux (ha sortit de l'app): si encara hi
// treballa, espera la resposta en lloc de donar el torn per fallat.
func (s *Server) windTurnBusy(kind, id string) bool {
	windTurnRegistry.Lock()
	defer windTurnRegistry.Unlock()
	key := turnKey{scope: s.sessDir(), kind: kind, id: id}
	return windTurnRegistry.turns[key] != nil || windTurnRegistry.queued[key] > 0
}

// cancelWindTurn atura el torn en curs d'un vent o rotllana. Torna fals si no
// n'hi havia cap (l'operació és idempotent: la UI no ha de fallar).
func (s *Server) cancelWindTurn(kind, id string) bool {
	return s.cancelWindThreadTurn(kind, id, "")
}

func (s *Server) cancelWindThreadTurn(kind, id, thread string) bool {
	windTurnRegistry.Lock()
	h := windTurnRegistry.turns[turnKey{scope: s.sessDir(), kind: kind, id: id}]
	windTurnRegistry.Unlock()
	if h == nil || thread != "" && h.thread != thread {
		return false
	}
	h.cancel()
	return true
}

// tornAturat diu si l'error d'un torn és que l'han aturat (i no una fallada).
func tornAturat(err error) bool {
	return err != nil && (err == context.Canceled || strings.Contains(strings.ToLower(err.Error()), "context canceled"))
}

// handleWindCancel atura el torn d'un vent o d'una rotllana.
// POST {"wind":"id"} o {"rotllana":"id"}.
func (s *Server) handleWindCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Wind     string `json:"wind"`
		Rotllana string `json:"rotllana"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	wind := strings.TrimSpace(req.Wind)
	rot := strings.TrimSpace(req.Rotllana)
	if wind == "" && rot == "" {
		http.Error(w, "cal un vent o una rotllana", http.StatusBadRequest)
		return
	}
	aturat := false
	if wind != "" {
		aturat = s.cancelWindThreadTurn("wind", wind, r.URL.Query().Get("session")) || aturat
	}
	if rot != "" {
		aturat = s.cancelWindTurn("rotllana", rot) || aturat
	}
	writeJSON(w, map[string]bool{"ok": true, "aturat": aturat})
}
