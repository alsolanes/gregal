package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func call(name, args string) llm.ToolCall {
	c := llm.ToolCall{ID: name}
	c.Function.Name, c.Function.Arguments = name, args
	return c
}

// Torn complet amb model fals: el scout (fill real) investiga primer, el
// seu resum arriba al coordinador, i la sala rep carrils i relleus
// (researcher → coordinator → builder → tester).
func TestConduirTornRunsScoutAndEmitsLanes(t *testing.T) {
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "stats.py"), []byte("def mean(xs):\n    return sum(xs)/len(xs)\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var coordinatorSteps atomic.Int32
	var briefSeen atomic.Bool
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []llm.Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		// El scout corre en paral·lel: amb un model instantani el torn
		// s'acabaria abans que l'investigador tingués temps de lliurar el
		// brief i el test no provaria res. Unes dècimes per crida basten.
		time.Sleep(60 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		if len(req.Messages) > 0 && strings.Contains(req.Messages[0].Content, "SUBAGENT scout") {
			fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"stats.py:1 defines mean(); add describe() below it"},"finish_reason":"stop"}]}`)
			return
		}
		for _, m := range req.Messages {
			if m.Role == "user" && strings.Contains(m.Content, "RESEARCHER BRIEF") && strings.Contains(m.Content, "add describe() below it") {
				briefSeen.Store(true)
			}
		}
		switch coordinatorSteps.Add(1) {
		case 1:
			args, _ := json.Marshal(map[string]string{"path": "stats.py", "old_string": "def mean(xs):", "new_string": "def describe(xs):\n    return {}\n\n\ndef mean(xs):"})
			fmt.Fprintf(w, `{"choices":[{"message":{"tool_calls":[{"id":"e1","type":"function","function":{"name":"edit","arguments":%q}}]},"finish_reason":"tool_calls"}]}`, string(args))
		case 2:
			fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"id":"t1","type":"function","function":{"name":"bash","arguments":"{\"command\":\"go test ./...\"}"}}]},"finish_reason":"tool_calls"}]}`)
		default:
			fmt.Fprint(w, `{"choices":[{"message":{"content":"done"},"finish_reason":"stop"}]}`)
		}
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	// Un sol fitxer: en mode auto el scout no s'engegaria (projecte petit).
	s.cfg.Agent.Scout = "always"
	// El proveïdor del test és httptest (loopback = una ranura), on el scout
	// va en sèrie. Aquí es força el paral·lel perquè el test cobreixi el
	// lliurament del resum durant el torn.
	s.cfg.Agent.ParallelSubagents = 4
	s.permissive = true
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	task := "add a describe() function to stats.py with tests"
	gen := s.beginWorkshop(task, "m", 6)
	ctx := context.WithValue(context.Background(), workshopRunKey{}, gen)
	// A late report must not end up in the user steering queue.
	endSteer := s.steerBegin()
	defer func() {
		if len(endSteer()) != 0 {
			t.Error("scout leaked into unread user messages")
		}
	}()
	var mu sync.Mutex
	var kinds []string
	var handoffs []string
	scoutAgent := ""
	reply, _, err := s.conduirTorn(ctx, task, agent.ModeCode, "code", s.cfg.Providers["p"], role, 6, ws, nil, func(kind string, data any) {
		mu.Lock()
		defer mu.Unlock()
		switch kind {
		case "steer":
			t.Error("research was incorrectly labeled as user input")
		case "lane", "handoff":
			kinds = append(kinds, kind)
			if kind == "handoff" {
				m := data.(map[string]any)
				handoffs = append(handoffs, fmt.Sprintf("%s>%s:%s", m["from"], m["to"], m["kind"]))
			}
		case "delegate":
			if ev, ok := data.(agent.DelegateEvent); ok && ev.Agent != "" {
				scoutAgent = ev.Agent
			}
		}
	})
	if err != nil || reply != "done" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
	if !briefSeen.Load() {
		t.Fatal("the scout's brief must reach the coordinator")
	}
	if scoutAgent != agent.ScoutAgentName {
		t.Fatalf("scout must surface as a real delegate child, got %q", scoutAgent)
	}
	// Els relleus són els mateixos però l'ordre ja no és fix: el brief del
	// researcher entra al torn quan l'investigador acaba, que pot ser després
	// del primer relleu a builder. Es comprova el conjunt, no la seqüència.
	got := strings.Join(handoffs, " ")
	for _, want := range []string{
		"coordinator>researcher:read",
		"researcher>coordinator:brief",
		"coordinator>builder:edit",
		"builder>tester:test",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("falta el relleu %q a %q", want, got)
		}
	}
	s.mu.Lock()
	lanes := append([]workshopLane{}, s.activity.Lanes...)
	agents := append([]agent.DelegateEvent{}, s.activity.Agents...)
	s.mu.Unlock()
	if len(lanes) != 3 || lanes[0].Kind != "scout" || lanes[0].Agent == "" || lanes[1].Role != roleBuilder || lanes[2].Role != roleTester {
		t.Fatalf("lanes: %+v", lanes)
	}
	if len(agents) != 1 || agents[0].ID != lanes[0].Agent || agents[0].Status != agent.DelegateCompleted {
		t.Fatalf("scout child in the room: %+v", agents)
	}
}
