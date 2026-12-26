package web

import (
	"context"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/news"
)

func TestAgendaEvaluatesOnlyNewSources(t *testing.T) {
	s := localTestServer(t)
	w, _ := s.winds.ByID("xaloc")
	now := time.Now()
	a, _, _ := s.readAgenda()
	h := windHistory(s, w.ID)
	h.messages = []llm.Message{{Role: "user", Content: "Segueixo el Girona", Ts: now.Add(-time.Hour).Unix()}}
	if err := saveWindHistoryTo(s, w, h.name, h.messages); err != nil {
		t.Fatal(err)
	}
	old, feed := agendaModel, agendaFeed
	t.Cleanup(func() { waitBackground(); agendaModel, agendaFeed = old, feed })
	answer := `{"topic":"Girona FC","question":"Vols els resultats de la lliga?"}`
	agendaModel = func(*Server, context.Context, string) (string, error) { return answer, nil }
	winds := []companion.Wind{w}
	if err := s.studyAgenda(context.Background(), &a, winds, now); err != nil {
		t.Fatal(err)
	}
	if !a.question(now, map[string]companion.Wind{w.ID: w}).Ask {
		t.Fatal("no question")
	}
	agendaFeed = func(_ context.Context, _ news.Section, when time.Time) ([]news.Article, []string) {
		return []news.Article{{ID: "match", Title: "Girona", URL: "https://example.org/1", Published: when.Add(-time.Hour)}}, nil
	}
	for _, tc := range []struct {
		answer string
		want   int
	}{
		{`{"id":"invented","score":93,"text":"Gol!"}`, 0},
		{`{"id":"match","score":54,"text":"Gol!"}`, 0},
		{`{"id":"match","score":67,"text":"Gol!"}`, 67},
	} {
		answer = tc.answer
		topic := a.Items[0]
		pick, err := s.discover(context.Background(), &a, &topic, w, now)
		if err != nil || pick.Score != tc.want {
			t.Fatalf("%v %v", pick, err)
		}
		again, err := s.discover(context.Background(), &a, &topic, w, now)
		if err != nil || again.Score != 0 {
			t.Fatal("repeated article")
		}
	}
}
