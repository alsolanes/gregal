package ooxml

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestChartEditableWorkbook(t *testing.T) {
	c := ChartSpec{Type: "column", Categories: []string{"=B3", "Girona"}, Series: []ChartSeries{
		{Name: "=A1", Values: FlexNumbers{0, 41}}, {Name: "Juny", Values: FlexNumbers{8, -3.25}},
	}}
	p := NewPptx(GetTheme(""), "Concerts")
	if _, err := p.BuildSlides(DeckSpec{Slides: []SlideSpec{{Layout: "content", Title: "Prova", Chart: &c}}}); err != nil {
		t.Fatal(err)
	}
	first := p.SlideParts()[0]
	second, err := p.DuplicateSlide(0, -1)
	if err != nil {
		t.Fatal(err)
	}
	a, b := checkChartBook(t, p, first), checkChartBook(t, p, second)
	if a == b || a == "" || b == "" {
		t.Fatal("duplicate lost independent data")
	}
	if err := p.DeleteSlide(0); err != nil {
		t.Fatal(err)
	}
	if p.Pkg.Has(a) || checkChartBook(t, p, second) != b {
		t.Fatal("wrong workbook after deletion")
	}
	if issues := Validate(p.Pkg); len(issues) > 0 {
		t.Fatal(issues)
	}
	verifyChartValues(t, p, b)
}

func checkChartBook(t *testing.T, p *Pptx, slide string) string {
	t.Helper()
	charts := p.Pkg.ByType(slide, RelChart)
	if len(charts) != 1 {
		t.Fatal("missing chart")
	}
	part := charts[0]
	doc, err := p.Pkg.XML(part)
	if err != nil {
		t.Fatal(err)
	}
	tag := doc.Root().Child("c:externalData")
	book, rel, ok := p.Pkg.RelByID(part, tag.Get("r:id"))
	if !ok || rel.Type != relWorkbook || p.Pkg.ContentType(book) != ctWorkbook {
		t.Fatal("missing workbook relationship")
	}
	raw, _ := p.Pkg.Raw(part)
	for _, s := range []string{"Sheet1!$A$2:$A$3", "Sheet1!$B$1", "Sheet1!$C$1", "Sheet1!$B$2:$B$3", "Sheet1!$C$2:$C$3"} {
		if !strings.Contains(string(raw), s) {
			t.Errorf("missing series formula %s", s)
		}
	}
	return book
}

func verifyChartValues(t *testing.T, p *Pptx, b string) {
	t.Helper()
	raw, _ := p.Pkg.Raw(b)
	wb, err := excelize.OpenReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = wb.Close() }()
	for cell, want := range map[string]string{"A2": "=B3", "A3": "Girona", "B1": "=A1", "B2": "0", "C1": "Juny", "C3": "-3.25"} {
		got, err := wb.GetCellValue("Sheet1", cell)
		if err != nil || got != want {
			t.Errorf("%s = %q, want %q (%v)", cell, got, want, err)
		}
		if formula, err := wb.GetCellFormula("Sheet1", cell); err != nil || formula != "" {
			t.Errorf("formula in %s: %q, %v", cell, formula, err)
		}
	}
}
