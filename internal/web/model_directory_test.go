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
