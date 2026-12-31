package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"gregal/internal/llm"
)

// Una conversa llarga s'ha de resumir per blocs i combinar-los: abans es
// descartava el mig («missatges intermedis omesos») i les decisions que hi
// vivien no arribaven mai al resumidor. Aquest test posa una marca al mig
// que l'antic camí hauria perdut i comprova que algun bloc la inclou.
func TestSummarizeJerarquicNoDescartaElMig(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Messages []llm.Message `json:"messages"`
		}
		_ = json.Unmarshal(raw, &req)
		// Consigna al system i text a resumir a l'usuari: es miren tots dos.
		body := ""
		for _, m := range req.Messages {
			body += m.Content + "\n"
		}
		if len(req.Messages) != 2 || req.Messages[0].Role != "system" || req.Messages[1].Role != "user" {
			body = "SENSE SYSTEM"
		}
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		resp := "PART"
		if strings.Contains(body, "Partial summaries") {
			resp = "FINAL"
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, resp)
	}))
	defer srv.Close()

	// 30 missatges de 800 caràcters (~24000 runes): més d'un bloc de 12000.
	// La marca va a l'índex 5, que l'antic tall (>25 → índexs 1..9 omesos)
	// hauria eliminat.
	var convo []llm.Message
	for i := 0; i < 30; i++ {
		c := strings.Repeat("x", 800)
		if i == 5 {
			c = "DECISIO-AL-MIG " + c
		}
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		convo = append(convo, llm.Message{Role: role, Content: c})
	}

	out, err := Summarize(context.Background(), llm.New(), llm.Target{BaseURL: srv.URL, Model: "m"}, nil, convo, "en")
	if err != nil {
		t.Fatal(err)
	}
	if out != "FINAL" {
		t.Fatalf("calia el resum combinat, tenim %q", out)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) < 3 {
		t.Fatalf("esperava map+reduce (≥3 crides), n'hi ha %d", len(bodies))
	}
	for _, b := range bodies {
		if strings.Contains(b, "DECISIO-AL-MIG") {
			return
		}
	}
	t.Fatal("el mig de la conversa no s'ha enviat cap cop al resumidor")
}

func TestLocalSummarySingleRequestWithKnownRoom(t *testing.T) {
	var mu sync.Mutex
	var requests []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		mu.Lock()
		requests = append(requests, string(body))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer api.Close()
	var h []llm.Message
	for i := range 7 {
		h = append(h, llm.Message{Role: "user", Content: fmt.Sprintf("marker-%d ", i) + strings.Repeat("x", 4500)})
	}
	target := llm.Target{BaseURL: api.URL, Model: "test"}
	ctx := context.WithValue(t.Context(), chosenModelKey{}, true)
	for _, c := range []context.Context{
		localSummaryContext(ctx, target, nil, 16384),
		localSummaryContext(ctx, target, &target, 80000),
		localSummaryContext(ctx, llm.Target{BaseURL: "https://example.com/v1"}, nil, 80000),
	} {
		if c.Value(summaryRoomKey{}) != nil {
			t.Error("wrong context assumed")
		}
	}
	ctx = localSummaryContext(ctx, target, nil, 80000)
	if _, err := Summarize(ctx, llm.New(), target, nil, h, "ca"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("expected one summary for 31500 characters, got %d", len(requests))
	}
	for _, want := range []string{"marker-0", "marker-3", "marker-6", `"enable_thinking":false`} {
		if !strings.Contains(requests[0], want) {
			t.Error("missing", want)
		}
	}
}

func TestLocalSummaryRetainsRoomAcrossChunkBoundary(t *testing.T) {
	target := llm.Target{BaseURL: "http://localhost:9000/v1", Model: "local"}
	ctx := context.WithValue(t.Context(), chosenModelKey{}, true)
	ctx = localSummaryContext(ctx, target, nil, 98304)
	room, _ := ctx.Value(summaryRoomKey{}).(int)
	if room != 90112 {
		t.Fatal(room)
	}
	for _, tc := range []struct {
		source   string
		maxParts int
	}{
		{strings.Repeat("x", 79263), 1},
		{strings.Repeat("x", room-1) + "à", 2},
		{strings.Repeat("x", room) + "a", 2},
		{strings.Repeat("ぴ🌍", 42000), 4},
		{strings.Repeat("a", room*6), 6},
		{strings.Repeat("abc\n[user]\n", 30001), 5},
	} {
		parts := summaryParts(tc.source, room)
		if len(parts) > tc.maxParts || strings.Join(parts, "") != tc.source {
			t.Fatalf("size %d: %d parts", len(tc.source), len(parts))
		}
		for _, part := range parts {
			if len(part) > room || part == "" || !utf8.ValidString(part) {
				t.Fatal(len(part))
			}
		}
	}
	large := strings.Repeat("lluny 🌐\n", 100000)
	if parts := summaryParts(large, room); len(parts) > summarizeMaxParts || strings.Join(parts, "") != large {
		t.Error("generic cap or content lost")
	}
}

func TestLocalSummaryLargeHistoryKeepsEveryMessage(t *testing.T) {
	var mu sync.Mutex
	var payloads []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		mu.Lock()
		payloads = append(payloads, string(body))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"handoff"}}]}`)
	}))
	defer api.Close()
	target := llm.Target{BaseURL: api.URL, Model: "test"}
	ctx := localSummaryContext(context.WithValue(t.Context(), chosenModelKey{}, true), target, nil, 98304)
	for _, n := range []int{14, 23} {
		var history []llm.Message
		for i := range n {
			history = append(history, llm.Message{Role: "user", Content: fmt.Sprintf("visible-%02d ", i) + strings.Repeat("x", 5650)})
		}
		if _, err := Summarize(ctx, llm.New(), target, nil, history, "ca"); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		rows := payloads
		payloads = nil
		mu.Unlock()
		want := 1
		if n > 14 {
			want = 3
		}
		if len(rows) != want {
			t.Fatalf("%d messages required %d calls, want %d", n, len(rows), want)
		}
		all := strings.Join(rows, "")
		for i := range n {
			if strings.Count(all, fmt.Sprintf("visible-%02d ", i)) != 1 {
				t.Fatalf("lost or repeated message %d", i)
			}
		}
	}
}
