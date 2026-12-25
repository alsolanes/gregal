package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Un compte sense saldo no respon encara que s'hi torni; un altre compte, sí.
func TestFallbackAnswersWhenTheAccountIsOutOfCredit(t *testing.T) {
	var primCalls int
	prim := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		primCalls++
		http.Error(w, `{"error":{"message":"limit is used up"}}`, http.StatusPaymentRequired)
	}))
	defer prim.Close()
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hola\"}}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
	}))
	defer other.Close()
	p := Target{BaseURL: prim.URL, APIKey: "a", Model: "m"}
	got, _, used, err := New().ChatStreamWithToolsFO(context.Background(), p, &Target{BaseURL: other.URL, APIKey: "b", Model: "n"}, nil, 0, 100, nil, nil, nil, nil)
	if err != nil || got != "hola" || !used {
		t.Fatalf("got=%q used=%v err=%v", got, used, err)
	}
	primCalls = 0
	_, _, used, err = New().ChatStreamWithToolsFO(context.Background(), p, &Target{BaseURL: prim.URL, APIKey: "a", Model: "n"}, nil, 0, 100, nil, nil, nil, nil)
	if err == nil || used || primCalls != 1 {
		t.Fatalf("same account: used=%v calls=%d err=%v", used, primCalls, err)
	}
}
