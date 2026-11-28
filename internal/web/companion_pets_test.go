package web

import (
	"context"
	"encoding/json"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// POST /api/companion/checkin amb pet=mel: el checkiner rep la persona de
// la Mel; la resposta marca quina mascota ha parlat. Sense pet: base.
func TestCheckinRoutesPetPersona(t *testing.T) {
	s, _ := companionTestServer(t)

	var gotSystem, gotUser string
	saved := petCheckiner
	petCheckiner = func(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, system, user string) (string, error) {
		gotSystem, gotUser = system, user
		return "Check-in de prova de la Mel", nil
	}
	t.Cleanup(func() { waitBackground(); petCheckiner = saved })

	rec := postJSON(t, s.handleCompanionCheckinPet, `{"pet":"mel"}`)
	if rec.Code != 200 {
		t.Fatalf("checkin mel: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Checkin string `json:"checkin"`
		Pet     string `json:"pet"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Pet != "mel" {
		t.Errorf("la resposta ha de dir la mascota, tinc %q", out.Pet)
	}
	// La persona de la Mel ha d'arribar al checkiner via la via del system:
	// capturem què s'ha passat com a «memory» quan hi ha pet.
	if gotSystem == "" || gotUser == "" {
		t.Error("el checkiner no ha rebut memòria/digest")
	}
}
