package gdocs

import (
	"reflect"
	"strings"
	"testing"

	"gregal/internal/ooxml"
)

func TestODFDeckNativeCharts(t *testing.T) {
	st := obre(t)
	doc := Doc{Kind: KindDeck, Title: "Evolució"}
	types := []string{"column", "bar", "line", "pie", "doughnut"}
	for _, kind := range types {
		chart := &ooxml.ChartSpec{Type: kind, Title: "Maig & juny", Categories: []string{"Palamós", "Ribes <3", "=B3"},
			Series: []ooxml.ChartSeries{{Name: "Matí", Values: ooxml.FlexNumbers{41, 0, 9.25}}, {Name: "Tarda", Values: ooxml.FlexNumbers{-10, 42, 14}}}}
		if kind == "pie" || kind == "doughnut" {
			chart.Series = chart.Series[:1]
		}
		slide := &ooxml.SlideSpec{Layout: "content", Title: "Concerts", Chart: chart, Boxes: map[string]ooxml.SlideBox{"visual": {X: .4, Y: .3, W: .5, H: .5}}}
		doc.Blocks = append(doc.Blocks, Block{Slide: slide})
	}
	data, _, err := st.ExportPortable(doc, "odp", "")
	if err != nil {
		t.Fatal(err)
	}
	d, err := st.Import("Concerts.odp", data, "", AuthorUser)
	if err != nil || len(d.Blocks) != len(types) {
		t.Fatalf("imported %d slides, %v", len(d.Blocks), err)
	}
	for i, b := range d.Blocks {
		if !reflect.DeepEqual(b.Slide.Chart, doc.Blocks[i].Slide.Chart) || b.Slide.Image != "" || len(b.Slide.Table) != 0 || b.Slide.Boxes["visual"].W != .5 {
			t.Errorf("%s slide lost editable content: %+v, chart %+v", types[i], b.Slide, b.Slide.Chart)
		}
	}
}

func TestODFDeckRejectsInvalidChartData(t *testing.T) {
	chart := &ooxml.ChartSpec{Type: "line", Categories: []string{"A", "B"}, Series: []ooxml.ChartSeries{{Name: "N", Values: ooxml.FlexNumbers{10, 15}}}}
	table, err := localChartTable(chart)
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := chartDocument("local-table", SheetChart{Type: "line", Range: "A1:B3"}, 15, 10, table)
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range [][2]string{
		{`office:value="15"`, `office:value="NaN"`},
		{`office:value="15"`, `office:value=""`},
		{`office:value="15"`, `office:value="15" table:formula="of:=A1"`},
		{`local-table.$B$2`, `another.$B$2`},
		{`xlink:href="."`, `xlink:href="https://invalid.example/"`},
		{`<table:table-row>`, `<table:table-row table:number-rows-repeated="1000000">`},
	} {
		s := strings.Replace(string(raw), edit[0], edit[1], 1)
		n, err := ooxml.Parse([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		var r odfReader
		if s == string(raw) || r.slideChart(n.First("chart:chart")) != nil {
			t.Errorf("expected unsupported chart after %s", edit[1])
		}
	}
}
