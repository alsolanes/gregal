package gdocs

import (
	"strings"
	"testing"

	"gregal/internal/ooxml"
)

func TestOfficeDeckRolesAndShapes(t *testing.T) {
	st := obre(t)
	spec := ooxml.DeckSpec{Title: "Línies", Slides: []ooxml.SlideSpec{
		{Layout: "big_number", Title: "Reserves", Number: "+23 %", Caption: "Darrer any", Notes: "Prova de notes.",
			Boxes:  map[string]ooxml.SlideBox{"number": {X: .2, Y: .2, W: .6, H: .3}},
			Shapes: []ooxml.SlideShape{{Type: "rect", X: 0, Y: 0, W: 1, H: 1, Fill: "#161619", Motif: "press"}, {Type: "ellipse", X: .65, Y: .63, W: .2, H: .2, Front: true, Fill: "#BADA55"}}},
		{Layout: "comparison", Title: "Opcions", LeftTitle: "A", RightTitle: "B", Left: "Llevant", Right: "Ponent"},
		{Layout: "closing", Title: "Gràcies"},
	}}
	for _, ext := range []string{"pptx", "odp"} {
		t.Run(ext, func(t *testing.T) {
			var file []byte
			var e error
			if ext == "pptx" {
				p := ooxml.NewPptx(ooxml.GetTheme(""), spec.Title)
				if _, err := p.BuildSlides(spec); err != nil {
					t.Fatal(err)
				}
				file, e = p.Pkg.Bytes()
			} else {
				d := Doc{Kind: KindDeck, Title: spec.Title}
				for i := range spec.Slides {
					d.Blocks = append(d.Blocks, Block{Slide: &spec.Slides[i]})
				}
				file, _, e = st.ExportPortable(d, ext, "")
			}
			if e != nil {
				t.Fatal(e)
			}
			doc, err := st.Import("Línies."+ext, file, "", AuthorUser)
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.Blocks) != 3 {
				t.Fatal("missing slides")
			}
			checkNumberPage(t, doc.Blocks[0].Slide)
			b, c := doc.Blocks[1].Slide, doc.Blocks[2].Slide
			if b.Layout != "comparison" || b.LeftTitle != "A" || b.RightTitle != "B" || !strings.Contains(b.Right, "Ponent") || c.Layout != "closing" {
				t.Fatalf("roles: %+v %+v", b, c)
			}
		})
	}
}

func checkNumberPage(t *testing.T, a *ooxml.SlideSpec) {
	t.Helper()
	if a.Layout != "big_number" || a.Number != "+23 %" || a.Caption != "Darrer any" || a.Notes != "Prova de notes." || a.Boxes["number"].W != .6 {
		t.Fatalf("number slide lost text or layout: %+v", a)
	}
	if len(a.Shapes) != 2 || a.Shapes[0].Motif != "press" || a.Shapes[0].Fill != "#161619" || !a.Shapes[1].Front || a.Shapes[1].Type != "ellipse" {
		t.Fatalf("decoration: %+v", a.Shapes)
	}
}

func TestODFOrderedParagraphs(t *testing.T) {
	st := obre(t)
	d, e := st.Create("Recepta", "1. Barreja\n2. Cou\n\n- Serveix", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	b, _, e := st.ExportPortable(d, "odt", "")
	if e != nil {
		t.Fatal(e)
	}
	result, e := st.Import("Recepta.odt", b, "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(result.Markdown(), "1. Barreja\n2. Cou\n\n- Serveix") {
		t.Fatal(result.Markdown())
	}
}
