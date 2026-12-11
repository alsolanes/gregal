package web

import (
	"testing"
	"time"

	"gregal/internal/companion"
)

// Una novetat porta la conversa on va passar: obrir-la des de Feina o des d'un avís porta allà,
// no al fil que el vent té actiu (abans, l'escriptori obria una altra conversa).
func TestNewsActivityCarriesItsConversation(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	w := companion.Wind{ID: "tramuntana", Name: "Tramuntana"}
	novetatsMu.Lock()
	saveNovetats(s, []windNovetat{{Wind: w.ID, Text: "Ja està: la pàgina d'àlbums", Ts: time.Now().Unix(), Session: "marea-albums"}})
	novetatsMu.Unlock()
	items := s.newsActivity(map[string]companion.Wind{w.ID: w})
	if len(items) != 1 || items[0].Session != "marea-albums" || items[0].Kind != "news" {
		t.Fatalf("items: %+v", items)
	}
}
