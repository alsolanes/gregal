package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestNoEmptySuccessOrAbandonedPromise(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		want        int
	}{
		{"empty", " \n\t", 2},
		{"catalan", "M’hi poso.", 2},
		{"english", "I’ll do it now.", 2},
		{"spanish", "Lo reviso ahora.", 2},
		{"markup", "<tool_call>write", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, n, seen := robustLoop(1, func(_ int, _ []llm.Message) (string, []llm.ToolCall, error) { return tc.reply, nil, nil })
			l.GuiaAnunci, l.SenseTancarPassos = true, true
			cleared := 0
			l.EnGuia = func() { cleared++ }
			l.Finalize = func(context.Context, []llm.Message) (string, error) { return tc.reply, nil }
			out, h, err := l.Run(t.Context(), "task")
			for err == nil && l.Esgotat && *n < 6 {
				out, h, err = l.Segueix(t.Context())
			}
			if err != nil || l.Motiu != MotiuEncallat || !l.Parcial || out == "" || out == strings.TrimSpace(tc.reply) || cleared != tc.want || *n != tc.want {
				t.Fatalf("got %q reason %q requests %d resets %d err %v", out, l.Motiu, *n, cleared, err)
			}
			assertNoBlankMessages(t, append(*seen, h))
		})
	}
}

func TestEmptyRecoveryDoesNotRepeatEffects(t *testing.T) {
	l, steps, _ := robustLoop(5, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
		switch n {
		case 1:
			return "", []llm.ToolCall{mkCall("w", "write", `{"path":"report.txt","content":"ok"}`)}, nil
		case 2:
			return "", nil, nil
		case 3:
			if !teGuia(h, guideEmptyReply) || len(ToolOutcomes(h)) != 1 {
				t.Fatal("lost result or missing guide")
			}
		}
		return "Report ready.", nil, nil
	})
	runs := 0
	l.RunTool = func(context.Context, string, string) (string, []string, error) { runs++; return "file saved", nil, nil }
	out, _, err := l.Run(t.Context(), "write")
	if err != nil || runs != 1 || *steps != 3 || l.Parcial || out != "Report ready." {
		t.Fatalf("out %q, err %v, runs %d", out, err, runs)
	}
}

func TestUserCorrectionResetsAnswerBudget(t *testing.T) {
	l, n, _ := robustLoop(5, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
		if n < 3 {
			return "Ara ho faig.", nil, nil
		}
		return "Quina data vols?", nil, nil
	})
	l.GuiaAnunci = true
	l.BeforeStep = func(h []llm.Message) []llm.Message {
		if *n == 1 {
			return append(h, llm.Message{Role: "user", Content: "First check the date."})
		}
		return h
	}
	out, _, err := l.Run(t.Context(), "task")
	if err != nil || out != "Quina data vols?" || *n != 3 || l.Parcial {
		t.Fatalf("%q %v", out, err)
	}
	for _, s := range []string{"Ara ho faig?", "M’hi poso si m’ho demanes.", "On it, there is a calendar.", "I'll do it now if you confirm.", "The job is still running."} {
		if SemblaAnunci(s) {
			t.Errorf("wrongly rejected %q", s)
		}
	}
}

func TestVaryingFailedActionsAreStalled(t *testing.T) {
	for _, recover := range []bool{false, true} {
		l, steps, _ := robustLoop(32, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
			if n == 4 && !teGuia(h, guideFailedBatches) {
				t.Fatal("missing recovery guide")
			}
			if n > 24 {
				return "finished", nil, nil
			}
			return "", uniqueRead(n), nil
		})
		l.RunTool = func(context.Context, string, string) (string, []string, error) {
			if recover && *steps%8 == 0 {
				return "contents", nil, nil
			}
			return "", nil, errors.New("bad path")
		}
		out, _, err := l.Run(t.Context(), "task")
		if err != nil {
			t.Fatal(err)
		}
		assertVaryingProgress(t, l, steps, out, recover)
	}
}

