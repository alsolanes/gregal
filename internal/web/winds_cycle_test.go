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
	"time"

	"gregal/internal/llm"
)

// Model and tool fixture. No real shell commands, approvals or remote calls.
func cycleProvider(t *testing.T, resumed *atomic.Bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []encMsg          `json:"messages"`
			Tools    []json.RawMessage `json:"tools"`
			Stream   bool              `json:"stream"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		text := "A summary of the checks"
		if resumed.Load() {
			text = "Finished from the saved results"
		}
		if !req.Stream {
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if len(req.Tools) == 0 || resumed.Load() {
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", text)
			return
		}
		n := 0
		for _, m := range req.Messages {
			if m.Role == "tool" {
				n++
			}
		}
		args := fmt.Sprintf(`{"path":"file-%d.txt"}`, n%2)
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"c%d\",\"function\":{\"name\":\"read\",\"arguments\":%q}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", n, args)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestEncarrecRespectsRemainingBudget(t *testing.T) {
	shortEncarrec(t)
	windTurnSteps, windAutoContinues = 12, 4
	tools := recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	hist := windHistory(s, "xaloc")
	s.Hub()
	// Enough for a full round and three more calls, not another full leg.
	const left = 15
	rec := &windEncarrecRec{ID: "enc-limit-test", Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: hist.name,
		Goal: "Fes-me una app SEMPRE", Origin: "app", State: encRunning, Created: time.Now().UTC(), Committed: true,
		Steps: encarrecMaxSteps - left,
		Hist:  []llm.Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "Fes-me una app SEMPRE"}}}
	if err := s.saveEncarrec(rec); err != nil {
		t.Fatal(err)
	}
	if err := s.runEncarrec(context.Background(), rec.ID, ""); err != nil {
		t.Fatal(err)
	}
	got := waitEncarrec(t, s, true)
	if got.Steps != encarrecMaxSteps || len(tools.commands()) != left || got.State != encBlocked || got.Reason != "budget" || !encarrecResumable(got) {
		t.Fatalf("steps=%d calls=%d state=%s reason=%s", got.Steps, len(tools.commands()), got.State, got.Reason)
	}
}

func assertPausedCycle(t *testing.T, s *Server, calls int) *windEncarrecRec {
	t.Helper()
	tasks := s.listEncarrecs()
	if len(tasks) != 1 {
		t.Fatalf("expected one paused task, got %d", len(tasks))
	}
	rec := tasks[0]
	if rec.State != encBlocked || rec.Reason != "stuck" || !encarrecResumable(rec) || rec.MessageID == "" || !rec.Committed {
		t.Fatalf("not recoverable: state=%q reason=%q message=%q", rec.State, rec.Reason, rec.MessageID)
	}
	if calls != 10 || len(rec.Hist) == 0 || rec.Hist[len(rec.Hist)-1].Role != "tool" {
		t.Fatalf("wanted ten completed tools ending with a tool result, got %d calls", calls)
	}
	if !strings.Contains(threadText(s), s.tr("He aturat la repetició", "I stopped because")) {
		t.Fatalf("thread must explain why it paused: %s", threadText(s))
	}
	return rec
}

func assertPausedBoard(t *testing.T, s *Server, rec *windEncarrecRec) {
	t.Helper()
	for _, query := range []string{"?summary=1", "?encarrecs=1"} {
		board := httptest.NewRecorder()
		s.handleWindTasks(board, httptest.NewRequest(http.MethodGet, "/api/winds/tasks"+query, nil))
		var response struct{ Tasks []windTaskSummary }
		if err := json.Unmarshal(board.Body.Bytes(), &response); err != nil || len(response.Tasks) != 1 {
			t.Fatalf("board: %s", board.Body.String())
		}
		item := response.Tasks[0]
		if item.Status != "failed" || item.State != "blocked" || item.Error != "stuck" || item.MessageID != rec.MessageID || item.Session != rec.Thread {
			t.Fatalf("wrong destination or compatibility state: %+v", item)
		}
	}
}

func TestWindCyclePausesAndResumesWithoutLosingResults(t *testing.T) {
	for _, live := range []bool{true, false} {
		t.Run(fmt.Sprintf("live=%t", live), func(t *testing.T) {
			shortEncarrec(t)
			windTurnSteps, windAutoContinues = 4, 3
			tools := recordTools(t)
			var resumed atomic.Bool
			s := decisionServer(t, cycleProvider(t, &resumed))
			if live {
				raw := windChat(t, s, "Fes-me una app per comptar passos")
				if !strings.Contains(raw, `"session":"`+windHistory(s, "xaloc").name+`"`) {
					t.Fatal("done must identify the committed thread")
				}
				if strings.Contains(raw, `"background"`) || !strings.Contains(raw, `"parcial":true`) {
					t.Fatalf("no automatic restart for a stalled turn: %s", raw)
				}
			} else {
				hist := windHistory(s, "xaloc")
				s.Hub()
				rec := &windEncarrecRec{ID: "enc-cycle-test", Owner: s.remindOwner(), Session: s.id, Wind: "xaloc", Thread: hist.name,
					Goal: "Fes-me una app", Origin: "app", State: encRunning, Created: time.Now().UTC(), Committed: true,
					Hist: []llm.Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "Fes-me una app"}}}
				if err := s.saveEncarrec(rec); err != nil {
					t.Fatal(err)
				}
				if err := s.runEncarrec(context.Background(), rec.ID, ""); err != nil {
					t.Fatal(err)
				}
			}
			rec := assertPausedCycle(t, s, len(tools.commands()))
			assertPausedBoard(t, s, rec)
			resumed.Store(true)
			w := httptest.NewRecorder()
			s.resumeEncarrecHTTP(w, rec)
			if w.Code != http.StatusOK {
				t.Fatalf("resume: %d %s", w.Code, w.Body.String())
			}
			done := waitEncarrec(t, s, true)
			if done.State != encDone || done.Hist != nil || len(tools.commands()) != 10 || !strings.Contains(threadText(s), "Finished from the saved results") {
				t.Fatalf("resume replayed tools or failed: state=%q tools=%d", done.State, len(tools.commands()))
			}
		})
	}
}
