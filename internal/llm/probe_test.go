package llm

import (
	"net/http"
	"net/http/httptest"

	"testing"
)

func TestProbeModels(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"data":[{"id":"b-model"},{"id":"a-model"}]}`))
	}))
	defer srv.Close()
	ids, err := ProbeModels(srv.URL, "sk-x")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if len(ids) != 2 || ids[0] != "a-model" || ids[1] != "b-model" {
		t.Fatalf("ids=%v", ids)
	}
	if gotAuth != "Bearer sk-x" {
		t.Fatalf("auth=%q", gotAuth)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer bad.Close()
	if _, err := ProbeModels(bad.URL, "k"); err == nil {
		t.Fatal("404 hauria de fallar")
	}
}
