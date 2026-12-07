package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/x/ansi"
)

// modelAmbText és un model llest amb la conversa substituïda per files
// conegudes i el viewport a dalt de tot.
func modelAmbText(t *testing.T, files ...string) Model {
	t.Helper()
	m := modelDeBarra(t, 100)
	m.lines = files
	m.refresh()
	m.vp.GotoTop()
	return m
}

// filaPantalla és la fila de pantalla on es veu la primera fila visual que
// conté marca.
func filaPantalla(t *testing.T, m Model, marca string) int {
	t.Helper()
	vp, _, _, _, _, _ := m.composicio(dimStyle)
	for i, f := range strings.Split(m.visual(), "\n") {
		if strings.Contains(ansi.Strip(f), marca) {
			return filaConversa + i - vp.YOffset
		}
	}
	t.Fatalf("%q no és a la conversa", marca)
	return 0
}

func ratoli(m Model, x, y int, accio tea.MouseAction, boto tea.MouseButton) (Model, tea.Cmd) {
	mod, cmd := m.Update(tea.MouseMsg{X: x, Y: y, Action: accio, Button: boto})
	return mod.(Model), cmd
}

func TestSeleccioArrossegarCopiaElRang(t *testing.T) {
	m := modelAmbText(t, "alfa beta gamma", "delta epsilon", "zeta")
	y0, y1 := filaPantalla(t, m, "alfa"), filaPantalla(t, m, "delta")
	m, cmd := ratoli(m, m.margeEsquerre()+strings.Index("alfa beta gamma", "beta"), y0, tea.MouseActionPress, tea.MouseButtonLeft)
	if cmd != nil || !m.sel.arrossega {
		t.Fatalf("el clic a la conversa ha d'iniciar la selecció: %+v", m.sel)
	}
	m, _ = ratoli(m, m.margeEsquerre()+10, y0, tea.MouseActionMotion, tea.MouseButtonLeft)
	m, _ = ratoli(m, m.margeEsquerre()+len("delta")-1, y1, tea.MouseActionMotion, tea.MouseButtonLeft)
	if !m.sel.actiu {
		t.Fatal("arrossegar ha de deixar una selecció activa")
	}
	if got := m.textSeleccionat(); got != "beta gamma\ndelta" {
		t.Fatalf("text=%q", got)
	}
	m, cmd = ratoli(m, m.margeEsquerre()+len("delta")-1, y1, tea.MouseActionRelease, tea.MouseButtonLeft)
	if cmd == nil || m.sel.arrossega || !m.sel.actiu {
		t.Fatalf("en deixar anar s'ha de copiar i mantenir el ressaltat: cmd=%v sel=%+v", cmd != nil, m.sel)
	}
	// El resultat de la còpia surt a la barra.
	mod, _ := m.Update(copiatSelMsg{n: 16, how: "Windows"})
	if st := mod.(Model).status; !strings.Contains(st, "16") || !strings.Contains(st, "Windows") {
		t.Fatalf("status=%q", st)
	}
}

// Un moviment sense botó a mig arrossegament vol dir que l'alliberament
// s'ha perdut: es tanca la selecció i es copia igualment.
func TestSeleccioAlliberamentPerdut(t *testing.T) {
	m := modelAmbText(t, "alfa beta gamma")
	y := filaPantalla(t, m, "alfa")
	m, _ = ratoli(m, m.margeEsquerre(), y, tea.MouseActionPress, tea.MouseButtonLeft)
	m, _ = ratoli(m, m.margeEsquerre()+3, y, tea.MouseActionMotion, tea.MouseButtonLeft)
	m, cmd := ratoli(m, m.margeEsquerre()+9, y, tea.MouseActionMotion, tea.MouseButtonNone)
	if cmd == nil || m.sel.arrossega || m.textSeleccionat() != "alfa" {
		t.Fatalf("cmd=%v sel=%+v text=%q", cmd != nil, m.sel, m.textSeleccionat())
	}
}
