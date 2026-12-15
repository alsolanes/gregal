package gdocs

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSuggestChangeAtOffsetAndUndo(t *testing.T) {
	s := obre(t)
	original := "Viatge a Sóller. **Sóller** al matí."
	d, err := s.Create("Tren", original+"\n\nUna altra cosa", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	b := d.Blocks[0]
	op := SuggestionEdit{Op: "propose", Block: b.ID, Base: 1, Start: len("Viatge a Sóller. **"), Position: 18, Quote: "Sóller", Text: "Palma", Note: "Canvi d'itinerari"}
	items, err := s.Suggest(d.ID, op)
	if err != nil || len(items) != 1 || items[0].State != "pending" {
		t.Fatal(err, items)
	}
	id := items[0].ID
	if dup, err := s.Suggest(d.ID, op); err != nil || len(dup) != 1 || dup[0].ID != id {
		t.Fatal(err, dup)
	}
	if f, err := s.Get(d.ID); err != nil || f.Version != 1 || f.Blocks[0].MD != original || len(f.suggestions) != 1 {
		t.Fatal(err, f)
	} else if raw, _ := json.Marshal(f); strings.Contains(string(raw), "Palma") {
		t.Fatal("unaccepted text leaked into client document")
	}
	cp, err := s.Duplicate(d.ID, "Una còpia")
	if err != nil {
		t.Fatal(err)
	}
	if list, err := s.Suggestions(cp.ID); err != nil || len(list) > 0 {
		t.Fatal(err, list)
	}
	other := d.Blocks[1]
	if _, err := s.Replace(d.ID, other.ID, "Notes de viatge", AuthorAgent, 1); err != nil {
		t.Fatal(err)
	}
	accept := SuggestionEdit{Op: "accept", ID: id}
	if items, err = s.Suggest(d.ID, accept); err != nil || items[0].State != "accepted" || items[0].Applied != 3 || items[0].Stale {
		t.Fatal(err, items)
	}
	if _, err = s.Suggest(d.ID, accept); !errors.Is(err, ErrNewerVersion) {
		t.Fatal(err)
	}
	cur, err := s.Get(d.ID)
	if err != nil || cur.Version != 3 || cur.Blocks[0].MD != "Viatge a Sóller. **Palma** al matí." || cur.Blocks[0].Author != AuthorUser {
		t.Fatal(err, cur)
	}
	if items, err = s.Suggest(d.ID, SuggestionEdit{Op: "undo", ID: id}); err != nil || items[0].State != "undone" {
		t.Fatal(err, items)
	}
	cur, err = s.Get(d.ID)
	if err != nil || cur.Version != 4 || cur.Blocks[0].MD != original || cur.Blocks[1].MD != "Notes de viatge" {
		t.Fatal(err, cur)
	}
	if items, err = s.Suggest(d.ID, SuggestionEdit{Op: "delete", ID: id}); err != nil || len(items) != 0 {
		t.Fatal(err, items)
	}
}

func TestSuggestGuardsAgainstConflictingEdits(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		s := obre(t)
		d, err := s.Create("Carta", "Adéu", AuthorUser)
		if err != nil {
			t.Fatal(err)
		}
		b := d.Blocks[0].ID
		q := SuggestionEdit{Op: "propose", Block: b, Base: 1, Position: 1, Quote: "Adéu", Text: "Bon dia"}
		for _, f := range []func(*SuggestionEdit){
			func(op *SuggestionEdit) { op.Quote = "déu" },
			func(op *SuggestionEdit) { op.Start = int(^uint(0) >> 1) },
			func(op *SuggestionEdit) { op.Text = "dos\ncanvis" },
			func(op *SuggestionEdit) { op.Text = strings.Repeat("ó", 1201) },
			func(op *SuggestionEdit) { op.Text = "Adéu" },
			func(op *SuggestionEdit) { op.Text = " " },
			func(op *SuggestionEdit) { op.Base = 2 },
			func(op *SuggestionEdit) { op.Position = -1 },
		} {
			bad := q
			f(&bad)
			if _, err := s.Suggest(d.ID, bad); err == nil {
				t.Fatal("bad suggestion accepted", bad)
			}
		}
		items, err := s.Suggest(d.ID, q)
		if err != nil {
			t.Fatal(err)
		}
		op := SuggestionEdit{ID: items[0].ID, Op: "accept"}
		base := 1
		if accepted {
			if _, err := s.Suggest(d.ID, op); err != nil {
				t.Fatal(err)
			}
			base, op.Op = 2, "undo"
		}
		if _, err := s.Replace(d.ID, b, "Fins demà", AuthorUser, base); err != nil {
			t.Fatal(err)
		}
		if items, err := s.Suggestions(d.ID); err != nil || !items[0].Stale {
			t.Fatal(err, items)
		}
		if _, err := s.Suggest(d.ID, op); !errors.Is(err, ErrNewerVersion) {
			t.Fatal(err)
		}
		if !accepted {
			op.Op = "decline"
			if items, err := s.Suggest(d.ID, op); err != nil || items[0].State != "declined" {
				t.Fatal(err, items)
			}
		}
		if f, err := s.Get(d.ID); err != nil || f.Version != base+1 || f.Markdown() != "Fins demà" {
			t.Fatal(err, f)
		}
	}
}
