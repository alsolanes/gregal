package tui

import (
	"strings"
	"testing"

	"gregal/internal/flow"
)

func grafDeProva() *flow.Flow {
	return &flow.Flow{
		Name: "tests verds",
		Desc: "prova-ho i arregla-ho",
		Nodes: []flow.Node{
			{ID: "tests", Kind: flow.KindTool, Title: "Executa els tests", Tool: "bash", Args: `{"command":"go test ./..."}`},
			{ID: "arregla", Kind: flow.KindAgent, Task: "Arregla\nel que falli"},
		},
		Edges: []flow.Edge{{From: "tests", To: "arregla", When: `tests conté "FAIL"`}},
	}
}

func TestGrafObreMenu(t *testing.T) {
	dir := t.TempDir()
	if _, err := flow.Desa(dir, grafDeProva()); err != nil {
		t.Fatal(err)
	}
	m := &Model{cwd: dir}
	m.flowCommand("")
	if m.menu == nil || len(m.menu.items) != 1 {
		t.Fatalf("volia un menú amb un graf: %+v", m.menu)
	}
	if !strings.Contains(m.menu.items[0].text, "tests verds") {
		t.Fatalf("item=%q", m.menu.items[0].text)
	}
	// Triar-lo ensenya el dibuix, no l'executa: executar toca fitxers.
	msg, seg := m.menu.run(m, m.menu.items[0].val)
	if seg != nil {
		t.Fatal("triar un graf no ha d'obrir cap submenú")
	}
	if !strings.Contains(msg, "/graf tests verds") {
		t.Fatalf("ha de dir com executar-lo:\n%s", msg)
	}
}

// Un graf que no existeix no ha de deixar el TUI ocupat per sempre.
func TestGrafInexistentNoDeixaOcupat(t *testing.T) {
	dir := t.TempDir()
	if _, err := flow.Desa(dir, grafDeProva()); err != nil {
		t.Fatal(err)
	}
	m := &Model{cwd: dir}
	m.startFlow("no-hi-es")
	if m.flow != nil || m.busy {
		t.Fatalf("flow=%v busy=%v", m.flow, m.busy)
	}
	if !strings.Contains(strings.Join(m.lines, "\n"), "no hi ha cap flux") {
		t.Fatalf("hauria de dir que no hi és:\n%s", strings.Join(m.lines, "\n"))
	}
}
