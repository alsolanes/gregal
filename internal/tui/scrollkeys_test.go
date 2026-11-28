package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// omplir deixa la conversa amb prou línies perquè hi hagi on pujar.
func omplir(m *Model, n int) {
	for i := range n {
		m.push(fmt.Sprintf("línia %d de la conversa", i))
	}
	m.refresh()
}

// Amb l'autocomplete obert el viewport encongeix. Abans, qualsevol canvi
// d'alçada forçava GotoBottom a View(), de manera que cada tecla et tornava
// al final i no es podia llegir res amunt mentre escrivies.
func TestEscriureNoEtBaixaAlFinal(t *testing.T) {
	m := planTestModel(t)
	mod, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = mod.(Model)
	omplir(&m, 200)

	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = mod.(Model)
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	m = mod.(Model)
	abans := m.vp.YOffset
	vistaAbans := m.View()

	// Escriure "/mo" obre el popup de suggeriments (canvia l'alçada).
	for _, r := range "/mo" {
		mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = mod.(Model)
	}
	if len(m.suggestions()) == 0 {
		t.Fatal("«/mo» havia d'obrir suggeriments")
	}
	if m.vp.YOffset != abans {
		t.Fatalf("escriure ha mogut la lectura: %d → %d", abans, m.vp.YOffset)
	}
	// I el que es pinta segueix sent el tros que llegíem, no el final.
	if strings.Contains(m.View(), "línia 199 de la conversa") && !strings.Contains(vistaAbans, "línia 199 de la conversa") {
		t.Fatal("la vista ha saltat al final en obrir el popup")
	}
}
