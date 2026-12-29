package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// The reply after a web search reaches the person as the model writes it: it is
// streamed live, requested once and never replaced.
func TestWindAnswerAfterSearchIsStreamedUntouched(t *testing.T) {
	var requests atomic.Int32
	const answer = "Calaf té uns 3.700 habitants, segons l'Idescat."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", answer)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	var shown strings.Builder
	events := &windLoopEvents{send: func(kind, text string) {
		if kind == "token" {
			shown.WriteString(text)
		}
	}}
	role := s.cfg.Roles["chat"]
	role.Provider = "p"
	for _, result := range []string{"ERROR: unavailable", "1. Calaf\n   https://a.test/p\n   3.627 habitants"} {
		shown.Reset()
		requests.Store(0)
		m := windLoopModel{server: s, provider: p, role: role, events: events, times: &loopTemps{}, specs: func() []llm.ToolSpec { return nil }}
		got, _, err := m.step(t.Context(), []llm.Message{{Role: "user", Content: "Quants habitants té Calaf?"}, {Role: "assistant"}, {Role: "tool", Name: "web_search", Content: result}})
		if err != nil || got != answer || shown.String() != answer || requests.Load() != 1 {
			t.Fatalf("%q shown %q, %d requests: %v", got, shown.String(), requests.Load(), err)
		}
	}
}

// Do not accept a decision based on its wording, answer length or options.
func TestWindModelPreservesQuestionsAfterWork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"The requested change is implemented and verified. Please confirm the next step.","tool_calls":[{"id":"q","type":"function","function":{"name":"question","arguments":"{\"query\":\"Anything else?\",\"options\":[\"Publish\",\"Done\"]}"}}]}}]}`)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	m := windLoopModel{server: s, provider: p, role: s.cfg.Roles["chat"], events: &windLoopEvents{}, times: &loopTemps{}, specs: func() []llm.ToolSpec {
		return []llm.ToolSpec{{Name: "question", Parameters: map[string]any{"type": "object"}}}
	}}
	h := []llm.Message{{Role: "user", Content: "Edit the site"}, {Role: "tool", Content: "Success"}}
	_, calls, err := m.step(t.Context(), h)
	if err != nil || len(calls) != 1 || calls[0].Function.Name != "question" {
		t.Fatalf("lost user decision: %+v %v", calls, err)
	}
}

func TestWindOneEvidenceRetryAndNoFalseCompletion(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"Fet: ja ho he publicat."}}]}`)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	m := windLoopModel{server: s, provider: p, role: s.cfg.Roles["chat"], events: &windLoopEvents{}, times: &loopTemps{}, work: true, specs: func() []llm.ToolSpec { return nil }}
	h := []llm.Message{{Role: "user", Content: "Canvia el títol"}}
	for i := 1; i <= 2; i++ {
		answer, _, err := m.step(t.Context(), h)
		if err != nil || answer != s.windMissingAction() || n.Load() != int32(i+1) {
			t.Fatalf("attempt %d: %s %d %v", i, answer, n.Load(), err)
		}
	}
}

func windLoopHandler(t *testing.T, stream bool, requests *atomic.Int32) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Tools  []json.RawMessage
			Stream bool
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		step := requests.Add(1)
		if req.Stream != stream || (step == 1) != (len(req.Tools) > 0) {
			t.Errorf("step %d: stream=%v tools=%d", step, req.Stream, len(req.Tools))
		}
		if stream {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
		} else {
			_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
		}
	})
}

func TestWindLoopModelFinalizesWithoutTools(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(windLoopHandler(t, stream, &requests))
			defer srv.Close()
			s := goalTestServer(t)
			p := config.Provider{BaseURL: srv.URL + "/v1"}
			s.cfg.Providers["p"] = p
			events := &windLoopEvents{}
			var tokens strings.Builder
			if stream {
				events.send = func(kind, text string) {
					if kind == "token" {
						tokens.WriteString(text)
					}
				}
			}
			m := windLoopModel{server: s, provider: p, role: s.cfg.Roles["chat"], events: events, times: &loopTemps{},
				specs: func() []llm.ToolSpec {
					return []llm.ToolSpec{{Name: "read", Parameters: map[string]any{"type": "object"}}}
				}}
			h := []llm.Message{{Role: "user", Content: "test"}}
			if text, calls, err := m.step(t.Context(), h); err != nil || text != "ok" || len(calls) != 0 {
				t.Fatalf("step: %q, %v, %v", text, calls, err)
			}
			if text, err := m.finalize(t.Context(), h); err != nil || text != "ok" {
				t.Fatalf("final: %q, %v", text, err)
			}
			if requests.Load() != 2 || m.times.passos != 2 || (stream && tokens.String() != "okok") {
				t.Fatalf("requests=%d steps=%d tokens=%q", requests.Load(), m.times.passos, tokens.String())
			}
		})
	}
}

