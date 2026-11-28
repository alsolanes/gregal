package tui

import (
	"testing"
	"time"
)

// Es repinta com a molt cada intervalViu: a cada tick de 60 ms seria refer
// el markdown disset vegades per segon.
func TestTextEnViuNoEsRefaACadaTick(t *testing.T) {
	m := planTestModel(t)
	primer := m.textEnViu("hola")
	m.streamShown = primer
	if segon := m.textEnViu("hola que tal"); segon != primer {
		t.Fatal("dins de l'interval s'ha de conservar el que ja hi havia")
	}
	m.streamRender = time.Now().Add(-2 * intervalViu)
	if tercer := m.textEnViu("hola que tal"); tercer == primer {
		t.Fatal("passat l'interval s'ha de repintar")
	}
}
