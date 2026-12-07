package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/team"
)

func TestCrewNowText(t *testing.T) {
	cases := []struct{ tool, path, args, ca, en string }{
		{"write", "cites/styles.css", "", "escriu styles.css", "writing styles.css"},
		{"edit", "", `{"path":"src/app.js","old":"SECRET","new":"x"}`, "escriu app.js", "writing app.js"},
		{"patch", "", `{"path":"C:\\proj\\index.html","edits":[{"old":"a`, "escriu index.html", "writing index.html"},
		{"multiedit", "a/b.go", "", "escriu b.go", "writing b.go"},
		{"write", "", `{"content":"x"}`, "escriu un fitxer", "writing a file"},
		{"read", "docs/README.md", "", "llegeix README.md", "reading README.md"},
		{"read", "", `{"path":"x/y.txt"}`, "llegeix y.txt", "reading y.txt"},
		{"grep", "", `{"pattern":"password"}`, "busca al projecte", "searching the project"},
		{"glob", "", "", "busca al projecte", "searching the project"},
		{"symbols", "", "", "busca al projecte", "searching the project"},
		{"bash", "", `{"command":"curl http://example.test/?key=abc"}`, "executa una ordre", "running a command"},
		{"bash_background", "", "", "executa una ordre", "running a command"},
		{"web_search", "", `{"query":"q"}`, "consulta la web", "checking the web"},
		{"web_fetch", "", "", "consulta la web", "checking the web"},
		{"todowrite", "", "", "todowrite", "todowrite"},
	}
	for _, c := range cases {
		ca, en := crewNowText(c.tool, c.path, c.args)
		if ca != c.ca || en != c.en {
			t.Errorf("crewNowText(%q,%q,%q) = %q,%q; want %q,%q", c.tool, c.path, c.args, ca, en, c.ca, c.en)
		}
		if strings.Contains(ca+en, "SECRET") || strings.Contains(ca+en, "curl") || len([]rune(ca)) > 60 || len([]rune(en)) > 60 {
			t.Errorf("crewNowText leaked or is too long: %q %q", ca, en)
		}
	}
	long, _ := crewNowText("read", strings.Repeat("x", 200)+".go", "")
	if len([]rune(long)) > 60 {
		t.Errorf("long name not bounded: %d runes", len([]rune(long)))
	}
}

func TestCrewJobAgentActivity(t *testing.T) {
	job := &crewJob{}
	job.setAgents([]tempestaAgent{{Angle: "build-1", State: "waiting"}, {Angle: "rev", State: "waiting"}})
	job.agentState("build-1", "working")
	_, v0 := job.agentsShown()

	job.agentTool("build-1", "write", `{"path":"a/styles.css"}`)
	agents, v1 := job.agentsShown()
	if len(agents) != 1 || agents[0].Steps != 1 || agents[0].NowEn != "writing styles.css" || agents[0].NowCa != "escriu styles.css" {
		t.Fatalf("after tool: %+v", agents)
	}
	if v1 == v0 {
		t.Error("a new activity text must bump the version")
	}
	// Mateixa activitat: el comptador puja, la versió no (el SSE no s'inunda).
	job.agentTool("build-1", "write", `{"path":"b/styles.css"}`)
	agents, v2 := job.agentsShown()
	if v2 != v1 || agents[0].Steps != 2 {
		t.Errorf("identical repeat: ver %d->%d steps %d", v1, v2, agents[0].Steps)
	}
	job.agentState("build-1", "done")
	agents, v3 := job.agentsShown()
	if agents[0].NowCa != "" || agents[0].NowEn != "" || v3 == v2 {
		t.Errorf("completed must clear now and bump: %+v ver %d", agents[0], v3)
	}
	job.agentTool("build-1", "read", "") // un seient acabat no torna a «fer»
	if agents, _ = job.agentsShown(); agents[0].NowEn != "" || agents[0].Steps != 2 {
		t.Errorf("finished seat changed: %+v", agents[0])
	}
	job.setAgents([]tempestaAgent{{Angle: "build-1", State: "working", NowEn: "stale", Steps: 9}})
	if agents, _ = job.agentsShown(); agents[0].Steps != 0 || agents[0].NowEn != "" {
		t.Errorf("new round must reset: %+v", agents[0])
	}
}

func crewStatusBody(t *testing.T, s *Server, id string) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleCrewStatus(rec, httptest.NewRequest(http.MethodGet, "/api/winds/crew/status?rotllana="+id, nil))
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	t.Log(rec.Body.String())
	return out
}

