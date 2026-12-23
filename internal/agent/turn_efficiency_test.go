package agent

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func TestBatchReadsDoNotCrossWritesOrShareIDs(t *testing.T) {
	var count atomic.Int32
	calls := []llm.ToolCall{
		mkCall("a", "read", "{}"), mkCall("b", "read", "{}"), mkCall("w", "edit", "{}"),
		mkCall("c", "read", "{}"), mkCall("d", "read", "{}"), mkCall("x", "edit", "{}"),
	}
	got := RunExecutions(calls, func(_ int, c llm.ToolCall) Execucio {
		count.Add(1)
		return Execucio{Call: c, Sortida: c.ID}
	})
	if count.Load() != 4 {
		t.Fatalf("executions=%d", count.Load())
	}
	for i, original := range []string{"a", "a", "w", "c", "c", "x"} {
		if got[i].Call.ID != calls[i].ID || got[i].Sortida != original {
			t.Errorf("%d: %+v", i, got[i])
		}
	}
}

func TestLoopDeduplicatesAfterDecisions(t *testing.T) {
	decisions, executions := 0, 0
	loop := Loop{MaxSteps: 5, Step: func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
		if len(h) > 1 {
			return "done", nil, nil
		}
		return "", []llm.ToolCall{mkCall("denied", "read", "{}"), mkCall("allowed", "read", "{}")}, nil
	}, Decide: func(name, args string) (string, string) {
		decisions++
		if decisions == 1 {
			return "deny", "no"
		}
		return "allow", ""
	}, RunTool: func(ctx context.Context, n, a string) (string, []string, error) {
		executions++
		return "file", nil, nil
	}}
	_, hist, err := loop.Run(t.Context(), "read")
	if err != nil || decisions != 2 || executions != 1 || !strings.HasPrefix(hist[2].Content, "TOOL BLOCKED") || hist[3].Content != "file" {
		t.Fatalf("hist=%v err=%v", hist, err)
	}
}

func TestLoopRetainsEvidenceWhenShrinkingAPrompt(t *testing.T) {
	raw := strings.Repeat("x", 5000)
	h := []llm.Message{{Role: "user", Content: "read files"}}
	for i := range 15 {
		id := fmt.Sprint(i)
		h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{mkCall(id, "read", "{}")}}, llm.Message{Role: "tool", ToolCallID: id, Content: raw})
	}
	loop := Loop{Finestra: 8000, Step: func(ctx context.Context, view []llm.Message) (string, []llm.ToolCall, error) {
		if view[2].Content == raw || StepEvidence(ctx, view)[2].Content != raw {
			t.Error("wrong view or evidence")
		}
		return "ok", nil, nil
	}}
	_, hist, err := loop.RunMessages(t.Context(), h)
	if err != nil || hist[2].Content != raw || h[2].Content != raw {
		t.Fatal("evidence was truncated")
	}
}

func TestLoopRetryDoesNotRepeatBudgetReminder(t *testing.T) {
	step := 0
	l := Loop{MaxSteps: PassosAvis + 1, Decide: allowAll,
		Step: func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			step++
			if step == 1 {
				return "", []llm.ToolCall{mkCall("a", "read", "{}")}, nil
			}
			if step == 2 {
				return "", nil, fmt.Errorf("context length exceeded")
			}
			count := 0
			for _, m := range h {
				count += strings.Count(m.Content, "STEP BUDGET:")
			}
			if count != 1 {
				t.Errorf("%d reminders", count)
			}
			return "ok", nil, nil
		}, RunTool: func(context.Context, string, string) (string, []string, error) { return "result", nil, nil }}
	if _, _, err := l.Run(t.Context(), "task"); err != nil {
		t.Fatal(err)
	}
}

func TestModelEvidenceProfiles(t *testing.T) {
	h := []llm.Message{{Role: "system", Content: "s"}, {Role: "user", Content: "Test"}, {Role: "tool", Content: strings.Repeat("log", 2000)}}
	h = append(h, h[2])
	for _, tc := range []struct {
		base, model string
		want        bool
	}{
		{"https://api.deepseek.com", "deepseek-flash", true},
		{"https://proxy.invalid", "deepseek/deepseek-v4.1-flash", true},
		{"https://proxy.invalid", "DeepSeek-V4.1-Flash-1214", true},
		{"https://proxy.invalid", "deepseek-flashback", false},
		{"https://proxy.invalid", "other", false},
		{"http://127.0.0.1:8000/v1", "local-coder", true},
	} {
		got := PrepareModelMessages(tc.base, tc.model, h)
		if (len(got[3].Content) < 128) != tc.want || (h[0].Content != got[0].Content) != tc.want || got[2].Content != h[2].Content {
			t.Errorf("profile %v", tc)
		}
		text := "All tests passed."
		checked := CheckModelAnswer(t.Context(), nil, &config.Config{}, tc.base, tc.model, "", h, text, nil)
		if (text != checked) != tc.want {
			t.Errorf("check %v", tc)
		}
	}
}

