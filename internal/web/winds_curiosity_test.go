package web

import (
	"context"
	"testing"
	"time"

	"gregal/internal/llm"
	"gregal/internal/news"
)

func TestWindAgendaConversationAndDelivery(t *testing.T) {
	s := localTestServer(t)
	w, _ := s.winds.ByID("xaloc")
	now := time.Now().In(s.loadConnections().zone())
	now = time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, now.Location())
	h := windHistory(s, w.ID)
	h.messages = []llm.Message{{Role: "user", Content: "M'interessa l'astronomia", Ts: now.Add(-time.Hour).Unix()}}
	if err := saveWindHistoryTo(s, w, h.name, h.messages); err != nil {
		t.Fatal(err)
	}
	old, feed := agendaModel, agendaFeed
	t.Cleanup(func() { waitBackground(); agendaModel, agendaFeed = old, feed })
	calls := 0
	agendaModel = func(_ *Server, _ context.Context, _ string) (string, error) {
		calls++
		if calls == 1 {
			return `{"topic":"Astronomia","explicit":true,"question":"Prefereixes observar planetes o estels?"}`, nil
		}
		return `{"id":"a","score":93,"text":"Avui pots observar Mart."}`, nil
	}
	polls := 0
	agendaFeed = func(_ context.Context, sec news.Section, at time.Time) ([]news.Article, []string) {
		polls++
		if sec.Edition != "local" {
			t.Fatal("inferred topic sent to a search service")
		}
		if polls == 1 {
			return nil, nil
		}
		return []news.Article{{ID: "a", Title: "Mart visible", Source: "Observatori", URL: "https://example.org/mart", Published: at.Add(-time.Minute)}}, nil
	}
	tick := func(at time.Time) {
		t.Helper()
		if err := s.agendaTick(context.Background(), at); err != nil {
			t.Fatal(err)
		}
	}
	tick(now)
	checkAgendaQuestion(t, s)
	tick(now.Add(30 * time.Minute))
	if calls != 1 || polls != 1 {
		t.Fatal("repeated work")
	}
	tick(now.Add(13 * time.Hour))
	if polls != 1 {
		t.Fatal("quiet hours")
	}
	tick(now.Add(24 * time.Hour))
	if len(loadAvui(s)) != 2 || len(loadNovetats(s)) != 2 {
		t.Fatalf("discovery missing: %+v", loadAvui(s))
	}
	tick(now.Add(48 * time.Hour))
	if len(loadAvui(s)) != 2 {
		t.Fatal("duplicate")
	}
	off := 0
	if err := s.changeAgenda(agendaChange{Limit: &off}); err != nil {
		t.Fatal(err)
	}
	before := polls
	tick(now.Add(72 * time.Hour))
	if polls != before {
		t.Fatal("off still polling")
	}
}

func checkAgendaQuestion(t *testing.T, s *Server) {
	t.Helper()
	a, _, err := s.readAgenda()
	if err != nil || len(a.Items) != 1 || len(a.Sent) != 1 || !a.Sent[0].Asked || len(loadAvui(s)) != 1 || len(loadNovetats(s)) != 1 {
		t.Fatalf("agenda=%+v err=%v", a, err)
	}
}

func TestWindAgendaAttentionAndFeedback(t *testing.T) {
	s := localTestServer(t)
	w, _ := s.winds.ByID("xaloc")
	now := time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC)
	a, _, _ := s.readAgenda()
	a.learn(w, agendaReading{Topic: "Vela", Question: "Vols seguir regates?"}, now)
	id := a.Items[0].ID
	a.Limit = 1
	a.Sent = []initiative{{Card: "x", Interest: id, At: now.Unix(), Direct: true}}
	if a.canSend(now, 100) || !a.canSend(now.Add(24*time.Hour), 75) {
		t.Fatal("daily cap")
	}
	a.feedback([]avuiCard{{ID: "x", Feedback: "useful"}}, now)
	a.feedback([]avuiCard{{ID: "x", Feedback: "useful"}}, now)
	if a.Items[0].Strength != 3 {
		t.Fatal("feedback applied twice")
	}
	a.Sent = append(a.Sent, initiative{Card: "y", Interest: id, At: now.Unix(), Direct: true})
	a.learn(w, agendaReading{ReplyTo: "y", Reaction: "later"}, now)
	if a.Items[0].Next <= now.Unix() || a.Items[0].Strength != 3 {
		t.Fatal("later")
	}
	if err := s.saveAgenda(a); err != nil {
		t.Fatal(err)
	}
	if err := s.changeAgenda(agendaChange{ID: id, Action: "public", Topic: "Vela"}); err != nil {
		t.Fatal(err)
	}
	if !s.withAgenda(avuiSettings{}).Agenda.Items[0].Public {
		t.Fatal("public")
	}
	if err := s.changeAgenda(agendaChange{ID: id, Action: "forget"}); err != nil {
		t.Fatal(err)
	}
	a, _, _ = s.readAgenda()
	a.learn(w, agendaReading{Topic: "Vela"}, now)
	if len(a.Items) != 0 {
		t.Fatal("forgotten topic resurfaced")
	}
	if err := s.ensureCuriosity(); err != nil || !s.jobs.Has(curiosityJobID(s.localOwner())) {
		t.Fatal("scheduler", err)
	}
}

func TestWindAgendaSettings(t *testing.T) {
	s := localTestServer(t)
	st := avuiSettingsPost(t, s, `{"agenda":{"limit":6}}`)
	if st.Agenda == nil || st.Agenda.Limit != 6 {
		t.Fatalf("missing agenda %+v", st)
	}
	st = avuiSettingsPost(t, s, `{"level":"calm"}`)
	if st.Level != "calm" || st.Agenda.Limit != 6 {
		t.Fatal("unrelated change reset the agenda")
	}
}

func TestWindAgendaForecast(t *testing.T) {
	data := map[string]any{
		"current": map[string]any{"time": "2026-12-26T23:15", "temperature_2m": 8, "weather_code": 2, "wind_speed_10m": 14, "apparent_temperature": 6},
		"hourly":  map[string]any{"time": []string{"2026-12-26T22:00", "2026-12-26T23:00", "2026-12-27T00:00", "2026-12-27T01:00"}, "temperature_2m": []int{9, 8, 7, 6}, "weather_code": []int{2, 2, 3, 3}, "precipitation_probability": []any{20, 40, 60, nil}, "wind_speed_10m": []int{10, 14, 16, 20}},
		"daily":   map[string]any{"time": []string{"2026-12-26"}, "temperature_2m_min": []int{5}, "temperature_2m_max": []int{12}, "weather_code": []int{3}, "precipitation_sum": []int{1}, "sunrise": []string{"08:00"}, "sunset": []string{"17:00"}, "precipitation_probability_max": []int{40}, "wind_gusts_10m_max": []int{33}, "uv_index_max": []int{2}},
	}
	w, err := weatherToday("Girona", data)
	if err != nil || w.Code != 2 || len(w.Hours) != 2 || w.Hours[1].Time != "00:00" || w.Hours[1].Rain != 60 || len(w.Days) != 1 || w.Days[0].Gust != 33 {
		t.Fatalf("%+v %v", w, err)
	}
}
