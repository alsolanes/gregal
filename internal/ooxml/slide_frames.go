package ooxml

import (
	"slices"
	"strings"
)

// OpenDocument editors may drop slide names on conversion yet preserve the
// names and editable text of individual frames. Only accept recognized roles.
func FrameRole(name string) (layout, role string, manual bool) {
	rest, ok := strings.CutPrefix(name, "Gregal frame ")
	if !ok {
		return "", "", false
	}
	layout, key, ok := strings.Cut(rest, " ")
	if !ok || !SlideLayout(layout) {
		return "", "", false
	}
	role, manual = strings.CutSuffix(key, " manual")
	if role != "left_title" && role != "right_title" && !slices.Contains(SlideBoxRoles, role) {
		return "", "", false
	}
	return layout, role, manual
}

func (s *SlideSpec) SetNamedBox(role string, b SlideBox) {
	if CheckBoxes(map[string]SlideBox{role: b}) != nil {
		return
	}
	if s.Boxes == nil {
		s.Boxes = make(map[string]SlideBox)
	}
	s.Boxes[role] = b
}

func (s *SlideSpec) RestoreBullets() {
	if !strings.HasPrefix(s.Body, "• ") {
		return
	}
	lines := strings.Split(s.Body, "\n")
	for i, line := range lines {
		value, ok := strings.CutPrefix(line, "• ")
		if !ok {
			return
		}
		lines[i] = value
	}
	s.Body = ""
	s.Bullets = lines
}

func (p *Pptx) importNamedFrames(shapes []ShapeInfo, s *SlideSpec) bool {
	names := map[string]bool{}
	parsed := SlideSpec{Image: s.Image, Table: s.Table, Chart: s.Chart, Shapes: s.Shapes, Background: s.Background, Notes: s.Notes}
	fields := map[string]*string{
		"title": &parsed.Title, "subtitle": &parsed.Subtitle, "left": &parsed.Left, "right": &parsed.Right,
		"left_title": &parsed.LeftTitle, "right_title": &parsed.RightTitle, "body": &parsed.Body, "number": &parsed.Number, "caption": &parsed.Caption,
	}
	for _, sh := range shapes {
		if sh.Kind == "group" {
			return false
		}
		if sh.Kind != "text" || sh.Text == "" {
			continue
		}
		if _, ok := p.drawingShape(sh); ok {
			continue
		}
		layout, role, manual := FrameRole(sh.Name)
		field := fields[role]
		// Mixed native and named text must go through the ordinary reader.
		// An extra text box added in another editor must never disappear.
		if field == nil || names[role] || parsed.Layout != "" && layout != parsed.Layout {
			return false
		}
		names[role] = true
		parsed.Layout = layout
		*field = sh.Text
		if manual {
			parsed.SetNamedBox(role, p.fractions(sh.Box))
		}
	}
	if parsed.Layout == "" {
		return false
	}
	parsed.RestoreBullets()
	*s = parsed
	return true
}
