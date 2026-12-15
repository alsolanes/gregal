package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
)

func TestPersistentLocalChoiceIsBoundToOneJob(t *testing.T) {
	var models, chat, cloud atomic.Int32
	var unavailable atomic.Bool
	hosted := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { cloud.Add(1); w.WriteHeader(400) }))
	defer hosted.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/models") {
			models.Add(1)
			if unavailable.Load() {
				_, _ = w.Write([]byte(`{"data":[{"id":"flux2-klein-4b","type":"image"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"local-writer"},{"id":"local-review"},{"id":"off-limits"},{"id":"flux2-klein-4b","type":"image"}]}`))
			return
		}
		var q struct {
			Model string
			Tools []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil || len(q.Tools) > 0 {
			t.Errorf("unexpected request %v", err)
		}
		n := chat.Add(1)
		if n == 1 && q.Model != "local-writer" || n == 2 && q.Model != "local-review" {
			t.Errorf("wrong target %s", q.Model)
		}
		answer := "El far de Roses"
		if n > 1 {
			answer = `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"El far de Roses","detail":"El nom és correcte."}],"next":""}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": answer}}}})
	}))
	defer local.Close()
	s := backlogServer(t)
	no := false
	s.cfg.Providers["p"] = config.Provider{BaseURL: hosted.URL + "/v1", APIKey: "private-key", Local: &no}
	s.cfg.Providers["lan"] = config.Provider{BaseURL: local.URL + "/v1"}
	s.cfg.Roles["other"] = config.Role{Provider: "lan", Model: "off-limits", LongRun: &no}
	s.cfg.Roles["other2"] = config.Role{Provider: "lan", Model: "off-limits"}
	fixed := s.persistentContext()
	if fixed.models["draft"].Local || !fixed.hasLocalProvider() {
		t.Fatal("expected a local alternative")
	}
	testPersistentHTTP(t, s, 200, "", nil)
	if models.Load() != 0 || cloud.Load() != 0 {
		t.Fatal("list must require opt-in")
	}
	w := httptest.NewRecorder()
	s.handlePersistent(w, httptest.NewRequest("GET", "/api/persistent?local=1", nil))
	var advertised struct{ Models []persistentModel }
	if json.Unmarshal(w.Body.Bytes(), &advertised) != nil || strings.Contains(w.Body.String(), "127.0.") || strings.Contains(w.Body.String(), "private-key") || len(advertised.Models) != 2 {
		t.Fatal(w.Body.String())
	}
	review, worker := advertised.Models[0], advertised.Models[1]
	if !review.Catalog || !review.Local || review.Name != "lan / local-review" || worker.Name != "lan / local-writer" {
		t.Fatal(advertised)
	}
	spec := agent.PersistentSpec{Task: "Digues el nom del far.", Scope: "draft", Reviewer: true, Minutes: 1, Rounds: 2}
	req := persistentRequest{Action: "start", Spec: spec, Target: worker.Target, ReviewTarget: review.Target, LocalWorker: true, LocalReviewer: true}
	unavailable.Store(true)
	testPersistentHTTP(t, s, 409, "", &req)
	if chat.Load() != 0 || models.Load() != 2 {
		t.Fatal("stale catalogue accepted")
	}
	unavailable.Store(false)
	started := testPersistentHTTP(t, s, 200, "", &req)
	for until := time.Now().Add(4 * time.Second); ; {
		v := testPersistentHTTP(t, s, 200, started.ID, nil)
		if v.Result.Status == "done" {
			if v.Worker.Target != worker.Target || v.Reviewer.Target != review.Target || !v.Worker.Catalog || !v.Reviewer.Catalog {
				t.Fatal(v)
			}
			break
		}
		if !persistentActive(v.Result.Status) || time.Now().After(until) {
			t.Fatalf("unverified result %+v", v)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if models.Load() != 3 || chat.Load() != 2 || cloud.Load() != 0 || s.persistentContext().models["draft"] != fixed.models["draft"] {
		t.Fatalf("unexpected effects probes=%d chat=%d cloud=%d", models.Load(), chat.Load(), cloud.Load())
	}
	s.mu.Lock()
	s.cfg.Providers["lan"] = config.Provider{BaseURL: hosted.URL, Local: &no}
	s.mu.Unlock()
	if fixed.cfg.Providers["lan"].BaseURL != local.URL+"/v1" {
		t.Fatal("provider changed in running snapshot")
	}
	testPersistentHTTP(t, s, 409, "", &req)
	if cloud.Load() != 0 {
		t.Fatal("contacted a nonlocal provider")
	}
}
