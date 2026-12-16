package ooxml

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngBytes és una imatge PNG petita.
func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Un Word fet del markdown dels blocs torna al mateix markdown: el que
// s'exporta d'un document viu s'hi pot tornar a obrir sense perdre res.
func TestDocxMarkdownRoundTrip(t *testing.T) {
	img := filepath.Join(t.TempDir(), "foto.png")
	if err := os.WriteFile(img, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	src := strings.Join([]string{
		"# Pla de llançament",
		"Un paràgraf amb **negreta**, *cursiva*, ~~ratllat~~, ++subratllat++, `codi` i un [enllaç](https://example.com/a).",
		"[Text vermell]{color=#C00000} i fons [groc]{bg=#FFFF00}.",
		"Centrat\n{align=center}",
		"## Objectius",
		"- Primer\n- Segon\n    - Dins del segon\n- Tercer",
		"1. U\n1. Dos",
		"> Una cita",
		"```\nfunc main() {}\n```",
		"| Fase | Data |\n| --- | --- |\n| Beta | Març |",
		"![Una foto](" + filepath.ToSlash(img) + ")",
		"Preu: 5 * 3 = 15 i snake_case_name.",
	}, "\n\n")
	x := NewDocx(DocxOptions{Title: "Pla", Theme: GetTheme("")})
	x.AppendMarkdown(src)
	data, err := x.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pk, err := OpenBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	var saved [][]byte
	md, err := DocxMarkdown(pk, func(b []byte) string {
		saved = append(saved, b)
		return "images/foto.png"
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Pla de llançament",
		"Un paràgraf amb **negreta**, *cursiva*, ~~ratllat~~, ++subratllat++, `codi` i un [enllaç](https://example.com/a).",
		"[Text vermell]{color=#C00000} i fons [groc]{bg=#FFFF00}.",
		"Centrat\n{align=center}",
		"## Objectius",
		"- Primer\n- Segon\n  - Dins del segon\n- Tercer",
		"1. U\n1. Dos",
		"> Una cita",
		"```\nfunc main() {}\n```",
		"| Fase | Data |\n| --- | --- |\n| Beta | Març |",
		"![Una foto](images/foto.png)",
		`Preu: 5 \* 3 = 15 i snake_case_name.`,
	} {
		if !strings.Contains(md, want) {
			t.Errorf("falta %q a:\n%s", want, md)
		}
	}
	if len(saved) != 1 || !bytes.Equal(saved[0], pngBytes(t)) {
		t.Fatalf("imatges desades: %d", len(saved))
	}
	if strings.Contains(md, "\n\nUna foto\n") {
		t.Fatalf("el peu de la imatge s'ha repetit com a paràgraf:\n%s", md)
	}
}

// Una imatge que el document no admet (ImageFunc torna "") no deixa cap
// enllaç trencat.
func TestDocxMarkdownSkipsImagesItCannotKeep(t *testing.T) {
	img := filepath.Join(t.TempDir(), "foto.png")
	if err := os.WriteFile(img, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	x := NewDocx(DocxOptions{Title: "Pla", Theme: GetTheme("")})
	x.AppendMarkdown("Abans\n\n![](" + filepath.ToSlash(img) + ")\n\nDesprés")
	data, _ := x.Pkg.Bytes()
	pk, _ := OpenBytes(data)
	md, err := DocxMarkdown(pk, func([]byte) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	// El títol del Word (DocxOptions.Title) és un paràgraf Title: un títol.
	if md != "# Pla\n\nAbans\n\nDesprés" {
		t.Fatalf("%q", md)
	}
}

func TestInlineMDMarks(t *testing.T) {
	for _, c := range []struct {
		runs []mdRun
		want string
	}{
		// Els espais queden fora de les marques.
		{[]mdRun{{text: "Hola "}, {text: " món ", st: mdStyle{bold: true}}, {text: "!"}}, "Hola  **món** !"},
		// Negreta que continua amb cursiva: no es tanca i es torna a obrir.
		{[]mdRun{{text: "a", st: mdStyle{bold: true}}, {text: "b", st: mdStyle{bold: true, italic: true}}}, "**a*b***"},
		{[]mdRun{{text: "x", st: mdStyle{link: "https://a.b/c d"}}}, "[x](https://a.b/c%20d)"},
		{[]mdRun{{text: "a`b", code: true}}, "``a`b``"},
		{[]mdRun{{text: "[nota] <b> a++b ~x~ _y_"}}, `\[nota\] \<b> a\+\+b \~x\~ \_y\_`},
	} {
		if got := inlineMD(c.runs); got != c.want {
			t.Errorf("%+v: %q, vull %q", c.runs, got, c.want)
		}
	}
	if got := escapeLines("# no és un títol\n1. ni una llista\n- ni això"); got != "\\# no és un títol\n1\\. ni una llista\n\\- ni això" {
		t.Errorf("%q", got)
	}
}

func TestHeroCoverRoundTrip(t *testing.T) {
	p := NewPptx(GetTheme(""), "Calaf")
	slides := []SlideSpec{
		{Layout: "hero", Title: "Calaf", Subtitle: "Una vila de l’Anoia"},
		{Layout: "hero", Title: "Patrimoni"},
		{Layout: "hero", Subtitle: "El mercat"},
	}
	if _, err := p.BuildSlides(DeckSpec{Slides: slides}); err != nil {
		t.Fatal(err)
	}
	out, err := PptxSlides(p.Pkg, nil)
	if err != nil || len(out) != len(slides) {
		t.Fatalf("read slides: %v / %v", out, err)
	}
	for i, want := range slides {
		if got := out[i]; got.Layout != "hero" || got.Title != want.Title || got.Subtitle != want.Subtitle || got.Body != "" {
			t.Errorf("lost cover layout or text: %+v", got)
		}
	}
}

func TestExternalCalloutOnBigNumber(t *testing.T) {
	p := NewPptx(GetTheme(""), "Edició externa")
	spec := DeckSpec{Slides: []SlideSpec{{Layout: "big_number", Title: "Evolució", Number: "240", Caption: "Visites"}}}
	if _, err := p.BuildSlides(spec); err != nil {
		t.Fatal(err)
	}
	slide := p.SlideParts()[0]
	if _, err := p.AddTextBox(slide, Box{900000, 5500000, 4900000, 500000}, "Revisat a Girona", TextOpts{Size: 1800}); err != nil {
		t.Fatal(err)
	}
	out, err := PptxSlides(p.Pkg, nil)
	if err != nil || len(out) != 1 {
		t.Fatalf("read slides: %v / %v", out, err)
	}
	sl := out[0]
	text := strings.Join([]string{sl.Body, sl.Left, sl.Right, sl.Caption, sl.Number}, " ")
	for _, word := range []string{"240", "Visites", "Revisat a Girona"} {
		if !strings.Contains(text, word) {
			t.Fatalf("lost external or original text %q: %+v", word, sl)
		}
	}
}

// Una presentació feta pel constructor torna a diapositives amb el mateix
// layout, els textos, la taula, el gràfic, la imatge i les notes.
func TestPptxSlidesRoundTrip(t *testing.T) {
	spec, err := ParseDeckSpec(sampleDeck)
	if err != nil {
		t.Fatal(err)
	}
	img := filepath.Join(t.TempDir(), "foto.png")
	if err := os.WriteFile(img, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	spec.Slides = append(spec.Slides, SlideSpec{Layout: "image", Title: "Equip", Body: "- **Persones** clau", Image: img})
	p := NewPptx(GetTheme(spec.Theme), spec.Title)
	if _, err := p.BuildSlides(spec); err != nil {
		t.Fatal(err)
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pk, err := OpenBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	images := 0
	slides, err := PptxSlides(pk, func(b []byte) string {
		images++
		return "images/x.png"
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(slides) != 10 {
		t.Fatalf("%d diapositives", len(slides))
	}
	want := []string{"title", "content", "section", "comparison", "big_number", "content", "two_columns", "content", "closing", "image"}
	for i, s := range slides {
		if !SlideLayout(s.Layout) {
			t.Errorf("diapositiva %d: layout %q", i+1, s.Layout)
		}
		if s.Layout != want[i] {
			t.Errorf("diapositiva %d: layout %q, vull %q (%+v)", i+1, s.Layout, want[i], s)
		}
	}
	if s := slides[0]; s.Title != "Pla de migració 2027" || s.Subtitle != "Comitè de direcció · octubre 2026" {
		t.Errorf("portada: %+v", s)
	}
	if s := slides[1]; !strings.Contains(s.Body, "- Costos d'infraestructura +38% en dos anys") || !strings.Contains(s.Body, "  - Riscos de seguretat") || s.Notes != "Començar per l'impacte econòmic." {
		t.Errorf("contingut: %+v", s)
	}
	if s := slides[3]; s.LeftTitle != "Públic" || s.RightTitle != "Privat" || !strings.Contains(s.Left, "Escala automàtica") || !strings.Contains(s.Right, "Control total") {
		t.Errorf("comparació: %+v", s)
	}
	if s := slides[4]; s.Number != spec.Slides[4].Number || s.Caption != spec.Slides[4].Caption || s.Body != "" {
		t.Errorf("xifra principal: %+v", s)
	}
	if c := slides[5].Chart; c == nil || c.Type != "column" || len(c.Series) != 2 || c.Series[1].Name != "Any 2" || c.Series[1].Values[1] != 60 || strings.Join(c.Categories, ",") != "A,B,C" {
		t.Errorf("gràfic: %+v", slides[5].Chart)
	}
	if c := slides[7].Chart; c == nil || c.Type != "doughnut" {
		t.Errorf("anell: %+v", slides[7].Chart)
	}
	if tb := slides[6].Table; len(tb) != 4 || tb[1][0] != "Pilot" || tb[3][2] != "2 mesos" {
		t.Errorf("taula: %+v", slides[6].Table)
	}
	if s := slides[9]; s.Image != "images/x.png" || !strings.Contains(s.Body, "**Persones** clau") || images != 1 {
		t.Errorf("imatge: %+v (%d imatges)", s, images)
	}
}
