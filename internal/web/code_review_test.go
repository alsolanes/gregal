package web

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func reviewTool(name, out string, images ...string) agent.Execucio {
	r := agent.Execucio{Sortida: out, Imatges: images}
	r.Call.Function.Name = name
	r.Call.Function.Arguments = `{"path":"ui.js","new_string":"resizeCanvas()"}`
	return r
}

func TestCodeReviewGoal(t *testing.T) {
	goal := "Crea un joc\n\n[controls]" + strings.Repeat("à", 7000) + "final mòbil"
	if newCodeReview(goal, "chat", true) != nil || newCodeReview("Explica el canvi", agent.ModeCode, true) != nil || newCodeReview("Crea un joc", agent.ModeCode, false) != nil {
		t.Fatal("unexpected extra calls")
	}
	c := newCodeReview(goal, agent.ModeCode, true)
	plans := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		plans++
		if !strings.Contains(h[1].Content, "[controls]") || !strings.HasSuffix(h[1].Content, "final mòbil") {
			t.Fatal("lost objective")
		}
		return "test portrait", nil
	}
	c.prepare(context.Background(), reader)
	c.prepare(context.Background(), reader)
	h := []llm.Message{{Role: "user", Content: "summary"}}
	got := c.prompt(h)[0].Content
	if plans != 1 || h[0].Content != "summary" || !strings.Contains(got, "test portrait") || !strings.Contains(got, "final mòbil") {
		t.Fatal("invalid transient reminder")
	}
	c.steer("only landscape")
	got = c.prompt(h)[0].Content
	if strings.Contains(got, "test portrait") || !strings.Contains(got, "only landscape") {
		t.Fatal("outdated reminder")
	}
}

func TestCodeReviewEvidence(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	for _, r := range []string{"TOOL BLOCKED: no", "ERROR: failed", ""} {
		c.observe(reviewTool("write", r))
	}
	if c.pending() {
		t.Fatal("no changes")
	}
	for range 20 {
		c.observe(reviewTool("read", strings.Repeat("x", 2000)))
	}
	c.observe(reviewTool("screenshot", "ok", "old"))
	c.observe(reviewTool("edit", "ok"))
	if len(c.images) > 0 || !c.pending() {
		t.Fatal("stale capture")
	}
	c.observe(reviewTool("browser", "ok", "fresh"))
	calls := 0
	read := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		checkEvidence(t, c, h)
		return `{"evidence":"button obscured","fix":"check safe area"}`, nil
	}
	ctx := context.Background()
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	c.critique(short, "DRAFT", nil, read)
	c.critique(ctx, "DRAFT?", nil, read)
	c.critique(ctx, "DRAFT", []llm.ToolCall{reviewTool("read", "").Call}, read)
	if calls != 0 {
		t.Fatal("premature review")
	}
	for i := 0; i < 4; i++ {
		c.observe(reviewTool("edit", "ok"))
		c.observe(reviewTool("browser", "ok", "fresh"))
		msg := c.critique(ctx, "DRAFT", []llm.ToolCall{reviewTool("publish", "").Call}, read)
		if strings.Contains(msg, "check safe area") != (i == 0) || c.pending() {
			t.Fatal("repeated review")
		}
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}

func TestCodeReviewTextOnly(t *testing.T) {
	c := newCodeReview("Build a game "+strings.Repeat("with levels ", 10), agent.ModeCode, false)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("screenshot", "ok", "png"))
	calls := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if len(h[1].Images) > 0 {
			return "", errors.New("unsupported")
		}
		return "not json", nil
	}
	if !strings.Contains(c.critique(context.Background(), "done", nil, reader), "incomplete") || calls != 2 || c.pending() {
		t.Fatal("invalid response handling")
	}
	c.observe(reviewTool("edit", "ok"))
	if c.pending() {
		t.Fatal("normal turn review limit")
	}
}

func TestFollowSixHours(t *testing.T) {
	ctx, cancel := withFollow(context.Background(), 360)
	defer cancel()
	if left := time.Until(followFor(ctx).until); left < 359*time.Minute || left > 6*time.Hour {
		t.Fatal(left)
	}
	parent, end := context.WithTimeout(ctx, time.Minute)
	defer end()
	child, stop := withFollow(parent, 360)
	defer stop()
	if time.Until(followFor(child).until) > time.Minute {
		t.Fatal("extended parent")
	}
}

func checkEvidence(t *testing.T, c *codeReview, h []llm.Message) {
	t.Helper()
	if len(c.logs) > 12 || len(h) != 2 || h[0].Content != independentReview || strings.Contains(h[1].Content, "DRAFT") || !strings.Contains(h[1].Content, "resizeCanvas") || len(h[1].Images) != 1 || h[1].Images[0] != "fresh" {
		t.Fatal("invalid review evidence")
	}
}

func TestCodeReviewTruncated(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("browser", "ok", "frame"))
	doc := reviewTool("write", "done")
	doc.Call.Function.Arguments = `{"path":"docs/README.md"}`
	c.observe(doc)
	calls := 0
	result := c.critique(context.Background(), "DRAFT", nil, func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if len(h[1].Images) != 1 || strings.Contains(h[1].Content, "DRAFT") {
			t.Fatal("lost evidence or exposed draft")
		}
		if calls == 1 {
			return `{"evidence":"missing portrait","fix":"verify{}

`, nil
		}
		return `{"evidence":"missing portrait","fix":"verify controls"}`, nil
	})
	if calls != 2 || !strings.Contains(result, "verify controls") || c.rounds != 1 {
		t.Fatal(result, calls, c.rounds)
	}
	for _, response := range []string{"null", "{", "[]", `{"fix":"invalid"}`} {
		if _, ok := parseIssue(response); ok {
			t.Errorf("accepted %q", response)
		}
	}
}
