package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// Si la finestra s'estreny, les respostes es tornen a pintar a l'amplada
// nova. Abans es retallaven les files pintades a l'amplada vella i quedaven
// trossos orfes: «… respondre» / «preguntes. Què» / «fem?».
func TestLesRespostesEsRepintenEnCanviarDAmplada(t *testing.T) {
	m := modelDeBarra(t, 130)
	text := "Hola! Sóc el Gregal: puc llegir i editar el projecte, executar ordres i respondre preguntes. Què fem?"
	m.push(m.md(text))
	mod, _ := m.Update(tea.WindowSizeMsg{Width: 84, Height: 30})
	m = mod.(Model)
	net := func(s string) string {
		var out []string
		for _, l := range strings.Split(stripANSI(s), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n")
	}
	if want, got := net(assistantMD(text, m.vp.Width)), net(m.visual()); !strings.Contains(got, want) {
		t.Fatalf("la resposta no és la d'una amplada %d:\nvol:\n%s\nté:\n%s", m.vp.Width, want, got)
	}
}

// La barra no porta glifs que Windows Terminal pinta de dues columnes: una
// fila d'una columna de més fa saltar tota la pantalla.
func TestLaBarraNoPortaGlifsAmples(t *testing.T) {
	m := modelDeBarra(t, 92)
	m.permissive = true
	m.status = "! error de prova"
	if l := ultimaLinia(m.View()); strings.ContainsAny(l, "⚠⛔✅❌") {
		t.Fatalf("glif ample a la barra:\n%s", l)
	}
}

// En repòs la barra no diu «llest».
func TestLaBarraEnRepos(t *testing.T) {
	m := modelDeBarra(t, 100)
	if l := stripANSI(ultimaLinia(m.View())); strings.Contains(l, T("barra.llest")) {
		t.Fatalf("en repòs no cal «llest»:\n%s", l)
	}
}
