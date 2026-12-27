package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// Keep logical line boundaries separate from physical rows. A streaming
// edit replaces the suffix starting at the first changed logical line.
type wrapMemo struct {
	ample     int
	src, rows []string
	ends      []int
}

func (w *wrapMemo) update(lines []string, width int) []string {
	if width != w.ample {
		*w = wrapMemo{ample: width}
	}
	i := 0
	for i < len(lines) && i < len(w.src) && lines[i] == w.src[i] {
		i++
	}
	n := 0
	if i > 0 {
		n = w.ends[i-1]
	}
	clear(w.rows[n:])
	clear(w.src[i:])
	w.rows, w.src, w.ends = w.rows[:n], w.src[:i], w.ends[:i]
	for _, s := range lines[i:] {
		v := s
		if width > 0 {
			v = embolcallaFila(s, width)
		}
		for row := range strings.SplitSeq(v, "\n") {
			w.rows = append(w.rows, row)
		}
		w.ends = append(w.ends, len(w.rows))
		w.src = append(w.src, s)
	}
	return w.rows
}

// Bubbles receives just the visible rows. Vertical offsets remain absolute
// for selection, search, resize and scrollback.
type transcriptView struct {
	viewport.Model
	rows []string
}

func (v transcriptView) bottom() int    { return max(0, len(v.rows)-v.Height) }
func (v transcriptView) AtBottom() bool { return v.YOffset >= v.bottom() }
func (v transcriptView) ScrollPercent() float64 {
	if v.AtBottom() {
		return 1
	}
	return float64(v.YOffset) / float64(v.bottom())
}
func (v *transcriptView) SetYOffset(y int) { v.YOffset = max(0, min(y, v.bottom())) }
func (v *transcriptView) GotoBottom()      { v.YOffset = v.bottom() }
func (v *transcriptView) ScrollUp(n int)   { v.SetYOffset(v.YOffset - n) }
func (v *transcriptView) ScrollDown(n int) { v.SetYOffset(v.YOffset + n) }
func (v *transcriptView) PageUp()          { v.ScrollUp(v.Height) }
func (v *transcriptView) PageDown()        { v.ScrollDown(v.Height) }
func (v *transcriptView) HalfPageUp()      { v.ScrollUp(v.Height / 2) }
func (v *transcriptView) HalfPageDown()    { v.ScrollDown(v.Height / 2) }
func (v *transcriptView) SetContent(s string) {
	v.rows = strings.Split(s, "\n")
	v.SetYOffset(v.YOffset)
}
func (v transcriptView) page() viewport.Model {
	top := max(0, min(v.YOffset, len(v.rows)))
	end := min(len(v.rows), top+max(0, v.Height))
	v.YOffset = 0
	v.Model.SetContent(strings.Join(v.rows[top:end], "\n"))
	return v.Model
}
func (v transcriptView) View() string { return v.page().View() }
func (v transcriptView) Update(msg tea.Msg) (transcriptView, tea.Cmd) {
	mouse, ok := msg.(tea.MouseMsg)
	if !ok || !v.MouseWheelEnabled || mouse.Action != tea.MouseActionPress {
		return v, nil
	}
	if mouse.Shift || mouse.Button == tea.MouseButtonWheelLeft || mouse.Button == tea.MouseButtonWheelRight {
		y := v.YOffset
		page, cmd := v.page().Update(msg)
		v.Model = page
		v.YOffset = y
		return v, cmd
	}
	switch mouse.Button {
	case tea.MouseButtonWheelUp:
		v.ScrollUp(v.MouseWheelDelta)
	case tea.MouseButtonWheelDown:
		v.ScrollDown(v.MouseWheelDelta)
	}
	return v, nil
}
