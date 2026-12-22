package web

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestRotllanaRequestedDebateReadsPreviousVoice(t *testing.T) {
	s, id := rotllanaStreamFixture(t, nil, func(_ context.Context, msgs []llm.Message) (string, error) {
		if !isJointAnswer(msgs) {
			return "", errors.New("unexpected fallback")
		}
		return "Anem pel camí curt.", nil
	})
	var voices []string
	rotllanaVoiceLoopStream = func(_ *Server, ctx context.Context, brief string, emit func(string, string), _ ...*routedRole) (exploracio, error) {
		who := voiceOf(brief)
		voices = append(voices, who)
		if scope, _ := ctx.Value(interactiveWindKey{}).(windTurnScope); scope.mode != "inspect" {
			t.Errorf("debate cannot write: %s", scope.mode)
		}
		text := "Camí curt per la fita R47."
		if who == "Xaloc" {
			if !strings.Contains(brief, "fita R47") {
				t.Error("second speaker did not receive the first proposal")
			}
			text = "La fita és abans del pont."
		}
		return exploracio{text: text}, nil
	}
	raw := postRotllanaStream(s, id, "debateu quina ruta ens convé?")
	if strings.Join(voices, ",") != "Tramuntana,Xaloc" || !strings.Contains(raw, "Anem pel camí curt.") {
		t.Fatalf("voices=%v stream=%s", voices, raw)
	}
}
