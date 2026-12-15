package gdocs

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"testing"
)

func TestGridReferences(t *testing.T) {
	for _, test := range []struct {
		axis                      string
		index, count              int
		scope, target, expr, want string
	}{
		{"row", 2, 3, "Dades", "Dades", `=SUM(A1:$B$3)+$A2+C$15+LOG10(A1)+"C2"&"B2""B8"`, `=SUM(A1:$B$6)+$A5+C$18+LOG10(A1)+"C2"&"B2""B8"`},
		{"row", 2, -2, "Taula", "Dades", `=SUM(Dades!A1:A4)+A2+DADES!C3+Dades!B4`, `=SUM(Dades!A1:A2)+A2+#REF!+Dades!B2`},
		{"column", 1, 1, "Dades", "Dades", "=SUM(A1:AA4)+Altres!A2+$B$4+B$2+$C2", "=SUM(B1:AB4)+Altres!A2+$C$4+C$2+$D2"},
		{"column", 2, -2, "Dades", "Dades", `=A1+D1+$C8+SUM(C2:F6)+SUM(B2:C5)+SUM($A:$D)`, `=A1+B1+#REF!+SUM(B2:D6)+SUM(#REF!)+SUM($A:$B)`},
		{"row", 3, -2, "Sheet2", "L'Alba", `='L''Alba'!$X$9+'Dades 2'!A4+LAlba!A9`, `='L''Alba'!$X$7+'Dades 2'!A4+LAlba!A9`},
		{"row", 2, 1, "F1", "F1", `=SUM(1:4)+SUM(C:D)+Table_B3+E1+1E2+F1!A2+Òrgan!A2+"A2"`, `=SUM(1:5)+SUM(C:D)+Table_B3+E1+1E2+F1!A3+Òrgan!A2+"A2"`},
		{"row", 2, 1, "F1", "F1", `=A1048576`, `=#REF!`},
		{"row", 2, -2, "F", "F", `=SUM(A1:B2)+SUM(B4:B2)+SUM(B2:B3)`, `=SUM(A1:B1)+SUM(B2:B2)+SUM(#REF!)`},
		{"row", 1, 2, "F1", "F1", `A12`, `A12`},
	} {
		q := GridShift{Axis: test.axis, Index: test.index, Count: test.count}
		if got := q.formula(test.expr, test.scope, test.target); got != test.want {
			t.Errorf("%s => %s, want %s", test.expr, got, test.want)
		}
	}
}

