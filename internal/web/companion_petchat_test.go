package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestPetChatPersistsAndCanBeLoadedAfterRestart(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	saved := petChatter
	petChatter = func(context.Context, *llm.Client, *config.Config, config.Provider, config.Role, []llm.Message) (string, error) {
		return "Continuem demà amb el projecte.", nil
	}
	t.Cleanup(func() { waitBackground(); petChatter = saved })

	first, _ := companionTestServer(t)
	rec := postJSON(t, first.handleCompanionPetChat, `{"pet":"pixel","message":"Recorda el fil del projecte"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST: %d %s", rec.Code, rec.Body.String())
	}

	// Un servidor nou simula el procés després d'un reinici.
	restarted, _ := companionTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/companion/chat?pet=pixel", nil)
	got := httptest.NewRecorder()
	restarted.handleCompanionPetChat(got, req)
	if got.Code != http.StatusOK {
		t.Fatalf("GET: %d %s", got.Code, got.Body.String())
	}
	var out struct {
		Pet     string `json:"pet"`
		History []struct {
			From string `json:"from"`
			Text string `json:"text"`
		} `json:"history"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Pet != "pixel" || len(out.History) != 2 {
		t.Fatalf("history: pet=%q messages=%d (%s)", out.Pet, len(out.History), got.Body.String())
	}
	if out.History[0].From != "user" || !strings.Contains(out.History[0].Text, "Recorda el fil") || out.History[1].From != "pet" {
		t.Fatalf("unexpected persisted messages: %+v", out.History)
	}
}