func TestWindLoopEventsDoNotExposeArgumentsOrRepeatConsultations(t *testing.T) {
	s := goalTestServer(t)
	var got []windActivity
	e := windLoopEvents{send: func(kind, text string) {
		if kind != "activity" || strings.Contains(text, "PRIVATE") {
			t.Fatalf("unexpected %s %s", kind, text)
		}
		var a windActivity
		if err := json.Unmarshal([]byte(text), &a); err != nil {
			t.Fatal(err)
		}
		got = append(got, a)
	}}
	ctx := e.startModel(s.withWindSteerKey(context.Background(), "wind", gregalWindID))
	progress := llm.StreamProgressFrom(ctx)
	progress(llm.ProgressText, 3)
	progress(llm.ProgressText, 4)
	_, finish := e.startTool(ctx, "PRIVATE_MCP", "PRIVATE_ARGS", false)
	finish()
	asking, finish := e.startTool(ctx, "wind", "PRIVATE_ARGS", false)
	announceWindAsking(asking, []companion.Wind{{ID: "tramuntana"}})
	announceWindAsking(asking, []companion.Wind{{ID: "duplicate"}})
	finish()
	_, finish = e.startTool(ctx, "wind", "PRIVATE_ARGS", false)
	finish()
	var phases []string
	for _, a := range got {
		if a.Step != 1 {
			t.Fatalf("unexpected step %d", a.Step)
		}
		phases = append(phases, a.Phase)
	}
	if !slices.Equal(phases, []string{"model", "responding", "tool", "tool_done", "tool", "tool_done", "tool", "tool_done"}) ||
		got[2].Tool != "tool" || !slices.Equal(got[4].Winds, []string{"tramuntana"}) || len(got[6].Winds) != 0 {
		t.Fatalf("unexpected activity: %+v", got)
	}
}

func TestWindLoopRepliesOnlyConsumeHandoffsOnce(t *testing.T) {
	var replies windReplies[string]
	replies.store("args", "ready")
	for i := range 2 {
		if got := replies.get("args"); got != "ready" {
			t.Fatalf("read %d: got %q, want ready", i+1, got)
		}
	}
	var wg sync.WaitGroup
	var consumed atomic.Int32
	for range 16 {
		wg.Go(func() {
			if v, ok := replies.take("args"); ok && v == "ready" {
				consumed.Add(1)
			}
		})
	}
	wg.Wait()
	if consumed.Load() != 1 {
		t.Fatalf("consumed %d times", consumed.Load())
	}
}

func TestFollowThroughWindHidesDraft(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []llm.Message }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		answer := "first draft"
		if count.Add(1) == 2 {
			answer = "checked answer"
			if len(req.Messages) < 4 || req.Messages[len(req.Messages)-2].Content != "first draft" {
				t.Error("missing draft")
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, `data: {"choices":[{"delta":{"content":%q}}]}

data: [DONE]

`, answer)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	role := s.cfg.Roles["chat"]
	role.Provider = "p"
	var tokens strings.Builder
	events := &windLoopEvents{send: func(kind, text string) {
		if kind == "token" {
			tokens.WriteString(text)
		}
	}}
	ctx, cancel := withFollow(t.Context(), 2)
	defer cancel()
	m := windLoopModel{server: s, provider: p, role: role, events: events, times: &loopTemps{}, specs: func() []llm.ToolSpec { return nil }, follow: followFor(ctx)}
	answer, _, err := m.step(ctx, []llm.Message{{Role: "user", Content: "Resumeix la conversa"}})
	if err != nil || answer != "checked answer" || tokens.String() != answer || count.Load() != 2 {
		t.Fatalf("%q %q %v %d", answer, tokens.String(), err, count.Load())
	}
}
