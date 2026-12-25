package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/session"
)

// Els avisos d'una conversa de Codi no són al xat de cap vent: s'han de llegir
// en obrir-la o esborrar-la, o el comptador no baixa mai.
func TestCodeConversationNoticesClear(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	unread := func() (out string) {
		for _, n := range loadNovetats(s) {
			if !n.Read && n.Conversation != "" {
				out += n.Conversation + " "
			}
		}
		return out
	}
	for _, name := range []string{"feina-u", "feina-dos"} {
		if _, err := session.Save(s.sessDir(), name, "code", []llm.Message{{Role: "user", Content: "hola"}}); err != nil {
			t.Fatal(err)
		}
		s.recordTornText(tornLloc{Conversa: name}, "Fet.")
		s.recordTornText(tornLloc{Conversa: name}, "Fet també.")
	}
	rec := httptest.NewRecorder()
	s.handleResume(rec, httptest.NewRequest(http.MethodPost, "/api/resume", strings.NewReader(`{"name":"feina-u"}`)))
	if rec.Code != http.StatusOK || unread() != "feina-dos feina-dos " {
		t.Fatalf("obrir: %d %s, pendents: %s", rec.Code, rec.Body, unread())
	}
	rec = httptest.NewRecorder()
	s.handleSessions(rec, httptest.NewRequest(http.MethodDelete, "/api/sessions?name=feina-dos", nil))
	if rec.Code != http.StatusOK || unread() != "" {
		t.Fatalf("esborrar: %d, pendents: %s", rec.Code, unread())
	}
}
