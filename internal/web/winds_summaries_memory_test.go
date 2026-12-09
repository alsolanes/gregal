package web

import "testing"

// L'avís «Ho recordaré» arriba just després de la resposta: el resum de la
// conversa (Xats, «Què ha fet l'equip») ha de dir la resposta, no la memòria.
func TestSummaryOfSkipsTheMemoryNotice(t *testing.T) {
	history := []map[string]any{
		{"from": "user", "text": "Quins concerts hi ha dissabte?", "ts": int64(10)},
		{"from": "pet", "text": "N'he trobat tres a Girona.", "ts": int64(20)},
		{"from": "pet", "kind": memoryKind, "text": "Li agrada el jazz", "ts": int64(30)},
	}
	got := summaryOf("wind:xaloc", history)
	if got.Text != "N'he trobat tres a Girona." || got.Ts != 20 || got.From != "pet" {
		t.Fatalf("resum: %+v", got)
	}
	if got.Count != 3 {
		t.Fatalf("el compte continua sent el de tots els missatges: %d", got.Count)
	}
}
