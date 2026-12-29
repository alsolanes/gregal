package web

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestShelfConciseDuplicateAcrossReviews(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	s, id, b := shelfTestServer(t, "- Biblioteca Central, carrer Major 12, Girona [example.org]\n- La Biblioteca Central és al carrer Major número 12 de Girona [example.org].")
	keep, dup := b.Notes[0], b.Notes[1]
	b.Marks[keep.ID] = shelfMark{Kind: "stable", Checked: now.Add(-time.Hour).Unix(), Due: now.Add(time.Hour).Unix()}
	b.Marks[dup.ID] = shelfMark{Kind: "conflict", Due: now.Add(-time.Minute).Unix()}
	if err := s.storeShelf(id, b); err != nil {
		t.Fatal(err)
	}
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		if !strings.Contains(p, keep.ID) || !strings.Contains(p, dup.ID) {
			t.Fatal("missing comparison")
		}
		return agendaJSON([]shelfVerdict{{ID: keep.ID, Kind: "obsolete", Confidence: 100}, {ID: dup.ID, Kind: "duplicate", Same: keep.ID, Confidence: 99}}), nil
	}
	if err := s.shelfTick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	after, err := s.readShelf(id, now)
	if err != nil || s.windBrain(id) != keep.Text || len(after.Archive) != 1 || after.Archive[0].ID != dup.ID || after.Marks[keep.ID].Checked != b.Marks[keep.ID].Checked {
		t.Fatal("expected only duplicate archived", err)
	}
	if err = s.applyShelfRequest(shelfRequest{Action: "restore", Wind: id, ID: dup.ID}, now); err != nil || !strings.Contains(s.windBrain(id), dup.Text) {
		t.Fatal("restore", err)
	}
}

func TestShelfDuplicateDetails(t *testing.T) {
	base := "- Biblioteca Central oberta dissabte 10-13 [example.org]"
	n := shelfNote{ID: "a", Text: base}
	for _, pair := range [][2]string{{"10-13", "10-14"}, {"oberta", "no oberta"}, {"example.org", "example.net"}} {
		keep := shelfNote{ID: "b", Text: strings.Replace(base, pair[0], pair[1], 1), shelfMark: shelfMark{Kind: "stable"}}
		if shelfDuplicate(n, keep) {
			t.Error("lost detail", pair)
		}
	}
}

func TestShelfGroupingBeyondBatch(t *testing.T) {
	notes := []shelfNote{{Text: "- Biblioteca Central oberta dissabte"}}
	for range 14 {
		notes = append(notes, shelfNote{Text: "- unrelated"})
	}
	notes = append(notes, shelfNote{ID: "match", Text: "- Dissabte obre la Biblioteca Central"})
	groupShelfNotes(notes)
	if notes[1].ID != "match" {
		t.Fatal("missed related note")
	}
}
