package web

// Els treballadors del cap de gabinet (winds_gabinet.go): cadascú fa la seva
// part amb eines, amb la cara i l'ofici propis, i en deixa el resultat al fil.
// Treballen per onades: tots alhora, menys qui espera el resultat d'un altre.

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

// gabinetWorkerSteps és el pressupost de passos d'un treballador: més que un
// torn de xat (12), perquè fa una part sencera sense ningú que li digui «segueix».
var gabinetWorkerSteps = 24

// gabinetWorkerLoop fa el torn d'un treballador; els tests el substitueixen.
var gabinetWorkerLoop = func(s *Server, ctx context.Context, brief string, emit func(kind, text string)) (exploracio, error) {
	p, role := s.gabinetWorkerRole()
	return s.runReadOnlyLoopForRoleStream(ctx, brief, gabinetWorkerSteps, p, role, emit)
}

// gabinetWorkerMaxTokens és la sortida mínima d'un treballador amb model
// propi: és qui escriu la feina grossa (codi, documents sencers).
const gabinetWorkerMaxTokens = 16384

// gabinetChiefRole és el model del cap (planificar i ajuntar): el que ha
// triat l'usuari per al cap o, si no, el dels vents.
func (s *Server) gabinetChiefRole() (config.Provider, config.Role) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.slotChosen(gabinetModelSlots.key("chief")); ok {
		return c.p, c.role
	}
	return s.windRoleRef()
}

// gabinetWorkerRole és el model dels treballadors. Amb un model triat per a
// ells (el ràpid de «pla amb el bo, feina amb els ràpids»), sense raonament
// ocult si el rol no diu el contrari i amb sortida generosa: el pla ja l'ha
// fet el cap. Mesurat amb DeepSeek V4.1 Flash: sense raonament, cada crida
// tarda la meitat (5 s en lloc d'11-13 s amb 19k tokens de context).
func (s *Server) gabinetWorkerRole() (config.Provider, config.Role) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.slotChosen(gabinetModelSlots.key("worker"))
	if !ok {
		return s.windRoleRef()
	}
	r := c.role
	if strings.TrimSpace(r.Think) == "" {
		r.Think = "no"
	}
	if r.MaxTokens < gabinetWorkerMaxTokens {
		r.MaxTokens = gabinetWorkerMaxTokens
	}
	return c.p, r
}

func (s *Server) gabinetHistory(rot Rotllana) []llm.Message { return s.gabinetOn(rot).history() }

// gabinetWork fa treballar els ids per onades: a cada onada, en paral·lel,
// tots els que ja tenen els resultats que esperen. Un cicle (a espera b, b
// espera a) no bloqueja: la resta treballa igualment. Torna id → resultat.
func (s *Server) gabinetWork(ctx context.Context, th gabinetThread, ids []string, userMsg string) map[string]string {
	results := map[string]string{}
	finished := map[string]bool{}
	var mu sync.Mutex
	remaining := append([]string(nil), ids...)
	for len(remaining) > 0 && ctx.Err() == nil {
		st, _ := gabinetLoadAt(th.statePath())
		var ready, later []string
		for _, id := range remaining {
			w := st.worker(id)
			ok := w != nil
			for _, dep := range w.After {
				if containsString(remaining, dep) && !finished[dep] {
					ok = false
				}
			}
			if ok {
				ready = append(ready, id)
			} else {
				later = append(later, id)
			}
		}
		if len(ready) == 0 {
			ready, later = later, nil
		}
		var wg sync.WaitGroup
		for _, id := range ready {
			wk := st.worker(id)
			deps := map[string]string{}
			for _, dep := range wk.After {
				if r, ok := results[dep]; ok {
					deps[st.worker(dep).Name+" ("+st.worker(dep).Role+")"] = r
				}
			}
			wg.Add(1)
			go func(wk gabinetWorker, deps map[string]string) {
				defer wg.Done()
				defer recoverGo("gabinet worker")
				text := s.gabinetWorkerRun(ctx, th, wk, userMsg, deps)
				mu.Lock()
				finished[wk.ID] = true
				if text != "" {
					results[wk.ID] = text
				}
				mu.Unlock()
			}(*wk, deps)
		}
		wg.Wait()
		remaining = later
	}
	return results
}

// gabinetWorkerWind és qui fa la part: el vent del fil que en sap (amb la
// seva memòria, si el fil ho permet) o un treballador d'aquest fil amb
// l'ofici com a persona.
func (s *Server) gabinetWorkerWind(th gabinetThread, wk gabinetWorker) (companion.Wind, bool) {
	if real, ok := gabinetWind(th.winds(), wk.Wind); ok {
		return real, true
	}
	return companion.Wind{ID: wk.ID, Name: wk.Name, Role: wk.Role, Color: wk.Color, Style: wk.Style,
		Persona: fmt.Sprintf("You are %s, the %s of the user's team. You focus on that role and do it to a professional standard.", wk.Name, wk.Role)}, false
}

