package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/config"
)

// El model triat al compositor mana en aquest torn (per davant del model per
// defecte dels vents i del router); un provider que no existeix és un 400.
func TestWindTurnUsesTheModelPickedInTheComposer(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: "http://127.0.0.1:1/v1"}, "altre": {BaseURL: "http://127.0.0.1:2/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "model-per-defecte"}
	s.role = "chat"
	wind, err := s.winds.Save(companion.Wind{Name: "Xaloc"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	old := windLoopStream
	t.Cleanup(func() { waitBackground(); windLoopStream = old })
	windLoopStream = func(s *Server, _ context.Context, _ string, _ func(string, string), routed ...*routedRole) (exploracio, error) {
		p, role := s.windRoleRef()
		if len(routed) > 0 && routed[0] != nil {
			p, role = routed[0].p, routed[0].role
		}
		got = append(got, role.Provider+"/"+role.Model+"@"+p.BaseURL)
		return exploracio{text: "D'acord."}, nil
	}
	chat := func(model string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]string{"wind": wind.ID, "message": "Hola, com va?", "model": model})
		rec := httptest.NewRecorder()
		s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(string(b))))
		return rec
	}
	chat("")
	chat("altre/model-triat")
	if len(got) != 2 || !strings.HasPrefix(got[0], "local/model-per-defecte@") || got[1] != "altre/model-triat@http://127.0.0.1:2/v1" {
		t.Fatalf("models dels torns: %q", got)
	}
	for _, bad := range []string{"no-existeix/model", "sense-barra", "local/"} {
		if rec := chat(bad); rec.Code != 400 {
			t.Fatalf("%q: %d %s", bad, rec.Code, rec.Body.String())
		}
	}
}
