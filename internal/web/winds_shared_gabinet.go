package web

// El cap de gabinet en un xat compartit entre persones (winds_shared.go). El
// propietari el posa o el treu; amb cap, el que s'escriu al grup el rep el
// cap, que reparteix la feina entre treballadors que tothom veu. Un missatge
// per a una persona («@carla …», «Carla, …») o que en respon una altra no
// desperta ningú, tret que nomeni el cap, un vent o algú de l'equip.
//
// La política del xat no canvia: els treballadors només busquen al web (cap
// fitxer, cap ordre), sense la memòria, les notes ni l'espai de treball de
// ningú, i només veuen la conversa d'aquest xat.
//
//	POST /api/winds/gabinet {shared, chief:true|false} → {chat, gabinet?}   (propietari)
//	GET  /api/winds/shared/chat?id=                    → {…, gabinet?}
//	POST /api/winds/shared/chat {id, message}          → {history, silenci, busy, gabinet} (amb cap: la feina segueix sola)

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// gabinetSharedLoop fa el torn d'un treballador al xat compartit: només web.
// Els tests el substitueixen.
var gabinetSharedLoop = func(s *Server, ctx context.Context, brief string, emit func(kind, text string)) (exploracio, error) {
	return sharedWebLoop(s, ctx, brief, gabinetWorkerSteps, emit)
}

// sharedChiefStops: xat → com aturar el cap que hi treballa (si s'esborra el xat).
var sharedChiefStops sync.Map

func (s *Server) sharedGabinetPath(id string) string {
	return filepath.Join(s.sharedDir(), id+".gabinet.json")
}

// gabinetShared és un xat compartit com a fil del cap. writer és qui ha
// escrit el missatge que es fa.
type gabinetShared struct {
	s      *Server
	chat   SharedChat
	writer string
}

// Never use the guest's private assistant as the group's chief.
func (g gabinetShared) chief() companion.Wind {
	if w, ok := g.s.sharedWindStore(g.chat.Owner).ByID(gregalWindID); ok {
		return sharedWindProfile(w)
	}
	return companion.Wind{ID: gregalWindID, Name: "Gregal"}
}

func (g gabinetShared) threadID() string        { return g.chat.ID }
func (g gabinetShared) statePath() string       { return g.s.sharedGabinetPath(g.chat.ID) }
func (g gabinetShared) winds() []companion.Wind { return g.s.sharedWinds(g.chat) }

func (g gabinetShared) busy() bool {
	_, busy := sharedBusy.Load(g.chat.ID)
	return busy
}

// begin marca el xat com a ocupat (el GET en diu busy). Si el propietari
// l'esborra mentre el cap treballa, el cap s'atura i no en queda res.
func (g gabinetShared) begin() (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	sharedBusy.Store(g.chat.ID, time.Now().Unix())
	sharedChiefStops.Store(g.chat.ID, cancel)
	return ctx, func() {
		cancel()
		sharedChiefStops.Delete(g.chat.ID)
		sharedBusy.Delete(g.chat.ID)
		if !g.exists() {
			_ = gabinetForget(g.statePath())
		}
	}
}

func (g gabinetShared) exists() bool {
	_, ok := g.s.sharedFor(g.chat.ID, g.chat.Owner)
	return ok
}

func (g gabinetShared) audience() string {
	return "\nTHIS IS A SHARED GROUP CHAT between several people (" + strings.Join(sharedHumans(g.chat), ", ") + "); the latest message is from " + g.writer +
		". \"The user\" means them. Workers here can only search and read the web: never set \"acts\". Nobody's memory, notes or files are available here.\n" + sharedPrivacyRule
}

// history: la conversa del xat en el format d'una rotllana; cada persona
// amb el seu nom (SpeakerID "user:<compte>").
func (g gabinetShared) history() []llm.Message {
	sharedMu.Lock()
	hist := g.s.sharedHistory(g.chat.ID)
	sharedMu.Unlock()
	out := make([]llm.Message, 0, len(hist))
	for _, m := range hist {
		msg := llm.Message{Role: "assistant", Content: m.AuthorName + ": " + sharedContextText(m), SpeakerID: m.Author, SpeakerName: m.AuthorName, Ts: m.Ts, Kind: m.Tag}
		if m.Kind == "human" {
			msg.Role, msg.SpeakerID = "user", "user:"+m.Author
		}
		out = append(out, msg)
	}
	return out
}

func (g gabinetShared) say(kind string, who companion.Wind, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if !g.exists() {
		return errSharedNotFound
	}
	m := sharedMsg{Kind: "wind", Author: who.ID, AuthorName: who.Name, Text: text, Ts: time.Now().Unix(), Tag: kind}
	if kind == "user" {
		m = sharedMsg{Kind: "human", Author: g.writer, AuthorName: g.writer, Text: text, Ts: m.Ts}
	}
	_, err := g.s.sharedAppend(g.chat.ID, m)
	return err
}

