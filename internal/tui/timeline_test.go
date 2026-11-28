package tui

import (
	"strings"
	"testing"
)

func TestQueueEsPotEditar(t *testing.T) {
	m := planTestModel(t)
	m.queued = []string{"primera", "segona", "tercera"}
	mod, _ := m.runCommand("/queue rm 2")
	m = mod.(Model)
	if strings.Join(m.queued, ",") != "primera,tercera" {
		t.Fatalf("/queue rm no ha tret la fila: %q", m.queued)
	}
	mod, _ = m.runCommand("/queue clear")
	if len(mod.(Model).queued) != 0 {
		t.Fatal("/queue clear no ha buidat la cua")
	}
}

func TestTimelineRoundTripDeSessio(t *testing.T) {
	in := []timelineEvent{{name: "read", args: `{"path":"a.go"}`, output: "ok", done: true}, {name: "bash", failed: true, done: true}}
	out := timelineFromSession(timelineToSession(in))
	if len(out) != 2 || out[0].output != "ok" || !out[1].failed {
		t.Fatalf("round trip=%+v", out)
	}
}
