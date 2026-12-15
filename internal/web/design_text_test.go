package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestDesignTextProposalPrivateAndPinned(t *testing.T) {
	var calls atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
			Tools []any `json:"tools"`
		}
		if json.Unmarshal(raw, &req) != nil || len(req.Messages) != 2 || len(req.Tools) > 0 || strings.Contains(string(raw), "private-path") || strings.Contains(string(raw), "password") || strings.Contains(string(raw), "image_url") {
			t.Error("unexpected conversation context or tools included")
			return
		}
		if !strings.Contains(req.Messages[1].Content, "Roses") || strings.Contains(req.Messages[1].Content, "target") {
			t.Error("wrong brief")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"texts\":[\"Far de Roses\",\"17 DE MAIG\"]}"}}]}`))
	}))
	defer backend.Close()
	s, _ := companionTestServer(t)
	s.cfg.Providers["art"] = config.Provider{BaseURL: backend.URL + "/v1", APIKey: "password"}
	s.cfg.Roles["chat"] = config.Role{Provider: "art", Model: "my-local-model"}
	s.convo = []llm.Message{{Role: "user", Content: "private-path"}}
	issue := func(method string, body any) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		data, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/api/design/text", bytes.NewReader(data))
		s.handleDesignText(rec, req)
		return rec
	}
	rec := issue(http.MethodGet, nil)
	var target struct {
		Target string `json:"target"`
	}
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "password") || strings.Contains(rec.Body.String(), backend.URL) || json.Unmarshal(rec.Body.Bytes(), &target) != nil || target.Target == "" {
		t.Fatalf("invalid descriptor, HTTP %d", rec.Code)
	}
	b := designBrief{Target: target.Target, Brief: "Escriu sobre Roses", Slots: []designSlot{{Kind: "heading", Text: "Cap de Creus", Capacity: 14}, {Kind: "detail", Capacity: 28}}}
	if r := issue("POST", b); r.Code != 200 || !strings.Contains(r.Body.String(), "Far de Roses") {
		t.Fatalf("proposal=%d %s", r.Code, r.Body.String())
	}
	proof := designBrief{Proofread: true, Target: s.posterModelFor("chat").Target, Slots: []designSlot{{Kind: "heading", Text: "Far de Roses", Capacity: 14}, {Kind: "detail", Text: "17 DE MAIG", Capacity: 28}}}
	if r := issue("POST", proof); r.Code != 200 {
		t.Errorf("proofreader error %d", r.Code)
	}
	proof.Brief = "rewrite"
	if r := issue("POST", proof); r.Code != 400 {
		t.Error("proofreading must not accept instructions")
	}
	if r := issue("POST", map[string]string{"image": "data:image/png;base64,xxx", "target": target.Target}); r.Code != 400 {
		t.Fatalf("unknown image accepted: %d", r.Code)
	}
	b.Slots[0].Capacity = 481
	if r := issue("POST", b); r.Code != 400 {
		t.Errorf("capacity accepted: %d", r.Code)
	}
	b.Slots[0].Capacity = 14
	s.cfg.Providers["art"] = config.Provider{BaseURL: "https://changed.example.invalid/v1"}
	if r := issue("POST", b); r.Code != http.StatusConflict {
		t.Errorf("unconfirmed change: %d", r.Code)
	}
	if calls.Load() != 2 || len(s.convo) != 1 {
		t.Errorf("%d model calls, history length %d", calls.Load(), len(s.convo))
	}
}

func TestDesignTextMenu(t *testing.T) {
	for _, proofread := range []bool{false, true} {
		b := designBrief{Proofread: proofread}
		if !proofread {
			b.Brief = "Canvia només el preu del tallat"
		}
		for range 32 {
			b.Slots = append(b.Slots, designSlot{Kind: "detail", Text: strings.Repeat("x", 150), Capacity: 160})
		}
		if !b.valid() {
			t.Error("full menu rejected")
		}
		b.Slots[0].Text += "!"
		if b.valid() {
			t.Error("total over budget accepted")
		}
		b.Slots[0].Text = "1,70 €"
		b.Slots = append(b.Slots, b.Slots[0])
		if b.valid() {
			t.Error("too many fields accepted")
		}
	}
}

func TestParseDesignText(t *testing.T) {
	for _, in := range []string{
		`{"texts":["a",""]}`,
		"```json\n{\"texts\":[\"a\",\"\"]}\n```",
	} {
		if got, ok := parseDesignText(in, 2); !ok || got[0] != "a" || got[1] != "" {
			t.Errorf("did not accept %q", in)
		}
	}
	for _, in := range []string{
		`{"texts":["a"]}`, `{"texts":["a",null]}`, `{"texts":["a",12]}`,
		`{"texts":["a","b"],"extra":1}`, `{"texts":["x","y"]} {"texts":[]}`,
		`{"texts":[""," "]}`, `{"texts":["ok", "` + strings.Repeat("x", 601) + `"]}`,
	} {
		if _, ok := parseDesignText(in, 2); ok {
			t.Errorf("invalid output accepted %q", in)
		}
	}
}
