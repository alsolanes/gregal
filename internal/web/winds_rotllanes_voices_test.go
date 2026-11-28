package web

import (
	"context"
	"encoding/json"

	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// rotllanaChatter crea una rotllana de prova amb dos vents i substitueix el
// chatter pel text donat.
func rotllanaChatter(t *testing.T, reply string) (*Server, string) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#29ADFF","role":"sistema"}`)
	postJSON(t, s.handleWinds, `{"name":"Marinada","color":"#A3E24E","role":"música"}`)
	created := postJSON(t, s.handleRotllanes, `{"name":"Capvespre","members":["mestral","marinada"]}`)
	var group struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &group); err != nil {
		t.Fatal(err)
	}
	saved := petChatter
	petChatter = func(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, role config.Role, msgs []llm.Message) (string, error) {
		return reply, nil
	}
	t.Cleanup(func() { waitBackground(); petChatter = saved })
	return s, group.Rotllana.ID
}

func TestRotllanaOneCallCannotSpeakForAnotherWind(t *testing.T) {
	s, id := rotllanaChatter(t, "Mestral: Mira: https://example.com\nNota: bon dia\nMarinada: veu inventada")
	rec := postJSON(t, s.handleRotllanaChat, `{"rotllana":"`+id+`","message":"comencem?"}`)
	if rec.Code != 200 {
		t.Fatalf("chat: %d %s", rec.Code, rec.Body.String())
	}
	disk, err := session.Load(s.sessDir(), "rotllana-"+id)
	if err != nil {
		t.Fatal(err)
	}
	if len(disk.Convo) != 2 || disk.Convo[1].SpeakerID != "mestral" ||
		disk.Convo[1].Content != "Mira: https://example.com\nNota: bon dia" {
		t.Fatalf("one call must produce only the assigned speaker: %+v", disk.Convo)
	}
}
