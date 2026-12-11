package web

import (
	"testing"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// El Desat recull tots els fils propis d'un vent, no només l'actiu: una
// «Nova conversa» no fa desaparèixer el que es va fer als fils anteriors.
func TestSavedScansEveryWindThread(t *testing.T) {
	s, _ := companionTestServer(t)
	w, err := s.winds.Save(companion.Wind{Name: "Desatfils"})
	if err != nil {
		t.Fatal(err)
	}
	vell := "company-" + w.ID
	nou := "company-" + w.ID + "-s1700000000000000000"
	// El directori de converses és compartit entre proves: res de la memòria
	// d'abans ha de tapar el que es desa aquí.
	for _, name := range []string{vell, nou} {
		windHistories.Delete(historyKey(s, "wind", name))
	}
	t.Cleanup(func() {
		for _, name := range []string{vell, nou} {
			windHistories.Delete(historyKey(s, "wind", name))
		}
		windSessionsMu.Lock()
		delete(s.windActiveSession, s.windSessionKey(w.ID))
		windSessionsMu.Unlock()
	})
	fils := map[string]string{
		vell: "Aquí tens la font: [Informe antic](https://example.com/antic)",
		nou:  "I aquí la nova: [Informe nou](https://example.com/nou)",
	}
	for name, text := range fils {
		msgs := []llm.Message{
			{Role: "user", Content: "busca-ho"},
			{Role: "assistant", Content: text, Ts: 1700000000},
		}
		if err := saveWindHistoryTo(s, w, name, msgs); err != nil {
			t.Fatal(err)
		}
	}
	for _, actiu := range []string{nou, vell} {
		windSessionsMu.Lock()
		s.windActiveSession[s.windSessionKey(w.ID)] = actiu
		windSessionsMu.Unlock()
		for _, only := range []string{"", w.ID} {
			items, err := s.collectSaved(only)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, it := range items {
				if it.Wind == w.ID {
					got[it.URL] = true
				}
			}
			for _, u := range []string{"https://example.com/antic", "https://example.com/nou"} {
				if !got[u] {
					t.Fatalf("actiu %s, wind=%q: falta %s al Desat: %+v", actiu, only, u, items)
				}
			}
		}
	}
}
