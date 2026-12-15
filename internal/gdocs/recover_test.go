package gdocs

import (
	"errors"
	"reflect"
	"testing"

	"gregal/internal/ooxml"
)

func TestRecoverPartsTransactionalAndVersioned(t *testing.T) {
	s := obre(t)
	before, err := s.Create("Proposta", "# Pla\n\nText inicial\n\nComiat", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := s.SaveRevision(before.ID, "Abans", 1)
	if err != nil {
		t.Fatal(err)
	}
	d := before
	for _, b := range before.Blocks {
		d, err = s.Replace(d.ID, b.ID, "Nou "+b.MD, AuthorUser, d.Version)
		if err != nil {
			t.Fatal(err)
		}
	}
	part := RevisionPart{Block: d.Blocks[1].ID}
	if _, err = s.RecoverParts(d.ID, rev.ID, 1, []RevisionPart{part}); !errors.Is(err, ErrNewerVersion) {
		t.Fatal(err)
	}
	for _, bad := range [][]RevisionPart{nil, {part, part}, {part, {Block: "missing"}}, {{Block: part.Block, Cell: "A1"}}, make([]RevisionPart, 257)} {
		if _, err = s.RecoverParts(d.ID, rev.ID, d.Version, bad); err == nil {
			t.Fatal("invalid parts")
		}
	}
	fresh, events, cancel, err := s.ReadAndWatch(d.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if fresh.Version != d.Version || d.Markdown() != fresh.Markdown() {
		t.Fatal("partial failure changed the file")
	}
	recovered, err := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{part})
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Blocks[1].MD != "Text inicial" || recovered.Blocks[1].Since != d.Blocks[1].Since || recovered.Version != d.Version+1 || recovered.Blocks[1].Author != AuthorUser {
		t.Fatal(recovered)
	}
	for _, i := range []int{0, 2} {
		if !reflect.DeepEqual(recovered.Blocks[i], fresh.Blocks[i]) {
			t.Fatal("unselected text was changed")
		}
	}
	select {
	case e := <-events:
		if e.Op != "replace" || e.Block.ID != part.Block {
			t.Fatal(e)
		}
	default:
		t.Fatal("no change notification")
	}
	if len(events) > 0 {
		t.Fatal("unexpected notifications")
	}
	same, err := s.RecoverParts(d.ID, rev.ID, recovered.Version, []RevisionPart{part})
	if err != nil || same.Version != recovered.Version || len(events) > 0 {
		t.Fatal("no-op recovery", err)
	}
}

func TestRecoverCellInputAndStyleRecalculate(t *testing.T) {
	s := obre(t)
	d, e := s.CreateSheet("Dades", "Ingressos", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	id := d.Blocks[0].ID
	style := CellFormat{Bold: true, Fill: "#AABBEE"}
	d, e = s.EditSheet(d.ID, id, SheetPatch{Cells: map[string]string{"A1": "9", "A2": "10", "B1": "=SUM(A1:A2)"}, Formats: map[string]CellFormat{"A1": style}}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := s.SaveRevision(d.ID, "Imports", d.Version)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.EditSheet(d.ID, id, SheetPatch{Cells: map[string]string{"A1": "101", "A2": "20", "C4": "Idea"}, Formats: map[string]CellFormat{"A1": {}, "C4": style}, Widths: map[string]int{"C": 120}}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	if d.Blocks[0].Values["B1"] != "121" {
		t.Fatal(d.Blocks)
	}
	for _, cell := range []string{"", "a1", "$A$1", "D", "=A1", " A1"} {
		if _, e := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{{Block: id, Cell: cell}}); e == nil {
			t.Fatal(cell)
		}
	}
	out, e := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{{Block: id, Cell: "A1"}, {Block: id, Cell: "C4"}})
	if e != nil {
		t.Fatal(e)
	}
	b := out.Blocks[0]
	if b.Values["B1"] != "29" || b.Cells["A2"] != "20" || b.Cells["C4"] != "" || b.Formats["A1"] != style || len(b.Formats) != 1 || b.Widths["C"] != 120 {
		t.Fatal(b)
	}
}

func TestRecoverSlideAndNotes(t *testing.T) {
	s := obre(t)
	d, e := s.CreateDeck("Equip")
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.InsertSlides(d.ID, "", []ooxml.SlideSpec{{Layout: "title", Title: "Obrim", Notes: "Truca"}, {Layout: "title", Title: "Seguim"}}, AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := s.SaveRevision(d.ID, "Prova", d.Version)
	if e != nil {
		t.Fatal(e)
	}
	first := d.Blocks[0].ID
	d, e = s.ReplaceSlide(d.ID, first, ooxml.SlideSpec{Layout: "title", Title: "Inici", Notes: "Publica"}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.ReplaceSlide(d.ID, d.Blocks[1].ID, ooxml.SlideSpec{Layout: "title", Title: "Nou"}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	out, e := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{{Block: first}})
	if e != nil {
		t.Fatal(e)
	}
	if out.Blocks[0].Slide.Notes != "Truca" || out.Blocks[1].Slide.Title != "Nou" {
		t.Fatal(out)
	}
}

func TestRecoverDeletedPartsInTheirOriginalOrder(t *testing.T) {
	s := obre(t)
	before, e := s.Create("Protocol", "Gener\n\nFebrer\n\nMarç\n\nAbril\n\nMaig", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := s.SaveRevision(before.ID, "Mesos", 1)
	if e != nil {
		t.Fatal(e)
	}
	d := before
	var parts []RevisionPart
	for _, index := range []int{4, 3, 2, 0} {
		id := before.Blocks[index].ID
		d, e = s.Delete(d.ID, id, AuthorUser, d.Version)
		if e != nil {
			t.Fatal(e)
		}
		parts = append(parts, RevisionPart{Block: id, Reinsert: true})
	}
	d, e = s.Insert(d.ID, d.Blocks[0].ID, "Juny", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	if _, err := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{{Block: parts[0].Block}}); !errors.Is(err, ErrBlockNotFound) {
		t.Fatal("must request reinsertion explicitly", err)
	}
	d, e = s.RecoverParts(d.ID, rev.ID, d.Version, parts)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Deleted) != 0 || d.Markdown() != before.Markdown()+"\n\nJuny" {
		t.Fatal(d)
	}
	for _, idx := range []int{0, 2, 3, 4} {
		if d.Blocks[idx].ID != before.Blocks[idx].ID || d.Blocks[idx].Since != d.Version {
			t.Fatal(d.Blocks[idx])
		}
	}
	if _, err := s.RecoverParts(d.ID, rev.ID, d.Version, parts); err == nil {
		t.Fatal("duplicated recovered blocks")
	}
}
func TestRecoverRejectsRetargetedSheetFormula(t *testing.T) {
	s := obre(t)
	d, e := s.CreateSheet("Dades", "Taula", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.InsertSheet(d.ID, d.Blocks[0].ID, "Nord", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.SetCells(d.ID, d.Blocks[0].ID, map[string]string{"A2": "=Nord!A1"}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := s.SaveRevision(d.ID, "Imports", d.Version)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.EditSheet(d.ID, d.Blocks[1].ID, SheetPatch{Name: "Sud"}, AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := s.RecoverParts(d.ID, rev.ID, d.Version, []RevisionPart{{Block: d.Blocks[0].ID, Cell: "A2"}}); e == nil {
		t.Fatal("ambiguous formula reference recovered")
	}
}
