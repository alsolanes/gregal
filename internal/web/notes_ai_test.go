package web

import (
	"context"
	"encoding/json"

	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// L'IA proposa, no desa: la nota no canvia fins que l'usuari la guarda.
func TestNotesAIProposesWithoutSaving(t *testing.T) {
	s := rutinaTestServer(t)
	srv, _ := fakeChatProvider(t, "x")
	defer srv.Close()
	useProvider(s, srv.URL)
	n := notesSave(t, s, map[string]any{"title": "Idees", "body": "comprar llet\ntrucar marta"})
	var gotAction, gotBody string
	old := noteAI
	noteAI = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, action, _, _, body string) (string, error) {
		gotAction, gotBody = action, body
		return "- [ ] Comprar llet\n- [ ] Trucar a la Marta", nil
	}
	defer func() { noteAI = old }()
	w := postJSON(t, s.handleNotesAI, `{"id":"`+n.ID+`","action":"tasks"}`)
	var out struct {
		Body    string `json:"body"`
		Changed bool   `json:"changed"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || !out.Changed || !strings.HasPrefix(out.Body, "- [ ] Comprar") {
		t.Fatalf("ai: %d %s", w.Code, w.Body.String())
	}
	if gotAction != "tasks" || strings.TrimSpace(gotBody) != "comprar llet\ntrucar marta" {
		t.Fatalf("model got %q %q", gotAction, gotBody)
	}
	if l := notesGet(t, s, ""); l.Notes[0].Excerpt == "" || strings.Contains(l.Notes[0].Excerpt, "Comprar") {
		t.Fatalf("note must not be saved by the proposal: %+v", l.Notes[0])
	}
	// El text de l'editor (encara sense desar) mana sobre el desat.
	postJSON(t, s.handleNotesAI, `{"id":"`+n.ID+`","action":"tidy","body":"esborrany nou"}`)
	if gotBody != "esborrany nou" {
		t.Fatalf("editor body ignored: %q", gotBody)
	}
	if w := postJSON(t, s.handleNotesAI, `{"action":"hack"}`); w.Code != 400 {
		t.Fatalf("unknown action: %d", w.Code)
	}
}
