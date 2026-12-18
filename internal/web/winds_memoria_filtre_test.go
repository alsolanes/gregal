package web

import "testing"

func TestDurableUserFact(t *testing.T) {
	cases := []struct {
		fact, said string
		want       bool
	}{
		{"Té un portàtil amb 32 GB de memòria.", "Jo tinc un portàtil amb 32 GB de memòria, hi cap?", true},
		{"És vegetarià i no menja peix.", "sóc vegetarià, tampoc menjo peix", true},
		{"Has a daughter who goes to nursery.", "my daughter goes to nursery on Mondays", true},
		// Descriuen la conversa, no la persona.
		{"Pregunta pel temps a Barcelona.", "Plourà avui a Barcelona?", false},
		{"Ahir va rebre una explicació sobre el mode persistent.", "Alguna novetat?", false},
		{"Dubta de les afirmacions de màrqueting dels llançaments.", "Diuen que és el primer? De debò?", false},
		{"Asks about ZDR terms of AI models.", "does deepseek flash have zdr?", false},
		// Tret de la resposta del vent, que s'ho havia inventat.
		{"Forma part del club de lectura i rep convocatòries.", "Algun correu?", false},
		{"Fa de revisor d'articles per a una revista.", "Mira el correu", false},
		{"", "qualsevol cosa", false},
	}
	for _, c := range cases {
		if got := durableUserFact(c.fact, c.said); got != c.want {
			t.Errorf("durableUserFact(%q, %q) = %v, volia %v", c.fact, c.said, got, c.want)
		}
	}
}

func TestRecentNotesKeepsTheNewest(t *testing.T) {
	notes := []string{"a", "b", "c", "d"}
	if got := recentNotes(notes, 2); len(got) != 2 || got[0] != "c" || got[1] != "d" {
		t.Fatalf("recentNotes = %v", got)
	}
	if got := recentNotes(notes, 9); len(got) != 4 {
		t.Fatalf("recentNotes curt = %v", got)
	}
}
