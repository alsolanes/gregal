package gdocs

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/ooxml"
)

func sampleFiles(t *testing.T, s *Store) map[string]Doc {
	t.Helper()
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	doc, e := s.Create("Proposta", "# Cala Aurora\n\nUn **espai** de trobada, conèixer el barri i el [programa](https://example.org/pla?a=1&b=2).\n\n## Calendari\n\n- Divendres\n- Dissabte\n\n| Lloc | Dia |\n| --- | --- |\n| Plaça | 14 |\n\n[pagebreak]\n\nSegona pàgina.", AuthorUser)
	check(e)
	_, raw := pngFile(t)
	src, e := s.AddImage(doc.ID, raw)
	check(e)
	doc, e = s.Insert(doc.ID, doc.Blocks[len(doc.Blocks)-1].ID, "![]("+src+")", AuthorUser)
	check(e)
	sheet, e := s.CreateSheet("Pressupost", "Dades", AuthorUser)
	check(e)
	sheet, e = s.SetCells(sheet.ID, sheet.Blocks[0].ID, map[string]string{"A1": "Lloc", "B1": "Places", "A2": "Llevant", "B2": "23", "A3": "Garbi", "B3": "17", "A4": "Total", "B4": "=SUM(B2:B3)", "E4": "'0012", "C7": "=IF(B4>10,\"sí\",\"no\")"}, AuthorUser, 1)
	check(e)
	sheet, e = s.InsertSheet(sheet.ID, sheet.Blocks[0].ID, "Resum", AuthorUser)
	check(e)
	sheet, e = s.SetCells(sheet.ID, sheet.Blocks[1].ID, map[string]string{"A1": "Places totals", "B1": "=Dades!B4+1"}, AuthorUser, sheet.Version)
	check(e)
	deck, e := s.CreateDeck("Taller")
	check(e)
	deck, e = s.InsertSlide(deck.ID, "", ooxml.SlideSpec{Layout: "title", Title: "Obrim el taller", Subtitle: "Setembre 2027", Notes: "Recordar el pressupost."}, AuthorUser)
	check(e)
	deck, e = s.InsertSlide(deck.ID, deck.Blocks[0].ID, ooxml.SlideSpec{Layout: "two_columns", Title: "Calendari", Left: "Llevant", Right: "Garbi"}, AuthorUser)
	check(e)
	deck, e = s.InsertSlide(deck.ID, deck.Blocks[1].ID, ooxml.SlideSpec{Layout: "content", Title: "Inscripcions", Table: [][]string{{"Poble", "Places"}, {"Llevant", "23"}, {"Garbi", "17"}}}, AuthorUser)
	check(e)
	return map[string]Doc{"odt": doc, "ods": sheet, "odp": deck}
}

func TestOpenDocumentRoundTrip(t *testing.T) {
	s := obre(t)
	for ext, original := range sampleFiles(t, s) {
		t.Run(ext, func(t *testing.T) {
			b, mime, e := s.ExportPortable(original, ext, "")
			if e != nil {
				t.Fatal(e)
			}
			r, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if e != nil || len(r.File) < 4 || r.File[0].Name != "mimetype" || r.File[0].Method != zip.Store || len(r.File[0].Extra) > 0 || string(b[38:38+len(mime)]) != mime {
				t.Fatalf("package header %v", e)
			}
			d, e := s.Import("Nou."+ext, b, "", AuthorUser)
			if e != nil {
				t.Fatal(e)
			}
			if d.Kind != original.Kind || d.ID == original.ID || d.Title != "Nou" {
				t.Fatalf("doc %v", d)
			}
			switch ext {
			case "odt":
				for _, expected := range []string{"# Cala Aurora", "**espai**", "[programa]", "## Calendari", "- Dissabte", "Plaça", "[pagebreak]", "![](images/"} {
					if !strings.Contains(d.Markdown(), expected) {
						t.Errorf("missing %s in %s", expected, d.Markdown())
					}
				}
			case "ods":
				if len(d.Blocks) != 2 || d.Blocks[0].Cells["B4"] != "=SUM(B2:B3)" || d.Blocks[1].Cells["B1"] != "=Dades!B4+1" || d.Blocks[0].Values["B4"] != "40" || d.Blocks[1].Values["B1"] != "41" || d.Blocks[0].Values["E4"] != "0012" || d.Blocks[0].Values["C7"] != "sí" {
					t.Fatalf("%+v", d.Blocks)
				}
				data, _, e := s.ExportPortable(d, "csv", d.Blocks[1].ID)
				if e != nil || string(data) != "Places totals,41\n" {
					t.Fatalf("second sheet: %q, %v", data, e)
				}
			case "odp":
				if len(d.Blocks) != 3 || d.Blocks[0].Slide.Notes != "Recordar el pressupost." || d.Blocks[1].Slide.Layout != "two_columns" || d.Blocks[1].Slide.Right != "Garbi" || len(d.Blocks[2].Slide.Table) != 3 {
					t.Fatalf("slides: %+v", d.Blocks)
				}
			}
		})
	}
}

func TestOpenDocumentFormula(t *testing.T) {
	for _, v := range []string{`=SUM('Nou espai'!$A$2:$C$4)`, `=IF($B1>54,"A1:B3,3",4)`, `=LOG10(C5)+Dades!A1`, `=ROUND(SUM(F1:F7)/12,0)`} {
		f, e := odfFormula(v, true)
		if e != nil {
			t.Fatal(e)
		}
		round, e := odfFormula(f, false)
		if e != nil || round != v {
			t.Errorf("%s produces %s -> %s (%v)", v, f, round, e)
		}
	}
	for _, v := range []string{`of:=['file:///other'#$X.A1]`, `bad:=3`, `of:=DDE("x"|"y")`, `of:=SUM([.A1:.B2]` + "\""} {
		if _, e := odfFormula(v, false); e == nil {
			t.Errorf("accepted %s", v)
		}
	}
}

