package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/session"
)

func TestLocalSetupSwitchAndRestart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", dir)
	t.Setenv("GREGAL_AUTH", filepath.Join(dir, "auth.yaml"))
	for _, key := range []string{"chat", "code", "think", "reviewer", windsModelScope, "teamSlot", "~think:p/m"} {
		if err := session.SaveModelDefault("", key, "p/m"); err != nil {
			t.Fatal(err)
		}
	}
	if err := session.SaveModelDefault("other", "chat", "p/m"); err != nil {
		t.Fatal(err)
	}
	s := goalTestServer(t)
	var calls atomic.Int32
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		if _, err := fmt.Fprint(w, `{"data":[{"id":"local-text"},{"id":"flux2-klein-4b","type":"image"}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer service.Close()
	body := func(action, model string) string {
		return fmt.Sprintf(`{"action":%q,"name":"halogen","url":%q,"model":%q,"image_model":"flux2-klein-4b"}`, action, service.URL, model)
	}
	if rec := postJSON(t, s.handleProviders, body("local_models", "")); rec.Code != 200 || !strings.Contains(rec.Body.String(), "local-text") {
		t.Fatal(rec.Body.String())
	}
	if rec := postJSON(t, s.handleProviders, body("local_setup", "not-available")); rec.Code != 400 {
		t.Fatal(rec.Body.String())
	}
	if s.cfg.Roles["code"].Provider != "p" || s.modelOverride["code"] != "p/m" {
		t.Fatal("discovery or failed setup changed active model")
	}
	if rec := postJSON(t, s.handleProviders, body("local_setup", "local-text")); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"warning":""`) {
		t.Fatalf("setup: %d %q", rec.Code, rec.Body.String())
	}
	if calls.Load() != 3 {
		t.Fatal("save did not recheck catalogue")
	}
	cfg, _, err := config.Load(s.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	for i, srv := range []*Server{s, New(cfg, s.cfgPath)} {
		for _, k := range []string{"chat", "think", "code", "reviewer"} {
			p, r := srv.roleRefFor(k)
			if p.BaseURL != service.URL+"/v1" || r.Model != "local-text" || r.FallbackModel != "" {
				t.Fatalf("stage %d, %s not switched", i, k)
			}
		}
		if _, r := srv.windRoleRef(); r.Model != "local-text" {
			t.Fatalf("stage %d, winds not switched", i)
		}
		if r, _, kind := srv.imageBackend(); kind != "role" || r.Model != "flux2-klein-4b" {
			t.Fatal("missing image model")
		}
		if srv.modelOverride["teamSlot"] != "p/m" || srv.modelOverride["~think:p/m"] != "p/m" {
			t.Fatal("lost unrelated overrides")
		}
	}
	if prefs, _ := session.LoadModelDefaults("other"); prefs["chat"] != "p/m" {
		t.Fatal("changed another user's preferences")
	}
}

func TestLocalSetupRequiresAdminPost(t *testing.T) {
	s := goalTestServer(t)
	check := adminWrites((*Server).handleProviders)
	for _, tc := range []struct {
		method string
		admin  bool
		want   int
	}{
		{http.MethodHead, false, 405}, {http.MethodDelete, true, 405}, {http.MethodPost, false, 403}, {http.MethodPost, true, 400},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "/api/providers", strings.NewReader(`{"action":"local_setup","name":"local","key":"fixture"}`))
		req = req.WithContext(context.WithValue(req.Context(), ctxKeyUser{}, &User{Name: "tester", Admin: tc.admin}))
		check(s, rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %v returned %d, want %d", tc.method, tc.admin, rec.Code, tc.want)
		}
	}
	if s.cfg.Roles["code"].Provider != "p" {
		t.Error("changed settings")
	}
}

func TestLocalCheckNeverConnectsOrLeaksText(t *testing.T) {
	s := goalTestServer(t)
	var calls atomic.Int32
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			if _, err := fmt.Fprint(w, `{"data":[{"id":"local-chat"}]}`); err != nil {
				t.Error(err)
			}
			return
		}
		calls.Add(1)
		if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"untrusted reply"}}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer service.Close()
	for model, want := range map[string]int{"local-chat": 200, "fake": 400} {
		rec := postJSON(t, s.handleProviders, fmt.Sprintf(`{"action":"local_check","name":"halogen","url":%q,"model":%q}`, service.URL, model))
		if rec.Code != want || strings.Contains(rec.Body.String(), "untrusted") || s.cfg.Roles["code"].Provider != "p" {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
		if want == 200 && !strings.Contains(rec.Body.String(), `"problem":"tools"`) {
			t.Fatal(rec.Body.String())
		}
	}
	if calls.Load() != 1 {
		t.Fatal("model was not checked")
	}
}
