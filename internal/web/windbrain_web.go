package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// El cervell del vent dins el servidor: sap on viu l'estat de l'usuari.

// windStateDir és el directori d'estat dels vents d'aquesta sessió: el de
// l'usuari si n'hi ha, o el compartit del config (mode local).
func (s *Server) windStateDir() string {
	if s.user != nil && !s.user.Tothom {
		return userStateDir(s.cfgPath, s.user.Name)
	}
	return s.goalDir
}

// windBrain torna el que el vent ja sap ("" si encara res).
func (s *Server) windBrain(windID string) string {
	return companion.LoadWindBrain(s.windStateDir(), windID)
}

// Keep raw Markdown available to the editor. A conversation between two
// scheduler ticks must never see a forecast after its deadline.
func (s *Server) currentBrain(id string) string {
	raw := s.windBrain(id)
	if raw == "" || !validWindSkillName(id) {
		return ""
	}
	marks := s.shelfMarks(id)
	now := time.Now().Unix()
	lines := shelfLines(raw)
	var kept []string
	for _, line := range lines {
		m := marks[respHash(id, "", line)]
		if m.usable(now) && (m.Pinned || !shortPrediction(shelfNote{Text: line}) || m.Kind == "temporary") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}
func (s *Server) shelfMarks(id string) map[string]shelfMark {
	var d struct{ Marks map[string]shelfMark }
	if data, err := os.ReadFile(s.shelfPath(id)); err == nil {
		_ = json.Unmarshal(data, &d)
	}
	return d.Marks
}
func (m shelfMark) usable(now int64) bool {
	if m.Pinned {
		return true
	}
	if m.Kind == "temporary" || m.Kind == "watch" {
		return m.Due > now
	}
	return m.Kind != "conflict"
}

const (
	windKnowledgeSkill  = "knowledge"
	windKnowledgeInline = 2000
)

// windKnowledgeBrief posa al prompt un coneixement curt. Si és llarg, només
// diu que hi és: el vent l'obre amb l'eina `skill` quan li cal, en comptes de
// rellegir desenes de fets que no tenen res a veure amb el missatge.
func (s *Server) windKnowledgeBrief(windID string) string {
	brain := strings.TrimSpace(s.currentBrain(windID))
	if len(brain) <= windKnowledgeInline {
		return companion.WindBrainSystem(brain)
	}
	return "\n\nYOUR SAVED TOPIC NOTES: past facts, possibly outdated. Only when they would help, open them with the skill tool (name \"" + windKnowledgeSkill + "\")."
}

// windKnowledgeTool respon la crida que obre aquestes notes.
func (s *Server) windKnowledgeTool(ctx context.Context, name, args string) (string, bool) {
	var a struct{ Name, Action string }
	if name != "skill" || json.Unmarshal([]byte(args), &a) != nil || (strings.EqualFold(a.Action, "save") || strings.EqualFold(a.Action, "search")) {
		return "", false
	}
	if a.Name == "saved-profile" && (a.Action == "" || strings.EqualFold(a.Action, "read")) {
		menu, ok := ctx.Value(windChatMenuKey{}).(windChatMenu)
		if !ok || menu.windID == "" || menu.windID != s.windOfTurn(ctx) {
			return "", false
		}
		var out strings.Builder
		out.WriteString("Saved background, oldest first within each source:\n")
		for _, fact := range s.chatProfile(menu.windID) {
			out.WriteString(fact.source + ": " + fact.text + "\n")
		}
		return out.String(), true
	}
	if a.Name != windKnowledgeSkill {
		return "", false
	}
	brain := s.currentBrain(s.windOfTurn(ctx))
	return brain, brain != ""
}

// windOfTurn torna l'id del vent que fa aquest torn ("" si no n'és cap).
func (s *Server) windOfTurn(ctx context.Context) string {
	for _, dir := range agent.SkillsDirsOf(ctx) {
		if id := filepath.Base(dir); dir == s.windSkillsDir(id) {
			return id
		}
	}
	return ""
}

// backgroundModelCtx prepara una crida de fons del vent (memòria,
// coneixement, foto): sense raonar, que per triar dues línies no cal (amb
// Qwen a halogen, 1.000-1.500 tokens de pensament contra 2-300), i marcada
// com a lateral perquè a llama.cpp no ocupi el slot de la conversa.
func backgroundModelCtx(ctx context.Context) context.Context {
	return llm.WithSideCall(llm.WithThink(ctx, "no"))
}

// windLearnLoop és la via d'extracció; els tests la substitueixen.
var windLearnLoop = func(s *Server, ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, msgs []llm.Message) (string, error) {
	out, _, err := client.ChatFO(ctx, cfg.PrimTarget(p, role), cfg.FallbackTarget(role), msgs, role.Temperature, role.MaxTokens, nil)
	return out, err
}
