package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/ownership"
	"gregal/internal/profile"
)

// Ownership (funció 3 del pla d'equip): l'eina decide porta les
// bifurcacions de disseny a la persona abans del codi i en deixa un ADR a
// .gregal/decisions. Fa servir el mateix camí que question (OrdrePregunta),
// així el TUI, la web, el headless i Telegram la reben sense canvis; el
// motor interpreta la resposta i escriu la decisió.

// decideToolSpec és l'eina decide.
func decideToolSpec() llm.ToolSpec {
	str := map[string]any{"type": "string"}
	return llm.ToolSpec{Name: "decide",
		Description: "Ask the user to make a design decision BEFORE you write the code that commits to it (data model, library, architecture, security or performance trade-off). Give 2-4 options, each with its trade-off, and the one you recommend. The user picks one and gives a one-line reason; the decision is recorded as an ADR in .gregal/decisions. Choose reversible implementation details yourself, including sample data and layout in prototypes. Never ask again for a decision already made or delegated to you. If nobody can answer (non-interactive run), the recommended option is followed provisionally and a call is left for the user.",
		Parameters: map[string]any{"type": "object", "properties": map[string]any{
			"question": str,
			"context":  str,
			"options": map[string]any{"type": "array", "minItems": 2, "maxItems": 4, "items": map[string]any{"type": "object", "properties": map[string]any{
				"label": str, "tradeoff": str,
			}, "required": []string{"label", "tradeoff"}}},
			"recommended": str,
			"files":       map[string]any{"type": "array", "items": str},
		}, "required": []string{"question", "options", "recommended"}}}
}

// ownershipRules s'afegeix al system prompt quan l'ownership no és off.
const ownershipRules = `OWNERSHIP RULES (the user must stay the main developer and be able to defend every part of the project)
- Before writing code that commits to a design choice the user would have to defend (data model, library or dependency, architecture, security or performance trade-off), call the decide tool with 2-4 options, their trade-offs and your recommendation. Wait for the answer and follow it.
- Never call decide for trivial, reversible or stylistic choices (names, formatting, small refactors), nor for anything the user already decided in this conversation or in .gregal/decisions.
- If the user delegated a decision, follow that instruction. Do not interrupt a prototype to select sample values or a reversible use of the existing platform toolkit. Explain meaningful assumptions at handoff. This does not grant tool permissions.
- At most a few decide calls per task: group related choices into one decision.`

// OwnershipRules és el bloc de regles d'ownership per a un nivell i un mode
// ("" si no toca: nivell off o modes que no escriuen codi).
func OwnershipRules(level, mode string) string {
	if level == "off" {
		return ""
	}
	switch mode {
	case ModeChat, ModeInspect:
		return ""
	}
	return ownershipRules
}

// AmbOwnership afegeix les regles d'ownership al system prompt (abans de la
// directiva d'idioma, que el tanca).
func AmbOwnership(prompt string, cfg *config.Config, mode string) string {
	if cfg == nil {
		return prompt
	}
	return AmbContext(prompt, OwnershipRules(cfg.Team.Ownership.OwnershipLevel(), mode))
}

// SideChat adapta una crida lateral al model a ownership.Chat.
func SideChat(client *llm.Client, cfg *config.Config, p config.Provider, r config.Role) ownership.Chat {
	return func(ctx context.Context, system, user string) (string, error) {
		return sideCall(ctx, client, cfg, p, r, []llm.Message{
			{Role: "system", Content: sideSystem(system, cfg)},
			{Role: "user", Content: user},
		})
	}
}

// esDecisio diu si una crida és l'eina decide.
func esDecisio(c llm.ToolCall) bool { return c.Function.Name == "decide" }

func indexDecisio(calls []llm.ToolCall) int {
	for i, c := range calls {
		if esDecisio(c) {
			return i
		}
	}
	return -1
}

// decisioPendent: la persona ha triat però sense raó; se li ha tornat a
// preguntar per què.
type decisioPendent struct {
	call   llm.ToolCall
	d      ownership.Decision
	chosen string
}

// ownershipDataDir és on viu el registre de crides (les proves el canvien
// amb GREGAL_DATA_DIR).
var ownershipDataDir = profile.DataDir

// Prefixos amb què les interfícies retornen la resposta d'una pregunta
// (tui/claude.go i web/motor_web.go).
const (
	prefixTriat  = "L'usuari ha triat: "
	prefixLliure = "Resposta lliure de l'usuari: "
)

// senseResposta: ningú no ha pogut o volgut respondre (headless, Telegram,
// temps esgotat, Esc).
func senseResposta(r string) bool {
	r = strings.TrimSpace(r)
	return r == "" || strings.Contains(r, PreguntaSenseUI) || strings.HasPrefix(r, "L'usuari no ha respost") ||
		strings.HasPrefix(r, "PREGUNTA IL·LEGIBLE")
}

const opcioSenseRao = "Sense raó (ho deixo per després)"

// validaPreguntaODecisio valida els arguments d'una pregunta o, si és
// decide, els d'una decisió (2-4 opcions).
func validaPreguntaODecisio(c llm.ToolCall) error {
	if esDecisio(c) {
		_, err := ownership.ParseDecision(c.Function.Arguments)
		return err
	}
	return ValidaPregunta(c.Function.Arguments)
}