func TestGridTransferAndUndo(t *testing.T) {
	s := obre(t)
	d, e := s.CreateSheet("Dades", "Dades", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	k := d.Blocks[0].ID
	d, e = s.InsertSheet(d.ID, k, "Totals", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.EditSheet(d.ID, k, SheetPatch{
		Cells:   map[string]string{"A1": "Lloc", "B1": "Preu", "A2": "Est", "B2": "23", "A3": "Nord", "B3": "17", "B4": "=SUM(B2:B3)"},
		Formats: map[string]CellFormat{"B2": {Number: "currency"}, "A4": {Bold: true}},
		Widths:  map[string]int{"B": 142}, Charts: &[]SheetChart{{Type: "column", Range: "A1:B3"}},
	}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.SetCells(d.ID, d.Blocks[1].ID, map[string]string{"C1": "=Dades!B4+1", "C2": "=Dades!B2"}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range []struct {
		axis    string
		from, n int
	}{
		{"row", 2, 1}, {"row", 2, -1}, {"column", 2, 2}, {"column", 2, -1},
	} {
		latest, _ := s.Get(d.ID)
		op := GridEdit{Base: latest.Version, Shift: &GridShift{Block: k, Axis: a.axis, Index: a.from, Count: a.n}}
		next, undo, err := s.EditGrid(d.ID, op)
		if err != nil {
			t.Fatal(err)
		}
		x, y := next.Blocks[0], next.Blocks[1]
		if len(undo) != 2 || x.Version != next.Version || y.Version != next.Version {
			t.Fatalf("no version update: %+v", next)
		}
		if a.axis == "row" && a.n > 0 {
			if x.Cells["B5"] != "=SUM(B3:B4)" || x.Charts[0].Range != "A1:B4" || y.Cells["C1"] != "=Dades!B5+1" || y.Values["C1"] != "41" || x.Formats["B3"].Number != "currency" {
				t.Errorf("inserted row: %+v", next)
			}
		}
		if a.axis == "row" && a.n < 0 {
			if x.Cells["B3"] != "=SUM(B2:B2)" || y.Cells["C2"] != "=#REF!" || y.Values["C1"] != "18" || x.Charts[0].Range != "A1:B2" {
				t.Errorf("deleted row: %+v", next)
			}
		}
		if a.axis == "column" && a.n > 0 {
			if x.Widths["D"] != 142 || x.Cells["D4"] != "=SUM(D2:D3)" || y.Values["C1"] != "41" || x.Charts[0].Range != "A1:D3" {
				t.Errorf("inserted columns: %+v", next)
			}
		}
		if a.axis == "column" && a.n < 0 {
			if len(x.Charts) != 0 || len(x.Widths) != 0 || y.Cells["C1"] != "=#REF!+1" {
				t.Errorf("deleted column: %+v", next)
			}
		}
		if _, _, e = s.EditGrid(d.ID, op); !errors.Is(e, ErrNewerVersion) {
			t.Errorf("stale %v", e)
		}
		back, redo, e := s.EditGrid(d.ID, GridEdit{Base: next.Version, Patches: undo})
		if e != nil || len(redo) != 2 {
			t.Fatalf("undo: %v %+v", e, redo)
		}
		for i, original := range d.Blocks {
			restored := back.Blocks[i]
			if !maps.Equal(restored.Cells, original.Cells) || !maps.Equal(restored.Formats, original.Formats) || !maps.Equal(restored.Widths, original.Widths) || !slices.Equal(restored.Charts, original.Charts) || !maps.Equal(restored.Values, original.Values) {
				t.Fatalf("original %v undo %v", original, restored)
			}
		}
	}
}

func TestGridBounds(t *testing.T) {
	s := obre(t)
	d, e := s.CreateSheet("Dades", "Dades", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	k := d.Blocks[0].ID
	d, e = s.EditSheet(d.ID, k, SheetPatch{Cells: map[string]string{"XFD1048576": "last"}}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	for _, op := range []GridShift{{k, "column", 1, 2}, {k, "row", 1, 1}, {k, "bad", 1, -1}, {k, "row", 1, 0}, {k, "column", 0, -2}, {k, "row", 1048576, -2}, {k, "column", 1, -(1 << 30)}} {
		if _, _, e := s.EditGrid(d.ID, GridEdit{Base: d.Version, Shift: &op}); e == nil {
			t.Errorf("accepted %+v", op)
		}
	}
	read, _ := s.Get(d.ID)
	if d.Version != read.Version || read.Blocks[0].Values["XFD1048576"] != "last" {
		t.Fatal("data lost")
	}
}

func TestSparseShapeHasABudget(t *testing.T) {
	b := Block{Name: "Data", Cells: map[string]string{"XFD1": "wide", "A60000": "end"}}
	left := maxExcelSlots
	if last, e := capacityOf(b, false, &left); e != nil || last != "A60000" || left != maxExcelSlots-16384-1-60000 {
		t.Fatalf("footprint %s %d %v", last, left, e)
	}
	for i := 1; i <= 200; i++ {
		b.Cells["XFD"+strconv.Itoa(i)] = "wide"
	}
	if f, e := Workbook(Doc{Kind: KindSheet, Blocks: []Block{b}}); e == nil {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
		t.Fatal("oversized workbook")
	}
	left = maxExcelSlots
	if _, err := readWorksheet(nil, "Data", []byte(`<worksheet><sheetData><row><c r="XFD1"/></row><row r="1048577"><c r="A2"/></row></sheetData></worksheet>`), &left); err == nil {
		t.Fatal("invalid dimensions")
	}
}
func TestGridBrokenReference(t *testing.T) {
	d := Doc{Kind: KindSheet, Blocks: []Block{{Name: "Data", Cells: map[string]string{"A1": "=#REF!", "A2": "=#REF!+4", "A3": "=SUM(#REF!)"}}}}
	if e := calc(&d); e != nil {
		t.Fatal(e)
	}
	for key, v := range d.Blocks[0].Values {
		if v != "#REF!" {
			t.Errorf("%s %q", key, v)
		}
	}
}

func TestFormulaWorkAndReferenceErrors(t *testing.T) {
	b := Block{Name: "Data", Cells: map[string]string{
		"A1": "=#REF!", "A2": "=SUM(A1:A1)", "B2": "=A2*3", "A3": `="A1"&"#REF!"`,
		"B1": "=SUM(A3:A4)", "C1": "=SUM(C1:C90000)",
	}}
	d := Doc{Kind: KindSheet, Blocks: []Block{b}}
	if e := calc(&d); e != nil {
		t.Fatal(e)
	}
	for _, key := range []string{"A1", "A2", "B2", "C1"} {
		if d.Blocks[0].Values[key] != "#REF!" {
			t.Error(key, d.Blocks[0].Values)
		}
	}
	if d.Blocks[0].Values["A3"] != "A1#REF!" {
		t.Fatal(d.Blocks[0].Values)
	}
	for i := 1; i < 2000; i++ {
		b.Cells["D"+strconv.Itoa(i)] = "=D" + strconv.Itoa(i+1)
	}
	if e := formulaErrors(&d); e[cela{"data", 4, 1}] != "#CALC!" {
		t.Fatalf("unbounded chain: %d", len(e))
	}
	for _, raw := range []string{`=WEBSERVICE(A2)`, `=_xlfn.WEBSERVICE (A1)`, `=DDE(A1,A2,A3)`, `=SUM( A1 | A2)`} {
		if e := checkFormula(raw); e == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	if err := checkFormula(`="A|B: WEBSERVICE(A2)"`); err != nil {
		t.Fatal(err)
	}
}
