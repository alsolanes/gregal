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
	var briefs strings.Builder
	provider := httptest.NewServer(drawerRoutineModel(&briefs, w.ID))
	t.Cleanup(provider.Close)
	s.cfg.Providers["p"] = config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Agent.MaxSteps = 3

	job := jobs.Job{ID: "rutina-xaloc-1", Name: "Classificació al dia", Kind: "daily", Enabled: true,
		Wind: w.ID, Prompt: "Only on Mondays (any other day reply (res)): save the standings in your classificacio shelf with calaix put."}
	run, err := s.executeJob(context.Background(), job, runs.Run{})
	if err != nil || run.Status != "ok" {
		t.Fatalf("rutina: %+v %v", run, err)
	}
	joined := briefs.String()
	if !strings.Contains(joined, w.ID) {
		t.Fatalf("el briefing de la rutina no dona l'id del vent %q", w.ID)
	}
	if !strings.Contains(joined, "calaix") {
		t.Fatal("el briefing de la rutina hauria d'esmentar el calaix")
	}
	d := s.loadCalaix(w)
	i := shelfIndex(d, "classificacio")
	if i < 0 || len(d.Shelves[i].Items) != 1 || d.Shelves[i].Items[0]["team"] != "FC Barcelona" {
		t.Fatalf("el put no s'ha desat al calaix: %+v", d.Shelves)
	}
}

// drawerRoutineModel first saves the shelf and then, once it sees the tool
// result, answers. It records everything it was told.
func drawerRoutineModel(briefs *strings.Builder, wind string) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream   bool          `json:"stream"`
			Messages []llm.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rw, err.Error(), http.StatusBadRequest)
			return
		}
		done := false
		for _, m := range req.Messages {
			done = done || m.Role == "tool"
			briefs.WriteString(m.Content + "\n")
		}
		message := map[string]any{"role": "assistant", "content": "Desada la classificació."}
		if !done {
			args := fmt.Sprintf(`{"wind":%q,"action":"put","shelf":"classificacio","title":"LaLiga","items":[{"position":1,"team":"FC Barcelona","played":18,"points":51,"form":"WWWWW"}]}`, wind)
			message = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": "calaix-call", "type": "function", "function": map[string]string{"name": "calaix", "arguments": args}}}}
		}
		if !req.Stream {
			_ = json.NewEncoder(rw).Encode(map[string]any{"choices": []any{map[string]any{"message": message}}})
			return
		}
		rw.Header().Set("Content-Type", "text/event-stream")
		b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": message, "finish_reason": "stop"}}})
		_, _ = fmt.Fprintf(rw, "data: %s\n\ndata: [DONE]\n\n", b)
	}
}

func TestRoutineDrawerBoundary(t *testing.T) {
	for _, raw := range []string{"{}", "bad", `{"wind":"other","action":"put"}`} {
		if d, _ := routineDrawerDecision("own", raw); d != "deny" {
			t.Fatal(raw)
		}
	}
}
