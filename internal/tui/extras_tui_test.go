package tui

import (
	"testing"
)

// /btw amb el torn en marxa no s'encua: es respon al marge.
func TestBtwWhileBusyIsNotQueued(t *testing.T) {
	m := planTestModel(t)
	m.busy = true
	mod, cmd := m.btwCmd("what now?")
	if cmd == nil || len(mod.(Model).queued) != 0 {
		t.Fatalf("btw must answer on the side (cmd=%v queued=%v)", cmd != nil, mod.(Model).queued)
	}
	if out := m.agentsList(); out == "" {
		t.Fatal("agents list must say something")
	}
}
