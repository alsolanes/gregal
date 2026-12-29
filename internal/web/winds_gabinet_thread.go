package web

// On treballa el cap de gabinet (winds_gabinet.go). El motor (planificar,
// fer treballar l'equip, ajuntar) és el mateix a qualsevol fil; el que canvia
// és el fil: d'on es llegeix la conversa, on s'hi escriu, on es desa l'estat
// del cap, com es marca el torn i què pot fer cada treballador (memòria,
// fitxers, eines). gabinetThread ho reuneix; gabinetRot és una rotllana amb
// els teus vents.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

type gabinetThread interface {
	chief() companion.Wind
	threadID() string
	statePath() string // on es desa l'estat del cap (i la clau en memòria)
	history() []llm.Message
	say(kind string, who companion.Wind, text string) error
	busy() bool
	begin() (context.Context, func()) // registra el torn; done l'allibera
	winds() []companion.Wind          // vents que poden fer una part
	audience() string                 // qui parla amb el cap, per al pla i la síntesi ("" = la persona de sempre)
	workerSystem(wind companion.Wind, real bool, team string) string
	workerTools(wk gabinetWorker) string // què pot fer el treballador, al final de la consigna
	workerLoop(ctx context.Context, wk gabinetWorker, wind companion.Wind, real bool, brief string, emit func(kind, text string)) (exploracio, error)
}

// gabinetWind és el vent d'aquest fil amb aquest id, si n'hi ha.
func gabinetWind(pool []companion.Wind, id string) (companion.Wind, bool) {
	id = strings.TrimSpace(id)
	for _, w := range pool {
		if id != "" && w.ID == id && w.ID != gregalWindID {
			return w, true
		}
	}
	return companion.Wind{}, false
}

// gabinetRot: una rotllana amb els teus vents. Els treballadors hi tenen la
// teva memòria, l'espai de treball del fil i, si l'encàrrec ho demana,
// poden escriure fitxers.
type gabinetRot struct {
	s   *Server
	rot Rotllana
}

func (s *Server) gabinetOn(rot Rotllana) gabinetRot { return gabinetRot{s: s, rot: rot} }

func (g gabinetRot) chief() companion.Wind { return g.s.gabinetChief() }
func (g gabinetRot) threadID() string      { return g.rot.ID }
func (g gabinetRot) statePath() string     { return gabinetPath(g.s, g.rot.ID) }
func (g gabinetRot) busy() bool            { return g.s.windTurnBusy("rotllana", g.rot.ID) }
func (g gabinetRot) audience() string      { return "" }
func (g gabinetRot) winds() []companion.Wind {
	return mustWinds(g.s)
}

func (g gabinetRot) begin() (context.Context, func()) {
	return g.s.beginWindTurn("rotllana", g.rot.ID, context.Background())
}

func (g gabinetRot) history() []llm.Message {
	hist := rotllanaHistory(g.s, g.rot.ID)
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	return append([]llm.Message(nil), hist.messages...)
}

// say afegeix un missatge al fil (de la persona o d'algú de l'equip).
func (g gabinetRot) say(kind string, who companion.Wind, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	m := llm.Message{Role: "user", Content: text, Ts: time.Now().Unix()}
	if kind != "user" {
		m = llm.Message{Role: "assistant", Content: who.Name + ": " + text, SpeakerID: who.ID, SpeakerName: who.Name, Ts: time.Now().Unix(), Kind: kind}
	}
	hist := rotllanaHistory(g.s, g.rot.ID)
	hist.mu.Lock()
	defer hist.mu.Unlock()
	next := append(append([]llm.Message(nil), hist.messages...), m)
	if err := saveRotllanaHistory(g.s, g.rot.ID, next); err != nil {
		return err
	}
	hist.messages = podaHistorialVent(next)
	hist.gen++
	return nil
}

func (g gabinetRot) workerSystem(wind companion.Wind, real bool, team string) string {
	s := g.s
	system := companion.RotllanaSystem(wind, team, s.personalMemory(), s.windUserName()) + s.windRulesBrief() + windNowBrief() + s.windServerBrief() + s.windConnectionsBrief()
	if real {
		system += windTradeBrief(wind) + s.windKnowledgeBrief(wind.ID) + s.windMemorySystem(wind.ID) + s.windSkillsSystem(wind.ID)
	}
	return system
}

func (g gabinetRot) workerTools(wk gabinetWorker) string {
	if !wk.Acts {
		return " You only read and search in this part: do not create or change files."
	}
	wsp, _ := g.s.ventWorkspace()
	return windCodeBrief + windProjectesBrief(wsp)
}

func (g gabinetRot) workerLoop(ctx context.Context, wk gabinetWorker, wind companion.Wind, real bool, brief string, emit func(kind, text string)) (exploracio, error) {
	s := g.s
	ctx = withWindWorkspaceScope(s.interactiveWindCtx(s.withWindSteerKey(ctx, "rotllana", g.rot.ID)), g.rot.Workspace)
	if !wk.Acts {
		ctx = s.readOnlyWindCtx(ctx)
	}
	if real {
		ctx = agentSkills(ctx, s, wind.ID)
	}
	return gabinetWorkerLoop(s, ctx, brief, emit)
}

// gabinetWindsBrief és la llista de vents que el cap pot fer treballar.
func gabinetWindsBrief(th gabinetThread) string {
	var b strings.Builder
	for _, w := range th.winds() {
		fmt.Fprintf(&b, "- %s: %s\n", w.ID, oneLine(w.Role, 80))
	}
	if b.Len() == 0 {
		return "- none\n"
	}
	return b.String()
}
