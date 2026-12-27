package web

import (
	"encoding/json"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// El missatge del torn en curs encara no és al fil desat: el torn el desa
// quan acaba, amb la resposta. Fins ara, qualsevol lectura del fil a mig torn
// (recarregar l'escriptori, tornar-hi des d'un altre fil, obrir-lo al mòbil)
// el perdia: el vent «Cercant informació · 1m 20s» i, a sobre, res teu. El
// mateix amb el que hi has afegit mentre treballava (steer, winds_steer.go).
//
// Cada torn registra el seu missatge per fil (la mateixa clau que l'historial)
// i la bústia de steer; els GET del fil els hi afegeixen fins que el torn
// acaba. El torn es desa abans de tancar-se: en aquella finestra el missatge
// ja és al fil i no es repeteix.

type windInflight struct {
	msg      llm.Message
	steer    turnKey
	progress windProgress
}

type windProgress struct {
	Phase            string `json:"phase"`
	Tool             string `json:"tool,omitempty"`
	Step             int    `json:"step,omitempty"`
	Elapsed          int64  `json:"elapsed_ms"`
	Idle             int64  `json:"idle_ms"`
	started, updated time.Time
}

// Store only public activity metadata. Pings and history reads are not progress.
func windProgressOf(key conversationHistoryKey) *windProgress {
	windInflightRegistry.Lock()
	defer windInflightRegistry.Unlock()
	in := windInflightRegistry.turns[key]
	if in == nil {
		return nil
	}
	v := in.progress
	v.Elapsed = time.Since(v.started).Milliseconds()
	v.Idle = time.Since(v.updated).Milliseconds()
	return &v
}

func (in *windInflight) observe(kind, text string) {
	if in == nil {
		return
	}
	var a windActivity
	switch kind {
	case "activity":
		if json.Unmarshal([]byte(text), &a) != nil {
			return
		}
	case "token":
		if text == "" {
			return
		}
		a.Phase = "responding"
	default:
		return
	}
	windInflightRegistry.Lock()
	defer windInflightRegistry.Unlock()
	v := &in.progress
	v.Phase, v.Tool, v.updated = a.Phase, a.Tool, time.Now()
	if a.Step > 0 {
		v.Step = a.Step
	}
}

var windInflightRegistry = struct {
	sync.Mutex
	turns map[conversationHistoryKey]*windInflight
}{turns: map[conversationHistoryKey]*windInflight{}}

// windInflightBegin registra el missatge del torn que comença al fil `key`.
// El que torna s'ha de cridar quan el torn acaba.
func windInflightBegin(key conversationHistoryKey, msg llm.Message, steer turnKey) func() {
	_, end := trackWindTurn(key, msg, steer)
	return end
}

func trackWindTurn(key conversationHistoryKey, msg llm.Message, steer turnKey) (*windInflight, func()) {
	now := time.Now()
	in := &windInflight{msg: msg, steer: steer, progress: windProgress{Phase: "preparing", started: now, updated: now}}
	windInflightRegistry.Lock()
	windInflightRegistry.turns[key] = in
	windInflightRegistry.Unlock()
	return in, func() {
		windInflightRegistry.Lock()
		if windInflightRegistry.turns[key] == in {
			delete(windInflightRegistry.turns, key)
		}
		windInflightRegistry.Unlock()
	}
}

// withWindInflight afegeix al fil desat el missatge del torn en curs i el que
// s'hi ha afegit mentre treballa, si encara no hi són. El bool diu si aquest
// fil té un torn en marxa: el client hi torna a posar «Treballant…».
func withWindInflight(key conversationHistoryKey, messages []llm.Message) ([]llm.Message, bool) {
	windInflightRegistry.Lock()
	in := windInflightRegistry.turns[key]
	windInflightRegistry.Unlock()
	if in == nil {
		return messages, false
	}
	for i := len(messages) - 1; i >= 0; i-- {
		m := &messages[i]
		if m.Role == "user" && m.Content == in.msg.Content && m.Ts == in.msg.Ts {
			// El missatge ja és al fil (es desa en començar el torn): només
			// hi falta el que s'ha escrit mentre treballa i encara no hi és.
			out := messages
			for _, st := range windSteerPeek(in.steer) {
				saved := false
				for _, later := range messages[i+1:] {
					if later.Role == st.Role && later.Content == st.Content {
						saved = true
						break
					}
				}
				if !saved {
					if len(out) == len(messages) {
						out = append([]llm.Message(nil), messages...)
					}
					out = append(out, st)
				}
			}
			return out, true
		}
	}
	if key.kind == "wind" {
		messages = trimFailedRetry(messages, in.msg.Content)
	}
	steer := windSteerPeek(in.steer)
	out := make([]llm.Message, len(messages)+1+len(steer))
	copy(out, messages)
	out[len(messages)] = in.msg
	copy(out[len(messages)+1:], steer)
	return out, true
}

// windInflightTurn és el torn en marxa d'un fil, tal com el veu la llista de converses.
type windInflightTurn struct {
	text string
	at   time.Time
}

// windInflightTurnOf diu si el fil `key` té un torn en marxa i amb quin missatge.
func windInflightTurnOf(key conversationHistoryKey) (windInflightTurn, bool) {
	windInflightRegistry.Lock()
	in := windInflightRegistry.turns[key]
	windInflightRegistry.Unlock()
	if in == nil {
		return windInflightTurn{}, false
	}
	at := time.Now()
	if in.msg.Ts > 0 {
		at = time.Unix(in.msg.Ts, 0)
	}
	return windInflightTurn{text: in.msg.Content, at: at}, true
}

// windSteerPeek torna, sense treure'ls, els missatges de steer del torn: els
// que el model ja ha llegit i els que encara esperen.
func windSteerPeek(key turnKey) []llm.Message {
	windSteerRegistry.Lock()
	b := windSteerRegistry.boxes[key]
	windSteerRegistry.Unlock()
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := append([]llm.Message(nil), b.taken...)
	for _, text := range b.inbox {
		out = append(out, llm.Message{Role: "user", Content: text})
	}
	return out
}

// windUserMessages: el que has escrit, com a missatges teus del fil.
func windUserMessages(texts []string) []llm.Message {
	now := time.Now().Unix()
	out := make([]llm.Message, 0, len(texts))
	for _, t := range texts {
		out = append(out, llm.Message{Role: "user", Content: t, Ts: now})
	}
	return out
}

// appendWindUserMessages desa al fil d'un vent el que has escrit mentre
// treballava i el model ja no ha arribat a llegir, quan ningú no el pot
// reenviar (el client que esperava el torn ha marxat).
func (s *Server) appendWindUserMessages(wind companion.Wind, hist *windHistoryEntry, texts []string) {
	hist.mu.Lock()
	defer hist.mu.Unlock()
	if hist.deleted || len(texts) == 0 {
		return
	}
	next := append(append([]llm.Message(nil), hist.messages...), windUserMessages(texts)...)
	if err := saveWindHistoryTo(s, wind, hist.name, next); err != nil {
		return
	}
	hist.messages = podaHistorialVent(next)
	hist.gen++
}