// resolDecisio interpreta la resposta a decide. Torna la crida a la qual
// va el resultat (la decide original), el text per al model i si cal
// tornar a preguntar (llavors t.pregunta ja és el «per què?»).
func (t *Torn) resolDecisio(q llm.ToolCall, resposta string) (llm.ToolCall, string, bool) {
	if p := t.decisio; p != nil {
		// Resposta a «per què?».
		t.decisio = nil
		reason := ""
		if !senseResposta(resposta) {
			r := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(resposta), prefixLliure), prefixTriat))
			if !strings.HasPrefix(r, opcioSenseRao) {
				reason = r
			}
		}
		return p.call, t.escriuDecisio(p.call, p.d, p.chosen, reason), false
	}
	d, err := ownership.ParseDecision(q.Function.Arguments)
	if err != nil {
		return q, "MALFORMED DECISION: " + err.Error(), false
	}
	if senseResposta(resposta) {
		return q, t.decisioProvisional(d), false
	}
	resposta = strings.TrimSpace(resposta)
	var chosen, reason string
	switch {
	case strings.HasPrefix(resposta, prefixTriat):
		// Una opció triada de la llista: el que hi ha darrere és la
		// descripció de l'opció, no una raó.
		pick := strings.TrimPrefix(resposta, prefixTriat)
		for _, o := range d.Options {
			if strings.HasPrefix(strings.ToLower(pick), strings.ToLower(o.Label)) {
				chosen = o.Label
				break
			}
		}
		if chosen == "" {
			chosen, _, _ = d.MatchAnswer(pick)
		}
		if chosen == "" {
			chosen = strings.TrimSpace(pick)
		}
	default:
		text := strings.TrimSpace(strings.TrimPrefix(resposta, prefixLliure))
		var ok bool
		chosen, reason, ok = d.MatchAnswer(text)
		if !ok {
			// Una opció pròpia de la persona: el text ja diu què i per què.
			chosen, reason = oneLineClip(text, 120), text
		}
	}
	if strings.TrimSpace(reason) == "" {
		// La raó és el que permet defensar la decisió: es demana un cop.
		t.decisio = &decisioPendent{call: q, d: d, chosen: chosen}
		args, _ := json.Marshal(map[string]any{
			"question": fmt.Sprintf("Per què «%s»? Escriu la raó en una línia: és el que et permetrà defensar la decisió.", chosen),
			"options":  []map[string]string{{"label": opcioSenseRao}},
		})
		nova := llm.ToolCall{ID: q.ID + "-rao", Type: q.Type}
		nova.Function.Name = "decide"
		nova.Function.Arguments = string(args)
		t.pregunta = &nova
		return q, "", true
	}
	return q, t.escriuDecisio(q, d, chosen, reason), false
}

// escriuDecisio desa l'ADR i torna el text per al model.
func (t *Torn) escriuDecisio(q llm.ToolCall, d ownership.Decision, chosen, reason string) string {
	d.Chosen, d.Reason = chosen, reason
	if d.Reason == "" {
		d.Reason = "(no donada)"
	}
	dir := t.dirTorn()
	d.By = ownership.WhoAmI(dir)
	where := ""
	if dir != "" {
		if path, err := ownership.WriteADR(dir, d); err == nil {
			where = " (" + relTo(dir, path) + ")"
		} else {
			where = " (could not record the ADR: " + err.Error() + ")"
		}
	}
	out := fmt.Sprintf("DECISION RECORDED%s: the user chose «%s».", where, chosen)
	if reason != "" {
		out += fmt.Sprintf(" Reason: %s.", reason)
	} else {
		out += " No reason given."
	}
	return out + " Follow this decision. If something you find later contradicts it, call decide again instead of silently changing course."
}

// decisioProvisional: ningú no pot decidir ara. No es bloqueja: s'obre una
// crida, se segueix la recomanada i l'ADR queda provisional.
func (t *Torn) decisioProvisional(d ownership.Decision) string {
	dir := t.dirTorn()
	if dir == "" {
		return fmt.Sprintf("NOBODY CAN DECIDE NOW: proceed with the recommended option «%s» and state in your final answer that this decision is provisional.", d.Recommended)
	}
	path, id, err := ownership.Provisional(dir, ownershipDataDir(), d)
	if err != nil {
		return fmt.Sprintf("NOBODY CAN DECIDE NOW: proceed with the recommended option «%s» (the ADR could not be written: %v) and state in your final answer that this decision is provisional.", d.Recommended, err)
	}
	return fmt.Sprintf("NOBODY CAN DECIDE NOW: proceed with the recommended option «%s». It is recorded as PROVISIONAL in %s and call %s is open for the user. Say in your final answer that this decision is provisional and pending the user.", d.Recommended, relTo(dir, path), id)
}

// decideSenseNingu resol una crida decide en mode autònom, sense passar per
// la UI.
func (t *Torn) decideSenseNingu(c llm.ToolCall) []Event {
	evs := []Event{{Tipus: EvCrida, Eina: c.Function.Name, EinaArgs: c.Function.Arguments, ID: c.ID}}
	d, err := ownership.ParseDecision(c.Function.Arguments)
	text := ""
	if err != nil {
		text = "MALFORMED DECISION: " + err.Error() + ". Call decide again with a question, 2-4 options with trade-offs and the recommended one."
	} else {
		text = t.decisioProvisional(d)
	}
	t.Hist = append(t.Hist, ToolMsg(c, text))
	return append(evs, Event{Tipus: EvResultat, Eina: c.Function.Name, Text: text, Fallada: err != nil, ID: c.ID})
}

func relTo(dir, path string) string {
	if r, err := filepath.Rel(dir, path); err == nil {
		return filepath.ToSlash(r)
	}
	return path
}

func oneLineClip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
