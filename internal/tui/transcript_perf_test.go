package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

func TestTranscriptMatchesFullViewport(t *testing.T) {
	v := transcriptView{Model: viewport.New(24, 4)}
	full := viewport.New(24, 4)
	var memo wrapMemo
	for _, width := range []int{24, 13, 35} {
		v.Width, full.Width = width, width
		for _, lines := range [][]string{
			{"inici", "segona\ntercera", "", strings.Repeat("à龍 ", 20), "final"},
			{"inici", "segona\ntercera", "", strings.Repeat("à龍 ", 20), "final\nsegüent"},
			{"inici", "canvi", "", strings.Repeat("à龍 ", 20), "final"},
			{"només una"}, nil,
		} {
			v.rows = memo.update(lines, width)
			var wrapped []string
			for _, line := range lines {
				wrapped = append(wrapped, embolcallaFila(line, width))
			}
			full.SetContent(strings.Join(wrapped, "\n"))
			for _, y := range []int{0, 1, 1000} {
				full.SetYOffset(y)
				v.SetYOffset(y)
				if v.YOffset != full.YOffset || v.AtBottom() != full.AtBottom() || v.View() != full.View() {
					t.Fatalf("width=%d y=%d lines=%q got %q want %q", width, y, lines, v.View(), full.View())
				}
				msg := tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress}
				v, _ = v.Update(msg)
				full, _ = full.Update(msg)
				if v.YOffset != full.YOffset {
					t.Fatal("mouse wheel lost position")
				}
			}
		}
	}
}
