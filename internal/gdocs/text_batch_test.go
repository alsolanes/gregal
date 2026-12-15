package gdocs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestEditTextReplayAcrossReopen(t *testing.T) {
	s := obre(t)
	d, e := s.Create("Quadern", "Original", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	ops := []TextEdit{{Op: "replace", Block: d.Blocks[0].ID, Base: 1, MD: "Canvi"}, {Op: "insert", After: d.Blocks[0].ID, Key: "nova", MD: "Afegit"}}
	for _, bad := range []string{"1", "not a hexadecimal request value!", "11223344556677889900AABBCCDDEEFF"} {
		if _, _, e = s.EditTextOnce(d.ID, bad, ops); !errors.Is(e, ErrInvalid) {
			t.Fatal(e)
		}
	}
	const req = "11223344556677889900aabbccddeeff"
	v, ack, e := s.EditTextOnce(d.ID, req, ops)
	if e != nil || v != 2 || len(ack) != 1 {
		t.Fatal(v, ack, e)
	}
	if _, e = s.Insert(d.ID, ack[0].ID, "Més", AuthorAgent); e != nil {
		t.Fatal(e)
	}
	other, e := Open(s.Root)
	if e != nil {
		t.Fatal(e)
	}
	watch, stop := other.Watch(d.ID)
	defer stop()
	retry, resp, e := other.EditTextOnce(d.ID, req, ops)
	if e != nil || retry != v || !slices.Equal(ack, resp) {
		t.Fatal(retry, resp, e)
	}
	if _, _, e = other.EditTextOnce(d.ID, req, ops[1:]); !errors.Is(e, ErrInvalid) {
		t.Fatal("request reuse", e)
	}
	select {
	case c := <-watch:
		t.Fatalf("retry caused a second event %+v", c)
	default:
	}
	got, e := s.Get(d.ID)
	if e != nil || got.Version != 3 || len(got.Blocks) != 3 || got.Markdown() != "Canvi\n\nAfegit\n\nMés" {
		t.Fatal(got, e)
	}
	public, e := json.Marshal(got)
	if e != nil || bytes.Contains(public, []byte(req)) {
		t.Fatal("save metadata leaked", e)
	}
}

func TestEditTextReplayHistoryLimit(t *testing.T) {
	s := obre(t)
	d, e := s.Create("Prova", "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	ops := []TextEdit{{Op: "insert", Key: "tmp", MD: "Sal"}}
	for i := range 66 {
		_, ack, e := s.EditTextOnce(d.ID, fmt.Sprintf("%032x", i), ops)
		if e != nil {
			t.Fatal(e)
		}
		if i == 0 {
			if _, e = s.Delete(d.ID, ack[0].ID, AuthorUser, 2); e != nil {
				t.Fatal(e)
			}
		}
	}
	for i := range 2 {
		if _, _, e = s.EditTextOnce(d.ID, fmt.Sprintf("%032x", i), ops); !errors.Is(e, ErrNewerVersion) {
			t.Fatal("late repeated insert", i, e)
		}
	}
	got, e := s.Get(d.ID)
	if e != nil || got.Version != 68 || len(got.receipts) != 64 || len(got.Blocks) != 65 {
		t.Fatal(len(got.Blocks), e)
	}
}
