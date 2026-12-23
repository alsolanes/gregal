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
	"time"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindLookupDrivenByTools(t *testing.T) {
	for _, q := range []string{"Quants habitants té Calaf?", "Quan juga el meu fill?", "No busquis", "Look this up", "Una altra cosa"} {
		h := windTurnMessagesCtx("system", "private", nil, q, time.Now())
		if lookupFor(h) != nil {
			t.Fatalf("forced lookup for %s", q)
		}
		var search, next, other llm.ToolCall
		search.Function.Name, search.Function.Arguments = "web_search", "first"
		next.Function.Name, next.Function.Arguments = "web_search", "second"
		other.Function.Name = "read"
		h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{search}}, llm.Message{Role: "tool", Name: "web_search", Content: "ERROR: unavailable"})
		l := lookupFor(h)
		if l == nil || l.blocked {
			t.Fatal("transient failure should allow recovery")
		}
		specs := []llm.ToolSpec{{Name: "web_search"}, {Name: "read"}}
		_, available := l.prepare(h, specs)
		got := l.distinct([]llm.ToolCall{search, next, next, other}, available)
		if len(got) != 2 || got[0].Function.Arguments != "second" || got[1].Function.Name != "read" {
			t.Fatal(got)
		}
		for _, result := range []string{"TOOL BLOCKED: denied", "NOT RUN"} {
			b := lookupFor(append(h, llm.Message{Role: "tool", Name: "web_fetch", Content: result}))
			if _, allowed := b.prepare(h, specs); !b.blocked || len(allowed) != 0 {
				t.Fatal(result)
			}
		}
		for _, m := range []llm.Message{{Role: "user", Content: q}, {Role: "tool", Name: "read"}, {Role: "tool", Name: "web_images"}} {
			if lookupFor(append(h, m)) != nil {
				t.Fatal("stale or mixed evidence")
			}
		}
	}
}

func TestWindLookupRecovery(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if requests.Add(1) == 1 {
			_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"No ho sé."}}]}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{"id":"c1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"Calaf població Idescat\"}"}}]}}]}`)
	}))
	defer srv.Close()
	s := goalTestServer(t)
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	m := windLoopModel{server: s, provider: p, role: s.cfg.Roles["chat"], events: &windLoopEvents{}, times: &loopTemps{}, checkSources: true, specs: func() []llm.ToolSpec {
		return []llm.ToolSpec{{Name: "web_search", Parameters: map[string]any{"type": "object"}}}
	}}
	_, calls, err := m.step(t.Context(), []llm.Message{{Role: "user", Content: "Quants habitants té Calaf?"}, {Role: "assistant"}, {Role: "tool", Name: "web_search", Content: "ERROR: unavailable"}})
	if err != nil || len(calls) != 1 || calls[0].Function.Name != "web_search" || requests.Load() != 2 {
		t.Fatalf("%v %v", calls, err)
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
