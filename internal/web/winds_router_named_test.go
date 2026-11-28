package web

import (
	"context"
	"net/http"
	"net/http/httptest"

	"sync/atomic"
	"testing"

	"gregal/internal/llm"
)

// No routing request may compete with the actual reply on a busy provider.
func TestRotllanaSelectionIsLocalAndKeepsTheThread(t *testing.T) {
	s, _ := companionTestServer(t)
	id := makeRotllanaTrio(t, s)
	rot, _ := s.rotllanaByID(id)
	var requests atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"parlen\":[\"tramuntana\"]}"}}]}`))
	}))
	defer provider.Close()
	for name, p := range s.cfg.Providers {
		p.BaseURL = provider.URL
		s.cfg.Providers[name] = p
	}
	tail := []llm.Message{{Role: "assistant", SpeakerID: "tramuntana", Content: "Tramuntana: hola"}}
	got := s.routeRotllanaSpeakers(context.Background(), rot, "", "hola a tothom", tail)
	if requests.Load() != 0 {
		t.Fatalf("speaker selection called provider %d times", requests.Load())
	}
	// Un missatge sense ofici ni nom el continua qui portava el fil.
	if len(got) != 1 || got[0].ID != "tramuntana" {
		t.Fatalf("expected the wind that was talking, got %+v", got)
	}
}
