package agent

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// Vist amb el model real: el torn s'acaba i el que arriba a la pantalla és
// l'XML d'una crida que el client no ha reconegut com a tal.
func TestTreuLaCridaDEinaEscritaComAText(t *testing.T) {
	cru := "El PATH no s'ha afegit bé a la subshell. Ho refaig i creo el `go.mod`.\n\n" +
		"<tool_call>\n<function=write>\n<parameter=path>\n/tmp/x/go.mod\n</parameter>\n" +
		"<parameter=content>\nmodule notes\n</parameter>\n</function>\n</tool_call>"
	net, hiEra := SenseEinaText(cru)
	if !hiEra {
		t.Fatal("no ha vist la crida escrita com a text")
	}
	if strings.Contains(net, "<tool_call") || strings.Contains(net, "<function") || strings.Contains(net, "parameter") {
		t.Errorf("queda XML al text:\n%s", net)
	}
	// La frase d'abans sí que val la pena ensenyar-la.
	if !strings.Contains(net, "Ho refaig") {
		t.Errorf("s'ha menjat el text de debò:\n%s", net)
	}
}

// The server could not parse the arguments and sent the call as text: the turn
// ended there, halfway through the work, with this on the screen.
func TestMistralCallWithBrokenArgumentsIsNotTheAnswer(t *testing.T) {
	net, found := SenseEinaText("One last adjustment to the grid.[TOOL_CALLS]patch[ARGS]{\"edits\": [{\"old: \".a\"}]}")
	if !found || net != "One last adjustment to the grid." {
		t.Fatalf("found=%v text=%q", found, net)
	}
}

// The Vents chat runs on Loop: a broken call is asked for again, a bounded
// number of times, and its markup never reaches the person.
func TestLoopAsksAgainForACallWrittenAsText(t *testing.T) {
	const broken = `Last fix.[TOOL_CALLS]patch[ARGS]{"edits": [{"old: ".a"}]}`
	for _, tc := range []struct {
		name         string
		replies      []string
		want         string
		steps        int
		wantsPartial bool
	}{
		{"recovers", []string{broken, "Done."}, "Done.", 2, false},
		{"gives up", []string{broken, broken, broken, "What was done."}, "What was done.", 4, true},
	} {
		steps := 0
		l := &Loop{MaxSteps: 9, Step: func(_ context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			steps++
			return tc.replies[steps-1], nil, nil
		}}
		out, _, err := l.Run(t.Context(), "Fix the grid")
		if err != nil || out != tc.want || steps != tc.steps || l.Parcial != tc.wantsPartial {
			t.Errorf("%s: out=%q steps=%d partial=%v err=%v", tc.name, out, steps, l.Parcial, err)
		}
	}
}
