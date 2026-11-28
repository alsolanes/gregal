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
		sent := windTurnMessagesAt("SYS", history, msg, start)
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
