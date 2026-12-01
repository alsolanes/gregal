package web

import (
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

// El system d'un torn de vent va abans de tot l'historial: si canvia entre
// torns, el proveïdor torna a processar la conversa sencera. A les mètriques
// reals, la primera crida de cada torn només treia un 10% de la memòria cau,
// perquè hi havia la memòria de la persona (que s'aprèn després de cada
// torn), el resum de la sessió de codi, el tram del dia i l'idioma del
// missatge al mig del system.
func TestWindSystemIsStableAcrossTurnsOfAConversation(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Marinada","role":"cuina"}`)
	wind, ok := s.winds.ByID("marinada")
	if !ok {
		t.Fatal("no s'ha creat el vent")
	}
	if err := s.rememberPersonal("Li agrada el peix blau"); err != nil {
		t.Fatal(err)
	}
	first := "Què puc fer per sopar aquesta nit amb el que tinc a la nevera?"
	sys1 := windChatSystemPrompt(s, wind, first, nil)

	// Entre torn i torn: la memòria de fons aprèn un fet, la persona treballa
	// al xat de codi i el missatge següent és massa curt per saber-ne l'idioma.
	if err := s.rememberPersonal("Li agrada la cuina de mercat"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.convo = append(s.convo, llm.Message{Role: "user", Content: "arregla el test de la cua"}, llm.Message{Role: "assistant", Content: "fet"})
	s.mu.Unlock()
	previous := []llm.Message{
		{Role: "user", Content: first, Ts: time.Now().Unix()},
		{Role: "assistant", Content: "Una truita de patates i una amanida."},
	}
	sys2 := windChatSystemPrompt(s, wind, "ok", previous)
	if sys1 != sys2 {
		n := 0
		for n < len(sys1) && n < len(sys2) && sys1[n] == sys2[n] {
			n++
		}
		t.Fatalf("el system ha canviat entre torns al caràcter %d de %d:\n…%s", n, len(sys1), sys2[max(0, n-80):min(len(sys2), n+80)])
	}
	for _, volatile := range []string{"morning", "afternoon", "evening", "LANGUAGE: the user's last message"} {
		if strings.Contains(sys1, volatile) {
			t.Fatalf("el system porta una part que canvia d'un torn a l'altre: %q", volatile)
		}
	}

	// Una edició de la persona (una nota esborrada) sí que s'ha de notar.
	if _, err := s.forgetPersonal("peix blau"); err != nil {
		t.Fatal(err)
	}
	if sys3 := windChatSystemPrompt(s, wind, "i per postres?", previous); strings.Contains(sys3, "peix blau") {
		t.Fatal("una nota esborrada no pot quedar congelada al system")
	}
}
