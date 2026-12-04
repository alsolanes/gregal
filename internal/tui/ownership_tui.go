package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/ownership"
	"gregal/internal/profile"
)

// Ownership al TUI: /perque explica el diff sense commit (o contra un ref)
// i /mapa ensenya el mapa de teoria del projecte. Les respostes arriben
// com a asideMsg, igual que /recap.

// perqueCmd demana una nota de «per què» per tros del diff.
func (m Model) perqueCmd(arg string) (tea.Model, tea.Cmd) {
	base := strings.TrimSpace(arg)
	p, r, ok := m.sideRef()
	if !ok {
		m.push(systemLine(T("btw.senseModel")))
		return m, nil
	}
	chat := agent.SideChat(m.client, m.cfg, p, r)
	root := m.cwd
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		diff, err := ownership.Diff(ctx, root, base)
		if err != nil {
			return asideMsg{title: T("perque.titol"), err: err}
		}
		if strings.TrimSpace(diff) == "" {
			return asideMsg{title: T("perque.titol"), text: T("perque.buit")}
		}
		notes, err := ownership.ExplainDiff(ctx, chat, diff)
		return asideMsg{title: T("perque.titol"), text: notesText(notes), err: err}
	}
}

func notesText(notes []ownership.Note) string {
	if len(notes) == 0 {
		return T("perque.buit")
	}
	var b strings.Builder
	for _, n := range notes {
		fmt.Fprintf(&b, "- `%s:%d` %s", n.File, n.Line, n.Why)
		if n.Concept != "" {
			fmt.Fprintf(&b, " _(%s)_", n.Concept)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// mapaCmd ensenya el mapa de teoria (git blame pot trigar: en segon pla).
func (m Model) mapaCmd() (tea.Model, tea.Cmd) {
	root := m.cwd
	return m, func() tea.Msg {
		ownership.SyncProvisional(root, profile.DataDir())
		tm, err := ownership.Map(root)
		if err != nil {
			return asideMsg{title: T("mapa.titol"), err: err}
		}
		return asideMsg{title: T("mapa.titol"), text: mapaText(tm)}
	}
}

func mapaText(tm ownership.TheoryMap) string {
	if len(tm.Modules) == 0 {
		return T("mapa.buit")
	}
	var b strings.Builder
	b.WriteString("| " + T("mapa.cap") + " |\n|---|---|---|---|---|\n")
	for _, m := range tm.Modules {
		tu, ag := "–", "–"
		if m.Lines > 0 {
			tu, ag = fmt.Sprintf("%.0f%%", m.UserShare*100), fmt.Sprintf("%.0f%%", m.AgentShare*100)
		}
		def := "–"
		if m.LastDefended != nil {
			def = m.LastDefended.Format("2006-01-02")
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s |\n", m.Name, len(m.ADRs), tu, ag, def)
	}
	if tm.Note != "" {
		b.WriteString("\n_" + tm.Note + "_\n")
	}
	return b.String()
}