func keysOf(m map[string]any) []string {
	var k []string
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

func checkCrewStatusAgents(t *testing.T, out map[string]any) {
	t.Helper()
	agents := out["agents"].([]any)
	if len(agents) != 1 {
		t.Fatalf("waiting seats must not show: %v", agents)
	}
	a := agents[0].(map[string]any)
	if a["now_en"] != "writing index.html" || a["now_ca"] != "escriu index.html" || a["steps"] != float64(1) || a["state"] != "working" {
		t.Errorf("agent: %v", a)
	}
	if !reflect.DeepEqual(out["files"], []any{"cites/index.html", "cites/styles.css"}) {
		t.Errorf("files: %v", out["files"])
	}
}

func TestCrewStatusProgressContract(t *testing.T) {
	s, id := rotllanaChatter(t, "chat")
	key := crewRegistryKey(s, id)
	job := &crewJob{}
	crewJobs.Store(key, job)
	defer crewJobs.Delete(key)
	defer clearCrewRun(s, id)

	_ = job.set("working")
	job.iniciaRun()
	job.setRound(2)
	job.setAgents([]tempestaAgent{
		{Index: 0, Angle: "build-1", Label: "Pixel", Ca: "Pixel", En: "Pixel", DescCa: "index.html", DescEn: "index.html", State: "waiting"},
		{Index: 1, Angle: "rev", Label: "Rev", Ca: "Rev", En: "Rev", State: "waiting"},
	})
	job.agentState("build-1", "working")
	job.agentTool("build-1", "write", `{"path":"cites/index.html"}`)
	job.mu.Lock()
	job.inici = time.Now().Add(-312 * time.Second)
	job.mu.Unlock()
	job.senyal.Store(time.Now().Add(-14 * time.Second).UnixNano())
	for _, p := range []string{"cites/index.html", "cites/styles.css"} {
		crewWritesMu.Lock()
		crewWrites[key] = append(crewWrites[key], p)
		crewWritesMu.Unlock()
	}

	out := crewStatusBody(t, s, id)
	want := []string{"agents", "elapsed_s", "files", "idle_s", "max_rounds", "round", "running", "step"}
	if got := keysOf(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	if out["running"] != true || out["step"] != "working" || out["round"] != float64(2) || out["max_rounds"] != float64(crewMaxRounds) {
		t.Errorf("basic fields: %v", out)
	}
	if e, i := out["elapsed_s"].(float64), out["idle_s"].(float64); e < 312 || e > 330 || i < 14 || i > 30 {
		t.Errorf("elapsed=%v idle=%v", e, i)
	}
	checkCrewStatusAgents(t, out)

	job.touch() // un senyal reinicia el «sense dir res»
	if i := crewStatusBody(t, s, id)["idle_s"].(float64); i > 2 {
		t.Errorf("idle_s after touch = %v", i)
	}

}

func TestCrewStatusFinishedHasNoProgress(t *testing.T) {
	s, id := rotllanaChatter(t, "chat")
	key := crewRegistryKey(s, id)
	job := &crewJob{}
	crewJobs.Store(key, job)
	defer crewJobs.Delete(key)
	job.setRound(3)
	job.setAgents([]tempestaAgent{{Angle: "a", State: "working"}})
	_ = job.set("done")
	if got := keysOf(crewStatusBody(t, s, id)); !reflect.DeepEqual(got, []string{"running", "step"}) {
		t.Errorf("finished job keys = %v", got)
	}
	crewJobs.Delete(key)
	if got := keysOf(crewStatusBody(t, s, id)); !reflect.DeepEqual(got, []string{"running", "step"}) {
		t.Errorf("no job keys = %v", got)
	}
}

func TestCrewStatusFilesCapped(t *testing.T) {
	job := &crewJob{}
	var files []string
	for i := 0; i < 40; i++ {
		files = append(files, "f"+string(rune('a'+i%26))+string(rune('a'+i/26))+".txt")
	}
	out := map[string]any{}
	job.addProgress(out, files, time.Now())
	got := out["files"].([]string)
	if len(got) != crewStatusFilesMax || got[len(got)-1] != files[39] {
		t.Errorf("files cap: %d last=%s", len(got), got[len(got)-1])
	}
}

// El camí real: un seient que crida una eina arriba a la feina de la colla com
// a activitat, i cada senyal (delta o eina) reinicia el rellotge de silenci.
func TestRunTeamFlowFeedsCrewJobActivity(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"tool_calls": []any{map[string]any{"id": "g", "type": "function", "function": map[string]any{"name": "glob", "arguments": `{"pattern":"*.txt"}`}}}}, "finish_reason": "tool_calls"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "finished"}, "finish_reason": "stop"}}})
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 1024, ContextWindow: 8192}
	flow := team.FlowSpec{Nodes: []team.FlowNode{{ID: "build", Role: "builder", Instruction: "build"}}, Output: "build"}

	job := &crewJob{}
	job.setAgents([]tempestaAgent{{Angle: "build", State: "waiting"}})
	job.senyal.Store(time.Now().Add(-time.Hour).UnixNano())
	s.runTeamFlow(context.Background(), teamFlowRun{
		task: "list files", flow: &flow, withTools: true, workspace: root,
		subagents: map[string]*agent.SubagentDef{}, cfg: s.cfg, client: llm.New(),
		provider: s.cfg.Providers["p"], role: role, started: time.Now(), senyal: job.touch,
	}, func(kind string, value any) {
		e, ok := value.(team.Event)
		if !ok {
			return
		}
		switch e.Type {
		case "tool":
			job.agentTool(e.Agent, e.Activity, e.Message)
		case "working":
			job.agentState(e.Agent, "working")
		case "completed":
			job.agentState(e.Agent, "done")
		}
	})
	out := map[string]any{}
	job.addProgress(out, nil, time.Now())
	if out["idle_s"].(int) > 5 {
		t.Errorf("idle_s = %v: the flow signals did not reach the job", out["idle_s"])
	}
	agents := job.agents
	if len(agents) != 1 || agents[0].Steps != 1 || agents[0].State != "done" || agents[0].NowEn != "" {
		t.Errorf("job saw: %+v", agents)
	}
}
