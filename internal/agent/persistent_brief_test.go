package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestPersistentBriefInspectionOnlyWhenRequested(t *testing.T) {
	s := PersistentSpec{Scope: "inspect", Task: "What is in this file?"}
	if s.briefInspection(nil) || !s.briefInspection([]string{"En punts breus."}) ||
		s.briefInspection([]string{"No ho facis en punts curts."}) ||
		s.briefInspection([]string{"El fitxer conté punts curts?"}) ||
		!s.briefInspection([]string{"Respon en tres punts curts. No cal copiar tot el codi."}) ||
		!s.briefInspection([]string{"Use short bullet points"}) ||
		!s.briefInspection([]string{"Dámelo en puntos cortos."}) ||
		s.briefInspection([]string{"En punts curts", "Ara detalla-ho tot."}) {
		t.Fatal("incorrect instruction priority")
	}
	s.Scope = "draft"
	if s.briefInspection([]string{"En punts curts"}) || !isBriefReport("- Primera font\n- Segona font") ||
		isBriefReport("- Una font\n  - Més notes") || isBriefReport("- "+strings.Repeat("word ", 80)) {
		t.Fatal("do not rewrite other deliverables or already brief findings")
	}
}

func TestPersistentBadShorteningNeverTruncatesEvidence(t *testing.T) {
	for _, raw := range []string{"ok", `{"points":[]}`, `{"points":["un\ndos"]}`, `{"points":[""]}`} {
		cfg, spec, o, calls := scriptedPersistent(t, raw)
		spec.Scope = "inspect"
		original := strings.Repeat("Prova ", 120)
		out := PersistentResult{Answer: original}
		if result := shortenInspection(t.Context(), llm.New(), cfg, o.Worker, spec, nil, &out); result != original || out.Calls != 1 || calls.Load() != 1 {
			t.Fatalf("unexpected replacement or accounting for %q", raw)
		}
	}
}

func TestPersistentShortAnswerReviewedWithOriginalEvidence(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "far.txt"), []byte("El far de Roses"), 0600); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	const summary = "El far de Roses (far.txt)."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []llm.Message
			Tools    []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			t.Error("missing input")
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		in := req.Messages[len(req.Messages)-1].Content
		n := calls.Add(1)
		if n > 2 && len(req.Tools) > 0 {
			t.Error("a formatting or review call can never use tools")
		}
		var text string
		switch n {
		case 1:
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"c1","type":"function","function":{"name":"read","arguments":"{\"path\":\"far.txt\"}"}}]},"finish_reason":"tool_calls"}]}`))
			return
		case 2:
			text = strings.Repeat("El far de Roses. ", 28)
		case 3:
			if req.Model != "worker" || !strings.Contains(in, "punts curts") || !strings.Contains(in, "El far de Roses") {
				t.Error("wrong rewrite context")
			}
			text = `{"points":["` + summary + `"]}`
		case 4:
			var body struct {
				Answer   string `json:"worker_claim"`
				Evidence string `json:"evidence"`
			}
			if req.Model != "reviewer" || json.Unmarshal([]byte(in), &body) != nil || body.Answer != "- "+summary || !strings.Contains(body.Evidence, "El far de Roses") || strings.Contains(body.Evidence, summary) {
				t.Errorf("review without independent source %q", in)
			}
			text = persistentYes
		default:
			t.Error("unexpected extra request")
			w.WriteHeader(400)
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}}); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	worker := config.Role{Provider: "local", Model: "worker", ContextWindow: 32768, MaxTokens: 2000}
	reviewer := worker
	reviewer.Model = "reviewer"
	cfg := &config.Config{Roles: map[string]config.Role{"code": worker}, Providers: map[string]config.Provider{"local": {BaseURL: srv.URL + "/v1"}}}
	var phases []string
	res := RunPersistent(t.Context(), llm.New(), cfg, PersistentSpec{Scope: "inspect", Task: "Llegeix far.txt i indica el nom.", Minutes: 1, Rounds: 1, Reviewer: true}, PersistentOptions{
		Worker: worker, Reviewer: reviewer, Dir: dir, Notes: func() []string { return []string{"En punts curts."} },
		Progress: func(phase string, _, _ int, _ []string) { phases = append(phases, phase) },
	})
	if res.Status != "done" || res.Calls != 4 || calls.Load() != 4 || res.Answer != "- "+summary || !strings.HasSuffix(strings.Join(phases, ","), "summarize,review") {
		t.Fatalf("%+v requests=%d phases=%v", res, calls.Load(), phases)
	}
}
