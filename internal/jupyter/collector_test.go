package jupyter

import (
	"encoding/json"
	"strings"
	"testing"
)

func msg(typ string, content map[string]any) wireMsg {
	raw, _ := json.Marshal(content)
	return wireMsg{Header: msgHeader{MsgType: typ}, Content: raw}
}

func TestCollectorMergesStreamsAndCounts(t *testing.T) {
	c := newCollector()
	c.add(msg("execute_input", map[string]any{"execution_count": 4}))
	c.add(msg("stream", map[string]any{"name": "stdout", "text": "ho"}))
	c.add(msg("stream", map[string]any{"name": "stdout", "text": "la\n"}))
	c.add(msg("stream", map[string]any{"name": "stderr", "text": "avís\n"}))
	c.add(msg("execute_reply", map[string]any{"status": "ok", "execution_count": 4}))
	c.add(msg("status", map[string]any{"execution_state": "idle"}))
	if !c.replied || !c.idle {
		t.Fatal("reply and idle")
	}
	r := c.result(false)
	if r.Status != "ok" || *r.ExecCount != 4 || len(r.Outputs) != 2 {
		t.Fatalf("result = %+v %s", r, r.Outputs)
	}
	if !strings.Contains(string(r.Outputs[0]), `"hola\n"`) {
		t.Fatalf("stdout not merged: %s", r.Outputs[0])
	}
}

func TestCollectorClearAndUpdateDisplay(t *testing.T) {
	c := newCollector()
	c.add(msg("stream", map[string]any{"name": "stdout", "text": "10%"}))
	c.add(msg("clear_output", map[string]any{"wait": true}))
	c.add(msg("stream", map[string]any{"name": "stdout", "text": "100%\n"}))
	c.add(msg("display_data", map[string]any{"data": map[string]any{"text/plain": "bar 0"}, "transient": map[string]any{"display_id": "d1"}}))
	c.add(msg("update_display_data", map[string]any{"data": map[string]any{"text/plain": "bar 9"}, "transient": map[string]any{"display_id": "d1"}}))
	c.add(msg("update_display_data", map[string]any{"data": map[string]any{"text/plain": "unknown"}, "transient": map[string]any{"display_id": "nope"}}))
	text, _ := OutputsSummary("c1", c.result(false).Outputs)
	if strings.Contains(text, "10%") || !strings.Contains(text, "100%") || !strings.Contains(text, "bar 9") || strings.Contains(text, "bar 0") || strings.Contains(text, "unknown") {
		t.Fatalf("summary:\n%s", text)
	}
}

func TestCollectorCapsRunawayOutput(t *testing.T) {
	c := newCollector()
	chunk := strings.Repeat("x", 1<<20)
	for i := 0; i < 4; i++ {
		c.add(msg("stream", map[string]any{"name": "stdout", "text": chunk}))
	}
	if c.streamSize > maxStoredStream+100 {
		t.Fatalf("stored %d bytes", c.streamSize)
	}
	if !strings.Contains(c.outputs[0]["text"].(string), "truncated by Gregal") {
		t.Fatal("no truncation note")
	}
}

func TestCollectorInterruptedIsTimeout(t *testing.T) {
	c := newCollector()
	c.add(msg("error", map[string]any{"ename": "KeyboardInterrupt", "evalue": "", "traceback": []string{"KeyboardInterrupt"}}))
	if r := c.result(true); r.Status != "timeout" || len(r.Outputs) != 1 {
		t.Fatalf("result = %+v", r)
	}
}
