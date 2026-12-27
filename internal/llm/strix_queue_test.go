package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStrixCrucibleSlots(t *testing.T) {
	const base = "https://gateway.example.test/v1"
	RegisterStrix(base)
	defer strixBases.Delete(base)
	prev := ProviderTypeFor(base)
	RegisterProviderType(base, ProviderLlamaCpp)
	defer RegisterProviderType(base, prev)
	for _, model := range []string{"qwen4", "mistral-5-nano-local"} {
		req := chatRequest{Model: model}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		New().llamaExtras(ctx, base, "", &req)()
		if req.IDSlot != nil || req.CachePrompt != nil {
			t.Fatal("llama.cpp fields on Crucible")
		}
	}
}

func TestStrixQueue(t *testing.T) {
	for _, model := range []string{"mistral-5-nano-local", "qwen4"} {
		t.Run(model, func(t *testing.T) { checkStrixQueue(t, model) })
	}
}

func checkStrixQueue(t *testing.T, model string) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gregal-Queue") != "1" || r.Header.Get("X-Gregal-Priority") != "background" {
			t.Error("missing headers")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, pos := range []int{2, 2, 1, 0} {
			_, _ = fmt.Fprintf(w, ": gregal-queue {\"position\":%d,\"capacity\":4,\"active\":4,\"queued\":2}\n\n", pos)
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\n: gregal-queue {\"position\":0,\"capacity\":4,\"active\":1,\"queued\":0}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	notes := []string{}
	ctx := WithQueueNote(WithBackgroundPriority(context.Background()), func(s string) { notes = append(notes, s) })
	msgs := []Message{{Role: "user", Content: "hello"}}
	out, err := New().ChatStream(ctx, srv.URL, "", model, msgs, 0, 32, nil, nil)
	if err != nil || out != "ok" || len(notes) != 3 || !strings.Contains(notes[0], "2 de 2") || AvailableStreams(srv.URL, model) != 3 || AvailableStreams(srv.URL, "other") != 0 {
		t.Fatal(out, err, notes)
	}
	notes = nil
	out, _, err = New().ChatStreamWithTools(ctx, srv.URL, "", model, msgs, 0, 32, nil, nil, nil)
	if err != nil || out != "ok" || len(notes) != 3 {
		t.Fatal(out, err, notes)
	}
}
