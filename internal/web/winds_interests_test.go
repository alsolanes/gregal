package web

import (
	"testing"
	"time"
)

func TestAgendaPreferencesPersist(t *testing.T) {
	s := localTestServer(t)
	a, _, err := s.readAgenda()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	a.Items = append(a.Items, interest{ID: "i", Wind: "xaloc", Topic: "Vela", Strength: 2})
	a.Sent = append(a.Sent, initiative{Card: "x", Interest: "i", At: now.Unix(), Direct: true, Asked: true, Key: "sail", Text: "Vela?"})
	a.feedback([]avuiCard{{ID: "x", Feedback: "useful"}}, now)
	if err = s.saveAgenda(a); err != nil {
		t.Fatal(err)
	}
	st := avuiSettingsPost(t, s, `{"agenda":{"limit":1,"id":"i","topic":"Vela","action":"public"}}`)
	if st.Agenda == nil || !st.Agenda.Items[0].Public || st.Agenda.Items[0].Strength != 3 {
		t.Fatal(st)
	}
	a, _, err = s.readAgenda()
	if err != nil || a.canSend(now, 100) || !a.canSend(now.AddDate(0, 0, 1), 75) {
		t.Fatal("shared daily cap")
	}
	st = avuiSettingsPost(t, s, `{"agenda":{"id":"i","action":"forget"}}`)
	if len(st.Agenda.Items) != 0 {
		t.Fatal("forgotten topic still present")
	}
}
