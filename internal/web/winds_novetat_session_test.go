package web

import (
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// Una novetat diu en quin fil del vent és el seu missatge: tocar l'avís obre aquell fil, no el que el mòbil tenia triat.
func TestNovetatKnowsItsThread(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Garbinada","color":"#7FB3E0","role":"El temps"}`)
	w, _ := s.winds.ByID(windIDByName(t, s, "Garbinada"))
	other := "company-" + w.ID + "-s1765400000"
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: other, Title: other, Convo: []llm.Message{
		{Role: "assistant", Content: "Recorda la reunió", ID: "m-del-fil-2"},
	}}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { windHistories.Delete(historyKey(s, "wind", other)) })
	_ = windHistoryFor(s, other)
	if got := windSessionOfMessage(s, w.ID, "m-del-fil-2"); got != other {
		t.Fatalf("thread of the message: %q, want %q", got, other)
	}
	if got := windSessionOfMessage(s, w.ID, "no-hi-es"); got != "" {
		t.Fatalf("unknown message: %q", got)
	}
	if got := windSessionOfMessage(s, "un-altre-vent", "m-del-fil-2"); got != "" {
		t.Fatalf("another wind's thread: %q", got)
	}
}
