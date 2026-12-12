package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/config"
)

func TestModelDirectoryCoalescesAndSeparatesCredentials(t *testing.T) {
	var n int32
	upstream := kindsLLM(t, &n)
	var d modelDirectory
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := d.list("home", upstream.URL, "a", false)
			if err != nil || len(got) != 4 {
				t.Errorf("catalogue %v: %v", got, err)
			}
		}()
	}
	wg.Wait()
	if atomic.LoadInt32(&n) != 1 {
		t.Fatalf("requests %d", n)
	}
	d.list("home", upstream.URL, "b", false)
	d.list("home", upstream.URL, "b", true)
	d.list("home", upstream.URL+"/v1", "b", false)
	if atomic.LoadInt32(&n) != 4 {
		t.Fatalf("requests after changing key, refreshing and changing URL: %d", n)
	}
}

func TestModelDirectoryFirstTurnUsesLiveValidation(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	var n int32
	upstream := kindsLLM(t, &n)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: upstream.URL + "/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "xat-gran"}
	s.role = "chat"
	s.handleModels(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/models", nil))
	rec := httptest.NewRecorder()
	s.handleModel(rec, httptest.NewRequest("POST", "/api/model", strings.NewReader(`{"model":"local/xat-petit"}`)))
	selected, unavailable := s.refreshModelAvailability("chat")
	if rec.Code != 200 || unavailable || selected != "local/xat-petit" || atomic.LoadInt32(&n) != 2 {
		t.Fatalf("status %d selected %q unavailable %v requests %d", rec.Code, selected, unavailable, n)
	}
}

func BenchmarkModelDirectory(b *testing.B) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(120 * time.Millisecond)
		w.Write([]byte(`{"data":[{"id":"qwen4"}]}`))
	}))
	defer upstream.Close()
	s := &Server{cfg: &config.Config{}}
	s.cfg.Providers = map[string]config.Provider{"test": {BaseURL: upstream.URL + "/v1"}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		s.handleModels(rec, httptest.NewRequest("GET", "/api/models", nil))
		if rec.Code != 200 {
			b.Fatal(rec.Code)
		}
	}
	b.ReportMetric(float64(calls.Load()), "requests")
}

func TestModelsConfiguredIncludeLocal(t *testing.T) {
	var calls int32
	up := kindsLLM(t, &calls)
	s := goalTestServer(t)
	off := false
	s.cfg.Providers = map[string]config.Provider{
		"local":    {BaseURL: up.URL + "/v1"},
		"disabled": {BaseURL: up.URL + "/v1", Local: &off},
	}
	w := httptest.NewRecorder()
	s.handleProviders(w, httptest.NewRequest("GET", "/api/providers", nil))
	if strings.Count(w.Body.String(), `"keyless_local":true`) != 1 || strings.Contains(w.Body.String(), `"has_api_key":true`) {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	s.handleModels(w, httptest.NewRequest("GET", "/api/models?configured_only=1&include_local=1", nil))
	if !strings.Contains(w.Body.String(), `"local":[`) || strings.Contains(w.Body.String(), `"disabled":[`) || atomic.LoadInt32(&calls) != 1 {
		t.Fatal(w.Body.String())
	}
}

func TestModelProviderConcurrentUpdates(t *testing.T) {
	for _, test := range []bool{true, false} {
		t.Setenv("GREGAL_DATA_DIR", t.TempDir())
		started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
		var calls atomic.Int32
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				close(started)
				<-release
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"qwen"}]}`))
		}))
		s := goalTestServer(t)
		s.role = "chat"
		s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "default"}
		s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: up.URL}}
		w := httptest.NewRecorder()
		go func() {
			defer close(done)
			if test {
				s.handleProviders(w, httptest.NewRequest("POST", "/api/providers", strings.NewReader(`{"action":"test","name":"local"}`)))
			} else {
				s.handleModel(w, httptest.NewRequest("POST", "/api/model", strings.NewReader(`{"model":"local/qwen"}`)))
			}
		}()
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			close(release)
			up.Close()
			t.Fatal("provider not reached")
		}
		if s.mu.TryLock() {
			if !test {
				s.cfg.Providers["local"] = config.Provider{BaseURL: up.URL + "/other"}
			}
			s.mu.Unlock()
		} else {
			t.Error("network request holds session lock")
		}
		close(release)
		<-done
		if test {
			s.handleModels(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/models", nil))
			if w.Code != 200 || calls.Load() != 1 {
				t.Errorf("test %d, requests %d", w.Code, calls.Load())
			}
		} else if w.Code != 409 || s.modelOverride["chat"] != "" {
			t.Errorf("stale selection %d", w.Code)
		}
		up.Close()
	}
}
