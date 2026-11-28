package web

import (
	"testing"
)

// POST /api/retro/rewrite: canvia el to i reescriu els missatges d'agent
// amb el model; els de l'usuari no es toquen.
func TestRetroRewriteRegeneratesTexts(t *testing.T) {
	fake := &retroFake{}
	s := retroTestServer(t, fake)

	c := retroChannelFrom(t, retroPost(t, s, "/api/retro/start", `{}`))
	before := map[string]string{}
	for _, m := range c.Messages {
		before[m.ID] = m.Text
	}
	if len(before) == 0 {
		t.Fatal("el canal de prova no té missatges")
	}

	rec := retroPost(t, s, "/api/retro/rewrite", `{"key":"`+c.Key+`","persona":"sarcastic"}`)
	out := retroChannelFrom(t, rec)
	if out.Persona != "sarcastic" {
		t.Fatalf("persona no aplicada: %q", out.Persona)
	}
	changed, kept := 0, 0
	for _, m := range out.Messages {
		old, ok := before[m.ID]
		if !ok {
			t.Fatalf("missatge nou %s: la reescriptura no pot afegir ni treure", m.ID)
		}
		if m.Author == "user" || m.Author == "system" {
			if m.Text != old {
				t.Errorf("missatge %s (%s) tocat: només es reescriuen veus d'agent", m.ID, m.Author)
			}
			kept++
			continue
		}
		if m.Text == old {
			t.Errorf("missatge %s d'agent sense reescriure", m.ID)
		} else {
			changed++
		}
		if len(m.Receipts) == 0 && len(c.Messages[0].Receipts) > 0 {
			t.Errorf("missatge %s ha perdut els receipts", m.ID)
		}
	}
	if changed == 0 {
		t.Error("cap missatge d'agent reescrit")
	}
	_ = kept
}
