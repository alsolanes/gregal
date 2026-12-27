package web

import (
	"context"
	"errors"
	"gregal/internal/companion"
	"gregal/internal/news"
	"strings"
	"testing"
	"time"
)

func shelfTestServer(t *testing.T, raw string) (*Server, string, *windShelf) {
	t.Helper()
	s, w := memoryWind(t, "- personal")
	if err := companion.ReplaceWindBrain(s.windStateDir(), w.ID, raw); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(w.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	old := agendaModel
	t.Cleanup(func() { agendaModel = old })
	return s, w.ID, b
}
func TestShelfReviewOldNotes(t *testing.T) {
	s, id, b := shelfTestServer(t, "- Probabilitat de guanyar el partit 60%\n- El camp és de gespa\n- Previsió demà")
	now := time.Now().Truncate(time.Second)
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		if strings.Contains(p, "- personal") || !strings.Contains(p, "60%") {
			t.Fatal(p)
		}
		return agendaJSON([]shelfVerdict{
			{ID: b.Notes[0].ID, Kind: "obsolete", Confidence: 99},
			{ID: b.Notes[1].ID, Kind: "stable", Confidence: 98},
			{ID: b.Notes[2].ID, Kind: "temporary", Confidence: 96, Until: now.Add(time.Hour).Format(time.RFC3339)},
		}), nil
	}
	if err := s.shelfTick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.windBrain(id), "60%") {
		t.Fatal("old odds kept")
	}
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		t.Fatal("unneeded model call")
		return "", nil
	}
	if err := s.shelfTick(context.Background(), now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	b, err := s.readShelf(id, now.Add(time.Hour))
	if err != nil || len(b.Archive) != 2 || len(b.Notes) != 1 || b.Notes[0].Kind != "stable" {
		t.Fatal(b, err)
	}
}
func TestShelfReviewCannotOverwritePinned(t *testing.T) {
	s, id, b := shelfTestServer(t, "- Model must not remove")
	now := time.Now()
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) {
		err := s.applyShelfRequest(shelfRequest{Action: "pin", Wind: id, ID: b.Notes[0].ID}, now)
		return agendaJSON([]shelfVerdict{{ID: b.Notes[0].ID, Kind: "obsolete", Confidence: 99}}), err
	}
	if err := s.reviewShelf(context.Background(), id, "", now, true); err != nil {
		t.Fatal(err)
	}
	if s.windBrain(id) == "" {
		t.Fatal("removed pinned note")
	}
}
func TestShelfFailsClosed(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- Els resultats")
	for _, bad := range []string{"not json", "[]", `[{"ID":"invented","Kind":"obsolete","Confidence":100}]`} {
		agendaModel = func(_ *Server, _ context.Context, p string) (string, error) { return bad, nil }
		if s.reviewShelf(context.Background(), id, "", time.Now(), true) == nil {
			t.Fatal(bad)
		}
	}
	agendaModel = func(_ *Server, _ context.Context, p string) (string, error) { return "", errors.New("offline") }
	if s.reviewShelf(context.Background(), id, "", time.Now(), true) == nil || s.windBrain(id) != "- Els resultats" {
		t.Fatal("lost note")
	}
}
func TestShelfUpdateNeedsSource(t *testing.T) {
	s, id, b := shelfTestServer(t, "- Barça: entrenador antic")
	now := time.Now()
	n := b.Notes[0]
	v := shelfVerdict{ID: n.ID, Kind: "watch", Confidence: 98, Replace: "entrenador antic", With: "entrenador nou", Source: "story"}
	src := []shelfEvidence{{Topic: "Barça", Article: news.Article{ID: "story", Title: "El Barça té entrenador nou", URL: "https://example.org/new"}}}
	if text, _ := shelfCorrection(n, v, nil); text != "" {
		t.Fatal("invented source")
	}
	if err := s.applyVerdict(id, n, v, src, now); err != nil {
		t.Fatal(err)
	}
	b, _ = s.readShelf(id, now)
	if b.Notes[0].Source == "" || !strings.Contains(s.windBrain(id), "nou") || len(b.Archive) != 1 {
		t.Fatal(b)
	}
}
func TestShelfMixedReview(t *testing.T) {
	n := shelfNote{Text: "- Probabilitat de guanyar el partit 60%\n- Història de l’equip"}
	v := shelfVerdict{Replace: "- Probabilitat de guanyar el partit 60%", Kind: "obsolete", Confidence: 100}
	if k, _ := shelfClass(n, v, time.Now()); k != "conflict" {
		t.Fatal(k)
	}
	if text, _ := shelfCorrection(n, v, nil); text != "- Història de l’equip" {
		t.Fatal(text)
	}
}
func TestShelfFlatBullets(t *testing.T) {
	s, id, _ := shelfTestServer(t, "- A\n- B\n- A\n")
	if _, err := s.expireShelf(id, time.Now()); err != nil || s.windBrain(id) != "- A\n- B\n" {
		t.Fatal(s.windBrain(id), err)
	}
}
func TestShelfDedup(t *testing.T) {
	s, id, b := shelfTestServer(t, "- temperatura\n- temperatura ambient")
	a, c := b.Notes[0], b.Notes[1]
	if err := s.applyVerdict(id, a, shelfVerdict{ID: a.ID, Same: c.ID, Kind: "duplicate", Confidence: 98}, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if s.windBrain(id) != c.Text {
		t.Fatal(s.windBrain(id))
	}
}
