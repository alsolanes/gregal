package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type queueKey struct{}
type backgroundKey struct{}

func WithQueueNote(ctx context.Context, note func(string)) context.Context {
	return context.WithValue(ctx, queueKey{}, note)
}

func WithBackgroundPriority(ctx context.Context) context.Context {
	return context.WithValue(ctx, backgroundKey{}, true)
}

func queueModel(model string) bool {
	return model == "qwen4" || strings.HasPrefix(model, "mistral-5-nano-local")
}

var strixBases sync.Map

func RegisterStrix(base string) { strixBases.Store(normBase(base), true) }

func strixCrucible(base, model string) bool {
	_, ok := strixBases.Load(normBase(base))
	return ok && queueModel(model)
}

func queueHeaders(ctx context.Context, h http.Header, req chatRequest) {
	if !queueModel(req.Model) {
		return
	}
	if req.Stream {
		h.Set("X-Gregal-Queue", "1")
	}
	if isSideCall(ctx) || ctx.Value(backgroundKey{}) == true {
		h.Set("X-Gregal-Priority", "background")
	}
}

type queueState struct {
	Position, Active, Capacity, Queued int
	seen                               time.Time
}
type queueTarget struct{ base, model string }

var serverQueues sync.Map

// AvailableStreams is a short-lived hint. Zero denotes unknown capacity.
// A saturated server still allows one worker to join the fair queue.
func AvailableStreams(base, model string) int {
	v, ok := serverQueues.Load(queueTarget{strings.TrimRight(base, "/"), model})
	if !ok {
		return 0
	}
	s := v.(queueState)
	if time.Since(s.seen) > 30*time.Second {
		return 0
	}
	if s.Queued > 0 {
		return 1
	}
	return max(1, s.Capacity-s.Active)
}

type queueReader struct{ position int }

func (q *queueReader) read(ctx context.Context, base, model, line string) error {
	if !queueModel(model) {
		return nil
	}
	if data, ok := strings.CutPrefix(line, ": gregal-error "); ok {
		var e struct {
			Status  int
			Message string
		}
		if json.Unmarshal([]byte(data), &e) == nil {
			return fmt.Errorf("HTTP %d: %s", e.Status, e.Message)
		}
		return fmt.Errorf("error del servidor després de la cua")
	}
	data, ok := strings.CutPrefix(line, ": gregal-queue ")
	if !ok {
		return nil
	}
	var s queueState
	if json.Unmarshal([]byte(data), &s) != nil || !s.valid() {
		return nil
	}
	s.seen = time.Now()
	if strixCrucible(base, model) && KnownSlots(base) != s.Capacity {
		SetKnownSlots(base, s.Capacity)
	}
	serverQueues.Store(queueTarget{strings.TrimRight(base, "/"), model}, s)
	if s.Position != q.position {
		q.position = s.Position
		if note, ok := ctx.Value(queueKey{}).(func(string)); ok && note != nil {
			if s.Position > 0 {
				note(fmt.Sprintf("En cua al servidor · posició %d de %d", s.Position, s.Queued))
			} else {
				note("Petició admesa · esperant el model")
			}
		}
	}
	return nil
}

func (s queueState) valid() bool {
	return s.Capacity >= 1 && s.Capacity <= 16 && s.Active >= 0 && s.Active <= s.Capacity && s.Position >= 0 && s.Position <= s.Queued
}
