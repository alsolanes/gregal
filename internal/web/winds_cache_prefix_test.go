package web

import (
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

// El que s'envia en un torn és, sencer, l'inici del que s'envia al següent:
// el missatge de l'usuari torna amb la mateixa hora i l'historial no llisca
// un torn cada vegada.
func TestWindTurnPrefixIsStableAcrossTurns(t *testing.T) {
	windTurnsAnchorMu.Lock()
	windTurnsAnchors = map[string]time.Time{}
	windTurnsAnchorMu.Unlock()
	base := time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC)
	var history []llm.Message
	var prev []llm.Message
	breaks := 0
	for turn := 0; turn < 30; turn++ {
		start := base.Add(time.Duration(turn) * 3 * time.Minute)
		msg := "pregunta " + strings.Repeat("p", 300) + " " + string(rune('a'+turn%26))
		sent := windTurnMessagesAt("SYS", history, msg, start, 0)
		if prev != nil {
			// Tot el que es va enviar al torn anterior, excepte la resposta que
			// encara no hi era, ha de ser el principi d'aquest.
			if !messagesPrefix(prev, sent) {
				breaks++
			}
		}
		history = append(history,
			llm.Message{Role: "user", Content: msg, Ts: start.Unix()},
			llm.Message{Role: "assistant", Content: "resposta " + strings.Repeat("r", 1500)})
		prev = sent
	}
	t.Logf("trencaments del prefix en 30 torns: %d", breaks)
	// Sense el retall per blocs, a partir del torn ~8 es trencava a cada torn.
	if breaks > 6 {
		t.Fatalf("el prefix s'ha trencat %d cops en 30 torns", breaks)
	}
}

func messagesPrefix(a, b []llm.Message) bool {
	if len(a) > len(b) {
		return false
	}
	for i := range a {
		if a[i].Role != b[i].Role || a[i].Content != b[i].Content {
			return false
		}
	}
	return true
}

// El que canvia d'una conversa a l'altra va al primer missatge de l'usuari:
// el system (i les eines, que van després) és igual encara que el vent hagi
// après alguna cosa, i dins la conversa el prefix continua sent el mateix.
func TestWindContextLeavesTheSystemStable(t *testing.T) {
	blocks := []promptBlock{{"base", "BASE"}, {"code", " CODE"}, {"projects", "\n\nPROJECTS FOLDER: /p"}, {"memory", "\n\nMEMORY: a"}, {"lessons", "\n\nLESSONS: b"}}
	sys, ctx := splitWindContext(blocks)
	if got := joinPromptBlocks(sys); got != "BASE CODE" {
		t.Fatalf("system: %q", got)
	}
	if ctx != "PROJECTS FOLDER: /p\n\nMEMORY: a\n\nLESSONS: b" {
		t.Fatalf("context: %q", ctx)
	}
	start := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	history := []llm.Message{{Role: "user", Content: "fes una web", Ts: start.Unix()}, {Role: "assistant", Content: "feta"}}
	first := windTurnMessagesCtx("BASE CODE", ctx, nil, "fes una web", start, 0)
	second := windTurnMessagesCtx("BASE CODE", ctx, history, "canvia el color", start.Add(time.Minute), 0)
	if first[0].Content != "BASE CODE" || !strings.HasPrefix(first[1].Content, windContextOpen+ctx+windContextClose+"fes una web") {
		t.Fatalf("primer torn: %#v", first)
	}
	if !messagesPrefix(first, second) || strings.Contains(second[3].Content, "MEMORY") {
		t.Fatalf("segon torn: %#v", second)
	}
	if history[0].Content != "fes una web" {
		t.Fatalf("l'historial desat ha canviat: %q", history[0].Content)
	}
}
