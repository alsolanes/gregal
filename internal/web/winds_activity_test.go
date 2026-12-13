package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
)

// Observes flushed events without reading a ResponseRecorder concurrently.
type windEventRecorder struct {
	*httptest.ResponseRecorder
	events chan string
}

func (w *windEventRecorder) Write(b []byte) (int, error) {
	select {
	case w.events <- string(b):
	default:
	}
	return w.ResponseRecorder.Write(b)
}

func TestWindLoopActivityTracksRealStagesWithoutPrivateText(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if calls.Add(1) == 1 {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"PRIVATE_REASONING\"}}]}\n\n")
			fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"r1","function":{"name":"glob","arguments":"{\"pattern\":\"PRIVATE_ARGUMENT\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
		} else {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Final reply\"},\"finish_reason\":\"stop\"}]}\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	p := config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Providers["p"] = p
	var activity []string
	res, err := s.runReadOnlyLoopForRoleStream(context.Background(), "PRIVATE_TASK", 3, p, s.cfg.Roles["chat"], func(kind, text string) {
		if kind == "activity" {
			activity = append(activity, text)
		}
	})
	if err != nil || res.text != "Final reply" {
		t.Fatalf("loop err=%v reply=%q", err, res.text)
	}
	var stages []string
	for _, text := range activity {
		var a map[string]any
		if err := json.Unmarshal([]byte(text), &a); err != nil {
			t.Fatal(err)
		}
		for key := range a {
			if key != "phase" && key != "tool" && key != "step" {
				t.Fatalf("private/unexpected field: %s", text)
			}
		}
		if strings.Contains(text, "PRIVATE") || strings.Contains(text, s.cwd) {
			t.Fatalf("private activity: %s", text)
		}
		if tool, ok := a["tool"]; ok && tool != "glob" {
			t.Fatalf("not a tool NAME: %s", text)
		}
		stages = append(stages, fmt.Sprintf("%v:%v", a["phase"], a["step"]))
	}
	want := "model:1,thinking:1,preparing_tool:1,tool:1,tool_done:1,model:2,responding:2"
	if got := strings.Join(stages, ","); got != want {
		t.Fatalf("activity=%s want=%s", got, want)
	}
}