func TestReorderedRequestsAndDistinctSkills(t *testing.T) {
	for _, name := range []string{"read", "skill", "mcp_data_get"} {
		var d DoomTracker
		for i := 1; i < 30; i++ {
			if d.Note(DoomSig(name, fmt.Sprintf(`{"path":"r%d","id":"skill-%d"}`, i, i))) {
				t.Fatalf("different entries blocked for %s", name)
			}
		}
		a := DoomSig(name, `{"id":9007199254740992,"args":{"b":1,"a":2}}`)
		b := DoomSig(name, `{ "args": {"a":2, "b":1}, "id": 9007199254740992 }`)
		c := DoomSig(name, `{"id":9007199254740993,"args":{"b":1,"a":2}}`)
		if a != b || a == c || d.Note(a) || d.Note(b) || !d.Note(a) {
			t.Errorf("signature %s", name)
		}
	}
	var s stepSequence
	var stopped bool
	for step := 1; step <= 12; step++ {
		args := fmt.Sprintf(`{ "file":"file%d", "index":0 %s}`, step%2, strings.Repeat(" ", step))
		_, stopped = s.observe(1, func(i int) (llm.ToolCall, string, bool) { return mkCall("r", "lookup", args), "same", false })
		if stopped {
			break
		}
	}
	if !stopped {
		t.Fatal("alternating JSON whitespace hid a cycle")
	}
}

func TestUnchangedReadCannotHideVaryingFailures(t *testing.T) {
	for _, together := range []bool{false, true} {
		t.Run(fmt.Sprintf("sameBatch=%v", together), func(t *testing.T) {
			l, n, _ := robustLoop(3, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
				if n == 5 && !teGuia(h, guideFailedBatches) {
					t.Fatal("no reminder")
				}
				r := mkCall(fmt.Sprint("r", n), "read", `{"path":"README.md"}`)
				bad := mkCall(fmt.Sprint("b", n), "bash", fmt.Sprintf(`{"command":"go test ./not-found-%d"}`, n))
				if together {
					return "", []llm.ToolCall{r, bad}, nil
				}
				if n%2 == 0 {
					return "", []llm.ToolCall{bad}, nil
				}
				return "", []llm.ToolCall{r}, nil
			})
			l.SenseTancarPassos = true
			l.RunTool = func(_ context.Context, name, args string) (string, []string, error) {
				if name == "read" {
					return "same content", nil, nil
				}
				return "", nil, errors.New("unknown package " + args)
			}
			_, _, err := l.Run(t.Context(), "task")
			for err == nil && l.Esgotat && *n < 20 {
				_, _, err = l.Segueix(t.Context())
			}
			assertStaleReadStop(t, l, n, err)
		})
	}
}

func TestReadProgressChangesAndInvalidation(t *testing.T) {
	var l Loop
	stale := func(name, args, out string, images ...string) bool {
		c := mkCall("0", name, args)
		return l.staleBatch([]llm.ToolCall{c}, []llm.Message{ToolMsg(c, out, images...)})
	}
	read := `{"path":"s","offset":0}`
	for step, tc := range []struct {
		name, args, out string
		wantStale       bool
	}{
		{"read", read, "A", false},
		{"read", `{"offset":0, "path":"s"}`, "A", true},
		{"read", read, "B", false},
		{"read", read, "A", false},
		{"edit", `{"path":"s"}`, "TOOL DENIED", true},
		{"read", read, "A", true},
		{"write", `{"path":"s"}`, "ok", false},
		{"read", read, "A", false},
		{"skill", `{"name":"plan"}`, "a", false},
		{"skill", `{"name":"plan"}`, "a", true},
		{"skill", `{"name":"other"}`, "a", false},
		{"skill", `{"action":"save","name":"plan","content":"new"}`, "ok", false},
		{"read", read, "A", false},
		{"bash_output", `{"id":"p3"}`, "[p3] EN MARXA · go test · 1 línies", false},
		{"read", read, "A", false},
		{"read", read, "A", true},
	} {
		if stale(tc.name, tc.args, tc.out) != tc.wantStale {
			t.Fatalf("step %d, %s: expected stale=%t", step, tc.name, tc.wantStale)
		}
	}
	l.resetProgress()
	if stale("read", read, "A") {
		t.Fatal("user correction retained an old observation")
	}
	if stale("read_image", `{"path":"s.png"}`, "image", "A") || stale("read_image", `{"path":"s.png"}`, "image", "B") {
		t.Fatal("images confused")
	}
}