// workerSystem: la persona del treballador (o del vent del xat) i qui hi ha.
// Cap memòria, ni del vent ni de ningú.
func (g gabinetShared) workerSystem(wind companion.Wind, _ bool, team string) string {
	return sharedSystem(g.chat, wind, team, g.writer)
}

func (g gabinetShared) workerTools(gabinetWorker) string {
	return " In this shared chat you can only search and read the web (web_search, web_fetch, web_images): no files, no programs, no personal memory."
}

func (g gabinetShared) workerLoop(ctx context.Context, _ gabinetWorker, _ companion.Wind, _ bool, brief string, emit func(kind, text string)) (exploracio, error) {
	return gabinetSharedLoop(g.s, ctx, brief, emit)
}

// sharedChiefView: si el xat té cap, qui és (per pintar-ne la cara).
func (s *Server) sharedChiefView(c SharedChat) (map[string]string, bool) {
	if _, on := gabinetLoadAt(s.sharedGabinetPath(c.ID)); !on {
		return nil, false
	}
	chief := (gabinetShared{s: s, chat: c}).chief()
	return map[string]string{"id": chief.ID, "name": chief.Name, "color": chief.Color, "style": chief.Style}, true
}

// sharedChiefGone: el propietari ha esborrat el xat; el cap s'atura.
func (s *Server) sharedChiefGone(id string) {
	if stop, ok := sharedChiefStops.Load(id); ok {
		stop.(context.CancelFunc)()
	}
	_ = gabinetForget(s.sharedGabinetPath(id))
}

// handleSharedChief posa o treu el cap d'un xat compartit. Només el
// propietari; mentre algú hi treballa, no.
func (s *Server) handleSharedChief(w http.ResponseWriter, id string, on bool) {
	me := s.sharedMe()
	c, ok := s.sharedFor(strings.TrimSpace(id), me)
	if !ok {
		http.Error(w, "unknown shared chat", http.StatusNotFound)
		return
	}
	if c.Owner != me {
		http.Error(w, s.tr("només qui ha creat el xat hi pot posar o treure el cap", "only the chat's owner can add or remove the chief"), http.StatusForbidden)
		return
	}
	th := gabinetShared{s: s, chat: c, writer: me}
	gabinetMu.Lock()
	busy := th.busy()
	gabinetMu.Unlock()
	if busy {
		http.Error(w, errGabinetBusy.Error(), http.StatusConflict)
		return
	}
	var err error
	if _, has := gabinetLoadAt(th.statePath()); on && !has {
		_, err = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) { st.Lang, st.Run = gabinetLang(s, c.Name), "idle" })
	} else if !on {
		err = gabinetForget(th.statePath())
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := map[string]any{"chat": s.sharedView(c, me)}
	if st, has := gabinetLoadAt(th.statePath()); has {
		out["gabinet"] = st
	}
	writeJSON(w, out)
}

// sharedChiefWakes diu si el missatge és per al cap: el xat en té i no va
// per a una persona (o nomena el cap, un vent o algú de l'equip).
func (s *Server) sharedChiefWakes(c SharedChat, me, msg string) (gabinetShared, bool) {
	th := gabinetShared{s: s, chat: c, writer: me}
	st, on := gabinetLoadAt(th.statePath())
	if !on {
		return th, false
	}
	if wk, _ := gabinetMention(st, msg); wk != nil || sharedMentions(strings.ToLower(msg), strings.ToLower(th.chief().Name)) || len(windsNamedIn(th.winds(), msg)) > 0 {
		return th, true
	}
	sharedMu.Lock()
	prev := s.sharedHistory(c.ID)
	sharedMu.Unlock()
	return th, !sharedForPerson(c, msg) && !sharedAnswersPerson(append(prev, sharedMsg{Kind: "human", Author: me}))
}

// sharedChiefChat engega el cap i torna de seguida: el missatge ja és al fil
// i la feina segueix al servidor (el GET en diu busy i l'estat de l'equip).
func (s *Server) sharedChiefChat(w http.ResponseWriter, th gabinetShared, msg string) {
	if err := s.gabinetStart(th, msg); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errGabinetBusy) {
			code = http.StatusConflict
			err = errConst(s.tr("el cap de gabinet encara hi treballa: espera que acabi", "the chief of staff is still working: wait until it finishes"))
		}
		http.Error(w, err.Error(), code)
		return
	}
	sharedMu.Lock()
	hist := s.sharedHistory(th.chat.ID)
	sharedMu.Unlock()
	st, _ := gabinetLoadAt(th.statePath())
	writeJSON(w, map[string]any{"history": sharedHistoryJSON(hist, th.writer, 0), "silenci": true, "busy": th.busy(), "gabinet": st})
}
