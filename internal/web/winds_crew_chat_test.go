package web

import (
	"context"
	"encoding/json"

	"net/http"
	"net/http/httptest"

	"strings"

	"testing"
	"time"

	"gregal/internal/companion"

	"gregal/internal/team"
)

// Codi's mode does not reach the winds: a crew starts and finishes with
// Codi in Pregunta or Planifica, resumes with the answer to its question,
// and Codi keeps its mode.
func TestCrewStartsWhateverTheCodiMode(t *testing.T) {
	for _, mode := range []string{"plan", "chat", "inspect"} {
		t.Run(mode, func(t *testing.T) {
			s, _ := companionTestServer(t)
			a, _ := s.winds.Save(companion.Wind{Name: "Gregal", Role: "Organització"})
			b, _ := s.winds.Save(companion.Wind{Name: "Ratxa", Role: "Disseny"})
			savedWork, savedCoord := crewWork, crewCoordinator
			t.Cleanup(func() { waitBackground(); crewWork, crewCoordinator = savedWork, savedCoord })
			crewWork = func(*Server, context.Context, Rotllana, string, team.FlowSpec, bool) (string, error) {
				return "Fet", nil
			}
			calls := 0
			crewCoordinator = func(*Server, context.Context, string, string) (string, error) {
				calls++
				if calls == 1 {
					return `{"action":"ask","question":"De quin color?","options":["Blava","Verda"]}`, nil
				}
				return `{"action":"finish","conclusion":"Web feta."}`, nil
			}
			s.mode = mode
			rec := postJSON(t, s.handleCrewStart, `{"task":"build a web app","lang":"ca","reuse":["`+a.ID+`","`+b.ID+`"]}`)
			if rec.Code != http.StatusOK {
				t.Fatalf("got HTTP %d: %s", rec.Code, rec.Body.String())
			}
			var out struct {
				Rotllana Rotllana `json:"rotllana"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			waitCrew(t, s, out.Rotllana.ID, "waiting")
			rot, _ := s.rotllanaByID(out.Rotllana.ID)
			if got := s.crewTakeAnswer(rot, "Blava"); got != crewAnswerConsumed {
				t.Fatalf("the waiting crew must take the answer, got %v", got)
			}
			waitCrew(t, s, out.Rotllana.ID, "done")
			if s.mode != mode {
				t.Errorf("the crew changed Codi's mode to %q", s.mode)
			}
		})
	}
}

func TestCrewChatStreamProgressCancelAndHistory(t *testing.T) {
	s, id := rotllanaChatter(t, "ordinary chat")
	oldWork, oldCoord := crewWork, crewCoordinator
	t.Cleanup(func() { waitBackground(); crewWork, crewCoordinator = oldWork, oldCoord })
	started := make(chan struct{})
	abort := make(chan struct{})

	crewCoordinator = func(*Server, context.Context, string, string) (string, error) { return `{"action":"work"}`, nil }
	crewWork = func(_ *Server, ctx context.Context, _ Rotllana, _ string, _ team.FlowSpec, _ bool) (string, error) {
		close(started)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-abort:
			return "", context.Canceled
		}
	}
	rec := httptest.NewRecorder()
	finished := make(chan struct{})
	// A failure before the cancel request must also release the fixture.
	// Join the handler before cleanup waits on its background workers.
	defer func() {
		close(abort)
		<-finished
	}()
	go func() {
		defer close(finished)
		s.handleRotllanaChatStream(rec, httptest.NewRequest("POST", "/api/winds/rotllana/stream", strings.NewReader(`{"rotllana":"`+id+`","message":"Implementa una aplicació web de notes"}`)))
	}()
	select {
	case <-started:
	case <-finished:
		t.Fatalf("crew exited before work started: %d %s", rec.Code, rec.Body.String())
	case <-time.After(15 * time.Second):
		t.Fatal("crew work did not start")
	}
	invalid := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+id+`","wind":"not-a-member","message":"Implementa una aplicació web"}`)
	if invalid.Code != 400 {
		t.Fatalf("invalid recipient: %d", invalid.Code)
	}
	// Un missatge mentre la colla treballa: li arriba a la bústia i queda al fil, no fa una feina nova.
	busy := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+id+`","message":"hola"}`)
	if busy.Code != 200 || !strings.Contains(busy.Body.String(), `"queued":true`) {
		t.Fatalf("a message to a working crew is queued for it: %d %s", busy.Code, busy.Body.String())
	}
	cancel := postJSON(t, s.handleWindCancel, `{"rotllana":"`+id+`"}`)
	if cancel.Code != 200 {
		t.Fatalf("cancel: %d %s", cancel.Code, cancel.Body.String())
	}
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("stream did not finish after cancel")
	}
	body := rec.Body.String()
	if !strings.Contains(body, "event: phase") || !strings.Contains(body, "speaker:") || !strings.Contains(body, "event: token") || !strings.Contains(body, "round 1") || !strings.Contains(body, "event: done") {
		t.Fatalf("missing actual stream progress: %s", body)
	}
	rot, _ := s.rotllanaByID(id)
	hist := s.crewHistory(rot)
	n := 0
	for _, m := range hist {
		if m.Role == "user" && m.Content == "Implementa una aplicació web de notes" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("user message persisted %d times", n)
	}
	queued := false
	for _, m := range hist {
		queued = queued || (m.Role == "user" && m.Content == "hola")
	}
	if !queued {
		t.Fatal("the message written while the crew worked stays in the thread")
	}
	v, _ := crewJobs.Load(crewRegistryKey(s, id))
	if v.(*crewJob).get() != "cancelled" {
		t.Fatalf("step: %s", v.(*crewJob).get())
	}
}