func assertNoBlankMessages(t *testing.T, all [][]llm.Message) {
	t.Helper()
	for _, hist := range all {
		for _, m := range hist {
			if m.Role == "assistant" && strings.TrimSpace(m.Content) == "" {
				t.Fatal("empty assistant message")
			}
		}
	}
}

func assertVaryingProgress(t *testing.T, l *Loop, steps *int, out string, recover bool) {
	t.Helper()
	if recover {
		if out != "finished" || l.Parcial || l.ProgressSteps != 3 || l.StalledSteps != 21 {
			t.Fatalf("useful work interrupted %q, steps %d, progress %d stalled %d", out, *steps, l.ProgressSteps, l.StalledSteps)
		}
	} else if l.Motiu != MotiuEncallat || *steps != 9 || l.ProgressSteps != 0 || l.StalledSteps != 9 {
		t.Fatalf("errors counted as progress %d %d %d", *steps, l.ProgressSteps, l.StalledSteps)
	}
}

func assertStaleReadStop(t *testing.T, l *Loop, n *int, err error) {
	t.Helper()
	if err != nil || l.Motiu != MotiuEncallat || !l.Parcial || *n != 10 || l.ProgressSteps != 1 || l.StalledSteps != 9 {
		t.Fatalf("%v %q after %d requests, progress=%d stalled=%d", err, l.Motiu, *n, l.ProgressSteps, l.StalledSteps)
	}
}

func TestCatalogProgressPreservesReads(t *testing.T) {
	for _, lookup := range []bool{false, true} {
		t.Run(fmt.Sprintf("builtin=%v", lookup), func(t *testing.T) {
			l := Loop{ToolLookup: lookup}
			var history []llm.Message
			var doom DoomTracker
			step := func(name, args, out string, stalled bool) {
				t.Helper()
				before := l.staleBatches
				c := mkCall(fmt.Sprint(len(history)), name, args)
				history = append(history, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, out))
				history = l.vigila(history, []llm.ToolCall{c}, &doom)
				if (l.staleBatches > before) != stalled {
					t.Fatalf("%s %s: stalled=%t, want %t", name, out, l.staleBatches > before, stalled)
				}
			}
			const file, catalog = `{"path":"doc"}`, `{"names":["browser"]}`
			step("read", file, "original", false)
			step("load_tool", catalog, "schema", false)
			step("read", file, "original", lookup)
			step("load_tool", catalog, "schema", lookup)
			step("load_tool", catalog, "updated schema", false)
			step("read", file, "changed", false)
			step("write", file, "ok", false)
			step("read", file, "changed", false)
		})
	}
}

func TestCatalogDoesNotDelayRecoveryGuide(t *testing.T) {
	steps := []llm.ToolCall{
		mkCall("a", "read", `{"path":"doc"}`),
		mkCall("b", "load_tool", `{"names":["browser"]}`),
		mkCall("c", "read", `{"path":"doc"}`),
		mkCall("d", "read", `{"path":"missing-a"}`),
		mkCall("e", "read", `{"path":"missing-b"}`),
	}
	l, _, _ := robustLoop(8, func(n int, h []llm.Message) (string, []llm.ToolCall, error) {
		if teGuia(h, guideFailedBatches) != (n == 6) {
			t.Fatalf("unexpected recovery guide at step %d", n)
		}
		if n > len(steps) {
			return "done", nil, nil
		}
		return "", steps[n-1 : n], nil
	})
	l.ToolLookup = true
	l.RunTool = func(_ context.Context, name, args string) (string, []string, error) {
		if strings.Contains(args, "missing") {
			return "", nil, errors.New("file not found")
		}
		return name, nil, nil
	}
	out, _, err := l.Run(t.Context(), "task")
	if err != nil || out != "done" || l.ProgressSteps != 2 || l.StalledSteps != 3 {
		t.Fatalf("out=%q err=%v progress=%d stalled=%d", out, err, l.ProgressSteps, l.StalledSteps)
	}
}
