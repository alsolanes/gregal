package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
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

func TestWindInterruptedDraftIsDiscardedBeforeRetry(t *testing.T) {
	var attempts atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		messages := windTestToolRequest(t, w, r)
		if messages == nil {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if attempts.Add(1) == 1 {
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"DRAFT_WITHOUT_END\"}}]}\n\n")
			return // EOF, no finish reason or [DONE]
		}
		body, _ := json.Marshal(messages)
		if strings.Contains(string(body), "DRAFT_WITHOUT_END") {
			t.Error("discarded text fed to the next attempt")
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Resposta recuperada.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer model.Close()
	s := decisionServer(t, model)
	raw := windChat(t, s, "Fes una web de prova")
	draft, reset, final := strings.Index(raw, "DRAFT_WITHOUT_END"), strings.Index(raw, `"phase":"refocusing"`), strings.Index(raw, "Resposta recuperada.")
	if attempts.Load() != 2 || draft < 0 || reset <= draft || final <= reset {
		t.Fatalf("stream did not rewind before retry, attempts=%d: %s", attempts.Load(), raw)
	}
	if saved := threadText(s); strings.Contains(saved, "DRAFT_WITHOUT_END") || strings.Count(saved, "Resposta recuperada.") != 1 {
		t.Fatalf("incomplete or duplicated text persisted: %q", saved)
	}
}

func TestWindSteerInterruptRefocusesOnlyTheActiveProposal(t *testing.T) {
	const guide = "Limita la feina al port"
	var key turnKey
	var count atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		messages := windTestToolRequest(t, w, r)
		if messages == nil {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if count.Add(1) == 1 {
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"DRAFT_STEER_90967\"}}]}\n\n")
			w.(http.Flusher).Flush()
			if !windSteerQueue(key, guide, true) {
				t.Error("no model inbox")
			}
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
				t.Error("model call was not interrupted")
			}
			return
		}
		raw, _ := json.Marshal(messages)
		if strings.Count(string(raw), guide) != 1 || strings.Contains(string(raw), "DRAFT_STEER_90967") {
			t.Errorf("guides=%d, superseded=%t", strings.Count(string(raw), guide), strings.Contains(string(raw), "DRAFT_STEER_90967"))
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Només el port.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer model.Close()
	rec := recordTools(t)
	s := decisionServer(t, model)
	key = turnKey{scope: s.sessDir(), kind: "wind", id: "xaloc"}
	raw := windChat(t, s, "Fes una web de prova")
	if count.Load() != 2 || !strings.Contains(raw, "Només el port.") || strings.Count(raw, guide) != 1 || !strings.Contains(raw, "refocusing") || len(rec.commands()) != 0 {
		t.Fatalf("calls=%d, guide missing or duplicate: %s", count.Load(), raw)
	}
}

func TestWindSteerAndCancelRespectThreadAndSafeBoundaries(t *testing.T) {
	s := &Server{}
	const id = "test-thread-steer"
	ctx, done := s.beginWindThreadTurn("wind", id, "right", t.Context())
	defer done()
	key := turnKey{scope: s.sessDir(), kind: "wind", id: id}
	post := func(thread string) int {
		rec := httptest.NewRecorder()
		body := strings.NewReader("{\"wind\":\"" + id + "\",\"text\":\"guide\",\"interrupt\":true}")
		s.handleWindSteer(rec, httptest.NewRequest("POST", "/api/winds/steer?session="+thread, body))
		return rec.Code
	}
	cancel := func(thread string) bool {
		rec := httptest.NewRecorder()
		s.handleWindCancel(rec, httptest.NewRequest("POST", "/api/winds/cancel?session="+thread, strings.NewReader("{\"wind\":\""+id+"\"}")))
		return strings.Contains(rec.Body.String(), "\"aturat\":true")
	}
	box := windSteerBoxFor(key)
	if post("wrong") != 409 || cancel("wrong") || ctx.Err() != nil {
		t.Fatal("action crossed threads")
	}
	if post("right") != 200 || ctx.Err() != nil {
		t.Fatal("interrupted the tool or turn")
	}
	if got := windSteerDrain(key); len(got) != 1 {
		t.Fatalf("missing steer: %v", got)
	}
	// A correction between drain and start must not execute a stale step.
	if post("right") != 200 {
		t.Fatal("correction lost")
	}
	step, finish := box.interruptible(ctx)
	if step.Err() == nil || !finish() || ctx.Err() != nil {
		t.Fatal("did not discard stale proposal")
	}
	if left := windSteerLeft(key); len(left) != 1 || post("right") != 409 {
		t.Fatal("accepted after final drain")
	}
	if !cancel("right") || ctx.Err() == nil {
		t.Fatal("correct owner and thread could not stop turn")
	}
}

func TestWindSteerReleasesPassiveWaitsWithoutCancellingTurn(t *testing.T) {
	key := turnKey{scope: t.TempDir(), kind: "wind", id: "wait"}
	defer windSteerBeginFor(key, "t1")()
	box := windSteerBoxFor(key)
	first, finish1 := box.interruptible(t.Context())
	second, finish2 := box.interruptible(t.Context())
	if !windSteerPost(key, "t1", "next", false) || first.Err() != nil || second.Err() != nil {
		t.Fatal("queue interrupted a wait")
	}
	if !windSteerPost(key, "t1", "now", true) || first.Err() == nil || second.Err() == nil || t.Context().Err() != nil {
		t.Fatal("interrupt did not release just the passive waits")
	}
	if !finish1() || !finish2() || strings.Join(windSteerDrain(key), ",") != "next,now" {
		t.Fatal("lost the correction")
	}
	next, finish := box.interruptible(t.Context())
	if next.Err() != nil || finish() {
		t.Fatal("interrupted next step")
	}
}