func TestDelimitedFiles(t *testing.T) {
	s := obre(t)
	d, e := s.Import("Llistat.CSV", []byte("\xef\xbb\xbfNom;Codi;Preu;Nota\r\n\"Gat, gos\";0011;25;=2+2\r\nB;0020;-4;@ref"), "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	b := d.Blocks[0]
	if b.Cells["D2"] != "'=2+2" || b.Values["A2"] != "Gat, gos" || b.Values["B2"] != "0011" || b.Values["D2"] != "=2+2" {
		t.Fatalf("%v", b)
	}
	data, mime, e := s.ExportPortable(d, "tsv", "")
	if e != nil || !strings.HasPrefix(mime, "text/tab-separated") || !strings.Contains(string(data), "0011\t25\t'=2+2\nB\t0020\t-4\t'@ref") {
		t.Fatalf("tsv %q %v", data, e)
	}
	_, _, e = s.ExportPortable(d, "csv", "other")
	if e == nil {
		t.Fatal("selected missing sheet")
	}
	if _, e = delimitedSheet(Block{Cells: map[string]string{"XFD1048576": "x"}}, "csv"); e == nil {
		t.Fatal("dense export of sparse data")
	}
	if _, e = s.Import("Bad.csv", []byte("\"bad"), "", AuthorUser); e == nil {
		t.Fatal("bad quotes")
	}
	if _, e = s.Import("Bad.tsv", []byte("\x00\xff"), "", AuthorUser); e == nil {
		t.Fatal("non UTF-8")
	}
}

func TestPortableText(t *testing.T) {
	s := obre(t)
	d, e := s.Import("Text.txt", []byte("# Notes\n\n**hola**\n\n![](https://example.org/x.png)"), "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	data, _, e := s.ExportPortable(d, "txt", "")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(data), "# Notes") || !strings.Contains(string(data), "**hola**") || !strings.Contains(string(data), "![](") {
		t.Errorf("plain text: %q (%q)", data, d.Markdown())
	}
	md, e := s.Import("Text.md", []byte("# Notes\n\n**hola**"), "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	data, _, e = s.ExportPortable(md, "md", "")
	if e != nil || string(data) != "# Notes\n\n**hola**" {
		t.Errorf("md: %q %v", data, e)
	}
	if _, _, e = s.ExportPortable(md, "ods", ""); e == nil {
		t.Fatal("allowed incompatible export")
	}
}

func TestODFImportLimits(t *testing.T) {
	s := obre(t)
	for _, v := range []string{
		`<table:table-row table:number-rows-repeated="1000000"><table:table-cell><text:p>hi</text:p></table:table-cell></table:table-row>`,
		`<table:table-row><table:table-cell table:number-columns-repeated="-10"/></table:table-row>`,
		`<table:table-row><table:table-cell table:formula="of:=SUM([.A1:.D99999])"/></table:table-row>`,
		strings.Repeat("<a>", 100) + strings.Repeat("</a>", 100),
		`<table:table-row><table:table-cell><text:p><text:s text:c="9999999"/></text:p></table:table-cell></table:table-row>`,
	} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		mime, _ := z.Create("mimetype")
		if _, err := mime.Write([]byte(portableTypes["ods"].mime)); err != nil {
			t.Error(err)
		}
		content, _ := z.Create("content.xml")
		if _, err := content.Write([]byte(`<office:document-content` + odfNS + `><office:body><office:spreadsheet><table:table table:name="S">` + v + `</table:table></office:spreadsheet></office:body></office:document-content>`)); err != nil {
			t.Error(err)
		}
		if e := z.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e := s.Import("bad.ods", buf.Bytes(), "", AuthorUser); !errors.Is(e, ErrInvalid) {
			t.Errorf("invalid sheet %v, error %v", v, e)
		}
	}
	if docs, e := s.List(); e != nil || len(docs) != 0 {
		t.Fatal("rejected import wrote documents")
	}
}

// Optional fixtures for an independent office application. Keep test data
// out of profile storage and never overwrite a file outside the chosen dir.
func TestExportOfficeFixtures(t *testing.T) {
	dir := os.Getenv("GREGAL_TEST_OFFICE_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	s := obre(t)
	for ext, doc := range sampleFiles(t, s) {
		data, _, e := s.ExportPortable(doc, ext, "")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, "gregal-"+ext+"."+ext), data, 0600); e != nil {
			t.Fatal(e)
		}
		round := filepath.Join(dir, "returned", "gregal-"+ext+"."+ext)
		b, e := os.ReadFile(round)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		got, e := s.Import("back."+ext, b, "", AuthorUser)
		if e != nil {
			t.Fatal(e)
		}
		switch ext {
		case "odt":
			if !strings.Contains(got.Markdown(), "Cala Aurora") || !strings.Contains(got.Markdown(), "Plaça") {
				t.Fatal(got.Markdown())
			}
		case "ods":
			if len(got.Blocks) != 2 || got.Blocks[1].Values["B1"] != "41" {
				t.Fatalf("%+v", got.Blocks)
			}
		case "odp":
			if len(got.Blocks) != 3 || !strings.Contains(got.Blocks[0].Slide.Title, "Obrim") {
				t.Fatalf("unexpected returned deck %+v", got.Blocks)
			}
		}
		t.Logf("LibreOffice .%s, %d blocks", ext, len(got.Blocks))
	}
}