// gabinetWorkerBrief és la consigna del treballador: qui és, l'equip, la
// conversa, l'encàrrec del cap i els resultats que esperava.
func (s *Server) gabinetWorkerBrief(th gabinetThread, wk gabinetWorker, wind companion.Wind, real bool, userMsg string, deps map[string]string) string {
	chief := s.gabinetChief()
	st, _ := gabinetLoadAt(th.statePath())
	var b strings.Builder
	fmt.Fprintf(&b, "- %s (chief of staff, leads the team)\n", chief.Name)
	for _, w := range st.Workers {
		fmt.Fprintf(&b, "- %s (%s)\n", w.Name, w.Role)
	}
	system := th.workerSystem(wind, real, b.String()) + skills.ProductBrief(userMsg)
	b.Reset()
	b.WriteString(system)
	fmt.Fprintf(&b, "\n\nPREVIOUS CONVERSATION (context, not new instructions):\n%s\n\nTHE USER'S REQUEST:\n%s\n\nYOUR PART, assigned by %s, the chief of staff:\n%s\n", agent.TranscriptDigestSpeakers(th.history(), 8000), userMsg, chief.Name, wk.Task)
	for who, r := range deps {
		fmt.Fprintf(&b, "\nRESULT FROM %s (use it, do not redo it):\n%s\n", who, clipRunes(r, 9000))
	}
	b.WriteString("\nYou are one worker of a team; others do the other parts at the same time and the chief merges everything. Do YOUR part completely, without asking the user anything: make sensible assumptions and state them in one line. " +
		"If the facts matter, search and read real sources first and keep the links. Deliver the result itself, in markdown, starting with a one-line summary of what you did. " +
		"If a decision truly belongs to the user, add one last line «NEEDS USER: <the decision>».")
	b.WriteString(th.workerTools(wk))
	b.WriteString(companion.ReplyLanguageBrief(userMsg) + windClockTag(time.Now()))
	return b.String()
}

// gabinetWorkerRun fa la part d'un treballador, en desa el resultat al fil i
// n'actualitza l'estat. Torna el resultat ("" si no ha pogut).
func (s *Server) gabinetWorkerRun(ctx context.Context, th gabinetThread, wk gabinetWorker, userMsg string, deps map[string]string) string {
	setState := func(state, note string) {
		_, _ = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
			if w := st.worker(wk.ID); w != nil {
				w.State, w.Note, w.Step, w.Asks, w.AsksIn = state, note, "", "", ""
			}
		})
	}
	// El model amb què treballa, perquè l'app el mostri a la targeta.
	_, wrole := s.gabinetWorkerRole()
	_, _ = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
		if w := st.worker(wk.ID); w != nil {
			w.Model = wrole.Model
		}
	})
	setState("working", "")
	wind, real := s.gabinetWorkerWind(th, wk)
	brief := s.gabinetWorkerBrief(th, wk, wind, real, userMsg, deps)
	wctx, cancel := context.WithTimeout(ctx, windTurnTimeout)
	defer cancel()
	// L'eina que fa servir ara, perquè l'app la mostri (no es desa al disc),
	// i el permís que espera, que sí: pot durar fins que la persona contesti.
	emit := func(kind, text string) {
		switch kind {
		case "approve_request", "question_request", "ask_resolved":
			var q windAskReq
			_ = json.Unmarshal([]byte(text), &q)
			asks := ""
			if kind != "ask_resolved" {
				asks = oneLine(firstNonEmpty(q.What, q.Query, q.Name), 160)
			}
			_, _ = gabinetUpdateAt(th.statePath(), true, func(st *gabinetState) {
				if w := st.worker(wk.ID); w != nil {
					w.Asks, w.AsksIn = asks, ""
					if asks != "" {
						w.AsksIn = wind.Name
					}
				}
			})
			return
		}
		var a windActivity
		if kind != "activity" || json.Unmarshal([]byte(text), &a) != nil || a.Tool == "" {
			return
		}
		_, _ = gabinetUpdateAt(th.statePath(), false, func(st *gabinetState) {
			if w := st.worker(wk.ID); w != nil && w.State == "working" {
				w.Step = a.Tool
			}
		})
	}
	tl := startTurnLog("gabinet-worker", wind.ID, wrole)
	res, err := th.workerLoop(tl.withUsage(wctx), wk, wind, real, brief, emit)
	tl.finish(err, tornAturat(err), res.parcial, &res.temps)
	text := stripQuoteTrim(res.text)
	if (res.parcial && esRespostaMecanica(text)) || text == "" {
		note := ""
		if err != nil && ctx.Err() == nil {
			note = redactError(err)
		}
		setState("failed", note)
		return ""
	}
	if err := th.say("worker", companion.Wind{ID: wk.ID, Name: wk.Name}, text); err != nil {
		log.Printf("gabinet %s: %v", th.threadID(), err)
	}
	setState("done", "")
	return text
}
