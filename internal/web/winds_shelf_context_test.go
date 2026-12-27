package web

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestShelfExpiredBetweenTicks(t *testing.T) {
	s, id, b := shelfTestServer(t, "- Diumenge plourà\n- El vent es mesura en km/h")
	n := b.Notes[0]
	b.Marks[n.ID] = shelfMark{Kind: "temporary", Due: time.Now().Unix() - 1}
	if err := s.storeShelf(id, b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.windKnowledgeBrief(id), "plourà") || !strings.Contains(s.currentBrain(id), "km/h") || !strings.Contains(s.windBrain(id), "plourà") {
		t.Fatal("expiry or editing broken")
	}
}
func TestShelfConsolidate(t *testing.T) {
	s, id, b := shelfTestServer(t, "- Club de Girona\n- Fundat el 1930")
	a, c := b.Notes[0], b.Notes[1]
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		return agendaJSON([]shelfVerdict{{ID: c.ID, Same: a.ID, Kind: "stable", Confidence: 99}, {ID: a.ID, Kind: "stable", Confidence: 99}}), nil
	}
	if err := s.reviewShelf(context.Background(), id, "", time.Now(), true); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(id, time.Now())
	if err != nil || len(b.Archive) != 2 || len(b.Notes) != 1 || b.Notes[0].Text != "- Club de Girona · Fundat el 1930" {
		t.Fatal(b, err)
	}
}
