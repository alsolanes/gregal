package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckModelAccess(t *testing.T) {
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{401, "", "rejected"}, {403, "", "unavailable"}, {429, "", "unavailable"}, {200, "<html>", "unavailable"},
		{200, `{"data":[]}`, "unavailable"}, {200, `{"data":[{"id":"demo"}]}`, "available"}, {302, "", "unavailable"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer fixture" {
				t.Error("unexpected probe")
			}
			w.Header().Set("Location", "/redirect")
			w.WriteHeader(tc.code)
			_, _ = w.Write([]byte(tc.body))
		}))
		got := CheckModelAccess(t.Context(), srv.URL+"/v1", "fixture")
		srv.Close()
		if got != tc.want {
			t.Errorf("%d: got %s want %s", tc.code, got, tc.want)
		}
	}
}

func TestProbeBeforeRegistration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("x-api-key") != "fixture" || r.Header.Get("anthropic-version") == "" {
			t.Error("did not use the requested protocol")
		}
		if _, err := w.Write([]byte("{\"data\":[{\"id\":\"demo\"}]}")); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	if CheckModelAccessFor(t.Context(), srv.URL, "fixture", ProviderAnthropic) != "available" || ProviderTypeFor(srv.URL) != "" {
		t.Error("probe changed provider type or failed")
	}
}
