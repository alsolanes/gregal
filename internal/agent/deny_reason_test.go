package agent

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Qui aprova pot dir per què no: el model llegeix el motiu, no «denegat per
// l'usuari» (en una colla decideix un revisor automàtic, no la persona).
func TestRunOptsDenyReasonArribaAlModel(t *testing.T) {
	bodies := make(chan string, 8)
	server := fakeChild(t, bodies)
	defer server.Close()
	cfg := testCfg(server.URL)
	cfg.Permissions.Access = config.AccessAsk
	_, err := RunNonInteractiveOpts(context.Background(), llm.New(), cfg, RunOpts{
		Task: "make a file please", Mode: ModeCode, MaxSteps: 4, Dir: t.TempDir(),
		Tools:      []string{"read", "write"},
		Approve:    func(context.Context, llm.ToolCall, string) bool { return false },
		DenyReason: func(llm.ToolCall) string { return "this file is not assigned to you in this round." },
	})
	if err != nil {
		t.Fatal(err)
	}
	<-bodies
	second := <-bodies
	if strings.Contains(second, "by the user") || !strings.Contains(second, "not assigned to you") {
		t.Fatalf("el model ha de rebre el motiu de debò: %s", second)
	}
}
