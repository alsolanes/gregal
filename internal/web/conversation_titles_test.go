package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

func TestConversationsAreNamedOnceTheyHaveASubject(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	saved, calls, reply, seen := petChatter, 0, "-", ""
	petChatter = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, m []llm.Message) (string, error) {
		calls, seen = calls+1, m[1].Content
		return reply, nil
	}
	t.Cleanup(func() { waitBackground(); petChatter = saved })
	convo := []llm.Message{{Role: "user", Content: "![a.jpg](gregal-image:ab12) @/tmp/a.jpg Hola"}, {Role: "assistant", Content: "Hola!"}}
	save := func() {
		if _, err := session.Save(s.sessDir(), "feina-x", "code", convo); err != nil {
			t.Fatal(err)
		}
	}
	list := func() string {
		rec := httptest.NewRecorder()
		s.handleSessions(rec, httptest.NewRequest(http.MethodGet, "/api/sessions", nil))
		waitBackground()
		return rec.Body.String()
	}
	save()
	list()
	if body := list(); calls != 0 || !strings.Contains(body, `"title":"Hola"`) || strings.Contains(seen, "/tmp/") {
		t.Fatalf("a greeting: %d calls, saw %q, list %s", calls, seen, body)
	}
	convo = append(convo, llm.Message{Role: "user", Content: "Quant costa pintar un pis de 80 metres?"}, llm.Message{Role: "assistant", Content: "Entre 800 i 1.500 €."})
	reply = "«Pintar un pis de 80 metres.»"
	save()
	list()
	save() // a later turn rewrites the file and must not lose the name
	if body := list(); calls != 1 || strings.Contains(seen, "/tmp/") || !strings.Contains(body, `"title":"Pintar un pis de 80 metres"`) {
		t.Fatalf("named: %d calls, list %s", calls, body)
	}
}
