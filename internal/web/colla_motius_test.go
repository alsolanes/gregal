package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/team"
)

// Un membre que treballa (fa eines) no es talla com a «encallat»: el gos
// guardià ha de veure cada eina, no només quan el membre comença i acaba.
func TestTeamWatchdogVeuLesEinesDelMembre(t *testing.T) {
	oldIdle := teamIdleTimeout
	teamIdleTimeout = 400 * time.Millisecond
	t.Cleanup(func() { teamIdleTimeout = oldIdle })
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		if n := calls.Add(1); n <= 5 {
			args, _ := json.Marshal(map[string]string{"path": "a.txt"})
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"tool_calls": []any{map[string]any{"id": "r" + string(rune('0'+n)), "type": "function", "function": map[string]any{"name": "read", "arguments": string(args)}}}}, "finish_reason": "tool_calls"}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "finished"}, "finish_reason": "stop"}}})
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 1024, ContextWindow: 8192}
	flow := team.FlowSpec{Nodes: []team.FlowNode{{ID: "build", Role: "builder", Instruction: "read the file several times"}}, Output: "build"}
	var failed string
	answer := s.runTeamFlow(context.Background(), teamFlowRun{task: "read", flow: &flow, withTools: true, workspace: root, subagents: map[string]*agent.SubagentDef{}, cfg: s.cfg, client: llm.New(), provider: s.cfg.Providers["p"], role: role, started: time.Now()}, func(kind string, value any) {
		if e, ok := value.(team.Event); ok && e.Type == "failed" {
			failed = e.Message
		}
	})
	if answer == "" {
		t.Fatalf("un membre que treballa s'ha tallat (%q) després de %d crides", failed, calls.Load())
	}
}

// Una fallada que no és temps ni encallament diu el motiu (sanejat).
func TestTeamFailureReasonDiuElMotiu(t *testing.T) {
	ctx := context.Background()
	if got := teamFailureReason(errors.New("assigned file app.js changed in the project while the crew was working"), ctx); !strings.Contains(got, "app.js changed") {
		t.Fatalf("motiu: %q", got)
	}
	if got := teamFailureReason(context.DeadlineExceeded, ctx); got != "timeout" {
		t.Fatalf("temps: %q", got)
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if got := teamFailureReason(errors.New("x"), cctx); got != "" {
		t.Fatalf("una aturada no porta motiu: %q", got)
	}
}

// «Ja he intentat reprendre-la» només surt quan de debò s'ha reprès.
func TestCrewFailureMessageNomesDiuReintentQuanCal(t *testing.T) {
	say := func(_, en string) string { return en }
	if msg := crewFailureMessage(say, errors.New("assigned file app.js changed"), time.Minute, nil); strings.Contains(msg, "already retried") || !strings.Contains(msg, "app.js changed") {
		t.Fatalf("fallada normal: %q", msg)
	}
	if msg := crewFailureMessage(say, errors.New("stalled"), time.Minute, nil); !strings.Contains(msg, "already retried") {
		t.Fatalf("encallada: %q", msg)
	}
}
