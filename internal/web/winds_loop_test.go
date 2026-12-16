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

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestWindLookupBudget(t *testing.T) {
	qCall := llm.ToolCall{}
	qCall.Function.Name = "question"
	qCall.Function.Arguments = `{"query":"Vols que ho busqui?","options":["Sí","No"]}`
	if !windSearchOffer([]llm.ToolCall{qCall}) {
		t.Fatal("unnecessary search offer")
	}
	qCall.Function.Arguments = `{"query":"De quin equip parles?","options":["Barça","Girona"]}`
	if windSearchOffer([]llm.ToolCall{qCall}) {
		t.Fatal("lost clarification")
	}
	for _, q := range []string{"Quants habitants té Calaf?", "Com va quedar el Barça ahir?", "Població de Vic", "What was the score of the match?"} {
		h := windTurnMessagesCtx("system", "my private data", nil, q, time.Now())
		if lookupFor(h) == nil {
			t.Fatalf("missed %s", q)
		}
		blank := llm.Message{Role: "tool", Name: "web_search", Content: agent.MarcaExtern("web_search", "sense resultats ()")}
		var search llm.ToolCall
		search.Function.Name, search.Function.Arguments = "web_search", `{"query":"test"}`
		step := llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{search}}
		h = append(h, step, blank)
		other := search
		other.Function.Arguments = `{"query":"another"}`
		if got := lookupFor(h).distinct([]llm.ToolCall{search, other, other, qCall}, []llm.ToolSpec{{Name: "web_search"}}); len(got) != 1 || got[0].Function.Arguments != other.Function.Arguments {
			t.Fatal("duplicate or unavailable tool")
		}
		if lookupFor(h).done() || !lookupFor(append(h, step, blank)).done() {
			t.Fatal("empty search budget")
		}
		for _, result := range []string{"ERROR: denied", "NOT RUN", "TOOL BLOCKED: denied"} {
			if !lookupFor(append(h, llm.Message{Role: "tool", Name: "web_search", Content: result})).done() {
				t.Fatal(result)
			}
		}
	}
	for _, q := range []string{"Sense internet, quants habitants té Calaf?", "Tradueix: població de Vic", "resultat del meu examen", "Hola"} {
		if windPublicFact(q) {
			t.Fatal(q)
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
	m := windLoopModel{server: s, provider: p, role: s.cfg.Roles["chat"], events: &windLoopEvents{}, times: &loopTemps{}, fact: true, specs: func() []llm.ToolSpec {
		return []llm.ToolSpec{{Name: "web_search", Parameters: map[string]any{"type": "object"}}}
	}}
	_, calls, err := m.step(t.Context(), []llm.Message{{Role: "user", Content: "Quants habitants té Calaf?"}})
	if err != nil || len(calls) != 1 || calls[0].Function.Name != "web_search" || requests.Load() != 2 {
		t.Fatalf("%v %v", calls, err)
	}
}

func TestWindClosingOfferKeepsDecisions(t *testing.T) {
	const answer = "He comprovat el filtre de la biblioteca i he publicat la web a la xarxa local. Ja la pots obrir."
	h := []llm.Message{{Role: "user", Content: "Crea i publica una web"}, {Role: "tool", Content: "Publicat"}}
	q := llm.ToolCall{}
	q.Function.Name = "question"
	q.Function.Arguments = `{"query":"Vols que hi faci alguna cosa més?","options":["Ampliar les dades", "Acabat"]}`
	if !windClosingOffer(answer, []llm.ToolCall{q}, h) {
		t.Fatal("optional closing offer would block a finished task")
	}
	for _, args := range []string{
		`{"query":"La vols pública o privada?", "options":["Pública","Privada","Acabat"]}`,
		`{"query":"Vols que hi faci alguna cosa més?", "options":["Publica","Esborra"]}`,
		`{"query":"Vols que hi faci alguna cosa més? Cal el teu permís.", "options":["Sí","No"]}`,
		`{}`,
	} {
		c := q
		c.Function.Arguments = args
		if windClosingOffer(answer, []llm.ToolCall{c}, h) {
			t.Errorf("dropped decision %s", args)
		}
	}
	other := q
	other.Function.Name = "secret"
	if windClosingOffer(answer, []llm.ToolCall{q, q}, h) || windClosingOffer(answer, []llm.ToolCall{other}, h) ||
		windClosingOffer("", []llm.ToolCall{q}, h) || windClosingOffer(answer, []llm.ToolCall{q}, h[:1]) ||
		windClosingOffer(answer, []llm.ToolCall{q}, append(h, llm.Message{Role: "tool", Content: "ERROR: failed"})) {
		t.Fatal("only a standalone extra offer with a substantive result may close")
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
