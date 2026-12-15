package llm

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

const fakeFitErr = "provider http://127.0.0.1:8731/v1: HTTP 400: " +
	`{"error":{"message":"max_tokens 65536 does not fit: prompt is 62192 tokens ` +
	"and the context is 122880, leaving room for 60688.\",\"type\":\"invalid_request_error\"}}"

func TestFitBudgetExtreuLaSala(t *testing.T) {
	err := fmt.Errorf("provider: HTTP 400: %s", "max_tokens 65536 does not fit: prompt is 62192 tokens and the context is 122880, leaving room for 60688.")
	budget, ok := fitBudget(err, 65536)
	if !ok {
		t.Fatalf("hauria de reconèixer l'error de fit")
	}
	// room 60688 - 512 de marge
	if budget != 60176 {
		t.Fatalf("budget esperat 60176, rebut %d", budget)
	}
}

func TestRetryFitReintentaAmbLaSala(t *testing.T) {
	calls := []int{}
	err := retryFit(context.Background(), 65536, func(budget int) error {
		calls = append(calls, budget)
		if len(calls) == 1 {
			return errors.New(fakeFitErr)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("no hauria de fallar: %v", err)
	}
	if len(calls) != 2 {
		t.Fatalf("esperats 2 intents, fets %d", len(calls))
	}
	if calls[1] != 60176 {
		t.Fatalf("segon intent amb %d, esperat 60176", calls[1])
	}
}

func TestFitBudgetSmallContext(t *testing.T) {
	for _, tt := range []struct{ room, want int }{{948, 889}, {512, 480}, {128, 120}, {15, 15}, {1, 1}} {
		got, ok := fitBudget(fmt.Errorf("model: leaving room for %d", tt.room), 1365)
		if !ok || got != tt.want || got > tt.room {
			t.Errorf("room %d: got %d,%v, want %d", tt.room, got, ok, tt.want)
		}
	}
	calls := 0
	short := &LengthError{MaxTokens: 889}
	err := retryFit(t.Context(), 1365, func(n int) error {
		calls++
		if calls == 1 {
			return errors.New("max_tokens 1365 does not fit: leaving room for 948")
		}
		if n != 889 || calls > 2 {
			t.Fatalf("tried an impossible reservation of %d after the provider reported its window", n)
		}
		return short
	})
	if !errors.Is(err, short) || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
