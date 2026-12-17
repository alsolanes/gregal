package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// sse obre un stream SSE i retorna l'emissor (segur per a concurrència).
func sse(w http.ResponseWriter) func(ev string, v any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fl, _ := w.(http.Flusher)
	var mu sync.Mutex
	return func(ev string, v any) {
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev, b)
		if fl != nil {
			fl.Flush()
		}
	}
}

// sseWithHeartbeat manté la connexió oberta enviant un ping periòdic
// si el canal està en silenci (crucial durant la inferència de models locals i eines llargues).
func sseWithHeartbeat(w http.ResponseWriter, ctx context.Context, interval time.Duration) (func(ev string, v any), func()) {
	emit := sse(w)
	if interval <= 0 {
		interval = 15 * time.Second
	}
	hbCtx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				emit("ping", map[string]any{})
			}
		}
	}()
	return emit, cancel
}