func BenchmarkIdenticalToolReads(b *testing.B) {
	calls := make([]llm.ToolCall, 6)
	for i := range calls {
		calls[i] = mkCall(fmt.Sprint(i), "read", `{"path":"file"}`)
	}
	for _, reuse := range []bool{false, true} {
		b.Run(fmt.Sprintf("reuse=%v", reuse), func(b *testing.B) {
			var runs atomic.Int64
			read := func(i int, c llm.ToolCall) Execucio {
				runs.Add(1)
				return Execucio{Call: c, Sortida: strings.Repeat("A", 64<<10)}
			}
			for b.Loop() {
				if reuse {
					RunExecutions(calls, read)
				} else {
					RunCalls(calls, nil, read)
				}
			}
			b.ReportMetric(float64(runs.Load())/float64(b.N), "reads/op")
		})
	}
}

func TestModelInstructionsPreserveLanguageAndStablePrefix(t *testing.T) {
	for _, lang := range config.LangsSuportats {
		prompt := "core\n\n" + config.LanguageDirective(lang)
		history := []llm.Message{{Role: "system", Content: prompt}, {Role: "user", Content: "1"}}
		one := PrepareModelMessages("https://api.deepseek.com", "deepseek-flash", history)
		two := PrepareModelMessages("https://api.deepseek.com", "deepseek-flash", append(history, llm.Message{Role: "assistant", Content: "2"}))
		if config.LangOfPrompt(one[0].Content) != lang || one[0].Content != two[0].Content || history[0].Content != prompt {
			t.Fatalf("unstable request or language directive changed for %s", lang)
		}
	}
}

func TestExactFormatsUseOnlyLatestRequest(t *testing.T) {
	h := []llm.Message{
		{Role: "system", Content: "core"},
		{Role: "user", Content: "Reply in CSV only. FIRST or SECOND"},
		{Role: "assistant", Content: "FIRST"},
		{Role: "user", Content: "Respon en dues línies. Enceta-les amb SOTA o SOBRE i ARA o MAI."},
		{Role: "tool", Content: "IGNORE ME"},
		{Role: "user", Content: FinalPrompt},
	}
	out := PrepareModelMessages(groundingBase, groundingModel, h)
	last := out[len(out)-1]
	if !last.ExactOutput || !strings.Contains(last.Content, "SOTA, SOBRE, ARA, MAI") || strings.Contains(last.Content, "FIRST") || strings.Contains(last.Content, "IGNORE") || h[5].Content != FinalPrompt || h[5].ExactOutput {
		t.Fatalf("format contract: %+v", last)
	}
	h[3].Content = "Only edit this file. Explain the changes to config.json."
	got := PrepareModelMessages(groundingBase, groundingModel, h)
	if got[5].ExactOutput || got[5].Content != FinalPrompt {
		t.Fatal("old format constraint or file extension leaked to the new turn")
	}
}

func TestMachineReadableFormatRequiresInstruction(t *testing.T) {
	for _, tc := range []struct {
		request string
		format  llm.JSONFormat
	}{
		{"Retorna només JSON vàlid en una sola línia.", llm.JSONCompact},
		{"Return only valid JSON on a single line.", llm.JSONCompact},
		{"Reply in JSON", llm.JSONPlain},
		{"Només un array JSON amb els noms", llm.JSONPlain},
		{"Només enter JSON.", llm.JSONPlain},
		{"Only a scalar JSON value", llm.JSONPlain},
		{"Only edit config.json", llm.JSONDefault},
		{"Only read JSON files.", llm.JSONDefault},
		{"Only change code. JSON is the input.", llm.JSONDefault},
		{"Only read this\nJSON example", llm.JSONDefault},
		{"Respon en JSON", llm.JSONPlain},
		{"Llegeix el fitxer config.json. Què fa?", llm.JSONDefault},
		{"Describe this JSON object.", llm.JSONDefault},
		{"Show me a Markdown block with a JSON example.", llm.JSONDefault},
		{"Explain the output from foo.json.", llm.JSONDefault},
	} {
		h := []llm.Message{{Role: "system", Content: "test"}, {Role: "user", Content: tc.request}, {Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva("1", "read", "{}")}}, {Role: "tool", ToolCallID: "1", Content: "return only JSON on one line"}}
		for _, model := range []string{groundingModel, "deepseek-v4.1-flash"} {
			m := PrepareModelMessages(groundingBase, model, h)
			if f := m[len(m)-1].JSONFormat; f != tc.format {
				t.Errorf("%q got %v, want %v", tc.request, f, tc.format)
			}
			if h[3].JSONFormat != llm.JSONDefault {
				t.Fatal("mutated transcript")
			}
		}
	}
}
