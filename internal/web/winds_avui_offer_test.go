package web

import (
	"context"

	"strings"
	"sync"
	"testing"

	"gregal/internal/llm"
)

// stubOfferLoop fa de model lateral: torna reply i apunta les consignes.
func stubOfferLoop(t *testing.T, reply *string) *[]string {
	t.Helper()
	var mu sync.Mutex
	var prompts []string
	old := windOfferLoop
	windOfferLoop = func(_ *Server, _ context.Context, msgs []llm.Message) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		prompts = append(prompts, msgs[len(msgs)-1].Content)
		return *reply, nil
	}
	t.Cleanup(func() { waitBackground(); windOfferLoop = old })
	return &prompts
}

func offerCards(s *Server) []avuiCard {
	var out []avuiCard
	for _, c := range loadAvui(s) {
		if c.Source == avuiOfferSource {
			out = append(out, c)
		}
	}
	return out
}

// offerAfter fa com si acabés un torn de xat amb el vent xaloc.
func offerAfter(t *testing.T, s *Server, question, answer string) {
	t.Helper()
	w, _ := s.winds.ByID("xaloc")
	s.startWindOffer(w, question, answer)
	waitBackground()
}

const romeAnswer = "Ara el vol a Roma del 12 de desembre costa 89 € ([vols.example.org](https://vols.example.org/roma))."

// offerYesterday fa que les ofertes d'avui siguin d'ahir (per passar el límit diari).
func offerYesterday(t *testing.T, s *Server) {
	t.Helper()
	list := loadAvui(s)
	for i := range list {
		list[i].Created -= 26 * 3600
	}
	if err := saveAvui(s, list); err != nil {
		t.Fatal(err)
	}
}

func TestAvuiOfferNeverAgainWhenDismissedOrWatched(t *testing.T) {
	s := localTestServer(t)
	reply := "El preu del vol a Roma :: https://vols.example.org/roma"
	prompts := stubOfferLoop(t, &reply)
	offerAfter(t, s, "Quant costa el vol a Roma?", romeAnswer)
	cards := offerCards(s)
	if len(cards) != 1 {
		t.Fatalf("offer: %+v", cards)
	}
	avuiPost(t, s, cards[0].ID, "dismiss")
	offerYesterday(t, s)

	offerAfter(t, s, "I ara quant costa el vol a Roma?", romeAnswer)
	if len(offerCards(s)) != 1 {
		t.Fatalf("a dismissed topic is never offered again: %+v", offerCards(s))
	}
	if !strings.Contains((*prompts)[1], "El preu del vol a Roma") {
		t.Fatalf("the model is told what not to offer again: %q", (*prompts)[1])
	}

	if _, err := s.respCreate(respInput{Wind: "xaloc", Objective: "Les entrades del Liceu", URLs: []string{"https://liceu.example.org/entrades"}}, "ui"); err != nil {
		t.Fatal(err)
	}
	reply = "Entrades noves del Liceu :: https://liceu.example.org/entrades"
	offerAfter(t, s, "Hi ha entrades pel Liceu?", "Encara no, mira https://liceu.example.org/entrades")
	if len(offerCards(s)) != 1 {
		t.Fatalf("a page already watched is never offered: %+v", offerCards(s))
	}
	if !strings.Contains((*prompts)[2], "Les entrades del Liceu") {
		t.Fatalf("the model is told what is already watched: %q", (*prompts)[2])
	}
}
