package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Title, memory and other non-tool calls are independent of the task.
func windTestToolRequest(t *testing.T, w http.ResponseWriter, r *http.Request) []encMsg {
	t.Helper()
	var req struct {
		Messages []encMsg          `json:"messages"`
		Stream   bool              `json:"stream"`
		Tools    []json.RawMessage `json:"tools"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Error(err)
		return nil
	}
	if !req.Stream || len(req.Tools) == 0 {
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"-"},"finish_reason":"stop"}]}`); err != nil {
			t.Error(err)
		}
		return nil
	}
	return req.Messages
}

// A steering message arrives during the first model call. It belongs after
// the tool result and must still be there after the next batch has run.
func TestWindLoopInjectsSteerBeforeStep(t *testing.T) {
	const guide = "Limita la feina a la carpeta del port"
	var key turnKey
	var count atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		messages := windTestToolRequest(t, w, r)
		if messages == nil {
			return
		}
		n := count.Add(1)
		if n == 1 {
			if !windSteerQueue(key, guide, false) {
				t.Error("turn has no steer inbox")
			}
		} else {
			found := 0
			for i, m := range messages {
				if m.Role == "user" && strings.Contains(fmt.Sprint(m.Content), guide) {
					found++
					if i == 0 || messages[i-1].Role != "tool" {
						t.Error("instruction was not placed after tool result")
					}
				}
			}
			if found != 1 {
				t.Errorf("step %d saw the instruction %d times", n, found)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if n < 3 {
			args, _ := json.Marshal(fmt.Sprintf(`{"path":"file-%d.txt"}`, n))
			if _, err := fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"r%d\",\"function\":{\"name\":\"read\",\"arguments\":%s}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", n, args); err != nil {
				t.Error(err)
			}
			return
		}
		if _, err := fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Dues lectures.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"); err != nil {
			t.Error(err)
		}
	}))
	defer model.Close()
	recordTools(t)
	s := decisionServer(t, model)
	key = turnKey{scope: s.sessDir(), kind: "wind", id: "xaloc"}
	raw := windChat(t, s, "Fes una web de prova")
	if count.Load() != 3 || !strings.Contains(raw, "Dues lectures.") || strings.Count(raw, guide) != 1 {
		t.Fatalf("steer should appear once in the saved exchange, calls=%d: %s", count.Load(), raw)
	}
}
