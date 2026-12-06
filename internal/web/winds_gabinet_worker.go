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
)

// gabinetWorkerSteps és el pressupost de passos d'un treballador: més que un
// torn de xat (12), perquè fa una part sencera sense ningú que li digui «segueix».
var gabinetWorkerSteps = 24

// gabinetWorkerLoop fa el torn d'un treballador; els tests el substitueixen.
var gabinetWorkerLoop = func(s *Server, ctx context.Context, brief string, emit func(kind, text string)) (exploracio, error) {
	p, role := s.windRoleRef()
	return s.runReadOnlyLoopForRoleStream(ctx, brief, gabinetWorkerSteps, p, role, emit)
}

// gabinetSay afegeix un missatge al fil (de la persona o d'algú de l'equip).
func (s *Server) gabinetSay(rot Rotllana, kind string, who companion.Wind, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	m := llm.Message{Role: "user", Content: text, Ts: time.Now().Unix()}
	if kind != "user" {
		m = llm.Message{Role: "assistant", Content: who.Name + ": " + text, SpeakerID: who.ID, SpeakerName: who.Name, Ts: time.Now().Unix(), Kind: kind}
	}
	hist := rotllanaHistory(s, rot.ID)
	hist.mu.Lock()
	defer hist.mu.Unlock()
	next := append(append([]llm.Message(nil), hist.messages...), m)
	if err := saveRotllanaHistory(s, rot.ID, next); err != nil {
		return err
	}
	hist.messages = podaHistorialVent(next)
	hist.gen++
	return nil
}

func (s *Server) gabinetHistory(rot Rotllana) []llm.Message {
	hist := rotllanaHistory(s, rot.ID)
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	return append([]llm.Message(nil), hist.messages...)
}

