package llm

import (
	"context"
	"errors"

	"net"
	"strings"
	"testing"
	"time"
)

// A server that is not listening must fail after one short retry (a local
// server may be starting) with an actionable hint, not after six retries.
func TestConnexioRefusadaNoEsReintenta(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	retries := 0
	ctx := WithRetryHook(context.Background(), func(int, int, time.Duration, error) { retries++ })
	t0 := time.Now()
	_, err = New().Chat(ctx, "http://"+addr+"/v1", "", "m", []Message{{Role: "user", Content: "x"}}, 0, 10)
	if err == nil {
		t.Fatal("expected an error")
	}
	if retries != 1 {
		t.Fatalf("connection refused retried %d times, want 1", retries)
	}
	if !IsPermanentTransport(err) || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("err=%v", err)
	}
	if !IsRetryable(err) {
		t.Fatal("a fallback provider must still be tried")
	}
	if IsServerError(err) {
		t.Fatal("a transport error is not a server error")
	}
	if time.Since(t0) > 5*time.Second {
		t.Fatalf("took %v", time.Since(t0))
	}
}

// DNS failures are configuration errors: no retry at all.
func TestDNSNoEsReintenta(t *testing.T) {
	if n := refusedRetries(&net.DNSError{Err: "no such host", Name: "x.invalid", IsNotFound: true}); n != 0 {
		t.Fatalf("DNS retries = %d", n)
	}
	if n := refusedRetries(errors.New("dial tcp 127.0.0.1:9: connect: connection refused")); n != 1 {
		t.Fatalf("refused retries = %d", n)
	}
}
