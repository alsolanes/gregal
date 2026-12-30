package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func cridaVis(name, args string) llm.ToolCall {
	c := llm.ToolCall{ID: name}
	c.Function.Name = name
	c.Function.Arguments = args
	return c
}

// Un canvi de CSS sense cap captura: abans de tancar se li demana, una
// vegada, que miri com queda.
func TestLaPortaVisualDemanaMirarUnaVegada(t *testing.T) {
	torn := NouTorn(OpcionsTorn{Mode: ModeCode, Tasca: "fes la barra més neta",
		Hist: []llm.Message{{Role: "user", Content: "fes la barra més neta"}}})
	torn.RepPas("", []llm.ToolCall{cridaVis("edit", `{"path":"internal/web/app/refine.css","old_string":"a","new_string":"b"}`)}, nil)
	torn.RepExecucions([]Execucio{{Call: torn.Hist[len(torn.Hist)-1].ToolCalls[0], Sortida: "ok"}})

	evs := torn.RepPas("Fet.", nil, nil)
	if torn.Acabat() {
		t.Fatalf("havia de demanar una captura abans de tancar: %+v", evs)
	}
	last := torn.Hist[len(torn.Hist)-1]
	if last.Role != "user" || !strings.Contains(last.Content, "refine.css") {
		t.Fatalf("falta la guia visual: %+v", last)
	}
	// La resposta nova substitueix l'anterior, i l'avís no és de l'usuari.
	if !EsGuiaInterna(last.Content) || !strings.Contains(last.Content, respostaSencera) {
		t.Fatalf("avís sense marcar o sense demanar la resposta sencera: %q", last.Content)
	}
	torn.RepPas("Fet, sense pantalla per mirar-ho.", nil, nil)
	if !torn.Acabat() {
		t.Fatal("la segona vegada ha de poder tancar")
	}
}

func TestEinesDeCaptura(t *testing.T) {
	if admetCaptura([]llm.ToolSpec{{Name: "read"}, {Name: "edit"}, {Name: "bash"}}) {
		t.Error("a file read and a command are not a visual check")
	}
	for _, name := range []string{"screenshot", "browser", "bash_background"} {
		if !admetCaptura([]llm.ToolSpec{{Name: "read"}, {Name: name}}) {
			t.Errorf("missing visual check with %s", name)
		}
	}
}

func TestLaPortaVisualCallaSiJaHaMirat(t *testing.T) {
	var v visualReview
	v.observe(Execucio{Call: cridaVis("patch", `{"path":"desktop/connect.html","edits":[]}`), Sortida: "ok"})
	v.observe(Execucio{Call: cridaVis("screenshot", `{"target":"window","window":"Gregal"}`), Imatges: []string{"window"}})
	if f := v.pending; len(f) != 0 {
		t.Fatalf("ja ha mirat: %v", f)
	}
	v.observe(Execucio{Call: cridaVis("edit", `{"path":"internal/agent/loop.go"}`), Sortida: "ok"})
	if f := v.pending; len(f) != 0 {
		t.Fatalf("un .go de backend no és visual: %v", f)
	}
	v.observe(Execucio{Call: cridaVis("edit", `{"path":"internal/tui/render.go"}`), Sortida: "ok"})
	if f := v.pending; len(f) != 1 {
		t.Fatalf("el TUI és visual: %v", f)
	}
	v.observe(Execucio{Call: cridaVis("browser", `{"action":"screenshot"}`), Imatges: []string{"frame"}})
	if f := v.pending; len(f) != 0 {
		t.Fatalf("browser screenshot també compta: %v", f)
	}
}

// Una finestra o l'emulador no pregunten; tota la pantalla, sí.
func TestPermisosDeLaCaptura(t *testing.T) {
	p := DefaultPolicy()
	for args, want := range map[string]string{
		`{"target":"window","window":"Gregal"}`: "allow",
		`{"target":"android"}`:                  "allow",
		`{"target":"screen"}`:                   "ask",
	} {
		if d, _ := p.For("screenshot", args); d != want {
			t.Errorf("%s: %s, vol %s", args, d, want)
		}
	}
}
