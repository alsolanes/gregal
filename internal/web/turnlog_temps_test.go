package web

import (
	"testing"
	"time"

	"gregal/internal/config"
)

// El registre d'un torn d'agent diu quant ha estat dins del model i quant
// executant eines; el que passa entre una cosa i l'altra (revisió, apostes)
// no és de cap dels dos. Els events van en l'ordre que els emet el conductor.
func TestAgentTurnLogSplitsModelAndTools(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	tl := startTurnLog("agent", "code", config.Role{Provider: "p", Model: "m"})
	emit := tl.emitter(func(string, any) {})

	emit("progress", map[string]string{"phase": "model", "state": "waiting"})
	time.Sleep(100 * time.Millisecond)
	emit("speed", map[string]any{"prompt": 10, "completion": 5}) // la crida ha tornat
	time.Sleep(300 * time.Millisecond)                           // revisió automàtica: de ningú
	emit("tool_call", map[string]string{"id": "c1", "name": "bash"})
	emit("progress", map[string]string{"phase": "tools", "state": "running", "tools": "bash"})
	time.Sleep(100 * time.Millisecond)
	emit("tool_result", map[string]string{"id": "c1", "name": "bash"})
	time.Sleep(300 * time.Millisecond) // feina entre passos: de ningú
	emit("progress", map[string]string{"phase": "model", "state": "waiting"})
	time.Sleep(100 * time.Millisecond)
	emit("speed", map[string]any{"prompt": 10, "completion": 5})
	emit("assistant", map[string]string{"text": "fet"})
	tl.finish(nil, false, false, nil)

	r := readTurnLog(t)[0]
	if r.ModelMs < 200 || r.ToolsMs < 100 || r.WaitMs != 0 {
		t.Fatalf("each part must hold its own time: %+v", r)
	}
	// 600 ms del torn no són ni model ni eines.
	if rest := r.TotalMs - r.ModelMs - r.ToolsMs; rest < 600 {
		t.Fatalf("time between the model and the tools leaked into them (rest %d ms): %+v", rest, r)
	}
}
