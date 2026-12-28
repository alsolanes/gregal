package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

const privateDraftVoice = "Veu de la cooperativa"
const privateDraftStep = "Consulta el registre ACC-R7 abans de sumar els imports."

func checkWindDraftPrompt(t *testing.T, r *http.Request, call int) {
	t.Helper()
	var req struct {
		Messages []llm.Message
		Tools    []json.RawMessage
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 || len(req.Tools) > 0 {
		t.Error("wrong prompt or tools in a draft")
		return
	}
	system, input := req.Messages[0].Content, req.Messages[1].Content
	if strings.Contains(system, privateDraftStep) || strings.Contains(system, privateDraftVoice) || strings.Contains(input, "NO-OTHER") || strings.Contains(input, "NO-MEMORY") {
		t.Error("private data in the wrong field")
	}
	if call > 1 {
		if strings.Contains(input, privateDraftStep) || strings.Contains(input, privateDraftVoice) {
			t.Error("raw draft references reached reviewer")
		}
		return
	}
	checkDraftWorkerInput(t, input)
}

func checkDraftWorkerInput(t *testing.T, input string) {
	t.Helper()
	var payload struct {
		Reference    agent.DraftReference `json:"wind_reference"`
		Requirements []string
	}
	if json.Unmarshal([]byte(input), &payload) != nil || payload.Reference.Voice != privateDraftVoice ||
		len(payload.Reference.Skills) != 1 || payload.Reference.Skills[0].Text != privateDraftStep ||
		len(payload.Requirements) != 1 || payload.Requirements[0] != procedureTask {
		t.Error("the worker did not get just the selected wind's matching procedure")
	}
}

func TestPersistentWindDraftUsesHermesWithoutHistoryOrTools(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := int(calls.Add(1))
		checkWindDraftPrompt(t, r, call)
		text := "Quadratura dels moviments"
		if call > 1 {
			text = `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"Quadratura dels moviments","detail":"Correcte."}],"next":""}`
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}}); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	s := goalTestServer(t)
	s.cfg.Providers["p"] = config.Provider{BaseURL: srv.URL, APIKey: "private-key"}
	batch := skillBatch{Create: "Ada", Persona: privateDraftVoice, Confirm: true, Items: []skillCard{
		{Body: "---\nname: z-reconcile\ndescription: Per a la conciliació bancària\n---\n" + privateDraftStep},
		{Body: "---\nname: sports\ndescription: Futbol\n---\nNO-OTHER"},
	}}
	plan, err := s.importSkills(batch)
	if err != nil {
		t.Fatal(err)
	}
	if err = companion.ReplaceWindMemory(s.windStateDir(), plan.Wind, "- NO-MEMORY"); err != nil {
		t.Fatal(err)
	}
	c := s.persistentContext()
	target := c.models["draft"].Target
	req := persistentRequest{Wind: plan.Wind, Action: "start", Spec: agent.PersistentSpec{Scope: "draft", Task: procedureTask, Rounds: 2, Minutes: 1}, Target: target, ReviewTarget: target}
	detail := testPersistentHTTP(t, s, 200, "", &req)
	until := time.Now().Add(10 * time.Second)
	for persistentActive(detail.Result.Status) && time.Now().Before(until) {
		time.Sleep(10 * time.Millisecond)
		detail = testPersistentHTTP(t, s, 200, detail.ID, nil)
	}
	if detail.Result.Status != "done" || calls.Load() != 2 || detail.WindName != "Ada" || strings.Join(detail.Result.Skills, ",") != "z-reconcile" {
		t.Fatalf("status %s (%s), calls %d, skills %v", detail.Result.Status, detail.Result.Reason, calls.Load(), detail.Result.Skills)
	}
	saved, err := os.ReadFile(filepath.Join(c.dir, detail.ID+".json"))
	if err != nil || strings.Contains(string(saved), privateDraftStep) || strings.Contains(string(saved), privateDraftVoice) {
		t.Fatalf("draft reference persisted or missing record: %v", err)
	}
	req.Wind = "other-account"
	testPersistentHTTP(t, s, 409, "", &req)
}

func TestPersistentDraftRechecksIdentityAndPermissions(t *testing.T) {
	s, w := importedWind(t)
	c := s.persistentContext()
	ref := s.draftSource(w.ID, w.Created, c.dir)
	first, ok := ref(context.Background(), procedureTask, 8192)
	if !ok || len(first.Skills) != 1 {
		t.Fatal("missing initial skill")
	}
	guide, ok := ref(context.Background(), "Què fa el Bibliotecari?", 8192)
	if !ok || !strings.Contains(guide.Guide, "gregal-bibliotecari:") {
		t.Fatal("missing product guide")
	}
	s.cfg.Permissions.Tools = map[string]string{"skill": "deny"}
	s.policy = nil
	denied, ok := ref(context.Background(), procedureTask, 8192)
	if !ok || len(denied.Skills) != 0 {
		t.Fatal("permission denial did not apply")
	}
	s.cfg.Permissions.Tools = nil
	sk := skills.Skill{Nom: "z-reconcile", Descripcio: "Per a la conciliació bancària", Cos: privateDraftStep}
	if err := s.storeShelf(w.ID, &windShelf{Marks: map[string]shelfMark{procedureKey(w.ID, sk): {Kind: "conflict"}}}); err != nil {
		t.Fatal(err)
	}
	conflict, ok := ref(context.Background(), procedureTask, 8192)
	if !ok || len(conflict.Skills) != 0 {
		t.Fatal("conflicting revision used")
	}
	stale := s.draftSource(w.ID, "another-version", c.dir)
	if _, ok := stale(context.Background(), procedureTask, 8192); ok {
		t.Fatal("replaced wind accepted")
	}
	detail := persistentDetail{persistentRecord: persistentRecord{Wind: w.ID, WindCreated: w.Created, Spec: agent.PersistentSpec{Scope: "draft"}}}
	if s.bindDraftWind(&detail, persistentRequest{Action: "resume", Wind: "someone-else"}, &c) == nil {
		t.Fatal("reassigned wind on resume")
	}
	detail.Spec.Scope = "code"
	if s.bindDraftWind(&detail, persistentRequest{Action: "resume"}, &c) == nil {
		t.Fatal("wind attached to project execution")
	}
}
