package web

import (
	"encoding/json"
	"net/http"

	"testing"
)

// Desat: una resposta desada és una nota amb tipus; el cos és el markdown
// de la resposta amb la targeta tal qual.
func TestNotesKindAutoFromCard(t *testing.T) {
	s := rutinaTestServer(t)
	body := "Aquí la tens.\n\n```gregal-recipe\n{\"title\":\"Llenties estofades\",\"servings\":2}\n```\n"
	n := notesSave(t, s, map[string]any{"body": body, "kind": "auto"})
	if n.Kind != "recipe" || n.Title != "Llenties estofades" || n.Body != body {
		t.Fatalf("kind=%q title=%q body=%q", n.Kind, n.Title, n.Body)
	}
	if c := notesSave(t, s, map[string]any{"body": "```chart\n{\"title\":\"Pluja\"}\n```", "kind": "auto"}); c.Kind != "chart" || c.Title != "Pluja" {
		t.Fatalf("chart: %q %q", c.Kind, c.Title)
	}
	if w := notesSave(t, s, map[string]any{"body": "```gregal-web {\"title\":\"Tauler\"}\n```", "kind": "auto"}); w.Kind != "web" || w.Title != "Tauler" {
		t.Fatalf("same-line card: %q %q", w.Kind, w.Title)
	}
	if c := notesSave(t, s, map[string]any{"body": "```chartjs\nnew Chart()\n```", "kind": "auto"}); c.Kind != "text" {
		t.Fatalf("chartjs is code, not a card: %q", c.Kind)
	}
	if tip := notesSave(t, s, map[string]any{"body": "Posa sal al final.", "kind": "auto"}); tip.Kind != "text" || tip.Title != "Posa sal al final." {
		t.Fatalf("text: %q %q", tip.Kind, tip.Title)
	}
	// Una edició sense kind el conserva, i el fitxer el guarda.
	edited := notesSave(t, s, map[string]any{"id": n.ID, "title": "Llenties de l'àvia"})
	if edited.Kind != "recipe" {
		t.Fatalf("kind lost on edit: %q", edited.Kind)
	}
	code, raw := notesReq(t, s, http.MethodGet, "/api/notes?id="+n.ID, nil)
	var got struct{ Note Note }
	if code != 200 || json.Unmarshal(raw, &got) != nil || got.Note.Kind != "recipe" {
		t.Fatalf("read back: %d %s", code, raw)
	}
}
