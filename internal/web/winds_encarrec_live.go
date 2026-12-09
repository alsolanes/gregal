package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// El que fa un encàrrec ara mateix, per als clients que el miren.
//
// En segon pla ningú no escolta el flux del torn: sense això, l'app només
// podia dir «Treballant en segon pla» i el comptador de passos no es movia
// fins que acabava el tram (fins a una hora). Aquí es guarda, en memòria i
// només mentre el procés viu:
//
//   - els passos i el temps del tram en curs, per sumar-los als desats;
//   - l'eina que corre ara i el seu objectiu (l'ordre, el fitxer…);
//   - el rastre (winds_trace.go): el que el vent pensa i fa, amb les crides a
//     eines i els seus resultats, el mateix que veu qui segueix un torn en
//     directe. GET /api/winds/encarrecs/trace el serveix a trossos (after=).
//
// Res d'això no es desa a disc: després d'un reinici el rastre comença de nou.

const (
	// encarrecLiveMax: quants events de rastre es guarden per encàrrec.
	encarrecLiveMax = 800
	// encarrecLiveKeep: quant temps es guarda el rastre d'un encàrrec acabat.
	encarrecLiveKeep = 30 * time.Minute
)

type encarrecLiveEvent struct {
	Seq int       `json:"seq"`
	At  time.Time `json:"at"`
	windTrace
}

type encarrecLive struct {
	mu       sync.Mutex
	running  bool
	gen      int // quin tram corre: el torn en directe i el de fons es poden encavalcar
	base     int // passos desats quan ha començat el tram
	top      int // el pas més alt del rastre: un tram nou no hi torna a començar
	steps    int // passos del tram en curs
	legStart time.Time
	// waited i waitSince: el temps del tram que ha passat esperant una
	// targeta (permís, pregunta). No és feina: no compta a active_s.
	waited    time.Duration
	waitSince time.Time
	nowTool   string
	now       string
	nowAt     time.Time
	seq       int
	events    []encarrecLiveEvent
}

// encarrecLives: rastre viu per id d'encàrrec.
var encarrecLives sync.Map

func encarrecLiveFor(id string) *encarrecLive {
	if l, ok := encarrecLives.Load(id); ok {
		return l.(*encarrecLive)
	}
	l, _ := encarrecLives.LoadOrStore(id, &encarrecLive{})
	return l.(*encarrecLive)
}

func encarrecLiveOf(id string) *encarrecLive {
	if l, ok := encarrecLives.Load(id); ok {
		return l.(*encarrecLive)
	}
	return nil
}

// startLeg: comença un tram (o el torn en directe) amb base passos ja desats.
// Torna el número del tram, per a endLeg.
func (l *encarrecLive) startLeg(base int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gen++
	// «Reprèn» posa els passos del registre a zero (pressupost nou), però el
	// rastre és un de sol: si el tram tornés a començar per 1, els clients
	// ajuntarien el raonament d'aquest tram amb el del mateix número de l'altre.
	if base < l.top {
		base = l.top
	}
	l.running, l.base, l.steps, l.legStart = true, base, 0, time.Now()
	l.waited, l.waitSince = 0, time.Time{}
	l.nowTool, l.now, l.nowAt = "", "", time.Time{}
	return l.gen
}

// pause marca que el tram espera la persona (una targeta); la funció que torna
// ho tanca. Mentrestant el temps actiu no corre.
func (l *encarrecLive) pause() func() {
	if l == nil {
		return func() {}
	}
	l.mu.Lock()
	if !l.waitSince.IsZero() {
		l.mu.Unlock()
		return func() {}
	}
	l.waitSince = time.Now()
	l.mu.Unlock()
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if !l.waitSince.IsZero() {
			l.waited += time.Since(l.waitSince)
			l.waitSince = time.Time{}
		}
	}
}

// waitedNow és el que el tram ha esperat fins ara (també l'espera en curs).
func (l *encarrecLive) waitedNow() time.Duration {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.waited
	if !l.waitSince.IsZero() {
		w += time.Since(l.waitSince)
	}
	return w
}

// endLeg: el tram gen s'ha acabat; els seus passos ja són al registre desat.
// Si mentrestant n'ha començat un altre (el de fons després del torn en
// directe), no el toca.
func (l *encarrecLive) endLeg(gen int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if gen != l.gen {
		return
	}
	l.running, l.steps = false, 0
	l.nowTool, l.now = "", ""
}

// forget treu el rastre d'un encàrrec acabat al cap d'una estona.
func forgetEncarrecLive(id string) {
	time.AfterFunc(encarrecLiveKeep, func() {
		if l := encarrecLiveOf(id); l != nil {
			l.mu.Lock()
			running := l.running
			l.mu.Unlock()
			if !running {
				encarrecLives.Delete(id)
			}
		}
	})
}

