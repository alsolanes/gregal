package ooxml

import (
	"regexp"
	"strconv"
	"strings"
)

// Shape names in the selection pane carry structural roles only. Read text,
// colors, transforms and coordinates from the native objects even when a file
// has been edited in another application. No second, stale copy of the slide.
var drawingMotif = regexp.MustCompile("^[a-zA-Z0-9_-]{1,48}$")

func (s SlideShape) DrawingName() string {
	order := "base"
	if s.Front {
		order = "front"
	}
	motif := "-"
	if drawingMotif.MatchString(s.Motif) {
		motif = s.Motif
	}
	return "Gregal shape " + s.Type + " " + order + " " + motif
}

func NamedDrawing(name string) (SlideShape, bool) {
	a := strings.Fields(name)
	if len(a) < 5 || a[0] != "Gregal" || a[1] != "shape" {
		return SlideShape{}, false
	}
	if _, ok := ShapeTypes[a[2]]; !ok {
		return SlideShape{}, false
	}
	s := SlideShape{Type: a[2], Front: a[3] == "front"}
	if a[4] != "-" && drawingMotif.MatchString(a[4]) {
		s.Motif = a[4]
	}
	return s, true
}

func (p *Pptx) fractions(box Box) SlideBox {
	w, h := p.slideSize()
	return SlideBox{X: float64(box.X) / float64(w), Y: float64(box.Y) / float64(h), W: float64(box.CX) / float64(w), H: float64(box.CY) / float64(h)}
}

func nativeFill(node *Node) string {
	if node == nil {
		return ""
	}
	if node.Child("a:noFill") != nil {
		return "none"
	}
	if n := node.Path("a:solidFill", "a:srgbClr"); n != nil {
		return "#" + n.Get("val")
	}
	return ""
}

func (p *Pptx) drawingShape(sh ShapeInfo) (SlideShape, bool) {
	s, known := NamedDrawing(sh.Name)
	if !known || (sh.Kind != "text" && sh.Kind != "line") {
		return SlideShape{}, false
	}
	props := sh.Node.Child("p:spPr")
	if props == nil {
		return SlideShape{}, false
	}
	if geom := props.Child("a:prstGeom"); geom != nil {
		for name, preset := range ShapeTypes {
			if preset == geom.Get("prst") {
				s.Type = name
				break
			}
		}
	}
	b := p.fractions(sh.Box)
	s.X, s.Y, s.W, s.H = b.X, b.Y, b.W, b.H
	s.Text = sh.Text
	s.Fill = nativeFill(props)
	s.Line = nativeFill(props.Child("a:ln"))
	if text := sh.Node.First("a:rPr"); text != nil {
		if ink := nativeFill(text); ink != "none" {
			s.Color = ink
		}
	}
	if transform := props.Child("a:xfrm"); transform != nil {
		angle, _ := strconv.Atoi(transform.Get("rot"))
		s.Rotate = float64(angle) / 60000
		s.Flip = transform.Get("flipV") == "1"
	}
	return s, CheckShapes([]SlideShape{s}) == nil
}

func (p *Pptx) importSlideRoles(slide string, shapes []ShapeInfo, s *SlideSpec) {
	tree, err := p.slideTree(slide)
	if err != nil || tree.Parent == nil {
		return
	}
	hint, _ := strings.CutPrefix(tree.Parent.Get("name"), "Gregal ")
	if bg := tree.Parent.Path("p:bg", "p:bgPr"); bg != nil {
		fill := nativeFill(bg)
		if fill != "" && fill != "none" && CheckBackground(&SlideBackground{Color: fill}) == nil {
			s.Background = &SlideBackground{Color: fill}
		}
	}
	// Gregal covers use two text boxes, bottom-anchored title and top-anchored subtitle.
	if tree.Parent.Get("name") == "Gregal hero" {
		for i, sh := range shapes {
			if !strings.HasPrefix(sh.Name, "TextBox ") {
				continue
			}
			role := "subtitle"
			if body := sh.Node.Path("p:txBody", "a:bodyPr"); body != nil && body.Get("anchor") == "b" {
				role = "title"
			}
			shapes[i].Name = "Gregal frame hero " + role + " manual"
		}
	}
	if p.importNamedFrames(shapes, s) {
		return
	}
	number, caption, extra := p.readNumberFrames(shapes, s)
	switch hint {
	case "big_number":
		if number != "" && !extra {
			s.Layout = hint
			s.Number = number
			s.Caption = caption
			s.Body = ""
		}
	case "closing", "section":
		if s.Layout == "title" || s.Layout == "title_only" || s.Layout == "section" {
			s.Layout = hint
		}
	}
}

func (p *Pptx) readNumberFrames(shapes []ShapeInfo, s *SlideSpec) (string, string, bool) {
	number, caption := "", ""
	extra := false
	for _, sh := range shapes {
		role, ok := strings.CutPrefix(sh.Name, "Gregal role ")
		if !ok {
			// A user may add an independent callout in Impress or PowerPoint.
			// Preserve the generic reader's text instead of replacing its body.
			extra = extra || p.extraFrame(sh)
			continue
		}
		if moved, ok := strings.CutSuffix(role, " manual"); ok {
			role = moved
			s.SetNamedBox(role, p.fractions(sh.Box))
		}
		switch role {
		case "number":
			extra = extra || number != ""
			number = sh.Text
		case "caption":
			extra = extra || caption != ""
			caption = sh.Text
		default:
			extra = extra || p.extraFrame(sh)
		}
	}
	return number, caption, extra
}

func (p *Pptx) extraFrame(sh ShapeInfo) bool {
	if sh.Kind == "group" {
		return true
	}
	if sh.Kind != "text" || sh.Text == "" || sh.PhType == "title" || sh.PhType == "ctrTitle" {
		return false
	}
	_, drawing := p.drawingShape(sh)
	return !drawing
}
