package agent

import (
	"testing"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// think: auto raona on aporta i no als passos mecànics. Els altres valors
// del rol passen tal qual.
func TestThinkPerPas(t *testing.T) {
	cas := []struct {
		rol  string
		p    Pas
		vol  string
		desc string
	}{
		{"", Pas{Ordre: OrdrePasModel, Mecanic: true}, "", "sense think al rol, res"},
		{"no", Pas{Ordre: OrdrePasModel}, "no", "no és no"},
		{"auto", Pas{Ordre: OrdrePasModel}, "", "un pas que decideix, raona"},
		{"auto", Pas{Ordre: OrdrePasModel, Mecanic: true}, "no", "un pas mecànic, no"},
		{"auto", Pas{Ordre: OrdreAmplia}, "no", "CONTINUA/FINAL, no"},
		{"auto", Pas{Ordre: OrdreSintesi}, "no", "el resum, no"},
	}
	for _, c := range cas {
		if got := ThinkPerPas(c.rol, c.p); got != c.vol {
			t.Errorf("%s: %q", c.desc, got)
		}
	}
}

// El motor marca el pas següent: mecànic després d'una edició que ha anat
// bé, no després d'una lectura ni d'una negativa.
func TestMotorMarcaPasMecanic(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 20)
	if p := tn.Seguent(); p.Mecanic {
		t.Fatal("el primer pas planifica: no és mecànic")
	}
	tn.RepPas("", []llm.ToolCall{cridaProva("r1", "read", `{"path":"a.go"}`)}, nil)
	p := tn.Seguent()
	tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "package a"}})
	if p := tn.Seguent(); p.Ordre != OrdrePasModel || p.Mecanic {
		t.Fatalf("després de llegir es decideix: %v %v", p.Ordre, p.Mecanic)
	}
	edit := cridaProva("e1", "edit", `{"path":"a.go","old_string":"a","new_string":"b"}`)
	tn.RepPas("", []llm.ToolCall{edit}, nil)
	finsAExecuta(t, tn, []Execucio{{Call: edit, Sortida: "edit aplicat a a.go"}})
	if p := tn.Seguent(); p.Ordre != OrdrePasModel || !p.Mecanic {
		t.Fatalf("després d'una edició aplicada, pas mecànic: %v %v", p.Ordre, p.Mecanic)
	}
}
