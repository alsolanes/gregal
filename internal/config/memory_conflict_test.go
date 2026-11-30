package config

import (
	"testing"
)

func TestResolveConflict(t *testing.T) {
	mk := func() (MemoryDoc, string, string) {
		var d MemoryDoc
		old := d.AddRecord(NewRecord("convencio", "Use tabs for indentation")).Record
		p := d.AddConflict(NewRecord("", "Use spaces for indentation"), old.ID).Record
		return d, old.ID, p.ID
	}
	d, oldID, pID := mk()
	if p, _ := d.Find(pID); p.Type != TipusConvencio || p.Active() {
		t.Fatalf("pending=%+v", p)
	}
	if r, ok := d.ResolveConflict(pID, KeepNew); !ok || r.ID != oldID || r.Text != "Use spaces for indentation" || len(d.Records) != 1 {
		t.Fatalf("keep new: %+v %+v", r, d.Records)
	}
	d, oldID, _ = mk()
	// Amb l'id del record vell també es troba la proposta.
	if r, ok := d.ResolveConflict(oldID, KeepOld); !ok || r.Text != "Use tabs for indentation" || len(d.Records) != 1 {
		t.Fatalf("keep old: %+v %+v", r, d.Records)
	}
	d, _, pID = mk()
	if _, ok := d.ResolveConflict(pID, KeepBoth); !ok || len(d.Records) != 2 || !d.Records[1].Active() {
		t.Fatalf("keep both: %+v", d.Records)
	}
	d, oldID, pID = mk()
	d.RemoveRecord(oldID)
	if p, _ := d.Find(pID); !p.Active() {
		t.Fatalf("forgetting the old record leaves the new one as a fact: %+v", p)
	}
}
