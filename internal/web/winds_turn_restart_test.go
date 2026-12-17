package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// Mentre el model treballa, el teu missatge ja és al disc: si el servidor es
// reinicia a mig torn (una actualització, una caiguda), el fil no el perd. I
// en acabar bé, el missatge hi és una sola vegada.
func TestWindTurnSavesYourMessageBeforeTheModelAnswers(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	hist := windHistory(s, "xaloc")
	hist.mu.Lock()
	hist.messages = nil
	hist.mu.Unlock()

	var onDisk []llm.Message
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		// El que trobaria un servidor que arrenqués ara mateix.
		if saved, err := session.Load(s.sessDir(), hist.name); err == nil {
			onDisk = saved.Convo
		}
		return exploracio{text: "Fet."}, nil
	}
	rec := httptest.NewRecorder()
	s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"ordena la carpeta"}`)))
	if !strings.Contains(rec.Body.String(), "event: done") {
		t.Fatalf("el torn havia d'acabar:\n%s", rec.Body.String())
	}
	if n := len(onDisk); n == 0 || onDisk[n-1].Role != "user" || onDisk[n-1].Content != "ordena la carpeta" {
		t.Fatalf("a mig torn el missatge no era al disc: %+v", onDisk)
	}
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	users := 0
	for _, m := range hist.messages {
		if m.Role == "user" && m.Content == "ordena la carpeta" {
			users++
		}
	}
	if users != 1 {
		t.Fatalf("el missatge ha de ser al fil una sola vegada, hi és %d: %+v", users, hist.messages)
	}
}
