package web

import (
	"gregal/internal/config"
	"gregal/internal/llm"
	"strings"
	"testing"
)

func TestSkillOffer(t *testing.T) {
	s := &Server{cfg: &config.Config{}, Token: "private-example-token"}
	result := "He corregit el format de les dates i he verificat les files resultants."
	w := &llm.MessageWork{Total: 5, Steps: []llm.WorkStep{{Tool: "read", Args: "private-args"}, {Tool: "run", Failed: true}, {Tool: "read"}, {Tool: "run"}, {Tool: "run", Result: "private-output"}}}
	offer := func(r string) string { return s.skillOffer("Converteix les dates private-example-token", r, w, nil) }
	if got := offer(result); !strings.Contains(got, "read → run") || strings.Contains(got, "private-") {
		t.Fatalf("brief %q", got)
	}
	if offer("BLOCKED: "+result) != "" {
		t.Fatal("blocked")
	}
	w.Steps[4].Failed = true
	if offer(result) != "" {
		t.Fatal("failed")
	}
	w.Steps[4] = llm.WorkStep{Tool: "secret"}
	if offer(result) != "" {
		t.Fatal("secret")
	}
	w.Steps[4] = llm.WorkStep{Tool: "read"}
	w.Steps[1].Failed = false
	if offer(result) != "" {
		t.Fatal("routine work")
	}
	w.Steps[4].Tool = "edit"
	if offer(result) == "" {
		t.Fatal("multi-tool procedure")
	}
}
