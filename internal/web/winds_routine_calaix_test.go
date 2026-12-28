package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/jobs"
	"gregal/internal/llm"
	"gregal/internal/runs"
)

// Una rutina corre en mode només lectura, però el calaix és del vent: ha de
// saber el seu id i poder-hi desar la classificació amb put abans de respondre.
func TestWindRoutineCanSaveItsDrawer(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	s.cwd = t.TempDir()
	w, ok := s.winds.ByID("xaloc")
	if !ok {
		t.Fatal("falta el vent de prova")
	}
	var briefs []string
	provider := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream   bool          `json:"stream"`
			Messages []llm.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, err.Error(), 400)
			return
		}
		var message map[string]any
		if len(req.Messages) == 0 || req.Messages[0].Role == "system" || req.Messages[0].Role == "user" {
			for _, m := range req.Messages {
				if m.Role == "system" || m.Role == "user" {
					briefs = append(briefs, m.Content)
				}
			}
			args := fmt.Sprintf(`{"wind":%q,"action":"put","shelf":"classificacio","title":"LaLiga","items":[{"position":1,"team":"FC Barcelona","played":18,"points":51,"form":"WWWWW"}]}`, w.ID)
			message = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"id": "calaix-call", "type": "function", "function": map[string]string{"name": "calaix", "arguments": args}}}}
		} else {
			message = map[string]any{"role": "assistant", "content": "Desada la classificació."}
		}
		replyDrawerFixture(rw, req.Stream, message)
	}))
	t.Cleanup(provider.Close)
	s.cfg.Providers["p"] = config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Agent.MaxSteps = 3

	job := jobs.Job{ID: "rutina-xaloc-1", Name: "Classificació al dia", Kind: "daily", Enabled: true,
		Wind: w.ID, Prompt: "Only on Mondays (any other day reply (res)): save the standings in your classificacio shelf with calaix put."}
	run, err := s.executeJob(context.Background(), job, runs.Run{})
	if err != nil || run.Status != "ok" {
		t.Fatalf("rutina: %+v %v", run, err)
	}
	joined := strings.Join(briefs, "\n")
	if !strings.Contains(joined, w.ID) {
		t.Fatalf("el briefing de la rutina no dona l'id del vent %q", w.ID)
	}
	if !strings.Contains(joined, "calaix") {
		t.Fatal("el briefing de la rutina hauria d'esmentar el calaix")
	}
	assertRoutineShelf(t, s.loadCalaix(w))
}

func assertRoutineShelf(t *testing.T, d calaixData) {
	t.Helper()
	i := shelfIndex(d, "classificacio")
	if i < 0 || len(d.Shelves[i].Items) != 1 || d.Shelves[i].Items[0]["team"] != "FC Barcelona" {
		t.Fatalf("el put no s'ha desat al calaix: %+v", d.Shelves)
	}
}

func TestRoutineDrawerBoundary(t *testing.T) {
	for _, raw := range []string{"{}", "bad", `{"wind":"other","action":"put"}`} {
		if d, _ := routineDrawerDecision("own", raw); d != "deny" {
			t.Fatal(raw)
		}
	}
}

func replyDrawerFixture(rw http.ResponseWriter, stream bool, message map[string]any) {
	if stream {
		rw.Header().Set("Content-Type", "text/event-stream")
		if calls, ok := message["tool_calls"].([]any); ok {
			calls[0].(map[string]any)["index"] = 0
		}
		b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": message, "finish_reason": "stop"}}})
		_, _ = fmt.Fprintf(rw, "data: %s\n\ndata: [DONE]\n\n", b)
	} else {
		_ = json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": message}}})
	}
}
