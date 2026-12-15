package agent

import (
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestNextStepUsesMeasuredPromptAndNewObservations(t *testing.T) {
	meter := &llm.UsageMeter{}
	r := config.Role{Provider: "local", Model: "small-context-measured", ContextWindow: 4096, MaxTokens: 1365}
	cfg := &config.Config{Mode: ModeCode, Agent: config.AgentCfg{MaxSteps: 5}}
	worker := NouTorn(OpcionsTorn{
		Cfg: cfg, Pol: DefaultPolicy(), Mode: ModeCode, MaxSteps: 5, Tasca: "read",
		Rol:      func() (string, string) { return r.Provider, r.Model },
		Finestra: func() (int, int) { return r.ContextWindow, Budget(cfg, r) },
		Usage:    meter,
		Hist: []llm.Message{
			{Role: "user", Content: "read the code and check the result"},
			{Role: "assistant", ToolCalls: []llm.ToolCall{crida("read", `{"path":"x.go"}`)}},
		},
	})
	call := worker.Hist[1].ToolCalls[0]
	const source = "func Calc(x int) int {return x*2}\n"
	worker.Hist = append(worker.Hist, llm.Message{Role: "tool", ToolCallID: call.ID, Name: "read", Content: strings.Repeat(source, 95)})
	first := worker.Seguent()
	if first.Ordre != OrdrePasModel || first.promptSize != 0 {
		t.Fatalf("first: %v size=%d", first.Ordre, first.promptSize)
	}
	meter.Add(llm.Usage{PromptTokens: 2722, CompletionTokens: 399})
	worker.calibraDelComptador()
	run := crida("bash", `{"command":"go test ./..."}`)
	run.ID = "check"
	worker.Hist = append(worker.Hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{run}},
		llm.Message{Role: "tool", ToolCallID: run.ID, Name: "bash", Content: "ok\tfixture\t0.84s"})
	next := worker.Seguent()
	if next.Ordre != OrdrePasModel || next.promptSize < 3121 || next.promptSize > 3220 {
		t.Fatalf("lost measured size %d order %v", next.promptSize, next.Ordre)
	}
	if len(next.Hist) != 5 || next.Hist[2].Content != strings.Repeat(source, 95) {
		t.Fatal("discarded evidence that fits")
	}
	if limit := stepOutputLimit(cfg, r, next.promptSize); limit < 800 || limit > 920 || limit+next.promptSize+64 > 4096 {
		t.Fatalf("4K output reservation %d and estimated prompt %d", limit, next.promptSize)
	}
	// A second request in one step might be the verifier or a retry.
	meter.Add(llm.Usage{PromptTokens: 3030})
	meter.Add(llm.Usage{PromptTokens: 777})
	worker.calibraDelComptador()
	if worker.lastStepUsage.step != 1 {
		t.Fatal("mixed usage inherited by the worker")
	}
}

func TestStepUsageIsBoundToOneUnchangedPrefix(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: strings.Repeat("data", 500)}, {Role: "assistant", Content: "observed"}}
	u := stepUsage{provider: "local", model: "first", step: 3, messages: 1, estimate: llm.EstimateTokens(h[:1]), prompt: 1573}
	n := llm.EstimateTokens(h)
	if u.next(h, n, 4, "local", "first") <= u.prompt ||
		u.next(h, n, 4, "second", "first") != 0 || u.next(h, n, 4, "local", "second") != 0 ||
		u.next(h, n, 5, "local", "first") != 0 || u.next(h[:1], n, 4, "local", "first") != 0 {
		t.Fatal("usage scope")
	}
	h[0].Content = "compacted"
	if u.next(h, llm.EstimateTokens(h), 4, "local", "first") != 0 {
		t.Fatal("applied stale observation after compaction")
	}
	r := config.Role{Provider: "local", Model: "unknown-window-budget", MaxTokens: 4096}
	cfg := &config.Config{}
	if stepOutputLimit(cfg, r, 8100) != 4096 {
		t.Fatal("a default window is a guess")
	}
	r.ContextWindow = 8192
	if stepOutputLimit(cfg, r, 8100) != 192 || stepOutputLimit(cfg, r, 300) != 4096 || stepOutputLimit(nil, r, 8100) != 4096 {
		t.Fatal("minimum, maximum or no-configuration reservation")
	}
}
