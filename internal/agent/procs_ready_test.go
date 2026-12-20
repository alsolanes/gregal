package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestBashOutputDetectsListeningServer(t *testing.T) {
	store := Procs()
	p, err := store.Start("ready-test", t.TempDir(), "echo 'Server listening on http://127.0.0.1:34567'; sleep 60")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Kill(); p.Wait(3 * time.Second); store.Forget(p.ID) })
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	if got := esperaProces(ctx, p, 300, ""); !strings.Contains(got, "listening server") || !p.IsRunning() {
		t.Fatalf("server should still be available: %s (%s)", got, p.Tail(3))
	}
	if got := esperaProces(ctx, p, 0.2, "not there"); !strings.Contains(got, "still running") || strings.Contains(got, "listening server") {
		t.Fatalf("ignored explicit marker: %s", got)
	}
	if got := esperaProces(ctx, p, 300, "Server listening"); !strings.Contains(got, "output contains") {
		t.Fatal(got)
	}
	cancel()
	if got := esperaProces(ctx, p, 300, ""); !strings.Contains(got, "interrupted") || !p.IsRunning() {
		t.Fatalf("cancelled wait: %s", got)
	}
}

func TestBashOutputDoesNotTreatURLsAsReady(t *testing.T) {
	for _, line := range []string{"GET http://localhost:3000", "test listening", "failed connecting to http://127.0.0.1:8080", "ready for tests"} {
		if listeningRe.MatchString(line) {
			t.Errorf("false ready: %s", line)
		}
	}
	for _, line := range []string{"listening on port 5000", "Local: http://localhost:5173/", "Running on http://127.0.0.1:5173", "Server started on port 5000"} {
		if !listeningRe.MatchString(line) {
			t.Errorf("missed server: %s", line)
		}
	}
}
