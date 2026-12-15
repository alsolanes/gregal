package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

const sampleLayout = `{"designs":[{"name":"Trama","picture":[0,0,100,60],"title":{"font":"book","size":18,"box":[4,62,92,32],"align":"left","color":1},"decor":["ring 4 95 3 3 2"]}]}`

func TestPosterLayoutModel(t *testing.T) {
	var calls atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/chat/completions" || !strings.Contains(string(b), "Flor de maig") || !strings.Contains(string(b), "Títol a la dreta") {
			t.Error("unexpected route or layout request")
		}
		for _, text := range []string{"private-session", "credential", "target", "tools", "base64"} {
			if strings.Contains(string(b), text) {
				t.Errorf("unexpected %q", text)
			}
		}
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, sampleLayout)
	}))
	defer backend.Close()
	s, _ := companionTestServer(t)
	s.cfg.Providers["local"] = config.Provider{BaseURL: backend.URL + "/v1", APIKey: "credential"}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "my-local-model"}
	s.convo = []llm.Message{{Role: "user", Content: "private-session"}}
	target := s.posterModelFor("chat")
	if !target.Layout {
		t.Fatal("missing layout capability")
	}
	in := layoutRequest{posterRequest: posterRequest{Target: target.Target, Brief: "Flor de maig", Width: 900, Height: 900, Language: "ca"}, Copy: posterPage{Title: "Flor de maig"}, Visual: "type", Refine: "Títol a la dreta", Colors: []string{"#ffffff", "#000000", "#fa2100"}}
	out := posterCall(s, "layout", "POST", in)
	if out.Code != 200 || !json.Valid(out.Body.Bytes()) || len(parseLayouts(out.Body.String())) != 1 {
		t.Fatal(out.Code, out.Body.String())
	}
	checkLayoutInputs(t, s, in)
	if calls.Load() != 1 || len(s.convo) != 1 {
		t.Error("unexpected model calls or history change")
	}
}

func checkLayoutInputs(t *testing.T, s *Server, in layoutRequest) {
	t.Helper()
	in.Visual = "url"
	if rec := posterCall(s, "layout", "POST", in); rec.Code != 400 {
		t.Error("accepted invalid mode")
	}
	in.Visual = "image"
	in.Target = "old"
	if rec := posterCall(s, "layout", "POST", in); rec.Code != 409 {
		t.Error("accepted wrong model")
	}
	if rec := posterCall(s, "layout", "POST", map[string]string{"image": "raw"}); rec.Code != 400 {
		t.Error("accepted unexpected image")
	}
	if rec := posterCall(s, "layout", "GET", nil); rec.Code != 405 {
		t.Error("GET should not trigger a call")
	}
}

func TestPosterItems(t *testing.T) {
	plan := posterPlan{Title: "Cafè", Items: []string{"Te | 2 €", "Suc | 3 €"}}
	if !plan.complete(1) {
		t.Error("menu rejected")
	}
	for _, bad := range [][]string{{""}, {"a\nb"}, {strings.Repeat("x", 161)}, make([]string, 13)} {
		plan.Items = bad
		if plan.complete(1) {
			t.Error("accepted invalid menu")
		}
	}
}

func TestLayoutGuard(t *testing.T) {
	for _, bad := range []string{"{}", strings.Repeat("x", 28000), strings.Replace(sampleLayout, "4,62,92,32", "4,62,0,32", 1), strings.Replace(sampleLayout, "4,62,92,32", "4,62,5000,32", 1), strings.Replace(sampleLayout, "ring", strings.Repeat("N", 81), 1)} {
		if len(parseLayouts(bad)) != 0 {
			t.Error("invalid layout accepted")
		}
	}
}
