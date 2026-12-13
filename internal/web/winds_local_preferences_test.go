package web

import (
	"testing"
	"time"
)

func TestLocalLearnFromRecentAccountFeedback(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	hub := testHubWithUsers(t, "anna", "bert")
	s := hub.SessionFor(&User{Name: "anna"}, "s1")
	now := time.Now()
	cards := []avuiCard{
		{Source: "local", Topic: "concerts", Created: now.Unix(), Feedback: "useful"},
		{Source: "local", Topic: "news", Created: now.Unix(), Feedback: "notuseful"},
		{Source: "local", Topic: "news", Created: now.AddDate(0, 0, -31).Unix(), Feedback: "useful"},
		{Source: "job", Topic: "news", Created: now.Unix(), Feedback: "useful"},
	}
	if err := saveAvui(s, cards); err != nil {
		t.Fatal(err)
	}
	st := defaultLocalSettings()
	if len(s.localScores(st, now)) != 0 {
		t.Fatal("disabled")
	}
	st.Learn = true
	scores := s.localScores(st, now)
	if scores["concerts"] != 1 || scores["news"] != -1 {
		t.Fatal(scores)
	}
	if len(hub.SessionFor(&User{Name: "bert"}, "s1").localScores(st, now)) != 0 {
		t.Fatal("other account")
	}
	cards[0].Feedback = ""
	if err := saveAvui(s, cards); err != nil {
		t.Fatal(err)
	}
	if s.localScores(st, now)["concerts"] != 0 {
		t.Fatal("vote not undone")
	}
}

func TestLocalSmartDigest(t *testing.T) {
	now := time.Date(2026, 12, 13, 9, 0, 0, 0, time.FixedZone("local", 3600))
	st := defaultLocalSettings()
	st.Voice = true
	st.Smart = true
	st.Interests = "jazz, IA"
	st.Avoid = "futbol; curses"
	items := []localItem{
		{Title: "Notícia", Topic: "news"},
		{Title: "Futbol i jazz", Topic: "events"},
		{Title: "Mercat", Topic: "events"},
		{Title: "Taller d’IA", Topic: "events"},
		{Title: "Música", Topic: "concerts"},
	}
	scores := map[string]int{"news": -1, "concerts": 1}
	got := localRank(items, st, scores)
	if len(got) != 4 || got[0].Title != "Taller d’IA" || got[1].Title != "Música" || got[3].Title != "Notícia" {
		t.Fatal(got)
	}
	if !localAlert(st, got, scores, now, false) || !localAlert(st, got[1:], scores, now, false) || localAlert(st, got[2:], scores, now, false) || localAlert(st, got, scores, now, true) {
		t.Fatal("relevance or quiet hours")
	}
	st.LastAlert = now.Unix()
	if localAlert(st, got, scores, now.Add(time.Hour), false) || !localAlert(st, got, scores, now.AddDate(0, 0, 1), false) {
		t.Fatal("daily limit")
	}
	st.Voice = false
	if localAlert(st, got, scores, now.AddDate(0, 0, 1), false) {
		t.Fatal("muted")
	}
}
