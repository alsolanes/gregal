package web

import (
	"testing"
	"time"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// Una conversa nova surt a la barra des del primer missatge, amb aquest
// missatge de títol i «treballant», encara que el torn no l'hagi desat; quan
// el torn acaba (i no l'ha desat) torna a ser una sessió buida que no surt.
func TestRecentWindThreadsShowsRunningTurnAtOnce(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Ponent","color":"#7FB3E0","role":"El temps"}`)
	w, _ := s.winds.ByID(windIDByName(t, s, "Ponent"))

	old := "company-" + w.ID + "-s1"
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: old, Title: "x", Convo: []llm.Message{
		{Role: "user", Content: "Una conversa d'abans"}, {Role: "assistant", Content: "Fet."},
	}}); err != nil {
		t.Fatal(err)
	}
	fresh := "company-" + w.ID + "-s2"
	if _, err := session.SaveSession(s.sessDir(), session.Session{Name: fresh, Title: "Company — Ponent"}); err != nil {
		t.Fatal(err)
	}
	if got := s.recentWindThreads(); len(got) != 1 || got[0].Name != old || got[0].Working {
		t.Fatalf("sense torn, la sessió buida no surt: %+v", got)
	}

	end := windInflightBegin(historyKey(s, "wind", fresh), llm.Message{Role: "user", Content: "Quin temps farà\ndemà?", Ts: time.Now().Add(time.Hour).Unix()}, turnKey{})
	got := s.recentWindThreads()
	if len(got) != 2 || got[0].Name != fresh {
		t.Fatalf("el fil del torn en marxa va primer: %+v", got)
	}
	if !got[0].Working || got[0].Title != "Quin temps farà demà?" || got[0].Msgs != 1 {
		t.Fatalf("treballant, amb el missatge de títol: %+v", got[0])
	}
	if got[1].Working {
		t.Fatalf("l'altre fil no treballa: %+v", got[1])
	}

	end()
	if got := s.recentWindThreads(); len(got) != 1 || got[0].Name != old {
		t.Fatalf("acabat el torn sense desar, ja no hi és: %+v", got)
	}
}

// Un fil que ja existia i hi tornes a escriure puja a dalt mentre el vent hi treballa.
func TestRecentWindThreadsMovesWorkingThreadToTop(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Ponent","color":"#7FB3E0","role":"El temps"}`)
	w, _ := s.winds.ByID(windIDByName(t, s, "Ponent"))
	for _, name := range []string{"company-" + w.ID + "-s1", "company-" + w.ID + "-s2"} {
		if _, err := session.SaveSession(s.sessDir(), session.Session{Name: name, Title: "x", Convo: []llm.Message{
			{Role: "user", Content: "Hola " + name}, {Role: "assistant", Content: "Fet."},
		}}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	before := s.recentWindThreads()
	if len(before) != 2 {
		t.Fatalf("dos fils: %+v", before)
	}
	bottom := before[1].Name
	defer windInflightBegin(historyKey(s, "wind", bottom), llm.Message{Role: "user", Content: "Una altra cosa", Ts: time.Now().Add(time.Hour).Unix()}, turnKey{})()
	got := s.recentWindThreads()
	if got[0].Name != bottom || !got[0].Working {
		t.Fatalf("el fil amb el torn en marxa puja a dalt: %+v", got)
	}
	if got[0].Title != "Hola "+bottom {
		t.Fatalf("conserva el títol de sempre: %q", got[0].Title)
	}
}
