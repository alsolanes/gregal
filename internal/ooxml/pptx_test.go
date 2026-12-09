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

const sampleDeck = `{
 "title": "Pla de migració 2027",
 "theme": "default",
 "slides": [
  {"layout":"title","title":"Pla de migració 2027","subtitle":"Comitè de direcció · octubre 2026"},
  {"layout":"content","title":"Per què migrem","bullets":["Costos d'infraestructura +38% en dos anys","Plataforma actual sense suport des del 2027","  Riscos de seguretat sense pegats","Temps de desplegament: 3 setmanes"],"notes":"Començar per l'impacte econòmic."},
  {"layout":"section","title":"Opcions","subtitle":"Tres camins avaluats"},
  {"layout":"comparison","title":"Núvol públic vs. privat","left_title":"Públic","left":"- Escala automàtica\n- Pagament per ús","right_title":"Privat","right":"- Control total\n- Inversió inicial alta"},
  {"layout":"big_number","title":"Estalvi anual estimat","number":"1,2 M€","caption":"a partir del segon any, amb l'opció B"},
  {"layout":"content","title":"Cost per opció","chart":{"type":"column","categories":["A","B","C"],"series":[{"name":"Any 1","values":[120,85,200]},{"name":"Any 2","values":[90,60,150]}]}},
  {"layout":"two_columns","title":"Calendari","left":"1. Pilot (T1)\n2. Migració (T2–T3)\n3. Tancament (T4)","table":[["Fase","Inici","Durada"],["Pilot","Gen","2 mesos"],["Migració","Abr","5 mesos"],["Tancament","Oct","2 mesos"]]},
  {"layout":"content","title":"Repartiment del pressupost","chart":{"type":"doughnut","categories":["Infra","Equip","Llicències"],"series":[{"name":"Pressupost","values":[50,35,15]}]}},
  {"layout":"closing","title":"Gràcies","subtitle":"Preguntes?"}
 ]
}`

