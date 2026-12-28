package agent

import "testing"

func TestInvestigationEvidence(t *testing.T) {
	if got := ScoutFocuses("Compare 25/12 and 10/11 with 2026/12/02"); len(got) != 0 {
		t.Fatal(got)
	}
	if len(ScoutFocuses("Compare src/a and pkg/b")) != 2 {
		t.Fatal("missing source paths")
	}
	var w evidenceWindow
	call := func(s string) bool { return w.observe([]Execucio{{Call: cridaProva("r", "read", "{}"), Sortida: s}}) }
	call("ERROR: timeout")
	if w.canExtend(0) {
		t.Fatal("failed search")
	}
	call("found")
	if !w.canExtend(0) {
		t.Fatal("new evidence")
	}
	w.resetChunk()
	call("found")
	call("found")
	if !call("found") || w.canExtend(1) {
		t.Fatal("repeated observation")
	}
	call("another hit")
	if w.canExtend(1) {
		t.Fatal("unbounded discovery")
	}
	w.observe([]Execucio{{Sortida: "edited", Diff: "change"}})
	if !w.canExtend(1) {
		t.Fatal("diff ignored")
	}
}

func TestEvidenceWindowMotor(t *testing.T) {
	tn := tornProva(ModeCode, 10)
	tn.RepExecucions([]Execucio{{Call: cridaProva("1", "read", "{}"), Sortida: "file one"}})
	evs := tn.RepAmpliacio("Located the handler. Checking its callers.\nCONTINUE 3", nil)
	if len(evs) != 2 || evs[1].Text != "Located the handler. Checking its callers." {
		t.Fatal(evs)
	}
	tn.RepExecucions([]Execucio{{Call: cridaProva("2", "read", "{}"), Sortida: "file two"}})
	if tn.potAmpliar() {
		t.Fatal("search alone unlocked another extension")
	}
	tn.RepExecucions([]Execucio{{Call: cridaProva("3", "edit", "{}"), Sortida: "done", Diff: "+fix"}})
	if !tn.potAmpliar() {
		t.Fatal("new edit did not unlock extension")
	}
}
