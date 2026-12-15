package gdocs

import (
	"gregal/internal/ooxml"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func chartFixture(t *testing.T, st *Store) Doc {
	t.Helper()
	d, err := st.CreateSheet("Vendes", "L'estiu a Gràcia", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	freeze := true
	p := SheetPatch{
		Cells: map[string]string{"B2": "Mercat", "C2": "Juny", "D2": "Juliol",
			"B3": "Mataró", "C3": "18", "D3": "20", "B4": "Olot", "C4": "32", "D4": "41",
			"B5": "Palamós", "C5": "13", "D5": "=SUM(C3:C4)"},
		Widths:  map[string]int{"B": 163, "E": 69, "G": 169},
		Formats: map[string]CellFormat{"B2": {Bold: true, Fill: "#A2C0F0"}, "D6": {Number: "currency", Fill: "#FEF1D2", Border: true}},
		Charts: &[]SheetChart{{Type: "column", Title: "Visites per mercat", Range: "B2:D5"},
			{Type: "line", Title: "Visites per mes", Range: "B2:D5"},
			{Type: "pie", Title: "Quotes de juny", Range: "B2:C5"},
			{Type: "bar", Title: "Juny & juliol", Range: "B2:D5"}},
		Frozen: &freeze,
	}
	d, err = st.EditSheet(d.ID, d.Blocks[0].ID, p, AuthorUser, d.Version)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCalcChartFiles(t *testing.T) {
	dir := os.Getenv("GREGAL_TEST_OFFICE_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	st := obre(t)
	d := chartFixture(t, st)
	f, err := Workbook(d)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err = f.SaveAs(filepath.Join(dir, "gregal-charts.xlsx")); err != nil {
		t.Fatal(err)
	}
	buf, _, err := st.ExportPortable(d, "ods", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "gregal-charts.ods"), buf, 0600); err != nil {
		t.Fatal(err)
	}
	from, err := os.ReadFile(filepath.Join(dir, "returned", "gregal-charts.ods"))
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	checkODSChart(t, st, d, from, true)
}

func TestODFChartRoundTrip(t *testing.T) {
	st := obre(t)
	d := chartFixture(t, st)
	buf, _, e := st.ExportPortable(d, "ods", "")
	if e != nil {
		t.Fatal(e)
	}
	checkODSChart(t, st, d, buf, false)
}

func checkODSChart(t *testing.T, st *Store, want Doc, buf []byte, calc bool) {
	t.Helper()
	got, e := st.Import("Gràcia.ods", buf, "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	b, ref := got.Blocks[0], want.Blocks[0]
	if b.Name != ref.Name || !slices.Equal(b.Charts, ref.Charts) {
		t.Errorf("restored %q / %+v, want %q / %+v", b.Name, b.Charts, ref.Name, ref.Charts)
	}
	if !calc && (!maps.Equal(b.Widths, ref.Widths) || !maps.Equal(b.Formats, ref.Formats)) {
		t.Errorf("wrong widths %v or formats %+v, expected %v and %+v", b.Widths, b.Formats, ref.Widths, ref.Formats)
	}
	if b.Values["D5"] != "50" {
		t.Errorf("wrong sum: %s (%s)", b.Values["D5"], b.Cells["D5"])
	}
	if _, ok := b.Cells["D6"]; ok {
		t.Errorf("styled blank should have no value")
	}
	got, e = st.SetCells(got.ID, b.ID, map[string]string{"C3": "21"}, AuthorUser, got.Version)
	if e != nil {
		t.Fatal(e)
	}
	if next := got.Blocks[0]; next.Values["D5"] != "53" || !slices.Equal(next.Charts, ref.Charts) {
		t.Errorf("after edit: %+v %v", next.Charts, next.Values)
	}
}

func TestODFGraphRejectsUnsupportedBindings(t *testing.T) {
	c := SheetChart{Type: "line", Title: "x", Range: "B2:D5"}
	raw, _, err := odfChart("Dades", c, 14, 9)
	if err != nil {
		t.Fatal(err)
	}
	r := odfReader{}
	valid := strings.ReplaceAll(string(raw), "&#39;", "")
	for _, s := range []string{"'Dades'.C3:'Dades'.C5", "$Dades.$C$3:.$C$5", "Dades.C3:C5"} {
		col, row, last, ok := chartCells(s, "Dades")
		if !ok || col != 3 || row != 3 || last != 5 {
			t.Fatalf("missed reference %q", s)
		}
	}
	for _, s := range []string{"Dades.C3:Dades.D5", "Dades.C3:Dades.A1", "Other.C3:Other.C5", "Dades.C3:Other.C5", "C3:C5", "Dades.XFE1:Dades.XFE5"} {
		if _, _, _, ok := chartCells(s, "Dades"); ok {
			t.Errorf("accepted %q", s)
		}
	}
	for _, mod := range []string{valid, strings.Replace(valid, "Dades.C5", "Other.C5", 1), strings.Replace(valid, "Dades.C3", "Dades.D3", 1), strings.Replace(valid, "Dades.D2", "Dades.D1", 1), strings.Replace(valid, "chart:line", "chart:scatter", 1)} {
		p, e := ooxml.Parse([]byte(mod))
		if e != nil {
			t.Fatal(e)
		}
		_, ok := r.readChart(p.First("chart:chart"), "Dades")
		if ok != (mod == valid) {
			t.Errorf("incorrect acceptance: %t", ok)
		}
	}
}
