package web

// El motor del cap de gabinet (winds_gabinet.go): el cap planifica, els
// treballadors fan la seva part en paral·lel (per onades: qui depèn d'un
// altre espera el seu resultat), el cap ajunta i, si cal, pregunta o fa una
// altra volta sola. Tot corre al servidor: tancar l'app no ho para.
//
//	POST /api/winds/gabinet {message, workspace?, rotllana?} → {rotllana, gabinet}
//
// Un missatge al fil per /api/winds/rotllana(/stream) fa el mateix i en
// segueix la feina en directe (esdeveniments «tempesta» amb cada treballador).

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// gabinetMaxRounds: voltes seguides que el cap pot encadenar sense preguntar.
var gabinetMaxRounds = 3

var errGabinetBusy = errors.New("gabinet already working")

func gabinetLang(s *Server, msg string) string {
	if crewSpeaksCatalan(msg, s.cfg.Lang()) {
		return "ca"
	}
	return "en"
}

func (s *Server) handleGabinetStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Message   string `json:"message"`
		Name      string `json:"name"`
		Workspace string `json:"workspace"`
		Rotllana  string `json:"rotllana"`
		Shared    string `json:"shared"`
		Chief     *bool  `json:"chief"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	msg := strings.TrimSpace(req.Message)
	if id := strings.TrimSpace(req.Rotllana); req.Chief != nil && id != "" && msg == "" {
		s.handleGabinetChief(w, id, *req.Chief) // winds_gabinet_chief.go
		return
	}
	if id := strings.TrimSpace(req.Shared); req.Chief != nil && id != "" {
		s.handleSharedChief(w, id, *req.Chief) // winds_shared_gabinet.go
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = msg
	}
	if name == "" {
		http.Error(w, "message or name required", http.StatusBadRequest)
		return
	}
	var rot Rotllana
	if id := strings.TrimSpace(req.Rotllana); id != "" {
		var ok bool
		rot, ok = s.rotllanaByID(id)
		if _, isGab := gabinetLoad(s, id); !ok || !isGab || msg == "" {
			http.Error(w, "unknown gabinet or empty message", http.StatusNotFound)
			return
		}
	} else {
		chief := s.gabinetChief()
		saved, err := s.saveRotllana(Rotllana{Name: oneLine(name, 75), Members: []string{chief.ID}, Workspace: req.Workspace})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		rot = saved
		if _, err := gabinetUpdate(s, rot.ID, true, func(st *gabinetState) { st.Lang, st.Run = gabinetLang(s, name), "idle" }); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	// Sense missatge només es crea el fil: l'app hi envia el missatge pel camí
	// de la rotllana i en segueix la feina en directe.
	if msg != "" {
		if err := s.gabinetStart(s.gabinetOn(rot), msg); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
	}
	st, _ := gabinetLoad(s, rot.ID)
	writeJSON(w, map[string]any{"rotllana": rot, "gabinet": st})
}

// gabinetStart desa el missatge i engega la feina en segon pla. El torn
// queda registrat com el del fil: el botó d'aturar i «busy» ja hi van.
//
// Si la colla ja treballa, el missatge va al fil i a la cua: quan acaba la volta, en fa una altra amb el
// que s'hi ha afegit. Abans tornava 409 («gabinet already working») i el missatge es perdia.
func (s *Server) gabinetStart(th gabinetThread, msg string) error {
	gabinetMu.Lock()
	if th.busy() {
		if err := th.say("user", companion.Wind{}, msg); err != nil {
			gabinetMu.Unlock()
			return err
		}
		gabinetQueue[th.statePath()] = append(gabinetQueue[th.statePath()], msg)
		gabinetMu.Unlock()
		return nil
	}
	ctx, endTurn := th.begin()
	gabinetMu.Unlock()
	var once sync.Once
	done := func() { once.Do(endTurn) }
	if err := th.say("user", companion.Wind{}, msg); err != nil {
		done()
		return err
	}
	if _, err := gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
		st.Lang, st.Run, st.Question = gabinetLang(s, msg), "planning", ""
	}); err != nil {
		done()
		return err
	}
	goBackground(func() {
		defer done()
		for next := msg; next != ""; {
			s.gabinetRun(ctx, th, next)
			// La cua es mira i el torn es tanca sota el mateix bloqueig que la fa créixer: cap missatge no
			// pot quedar a la cua d'una colla que ja no treballa.
			gabinetMu.Lock()
			queued := gabinetQueue[th.statePath()]
			delete(gabinetQueue, th.statePath())
			if ctx.Err() != nil || len(queued) == 0 {
				done()
				gabinetMu.Unlock()
				return
			}
			gabinetMu.Unlock()
			next = strings.Join(queued, "\n\n")
			_, _ = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) { st.Run, st.Question = "planning", "" })
		}
	})
	return nil
}

// gabinetQueue: els missatges que han arribat mentre la colla treballava (fitxer d'estat → textos). Sota gabinetMu.
var gabinetQueue = map[string][]string{}

// gabinetChiefTimeout: el cap no pot esperar el model sense límit. Abans, un model que no responia deixava
// la colla «treballant» per sempre, sense dir res, i cada missatge nou rebia un 409.
var gabinetChiefTimeout = 5 * time.Minute

func (s *Server) gabinetSetRun(th gabinetThread, run string, fn ...func(*gabinetState)) gabinetState {
	st, err := gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
		st.Run = run
		if !gabinetRunning(run) {
			for i := range st.Workers {
				if st.Workers[i].State == "working" || st.Workers[i].State == "waiting" {
					st.Workers[i].State, st.Workers[i].Step = "idle", ""
				}
			}
		}
		for _, f := range fn {
			f(st)
		}
	})
	if err != nil {
		log.Printf("gabinet %s: no s'ha pogut desar l'estat: %v", th.threadID(), err)
	}
	return st
}

// gabinetRun és la feina d'un missatge: el treballador que s'ha nomenat amb
// @, o el cap amb voltes (fins a gabinetMaxRounds) que acaben, pregunten o
// continuen soles. Acabi com acabi, l'estat final queda desat.
func (s *Server) gabinetRun(ctx context.Context, th gabinetThread, msg string) {
	s.refreshSlotModels(gabinetModelSlots)
	st, _ := gabinetLoadAt(th.statePath())
	run := "done"
	if wk, rest := gabinetMention(st, msg); wk != nil {
		run = s.gabinetRunMention(ctx, th, wk.ID, rest, msg)
	} else {
		previous := th.history()
		if n := len(previous); n > 0 && previous[n-1].Role == "user" {
			previous = previous[:n-1]
		}
		for round := 1; round <= gabinetMaxRounds; round++ {
			next := ""
			run, next = s.gabinetRound(ctx, th, round, previous, msg)
			if next == "" || round == gabinetMaxRounds {
				break
			}
			// Una altra volta, sense esperar la persona: el cap diu què falta.
			previous, msg = th.history(), next
		}
	}
	if ctx.Err() != nil {
		run = "cancelled"
	}
	s.gabinetSetRun(th, run)
}

// gabinetRunMention: @nom o @ofici, aquell treballador respon directament.
func (s *Server) gabinetRunMention(ctx context.Context, th gabinetThread, id, rest, msg string) string {
	task := rest
	if task == "" {
		task = msg
	}
	s.gabinetSetRun(th, "working", func(st *gabinetState) {
		w := st.worker(id)
		w.Task, w.After, w.State = task, nil, "waiting"
	})
	if res := s.gabinetWork(ctx, th, []string{id}, msg); res[id] == "" {
		return "failed"
	}
	return "done"
}

// gabinetRound és una volta del cap: planificar, fer treballar l'equip i
// ajuntar-ho. Torna l'estat amb què acaba i, si cal, què ha de fer la volta
// següent.
func (s *Server) gabinetRound(ctx context.Context, th gabinetThread, round int, previous []llm.Message, msg string) (run, next string) {
	chief := th.chief()
	st := s.gabinetSetRun(th, "planning", func(st *gabinetState) { st.Round, st.Question = round, "" })
	ask := func(q string, options []string) (string, string) {
		_ = th.say("question", chief, crewQuestionText(q, options))
		s.gabinetSetRun(th, "waiting", func(st *gabinetState) { st.Question = q })
		return "waiting", ""
	}
	plan := s.gabinetPlanFor(ctx, th, st, previous, msg)
	switch {
	case ctx.Err() != nil:
		return "cancelled", ""
	case plan.Mode == "ask" && strings.TrimSpace(plan.Question) != "":
		return ask(strings.TrimSpace(plan.Question), plan.Options)
	case plan.Mode == "answer" && strings.TrimSpace(plan.Answer) != "" && len(plan.Workers) == 0:
		_ = th.say("", chief, plan.Answer)
		return "done", ""
	}
	var ids []string
	st, _ = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
		ids = s.gabinetRoster(append(th.winds(), chief), st, plan, msg)
		st.Run = "working"
	})
	say := strings.TrimSpace(plan.Say)
	if say == "" {
		say = gabinetDefaultSay(st, ids, st.Lang == "ca")
	}
	_ = th.say("gabinet-plan", chief, say)
	results := s.gabinetWork(ctx, th, ids, msg)
	if ctx.Err() != nil {
		return "cancelled", ""
	}
	if len(results) == 0 {
		text := "The team could not finish any part. Ask me again in a while."
		if st.Lang == "ca" {
			text = "L'equip no ha pogut acabar cap part. Torna-m'ho a demanar d'aquí a una estona."
		}
		_ = th.say("", chief, text)
		return "failed", ""
	}
	st = s.gabinetSetRun(th, "merging")
	text, next, question, options := s.gabinetMerge(ctx, th, st, previous, msg, ids, results)
	if ctx.Err() != nil {
		return "cancelled", ""
	}
	_ = th.say("", chief, text)
	if question != "" {
		return ask(question, options)
	}
	return "done", next
}

func gabinetDefaultSay(st gabinetState, ids []string, ca bool) string {
	var parts []string
	for _, id := range ids {
		if w := st.worker(id); w != nil {
			parts = append(parts, w.Name+" ("+strings.ToLower(w.Role)+")")
		}
	}
	if ca {
		return "Ho reparteixo: " + strings.Join(parts, ", ") + "."
	}
	return "Splitting it up: " + strings.Join(parts, ", ") + "."
}

// gabinetTempesta són els treballadors de la volta com els agents d'una
// Tempesta: la web i l'Android ja els pinten (nom, què fa, estat).
func gabinetTempesta(st gabinetState) []tempestaAgent {
	var out []tempestaAgent
	for i, w := range st.Workers {
		if w.State == "idle" {
			continue
		}
		desc := w.Role
		if w.Step != "" {
			desc += " · " + w.Step
		}
		out = append(out, tempestaAgent{Index: i, Angle: w.ID, Label: w.Name, Ca: w.Name, En: w.Name, DescCa: desc, DescEn: desc, State: w.State})
	}
	return out
}

// gabinetChat és un missatge al fil per /api/winds/rotllana(/stream): engega
// el cap i en segueix la feina fins que acaba o pregunta. Tancar el flux no
// para res: la feina continua al servidor.
func (s *Server) gabinetChat(w http.ResponseWriter, r *http.Request, rot Rotllana, msg string, stream bool) {
	before := len(s.gabinetHistory(rot)) + 1 // el missatge de la persona no es repeteix
	chief := s.gabinetChief()
	if err := s.gabinetStart(s.gabinetOn(rot), msg); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	var emit func(string, any)
	if stream {
		var stop func()
		emit, stop = windSSE(w, r.Context(), windPingInterval)
		defer stop()
		emit("phase", map[string]string{"phase": "thinking"})
	}
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	last, next := "", before
	for {
		st, _ := gabinetLoad(s, rot.ID)
		history := s.gabinetHistory(rot)
		if emit != nil {
			if b, _ := json.Marshal(st.Workers); string(b) != last {
				last = string(b)
				if agents := gabinetTempesta(st); len(agents) > 0 {
					emit("tempesta", map[string]any{"agents": agents})
				}
			}
			for ; next < len(history); next++ {
				// Només parla el cap: els resultats dels treballadors arriben plegats amb l'historial.
				if m := history[next]; m.Role == "assistant" && m.SpeakerID == chief.ID {
					emit("phase", map[string]string{"phase": "speaker:" + m.SpeakerID})
					emit("token", map[string]string{"token": strings.TrimPrefix(m.Content, m.SpeakerName+": ")})
				}
			}
		}
		if !gabinetRunning(st.Run) && !s.windTurnBusy("rotllana", rot.ID) {
			result := map[string]any{"reply": map[string]string{"wind": "", "text": ""}, "silenci": true, "history": s.rotllanaHistoryJSON(history), "gabinet": st}
			if emit != nil {
				emit("done", result)
			} else {
				writeJSON(w, result)
			}
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}
