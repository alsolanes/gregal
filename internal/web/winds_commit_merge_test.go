package web

import (
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

func windThreadTexts(s *Server, id string) []string {
	hist := windHistory(s, id)
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	var out []string
	for _, m := range hist.messages {
		out = append(out, m.Role+":"+m.Content)
	}
	return out
}

func hasText(list []string, want string) bool {
	for _, t := range list {
		if t == want {
			return true
		}
	}
	return false
}

// Un torn pot durar minuts. El que entra al fil mentrestant (un recordatori
// que es dispara, una nota que s'hi afegeix) no ho ha d'esborrar el desat del
// torn, i el torn tampoc s'ha de perdre perquè algú altre hi hagi escrit.
func TestCommitWindTurnKeepsWhatArrivedMeanwhile(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	w := companion.Wind{ID: "xaloc", Name: "Xaloc"}
	hist := windHistory(s, w.ID)
	if err := s.appendWindThread(w, hist,
		llm.Message{Role: "user", Content: "hola", Ts: 1},
		llm.Message{Role: "assistant", Content: "bon dia", Ts: 2}); err != nil {
		t.Fatal(err)
	}

	// El torn llegeix el fil i el model comença a treballar.
	hist.mu.RLock()
	base := append([]llm.Message(nil), hist.messages...)
	read := readWindTurn(hist)
	hist.mu.RUnlock()

	// Mentrestant: un recordatori (no puja la generació) i una nota (sí).
	postWindMessageLinked(s, w, "remind", "", "Truca a l'àvia", windMessageLinks{})
	if err := s.appendWindThread(w, hist, llm.Message{Role: "assistant", Kind: memoryKind, Content: "nota apresa", Ts: time.Now().Unix()}); err != nil {
		t.Fatal(err)
	}

	history := append(append([]llm.Message(nil), base...),
		llm.Message{Role: "user", Content: "quin temps farà?", Ts: 3},
		llm.Message{Role: "assistant", Content: "sol", Ts: 4})
	if _, err := s.commitWindTurn(w, hist, read, len(base), history); err != nil {
		t.Fatal(err)
	}
	waitBackground()

	got := windThreadTexts(s, w.ID)
	for _, want := range []string{"user:hola", "assistant:Truca a l'àvia", "assistant:nota apresa", "user:quin temps farà?", "assistant:sol"} {
		if !hasText(got, want) {
			t.Errorf("falta %q al fil: %v", want, got)
		}
	}
	if len(got) != 6 {
		t.Errorf("el fil hauria de tenir 6 missatges, sense duplicats: %v", got)
	}
	if n := len(got); n < 2 || got[n-2] != "user:quin temps farà?" || got[n-1] != "assistant:sol" {
		t.Errorf("la pregunta i la resposta del torn han d'anar juntes al final: %v", got)
	}
}

// Buidar el fil a mig torn mana: el torn no el torna a omplir.
func TestCommitWindTurnRespectsAClearedThread(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	w := companion.Wind{ID: "xaloc", Name: "Xaloc"}
	hist := windHistory(s, w.ID)
	if err := s.appendWindThread(w, hist, llm.Message{Role: "user", Content: "hola", Ts: 1}); err != nil {
		t.Fatal(err)
	}
	hist.mu.RLock()
	base := append([]llm.Message(nil), hist.messages...)
	read := readWindTurn(hist)
	hist.mu.RUnlock()
	if err := s.clearWindHistory(w, hist); err != nil {
		t.Fatal(err)
	}
	history := append(append([]llm.Message(nil), base...), llm.Message{Role: "assistant", Content: "resposta tardana", Ts: 2})
	if _, err := s.commitWindTurn(w, hist, read, len(base), history); err != nil {
		t.Fatal(err)
	}
	if got := windThreadTexts(s, w.ID); len(got) != 0 {
		t.Errorf("el fil buidat s'ha tornat a omplir: %v", got)
	}
}
