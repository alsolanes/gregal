package web

import (
	"testing"
)

// Escriure a un grup on la colla treballa: el missatge li arriba a la bústia i queda al fil, sense 409.
func TestCrewTakeMessageWhileWorking(t *testing.T) {
	s, id := rotllanaChatter(t, "chat")
	rot := Rotllana{ID: id}
	key := turnKey{scope: s.sessDir(), kind: "rotllana", id: rot.ID}
	if s.crewTakeMessage(rot, "afegeix un peu") {
		t.Fatal("sense bústia oberta, el missatge no es pot lliurar")
	}
	end := windSteerBegin(key)
	if !s.crewTakeMessage(rot, "afegeix un peu") {
		t.Fatal("amb la colla treballant, el missatge s'ha de lliurar")
	}
	if got := windSteerDrain(key); len(got) != 1 || got[0] != "afegeix un peu" {
		t.Fatalf("la colla l'ha de llegir: %v", got)
	}
	end()
	h := s.crewHistory(rot)
	if len(h) == 0 || h[len(h)-1].Role != "user" || h[len(h)-1].Content != "afegeix un peu" {
		t.Fatalf("el missatge queda al fil: %+v", h)
	}
}
