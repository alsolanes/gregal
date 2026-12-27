package agent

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

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// tiradaAmbCheckpoints fa una tirada autònoma de tres lectures amb un
// checkpoint a cada pas i torna quantes crides ha rebut el revisor i els
// checkpoints que ha vist el model.
func tiradaAmbCheckpoints(t *testing.T, comprovacions []string) (int32, []string) {
	t.Helper()
	dir := t.TempDir()
	for i := range 3 {
		if err := os.WriteFile(filepath.Join(dir, functionalInputName(i)), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var passos, revisor atomic.Int32
	var vistos []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model    string        `json:"model"`
			Messages []llm.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Model == "revisor" {
			revisor.Add(1)
			functionalReply(w, "VERDICT: APPROVED")
			return
		}
		vistos = vistos[:0]
		for _, m := range request.Messages {
			if strings.HasPrefix(m.Content, "AUTONOMOUS CHECKPOINT:") {
				vistos = append(vistos, m.Content)
			}
		}
		n := int(passos.Add(1))
		if n > 3 {
			functionalReply(w, "fet")
			return
		}
		functionalReply(w, "", functionalCall(t, "read-"+functionalInputName(n), "read", map[string]any{"path": functionalInputName(n - 1)}))
	}))
	defer server.Close()
	cfg := functionalConfig(server.URL)
	code := cfg.Roles["code"]
	code.Model = "revisor"
	cfg.Roles["reviewer"] = code
	cfg.Agent.Autonomous = config.AutonomousCfg{CheckpointEvery: 1, Verify: comprovacions}
	tools.TodoClear()
	t.Cleanup(tools.TodoClear)
	if _, err := RunNonInteractiveExIn(context.Background(), llm.New(), cfg, "Read the inputs", ModeAutonomous, 10, true, dir, nil); err != nil {
		t.Fatal(err)
	}
	return revisor.Load(), vistos
}

// Sense comprovacions configurades, un checkpoint no té res a dir: ni crida
// el revisor ni interromp el model.
func TestSenseComprovacionsNoHiHaCheckpoint(t *testing.T) {
	revisor, vistos := tiradaAmbCheckpoints(t, nil)
	if revisor != 0 || len(vistos) != 0 {
		t.Fatalf("revisor=%d checkpoints=%q", revisor, vistos)
	}
}

// Una comprovació configurada que falla arriba al model a mitja tirada, i
// tampoc no fa entrar cap revisor.
func TestLaComprovacioQueFallaArribaAlModel(t *testing.T) {
	revisor, vistos := tiradaAmbCheckpoints(t, []string{"exit 3"})
	if revisor != 0 || len(vistos) == 0 || !strings.Contains(vistos[0], "exit 3: FAIL (exit code 3)") {
		t.Fatalf("revisor=%d checkpoints=%q", revisor, vistos)
	}
}
