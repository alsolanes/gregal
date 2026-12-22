package web

import (
	"gregal/internal/llm"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTurnLanguagePreferenceAndHistory(t *testing.T) {
	for _, q := range []string{"No cal, mira quan juga el Barça", "Quan juga el Barça?", "Sí, fes-ho", "OK"} {
		if got := turnLanguage("ca", "en", q, nil); got != "Catalan" {
			t.Errorf("%s: %s", q, got)
		}
	}
	hist := []llm.Message{{Role: "user", Content: "Respon en anglès, si us plau"}, {Role: "assistant", Content: "Respon en català"}, {Role: "tool", Content: "en català"}}
	if turnLanguage("ca", "ca", "OK", hist) != "English" || turnLanguage("ca", "ca", "En català, sisplau", hist) != "Catalan" {
		t.Fatal("language change")
	}
	hist = []llm.Message{{Role: "user", Content: "Què em recomanes per sopar aquesta nit amb els nens?"}}
	if turnLanguage("", "en", "ok", hist) != "Catalan" || turnLanguage("en", "ca", "ok", hist) != "English" {
		t.Fatal("ambiguous turn")
	}
	s := goalTestServer(t)
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("X-Gregal-Language", "ca")
	ctx := s.withReplyLanguage(t.Context(), r, hist, "Sí")
	for _, q := range []string{"Sí", "This is some text in English"} {
		prompt := windTurnMessages("System", nil, q)
		last := &prompt[len(prompt)-1]
		setTurnLanguage(ctx, last, q)
		if !strings.HasSuffix(last.Content, "reply in Catalan]") || strings.Contains(last.Content, "reply in English") {
			t.Fatal(last.Content)
		}
	}
	messages := []llm.Message{{Role: "system", Content: "Be helpful"}, {Role: "tool", Content: "English result"}}
	result := applyReplyLanguage(ctx, messages)
	if !strings.Contains(result[0].Content, "Reply in Catalan") || result[1].Content != "English result" || messages[0].Content != "Be helpful" {
		t.Fatal(result)
	}
}
