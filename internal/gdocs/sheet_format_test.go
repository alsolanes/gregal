package gdocs

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestSheetDisplayMatchesWorkbook(t *testing.T) {
	b := Block{Name: "Data", Cells: map[string]string{}}
	for i, val := range []string{"12.30", "true", "cert", "false", "0012", "'0001", "12%", "0.1%", "1,4", "  -12", "  hi ", "=3", "=B1", "1E+06", "1.234567890123456789", "-6.0", "1.0E-9", "'98765432109876543219", "0", "123.012", "Llevant", "1.000,25", "'text", "'0001", "-3.1", "0,01", "1e-14", "15.4%", "=1+2"} {
		b.Cells[fmt.Sprintf("A%d", i+1)] = val
	}
	d := Doc{Kind: KindSheet, Blocks: []Block{b}}
	f, e := Workbook(d)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if e = calc(&d); e != nil {
		t.Fatal(e)
	}
	for k, v := range b.Cells {
		want := valorDe(f, b.Name, k)
		if got := d.Blocks[0].Values[k]; got != want {
			t.Errorf("%s %q: %q, want %q", k, v, got, want)
		}
	}
}

func TestSheetFormatAndCharts(t *testing.T) {
	st := obre(t)
	d, e := st.CreateSheet("Dades", "Dades", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	freeze := true
	p := SheetPatch{Cells: map[string]string{"A1": "Lloc", "B1": "Places", "A2": "Llevant", "B2": "23", "A3": "Garbi", "B3": "17", "B4": "=SUM(B2:B3)"},
		Formats: map[string]CellFormat{"A1": {Bold: true, Fill: "#A2C0F0", Color: "#112244", Align: "center", Border: true}, "B2": {Number: "currency", Italic: true}, "B3": {Number: "decimal"}},
		Charts:  &[]SheetChart{{Type: "column", Title: "Places", Range: "A1:B3"}}, Widths: map[string]int{"A": 150}, Frozen: &freeze}
	d, e = st.EditSheet(d.ID, d.Blocks[0].ID, p, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	f, e := Workbook(d)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	id, e := f.GetCellStyle("Dades", "A1")
	if e != nil || id == 0 {
		t.Fatal("missing cell style", e)
	}
	style, e := f.GetStyle(id)
	if e != nil || style.Font == nil || !style.Font.Bold || len(style.Fill.Color) == 0 {
		t.Fatalf("style %+v (%v)", style, e)
	}
	panes, e := f.GetPanes("Dades")
	if e != nil || panes.YSplit != 1 || !panes.Freeze {
		t.Fatal(panes, e)
	}
	file, e := f.WriteToBuffer()
	if e != nil {
		t.Fatal(e)
	}
	zipFile, e := zip.NewReader(bytes.NewReader(file.Bytes()), int64(file.Len()))
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, part := range zipFile.File {
		if strings.HasPrefix(part.Name, "xl/charts/chart") {
			found = true
		}
	}
	if !found {
		t.Fatal("expected editable Excel chart")
	}
	imported, e := st.Import("copia.xlsx", file.Bytes(), "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	s := imported.Blocks[0]
	if !s.Formats["A1"].Bold || !s.Frozen || len(s.Charts) != 1 || s.Charts[0].Range != "A1:B3" || s.Values["B4"] != "40" {
		t.Fatalf("xlsx import lost content: %+v", s)
	}
	odf, _, err := st.ExportPortable(d, "ods", "")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := st.Import("full.ods", odf, "", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	tab := restored.Blocks[0]
	if !tab.Frozen || tab.Formats["A1"] != p.Formats["A1"] || tab.Formats["B2"].Number != "currency" || tab.Values["B4"] != "40" {
		t.Fatalf("ODS lost formatting: %+v", tab)
	}
	d, e = st.SetCells(d.ID, d.Blocks[0].ID, map[string]string{"B2": "30"}, AuthorAgent, d.Version)
	if e != nil || !d.Blocks[0].Formats["A1"].Bold || d.Blocks[0].Values["B4"] != "47" {
		t.Fatal(d, e)
	}
	d, e = st.EditSheet(d.ID, d.Blocks[0].ID, SheetPatch{Formats: map[string]CellFormat{"A1": {}}, Charts: &[]SheetChart{}}, AuthorUser, d.Version)
	if e != nil || d.Blocks[0].Formats["A1"] != (CellFormat{}) || len(d.Blocks[0].Charts) != 0 {
		t.Fatal(d, e)
	}
	if _, e = st.EditSheet(d.ID, d.Blocks[0].ID, p, AuthorUser, 1); e == nil {
		t.Fatal("overwriting subsequent edits")
	}
	for _, bad := range []SheetPatch{
		{Formats: map[string]CellFormat{"A1": {Fill: "url(bad)"}}},
		{Formats: map[string]CellFormat{"A0": {Bold: true}}},
		{Widths: map[string]int{"B": 860000}},
		{Charts: &[]SheetChart{{Type: "line", Range: "A1:XFD1048576"}}},
		{Charts: &[]SheetChart{{Type: "url", Range: "A1:B2"}}},
	} {
		if _, e = st.EditSheet(d.ID, d.Blocks[0].ID, bad, AuthorUser, d.Version); !errors.Is(e, ErrInvalid) {
			t.Errorf("accepted %+v: %v", bad, e)
		}
	}
}

func TestSheetChartClearsSummary(t *testing.T) {
	tab := Block{Cells: map[string]string{"A1": "Lloc", "E8": "=D8/B8"}, Formats: map[string]CellFormat{"E9": {Bold: true}}}
	w, h := worksheetBounds(tab)
	if chartAnchor(w, h, 0) != "A11" || chartAnchor(w, h, 1) != "A30" || chartAnchor(7, 350, 0) != "I1" {
		t.Fatal("chart would cover data, formatting or an earlier chart")
	}
}

func TestSheetRenameKeepsQuotedAndLiveRefs(t *testing.T) {
	expr := `=IF(Dades!A1=2,"Dades!A1",'Dades'!B2)`
	if got := renameRef(expr, "Dades", "Preu d'avui"); got != `=IF('Preu d''avui'!A1=2,"Dades!A1",'Preu d''avui'!B2)` {
		t.Fatal(got)
	}
	st := obre(t)
	d := sampleFiles(t, st)["ods"]
	d, e := st.EditSheet(d.ID, d.Blocks[0].ID, SheetPatch{Name: "Llocs"}, AuthorUser, d.Version)
	if e != nil || d.Blocks[1].Cells["B1"] != "=Llocs!B4+1" || d.Blocks[1].Values["B1"] != "41" || d.Blocks[1].Version != d.Version {
		t.Fatal(d, e)
	}
}