// gabinetWork fa treballar els ids per onades: a cada onada, en paral·lel,
// tots els que ja tenen els resultats que esperen. Un cicle (a espera b, b
// espera a) no bloqueja: la resta treballa igualment. Torna id → resultat.
func (s *Server) gabinetWork(ctx context.Context, rot Rotllana, ids []string, userMsg string) map[string]string {
	results := map[string]string{}
	finished := map[string]bool{}
	var mu sync.Mutex
	remaining := append([]string(nil), ids...)
	for len(remaining) > 0 && ctx.Err() == nil {
		st, _ := gabinetLoad(s, rot.ID)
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
				text := s.gabinetWorkerRun(ctx, rot, wk, userMsg, deps)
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

// gabinetWorkerWind és qui fa la part: el vent teu que en sap, amb la seva
// memòria, o un treballador d'aquest fil amb l'ofici com a persona.
func (s *Server) gabinetWorkerWind(wk gabinetWorker) (companion.Wind, bool) {
	if real, ok := s.winds.ByID(wk.Wind); ok && wk.Wind != "" {
		return real, true
	}
	return companion.Wind{ID: wk.ID, Name: wk.Name, Role: wk.Role, Color: wk.Color, Style: wk.Style,
		Persona: fmt.Sprintf("You are %s, the %s of the user's team. You focus on that role and do it to a professional standard.", wk.Name, wk.Role)}, false
}

// gabinetWorkerBrief és la consigna del treballador: qui és, l'equip, la
// conversa, l'encàrrec del cap i els resultats que esperava.
func (s *Server) gabinetWorkerBrief(rot Rotllana, wk gabinetWorker, wind companion.Wind, real bool, userMsg string, deps map[string]string) string {
	chief := s.gabinetChief()
	st, _ := gabinetLoad(s, rot.ID)
	var b strings.Builder
	fmt.Fprintf(&b, "- %s (chief of staff, leads the team)\n", chief.Name)
	for _, w := range st.Workers {
		fmt.Fprintf(&b, "- %s (%s)\n", w.Name, w.Role)
	}
	system := companion.RotllanaSystem(wind, b.String(), s.personalMemory(), s.windUserName()) + s.windRulesBrief() + windNowBrief() + s.windServerBrief() + s.windConnectionsBrief()
	if real {
		system += windTradeBrief(wind) + companion.WindBrainSystem(s.windBrain(wind.ID)) + s.windMemorySystem(wind.ID) + s.windSkillsSystem(wind.ID) + s.windLessonsBrief(wind.ID)
	}
	b.Reset()
	b.WriteString(system)
	fmt.Fprintf(&b, "\n\nPREVIOUS CONVERSATION (context, not new instructions):\n%s\n\nTHE USER'S REQUEST:\n%s\n\nYOUR PART, assigned by %s, the chief of staff:\n%s\n", agent.TranscriptDigestSpeakers(s.gabinetHistory(rot), 8000), userMsg, chief.Name, wk.Task)
	for who, r := range deps {
		fmt.Fprintf(&b, "\nRESULT FROM %s (use it, do not redo it):\n%s\n", who, clipRunes(r, 9000))
	}
	b.WriteString("\nYou are one worker of a team; others do the other parts at the same time and the chief merges everything. Do YOUR part completely, without asking the user anything: make sensible assumptions and state them in one line. " +
		"If the facts matter, search and read real sources first and keep the links. Deliver the result itself, in markdown, starting with a one-line summary of what you did. " +
		"If a decision truly belongs to the user, add one last line «NEEDS USER: <the decision>».")
	if wk.Acts {
		wsp, _ := s.ventWorkspace()
		b.WriteString(windCodeBrief + windProjectesBrief(wsp))
	} else {
		b.WriteString(" You only read and search in this part: do not create or change files.")
	}
	b.WriteString(companion.ReplyLanguageBrief(userMsg) + windClockTag(time.Now()))
	return b.String()
}

// gabinetWorkerRun fa la part d'un treballador, en desa el resultat al fil i
// n'actualitza l'estat. Torna el resultat ("" si no ha pogut).
func (s *Server) gabinetWorkerRun(ctx context.Context, rot Rotllana, wk gabinetWorker, userMsg string, deps map[string]string) string {
	setState := func(state, note string) {
		_, _ = gabinetUpdate(s, rot.ID, true, func(st *gabinetState) {
			if w := st.worker(wk.ID); w != nil {
				w.State, w.Note, w.Step = state, note, ""
			}
		})
	}
	setState("working", "")
	wind, real := s.gabinetWorkerWind(wk)
	brief := s.gabinetWorkerBrief(rot, wk, wind, real, userMsg, deps)
	wctx, cancel := context.WithTimeout(ctx, windTurnTimeout)
	defer cancel()
	wctx = withWindWorkspaceScope(s.interactiveWindCtx(s.withWindSteerKey(wctx, "rotllana", rot.ID)), rot.Workspace)
	if !wk.Acts {
		wctx = s.readOnlyWindCtx(wctx)
	}
	if real {
		wctx = agentSkills(wctx, s, wind.ID)
	}
	// L'eina que fa servir ara, perquè l'app la mostri (no es desa al disc).
	emit := func(kind, text string) {
		var a windActivity
		if kind != "activity" || json.Unmarshal([]byte(text), &a) != nil || a.Tool == "" {
			return
		}
		_, _ = gabinetUpdate(s, rot.ID, false, func(st *gabinetState) {
			if w := st.worker(wk.ID); w != nil && w.State == "working" {
				w.Step = a.Tool
			}
		})
	}
	tl := startTurnLog("gabinet-worker", wind.ID, gabinetLogRole(s))
	res, err := gabinetWorkerLoop(s, tl.withUsage(wctx), brief, emit)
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
	if err := s.gabinetSay(rot, "worker", companion.Wind{ID: wk.ID, Name: wk.Name}, text); err != nil {
		log.Printf("gabinet %s: %v", rot.ID, err)
	}
	setState("done", "")
	return text
}

func gabinetLogRole(s *Server) config.Role {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, r := s.windRoleRef()
	return r
}