// emit rep els events del bucle (els mateixos que el flux d'un torn).
func (l *encarrecLive) emit(kind, text string) {
	switch kind {
	case "activity":
		var a windActivity
		if json.Unmarshal([]byte(text), &a) != nil {
			return
		}
		l.mu.Lock()
		switch a.Phase {
		case "model":
			l.steps++
			if l.nowTool == "" {
				l.nowAt = time.Now()
			}
		case "tool_done":
			l.nowTool, l.now, l.nowAt = "", "", time.Now()
		}
		l.mu.Unlock()
	case "trace":
		var t windTrace
		if json.Unmarshal([]byte(text), &t) != nil {
			return
		}
		l.mu.Lock()
		defer l.mu.Unlock()
		if t.Step > 0 {
			t.Step += l.base
			if t.Step > l.top {
				l.top = t.Step
			}
		}
		if t.Kind == "tool" {
			l.nowTool, l.now, l.nowAt = t.Tool, encarrecNowTarget(t.Tool, t.Args), time.Now()
		}
		// Els trossos de raonament d'un mateix pas van junts: un sol event
		// que creix, amb un seq nou perquè qui ja el tenia el torni a llegir.
		if n := len(l.events); t.Kind == "thinking" && n > 0 && l.events[n-1].Kind == "thinking" && l.events[n-1].Step == t.Step {
			last := l.events[n-1]
			if len(last.Text) < windTraceThinkMax {
				last.Text += t.Text
			}
			l.seq++
			last.Seq, last.At = l.seq, time.Now()
			l.events[n-1] = last
			return
		}
		l.seq++
		l.events = append(l.events, encarrecLiveEvent{Seq: l.seq, At: time.Now(), windTrace: t})
		if over := len(l.events) - encarrecLiveMax; over > 0 {
			l.events = append([]encarrecLiveEvent(nil), l.events[over:]...)
		}
	}
}

// encarrecNowTarget: sobre què treballa una crida (l'ordre, el fitxer…).
func encarrecNowTarget(tool, args string) string {
	var a map[string]any
	if json.Unmarshal([]byte(args), &a) == nil {
		pick := func(keys ...string) string {
			for _, k := range keys {
				if v, ok := a[k].(string); ok && strings.TrimSpace(v) != "" {
					return v
				}
			}
			return ""
		}
		t := ""
		switch tool {
		case "bash", "bash_background":
			t = pick("command", "cmd")
		case "write", "edit", "patch", "office_create", "office_edit", "pdf_create", "pdf_edit", "send_file":
			t = pick("path", "file", "file_path")
		}
		if t != "" {
			t = strings.Join(strings.Fields(t), " ")
			if r := []rune(t); len(r) > 120 {
				t = string(r[:119]) + "…"
			}
			return t
		}
	}
	return planTarget(tool, args)
}

// encarrecLiveState és el que s'afegeix a la vista d'un encàrrec que corre.
type encarrecLiveState struct {
	steps   int
	active  time.Duration
	nowTool string
	now     string
	nowAt   time.Time
	ok      bool
}

func (l *encarrecLive) state() encarrecLiveState {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.running {
		return encarrecLiveState{}
	}
	active := time.Since(l.legStart) - l.waited
	if !l.waitSince.IsZero() {
		active -= time.Since(l.waitSince)
	}
	return encarrecLiveState{steps: l.steps, active: max(active, 0), nowTool: l.nowTool, now: l.now, nowAt: l.nowAt, ok: true}
}

// since torna els events posteriors a after. truncated: n'hi havia que ja no
// hi són (el client s'ha perdut un tros i ha de començar de nou).
func (l *encarrecLive) since(after int) (events []encarrecLiveEvent, seq int, truncated bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	events = []encarrecLiveEvent{}
	for _, e := range l.events {
		if e.Seq > after {
			events = append(events, e)
		}
	}
	truncated = after > 0 && len(l.events) > 0 && l.events[0].Seq > after+1
	return events, l.seq, truncated
}

// handleWindEncarrecTrace: GET ?id=&after= → el rastre de l'encàrrec.
func (s *Server) handleWindEncarrecTrace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET"})
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	after, _ := strconv.Atoi(r.URL.Query().Get("after"))
	var rec *windEncarrecRec
	for _, x := range s.listEncarrecs() {
		if x.ID == id && x.Owner == s.remindOwner() {
			rec = x
			break
		}
	}
	if rec == nil {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	out := map[string]any{"id": rec.ID, "state": rec.State, "seq": 0, "events": []encarrecLiveEvent{}, "running": false}
	if l := encarrecLiveOf(rec.ID); l != nil {
		events, seq, truncated := l.since(after)
		st := l.state()
		out["events"], out["seq"], out["running"] = events, seq, st.ok
		if truncated {
			out["truncated"] = true
		}
	}
	writeJSON(w, out)
}
