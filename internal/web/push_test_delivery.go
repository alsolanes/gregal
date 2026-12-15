package web

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"gregal/internal/push"
)

// This is an explicit round trip initiated in the phone's settings. It
// never creates an inbox item, broadcasts, or accepts notification text.
type pushTestRequest struct {
	Token string `json:"token"`
	ID    string `json:"id"`
}

func (q pushTestRequest) valid() bool {
	if q.Token == "" || len(q.Token) > 4096 || len(q.ID) != 32 {
		return false
	}
	_, err := hex.DecodeString(q.ID)
	return err == nil
}

var pushTests = struct {
	sync.Mutex
	until map[string]time.Time
}{until: make(map[string]time.Time)}

// Keep only a short per-account cooldown. Never cache device tokens or
// request contents. One active user can't cause notifications on every device.
func (s *Server) reservePushTest(now time.Time) bool {
	key := s.sessDir() + "\x00" + s.usuari()
	pushTests.Lock()
	defer pushTests.Unlock()
	for k, end := range pushTests.until {
		if !now.Before(end) {
			delete(pushTests.until, k)
		}
	}
	if len(pushTests.until) >= 1024 || now.Before(pushTests.until[key]) {
		return false
	}
	pushTests.until[key] = now.Add(15 * time.Second)
	return true
}

func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var q pushTestRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&q); err != nil || !q.valid() {
		http.Error(w, "invalid", http.StatusBadRequest)
		return
	}
	sender := pushSender()
	if sender == nil {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	if !slices.ContainsFunc(myPushDevices(s), func(d pushDevice) bool { return d.Token == q.Token }) {
		http.Error(w, "unregistered", http.StatusNotFound)
		return
	}
	if !s.reservePushTest(time.Now()) {
		w.Header().Set("Retry-After", "15")
		http.Error(w, "cooldown", http.StatusTooManyRequests)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	err := sender.Send(ctx, q.Token, map[string]string{"k": "push_test", "id": q.ID})
	switch {
	case errors.Is(err, push.ErrUnregistered):
		http.Error(w, "unregistered", http.StatusGone)
	case err != nil:
		http.Error(w, "delivery", http.StatusBadGateway)
	default:
		// Only the receiving device can confirm delivery.
		writeJSON(w, map[string]bool{"accepted": true})
	}
}