func TestBuildDeckIsValid(t *testing.T) {
	spec, err := ParseDeckSpec(sampleDeck)
	if err != nil {
		t.Fatal(err)
	}
	p := NewPptx(GetTheme(spec.Theme), spec.Title)
	warns, err := p.BuildSlides(spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) > 0 {
		t.Fatalf("avisos: %v", warns)
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pk, err := OpenBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if iss := Validate(pk); len(iss) > 0 {
		t.Fatalf("problemes: %v", iss)
	}
	p2, _ := OpenPptx(pk)
	if n := len(p2.SlideParts()); n != 9 {
		t.Fatalf("diapositives: %d", n)
	}
	inv := Inventory(p2)
	if !strings.Contains(inv, "1,2 M€") || !strings.Contains(inv, "Comitè de direcció") {
		t.Fatalf("inventari:\n%s", inv)
	}
	if out := os.Getenv("GREGAL_OOXML_OUT"); out != "" {
		os.WriteFile(filepath.Join(out, "deck.pptx"), data, 0o644)
	}
}

func TestTemplateDeckOps(t *testing.T) {
	p, err := PptxFromTemplate("testdata/lo.pptx")
	if err != nil {
		t.Fatal(err)
	}
	before := len(p.SlideParts())
	if _, err := p.DuplicateSlide(0, -1); err != nil {
		t.Fatal(err)
	}
	if err := p.MoveSlide(before, 0); err != nil {
		t.Fatal(err)
	}
	if err := p.DeleteSlide(1); err != nil {
		t.Fatal(err)
	}
	if _, err := p.BuildSlides(DeckSpec{Slides: []SlideSpec{{Layout: "content", Title: "Nova", Bullets: []string{"u", "dos"}}, {Layout: "big_number", Title: "Xifra", Number: "42%"}}}); err != nil {
		t.Fatal(err)
	}
	n, err := FillShapes(p, 0, map[string]string{"title": "Títol nou"})
	if err != nil || n != 1 {
		t.Fatalf("fill: %d %v", n, err)
	}
	data, _ := p.Pkg.Bytes()
	pk, _ := OpenBytes(data)
	orig, _ := Open("testdata/lo.pptx")
	if iss := NewIssues(pk, orig); len(iss) > 0 {
		t.Fatalf("problemes nous: %v", iss)
	}
	p2, _ := OpenPptx(pk)
	if got := len(p2.SlideParts()); got != before+2 {
		t.Fatalf("diapositives %d, esperades %d", got, before+2)
	}
	inv := Inventory(p2)
	if !strings.Contains(inv, "Títol nou") || !strings.Contains(inv, "42%") {
		t.Fatalf("inventari:\n%s", inv)
	}
	if out := os.Getenv("GREGAL_OOXML_OUT"); out != "" {
		os.WriteFile(filepath.Join(out, "tpl.pptx"), data, 0o644)
	}
}

// Les caixes manuals (fraccions de la diapositiva) van al pptx tal qual:
// text, columnes, imatge i gràfic; el que no s'ha mogut es queda al layout.
func TestBuildSlideManualBoxes(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 20))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "foto.png"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	frac := func(b Box) SlideBox {
		return SlideBox{X: float64(b.X) / SlideW, Y: float64(b.Y) / SlideH, W: float64(b.CX) / SlideW, H: float64(b.CY) / SlideH}
	}
	title := Box{1000000, 500000, 6000000, 800000}
	pic := Box{6000000, 2000000, 4000000, 4000000}
	left := Box{600000, 3000000, 3000000, 2500000}
	chart := Box{500000, 2500000, 5000000, 3000000}
	spec := DeckSpec{Slides: []SlideSpec{
		{Layout: "image", Title: "Foto", Body: "Peu", Image: "foto.png", Boxes: map[string]SlideBox{"title": frac(title), "image": frac(pic)}},
		{Layout: "comparison", Title: "A o B", LeftTitle: "A", Left: "- u", RightTitle: "B", Right: "- dos", Boxes: map[string]SlideBox{"left": frac(left)}},
		{Layout: "content", Title: "Xifres", Chart: &ChartSpec{Type: "bar", Categories: []string{"T1"}, Series: []ChartSeries{{Name: "V", Values: FlexNumbers{3}}}}, Boxes: map[string]SlideBox{"visual": frac(chart)}},
		{Layout: "image", Title: "Foto", Body: "Peu", Image: "foto.png"},
	}}
	p := NewPptx(GetTheme(""), "Caixes")
	p.BaseDir = dir
	if warns, err := p.BuildSlides(spec); err != nil || len(warns) > 0 {
		t.Fatal(err, warns)
	}
	find := func(slide int, ok func(ShapeInfo) bool) ShapeInfo {
		for _, sh := range p.Shapes(p.SlideParts()[slide]) {
			if ok(sh) {
				return sh
			}
		}
		t.Fatalf("diapositiva %d: forma no trobada", slide+1)
		return ShapeInfo{}
	}
	text := func(s string) func(ShapeInfo) bool {
		return func(sh ShapeInfo) bool { return sh.Kind == "text" && strings.Contains(sh.Text, s) }
	}
	kind := func(k string) func(ShapeInfo) bool { return func(sh ShapeInfo) bool { return sh.Kind == k } }
	for _, c := range []struct {
		name  string
		slide int
		ok    func(ShapeInfo) bool
		want  Box
	}{
		{"títol", 0, text("Foto"), title},
		// La imatge (2:1) s'encaixa centrada dins la seva caixa, com object-fit: contain.
		{"imatge", 0, kind("picture"), Box{6000000, 3000000, 4000000, 2000000}},
		// Una columna moguda va sencera, amb el seu títol.
		{"columna", 1, func(sh ShapeInfo) bool { return text("u")(sh) && strings.Contains(sh.Text, "A") }, left},
		{"gràfic", 2, kind("chart"), chart},
	} {
		if b := find(c.slide, c.ok).Box; !nearBox(b, c.want) {
			t.Errorf("%s: %s, vol %s", c.name, b.In(), c.want.In())
		}
	}
	// El text que no s'ha mogut és on el deixa la diapositiva sense caixes.
	if a, b := find(0, text("Peu")).Box, find(3, text("Peu")).Box; a != b {
		t.Errorf("el text sense caixa s'ha mogut: %s vs %s", a.In(), b.In())
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pk, _ := OpenBytes(data)
	if iss := Validate(pk); len(iss) > 0 {
		t.Fatalf("problemes: %v", iss)
	}
}

// nearBox diu si dues caixes són iguals llevat de l'arrodoniment de les fraccions.
func nearBox(a, b Box) bool {
	d := func(x, y int) bool { return x-y < 20 && y-x < 20 }
	return d(a.X, b.X) && d(a.Y, b.Y) && d(a.CX, b.CX) && d(a.CY, b.CY)
}

func TestCheckBoxes(t *testing.T) {
	if err := CheckBoxes(map[string]SlideBox{"title": {0.1, 0.1, 0.5, 0.2}, "image": {0, 0, 1, 1}}); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]map[string]SlideBox{
		"rol":    {"logo": {0, 0, 0.5, 0.5}},
		"fora":   {"title": {0.8, 0, 0.5, 0.2}},
		"petita": {"body": {0.1, 0.1, 0, 0.2}},
		"neg":    {"body": {-0.2, 0.1, 0.3, 0.2}},
	} {
		if CheckBoxes(b) == nil {
			t.Errorf("%s: s'havia de refusar", name)
		}
	}
}
