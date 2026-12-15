package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/news"
)

func TestNewsHTTPPerProfileRefreshAndCache(t *testing.T) {
	s := backlogServer(t)
	var calls atomic.Int32
	start, release := make(chan struct{}, 1), make(chan struct{}, 1)
	svc := news.New(func(ctx context.Context, sec news.Section, now time.Time) ([]news.Article, []string) {
		calls.Add(1)
		select {
		case start <- struct{}{}:
		default:
		}
		select {
		case <-release:
		case <-ctx.Done():
			return nil, []string{"offline", "timeout"}
		}
		return []news.Article{{ID: "item", Title: "Música a Girona", Source: "Local", URL: "https://example.org/news", Published: now}}, nil
	})
	s.hub = &Hub{news: svc}
	request := func(server *Server, body, etag string, want int) (news.Desk, string) {
		t.Helper()
		w := httptest.NewRecorder()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequest(method, "/api/news", strings.NewReader(body))
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		server.handleNews(w, req)
		if w.Code != want || w.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("status %d (want %d): %s", w.Code, want, w.Body.String())
		}
		tag := w.Header().Get("ETag")
		var desk news.Desk
		if want == 200 && (tag == "" || json.Unmarshal(w.Body.Bytes(), &desk) != nil || strings.Contains(tag, "Girona")) {
			t.Fatalf("bad snapshot or tag %q %s", tag, w.Body.String())
		}
		if want == 304 && w.Body.Len() != 0 {
			t.Error("response on cache hit")
		}
		if want == 429 && w.Header().Get("Retry-After") != "30" {
			t.Error("cooldown")
		}
		return desk, tag
	}
	for _, bad := range []string{`{"action":"add","url":"https://example.org/news"}`, `{"action":"add"} {}`, `{"action":"add","term":"A","edition":"local","minutes":1,"style":"city"}`, strings.Repeat("X", 8300)} {
		request(s, bad, "", 400)
	}
	empty, tag := request(s, "", "", 200)
	if len(empty.Sections) > 0 || calls.Load() != 0 {
		t.Fatal("leaked desk")
	}
	request(s, "", tag, 304)
	makeDesk := `{"action":"add","term":"Girona","edition":"local","minutes":15,"style":"city"}`
	pending, busy := request(s, makeDesk, "", 200)
	if len(pending.Sections) != 1 || !pending.Sections[0].Busy || tag == busy {
		t.Fatal("missing busy")
	}
	select {
	case <-start:
	case <-time.After(2 * time.Second):
		t.Fatal("no job")
	}
	request(s, "", busy, 304)
	if calls.Load() != 1 {
		t.Fatal("duplicate refresh")
	}
	request(s, makeDesk, "", 409)
	other := &Server{goalDir: t.TempDir(), hub: s.hub}
	empty, otherTag := request(other, "", busy, 200)
	if len(empty.Sections) > 0 || busy == otherTag {
		t.Fatal("profile leak")
	}
	id := pending.Sections[0].ID
	request(other, fmt.Sprintf(`{"action":"pause","id":%q}`, id), "", 404)
	release <- struct{}{}
	for until := time.Now().Add(3 * time.Second); ; {
		snap, e := svc.Read(s.goalDir)
		if e != nil {
			t.Fatal(e)
		}
		if !snap.Sections[0].Busy {
			break
		}
		if time.Now().After(until) {
			t.Fatal("refresh hung")
		}
		time.Sleep(time.Millisecond * 5)
	}
	d, tag := request(s, "", busy, 200)
	if len(d.Sections[0].Articles) != 1 || d.Sections[0].Articles[0].Title != "Música a Girona" || tag == busy {
		t.Fatal(d)
	}
	request(s, "", tag, 304)
	request(s, fmt.Sprintf(`{"action":"refresh","id":%q}`, id), "", 429)
	request(s, fmt.Sprintf(`{"action":"remove","id":%q,"revision":%q}`, id, pending.Revision), "", 409)
	request(s, fmt.Sprintf(`{"action":"save","id":%q,"article":"item"}`, id), "", 200)
	d, _ = request(s, "", tag, 200)
	if len(d.Saved) != 1 {
		t.Fatal("lost save")
	}
	d, _ = request(s, fmt.Sprintf(`{"action":"remove","id":%q,"revision":%q}`, id, d.Revision), "", 200)
	if len(d.Sections) > 0 || len(d.Saved) != 1 {
		t.Fatal("removal lost bookmarks")
	}
}
