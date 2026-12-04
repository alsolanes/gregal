package agent

import (
	"fmt"
	"testing"

	"gregal/internal/llm"
)

func tancadaPerRepeticio(evs []Event) bool {
	for _, e := range evs {
		if e.Clau == "app.senseAccionsNoves" {
			return true
		}
	}
	return false
}

// Dues ordres DIFERENTS bloquejades per la política no tanquen la tasca: el
// model busca una altra manera. Abans es tancava a la segona.
func TestOrdresBloquejadesDiferentsNoTanquen(t *testing.T) {
	tn := tornApostes(t, "", nil)
	tn.Seguent()
	ordres := []string{"shutdown /s", "reboot", "sudo ls", "mkfs /dev/x"}
	for i, o := range ordres {
		evs := tn.RepPas("", []llm.ToolCall{cridaProva(fmt.Sprintf("b%d", i), "bash", fmt.Sprintf(`{"command":%q}`, o))}, nil)
		ultima := i == len(ordres)-1
		if tancadaPerRepeticio(evs) != ultima {
			t.Fatalf("ordre bloquejada %d (%q): tancada=%v, volia %v", i+1, o, tancadaPerRepeticio(evs), ultima)
		}
		if !ultima {
			if p := tn.Seguent(); p.Ordre != OrdrePasModel {
				t.Fatalf("després d'una ordre bloquejada el model ha de poder continuar: %v", p.Ordre)
			}
		}
	}
}

// La MATEIXA ordre bloquejada proposada una altra vegada és una repetició:
// es tanca a la segona, com sempre.
func TestMateixaOrdreBloquejadaTancaALaSegona(t *testing.T) {
	tn := tornApostes(t, "", nil)
	tn.Seguent()
	crida := func(id string) []Event {
		return tn.RepPas("", []llm.ToolCall{cridaProva(id, "bash", `{"command":"shutdown /s"}`)}, nil)
	}
	if tancadaPerRepeticio(crida("a")) {
		t.Fatal("la primera ordre bloquejada no tanca")
	}
	tn.Seguent()
	crida("b")
	tn.Seguent()
	if !tancadaPerRepeticio(crida("c")) {
		t.Fatal("la mateixa ordre bloquejada repetida ha de tancar la tasca")
	}
}

// Una ordre que passa posa el comptador a zero.
func TestOrdreBonaReiniciaElsBloquejos(t *testing.T) {
	tn := tornApostes(t, "", nil)
	tn.Seguent()
	bloquejada := func(id, o string) []Event {
		evs := tn.RepPas("", []llm.ToolCall{cridaProva(id, "bash", fmt.Sprintf(`{"command":%q}`, o))}, nil)
		tn.Seguent()
		return evs
	}
	for i, o := range []string{"shutdown /s", "reboot", "sudo ls"} {
		if tancadaPerRepeticio(bloquejada(fmt.Sprintf("a%d", i), o)) {
			t.Fatalf("no s'ha de tancar abans de %d passos bloquejats", maxBlocStalls)
		}
	}
	tn.RepPas("", []llm.ToolCall{cridaProva("ok", "bash", `{"command":"go test ./..."}`)}, nil)
	p := tn.Seguent()
	if p.Ordre != OrdreExecuta {
		t.Fatalf("esperava executar go test: %v", p.Ordre)
	}
	tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ok"}})
	tn.Seguent()
	for i, o := range []string{"shutdown /s", "reboot", "sudo ls"} {
		if tancadaPerRepeticio(bloquejada(fmt.Sprintf("c%d", i), o)) {
			t.Fatal("una ordre que passa ha de reiniciar el comptador de bloquejos")
		}
	}
}
