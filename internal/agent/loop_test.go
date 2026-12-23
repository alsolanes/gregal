package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/lsp"
)

func mkCall(id, name, args string) llm.ToolCall {
	var c llm.ToolCall
	c.ID = id
	c.Type = "function"
	c.Function.Name = name
	c.Function.Arguments = args
	return c
}

func TestFailedBrowserBatchRetainsMarkedState(t *testing.T) {
	calls := []llm.ToolCall{mkCall("site", "browser", `{"action":"batch"}`)}
	l := &Loop{Decide: allowAll, RunTool: func(context.Context, string, string) (string, []string, error) {
		return MarcaExtern("browser", "page after click"), nil, errors.New("batch stopped")
	}}
	h, err := l.lot(context.Background(), []llm.Message{{Role: "assistant", ToolCalls: calls}}, calls, &DoomTracker{})
	if err != nil || len(h) != 2 || !ToolOutcomes(h)[0].Failed() || !strings.Contains(h[1].Content, capExtern+"\npage after click") {
		t.Fatalf("lost browser failure or evidence: %v %#v", err, h)
	}
}

func TestSilentScriptCheckRequiresSuccessfulExecution(t *testing.T) {
	for _, tc := range []struct {
		command         string
		runErr          error
		check, verified bool
	}{
		{"python -m taller.prova_temps", nil, true, true},
		{"python -m taller.temps", nil, false, false},
		{"python taller/test_calc.py", nil, true, true},
		{"python taller/test_calc.py", errors.New("exit 1"), true, false},
		{"node ./test.js", nil, true, true},
		{"python3 -c \"import csv; rows=list(csv.reader(f)); assert rows\"", nil, true, true},
		{"python -c \"import json; json.load(open('f.json'))\"", nil, true, true},
		{"python -c \"print('ok')\"", nil, false, false},
		{"python app.py test_calc.py", nil, false, false},
		{"python -c \"print('assert ok')\"", nil, false, false},
		{"echo python test.py", nil, false, false},
	} {
		c := mkCall("t", "bash", `{"command":`+strconv.Quote(tc.command)+`}`)
		calls := []llm.ToolCall{c}
		l := &Loop{Decide: allowAll, RunTool: func(context.Context, string, string) (string, []string, error) { return "", nil, tc.runErr }}
		h, err := l.lot(t.Context(), []llm.Message{{Role: "assistant", ToolCalls: calls}}, calls, &DoomTracker{})
		if err != nil {
			t.Fatal(err)
		}
		o := ToolOutcomes(h)[0]
		if o.IsCheck() != tc.check || o.HasResult() != tc.verified {
			t.Errorf("%s: %+v", tc.command, o)
		}
		if ToolOutcomes(h[:1])[0].HasResult() {
			t.Fatal("missing tool was counted")
		}
	}
}

func allowAll(string, string) (string, string) { return "allow", "" }

func TestLoopInterruptionNeedsGuidanceAndNeverRunsObsoleteCalls(t *testing.T) {
	for _, tc := range []struct {
		guide bool
		want  string
		calls int
		err   error
	}{{false, "", 1, ErrStepInterrupted}, {true, "corrected", 2, nil}} {
		guide := tc.guide
		calls := 0
		pending := false
		l := Loop{MaxSteps: 1, BeforeStep: func(h []llm.Message) []llm.Message {
			if pending && guide {
				pending = false
				return append(h, llm.Message{Role: "user", Content: "correction"})
			}
			return h
		}, Step: func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			calls++
			if calls > 2 {
				t.Fatal("unbounded interrupt retry")
			}
			if calls == 1 {
				pending = true
				return "obsolete", []llm.ToolCall{mkCall("old", "write", "{}")}, ErrStepInterrupted
			}
			if !guide || h[len(h)-1].Content != "correction" {
				t.Fatalf("step without guidance: %v", h)
			}
			return "corrected", nil, nil
		}, Decide: func(string, string) (string, string) {
			t.Fatal("obsolete proposal requested permission")
			return "deny", ""
		}}
		out, h, err := l.Run(t.Context(), "task")
		if out != tc.want || calls != tc.calls || !errors.Is(err, tc.err) {
			t.Fatalf("guide=%t, out %q, calls %d, err %v", guide, out, calls, err)
		}
		for _, m := range h {
			if m.Content == "obsolete" || len(m.ToolCalls) != 0 {
				t.Fatal("superseded call saved")
			}
		}
	}
}

func TestLoopRequiresExplicitAllow(t *testing.T) {
	for _, decision := range []string{"ask", "unknown", "", "deny", "nil"} {
		t.Run(decision, func(t *testing.T) {
			l := Loop{RunTool: func(context.Context, string, string) (string, []string, error) {
				t.Error("ran a call without an explicit allow")
				return "", nil, nil
			}}
			if decision != "nil" {
				l.Decide = func(string, string) (string, string) { return decision, "pending" }
			}
			msgs, err := l.lot(t.Context(), nil, []llm.ToolCall{mkCall("w", "write", "{}")}, &DoomTracker{})
			if err != nil || len(msgs) == 0 || !strings.HasPrefix(msgs[0].Content, "TOOL BLOCKED:") || msgs[0].ToolCallID != "w" {
				t.Fatalf("missing blocked result: %v %v", msgs, err)
			}
		})
	}
}

func TestLoopDoesNotPromptForSuppressedCall(t *testing.T) {
	asked := 0
	l := Loop{Decide: func(string, string) (string, string) {
		asked++
		return "deny", "declined"
	}}
	_, err := l.lot(t.Context(), nil, []llm.ToolCall{
		mkCall("a", "write", "{}"), mkCall("b", "write", "{}"), mkCall("c", "write", "{}"),
	}, &DoomTracker{})
	// Each viable call has its own decision. The third is suppressed.
	if err != nil || asked != 2 {
		t.Fatalf("asked %d times: %v", asked, err)
	}
}

func TestLoopAndPlanRejectIncompleteCallsBeforeReview(t *testing.T) {
	for _, args := range []string{`{"path":`, `null`, `["x"]`, `{}{}`, `"file"`} {
		l := Loop{Decide: func(string, string) (string, string) { t.Fatal("reviewed invalid arguments"); return "deny", "" }}
		calls := []llm.ToolCall{mkCall("w", "write", args)}
		msgs, err := l.lot(t.Context(), nil, calls, &DoomTracker{})
		plans := PlanCalls(DefaultPolicy(), ModeCode, nil, calls)
		if err != nil || len(msgs) != 1 || msgs[0].Content != GuiaArgumentsTrencats("write") || plans[0].Fixed != msgs[0].Content || plans[0].Ask {
			t.Fatalf("mismatched result %q: %v %v %v", args, msgs, plans, err)
		}
	}
}

// Stepper fals: primer demana read, després respon final.
func fakeTwoStep(t *testing.T) Stepper {
	t.Helper()
	n := 0
	return func(ctx context.Context, hist []llm.Message) (string, []llm.ToolCall, error) {
		n++
		if n == 1 {
			return "", []llm.ToolCall{mkCall("c1", "read", `{"path":"/tmp/x"}`)}, nil
		}
		return "fet", nil, nil
	}
}

func TestRunLoop(t *testing.T) {
	l := &Loop{
		MaxSteps: 5,
		Step:     fakeTwoStep(t),
		RunTool: func(ctx context.Context, name, args string) (string, []string, error) {
			if name != "read" {
				t.Fatalf("eina inesperada: %s", name)
			}
			return "CONTINGUT", nil, nil
		},
		Decide: allowAll,
	}
	final, hist, err := l.Run(context.Background(), "tasca")
	if err != nil {
		t.Fatal(err)
	}
	if final != "fet" {
		t.Fatalf("final=%q", final)
	}
	found := false
	for _, m := range hist {
		if m.Role == "tool" && strings.Contains(m.Content, "CONTINGUT") && m.ToolCallID == "c1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("historial sense el tool result: %+v", hist)
	}
}

func TestMaxSteps(t *testing.T) {
	l := &Loop{
		MaxSteps: 3,
		Step: func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			return "", []llm.ToolCall{mkCall("c", "read", `{}`)}, nil
		},
		RunTool: func(ctx context.Context, n, a string) (string, []string, error) { return "x", nil, nil },
		Decide:  allowAll,
	}
	// Esgotar els passos ja no és un error: resposta parcial (pressupost.go).
	final, _, err := l.Run(context.Background(), "bucle")
	if err != nil || final == "" || !l.Parcial || l.Motiu != MotiuPassos {
		t.Fatalf("esperava resposta parcial: final=%q err=%v parcial=%v", final, err, l.Parcial)
	}
}

func TestDeny(t *testing.T) {
	l := &Loop{
		MaxSteps: 5,
		Step: func() Stepper {
			n := 0
			return func(ctx context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
				n++
				if n == 1 {
					return "", []llm.ToolCall{mkCall("c9", "format-disc", `{}`)}, nil
				}
				return "aturat", nil, nil
			}
		}(),
		RunTool: func(ctx context.Context, n, a string) (string, []string, error) { return "MAI", nil, nil },
		Decide:  func(n, a string) (string, string) { return "deny", "prova" },
	}
	final, hist, err := l.Run(context.Background(), "tasca")
	if err != nil || final != "aturat" {
		t.Fatalf("final=%q err=%v", final, err)
	}
	for _, m := range hist {
		if m.Role == "tool" && !strings.Contains(m.Content, "TOOL BLOCKED") {
			t.Fatalf("deny sense marca: %q", m.Content)
		}
	}
}

func TestSpecsAndPolicy(t *testing.T) {
	lsp.Configure(nil, true) // el compte no pot dependre de si hi ha gopls al PATH
	if len(Specs()) != 43 {
		t.Fatalf("specs=%d (han de ser 43)", len(Specs()))
	}
	if d, _ := PolicyFor("read", `{}`); d != "allow" {
		t.Fatalf("read=%s", d)
	}
	if d, _ := PolicyFor("office_read", `{}`); d != "allow" {
		t.Fatalf("office_read=%s", d)
	}
	if d, _ := PolicyFor("office_edit", `{}`); d != "ask" {
		t.Fatalf("office_edit=%s", d)
	}
	if d, _ := PolicyFor("office_open", `{"path":"a.docx"}`); d != "ask" {
		t.Fatalf("office_open=%s (obre programa extern: confirma)", d)
	}
	if d, _ := PolicyFor("write", `{}`); d != "ask" {
		t.Fatalf("write=%s", d)
	}
	if d, _ := PolicyFor("bash", `{"command":"sudo rm -rf /"}`); d != "deny" {
		t.Fatalf("bash sudo=%s", d)
	}
	if d, _ := PolicyFor("bash", `{"command":"ls"}`); d != "allow" {
		t.Fatalf("bash ls=%s", d)
	}
	for _, name := range []string{"gh_issue", "gh_pr"} {
		if d, _ := DefaultPolicy().For(name, `{}`); d != "allow" {
			t.Fatalf("%s=%s", name, d)
		}
	}
}

func TestCustomPolicy(t *testing.T) {
	p := &Policy{
		Tools:     map[string]string{"write": "deny", "read": "ask"},
		BashAllow: []string{"docker ps"},
		BashDeny:  []string{"halt-now"},
	}
	if d, _ := p.For("write", `{}`); d != "deny" {
		t.Fatalf("write override=%s", d)
	}
	if d, _ := p.For("read", `{}`); d != "ask" {
		t.Fatalf("read override=%s", d)
	}
	if d, _ := p.For("bash", `{"command":"docker ps"}`); d != "allow" {
		t.Fatalf("bash extra allow=%s", d)
	}
	// `docker ps` era l'exemple de lectura raonable que la casa no deixava
	// passar sola: ara sí. L'exemple de "necessita override" és una ordre
	// que continua demanant (`systemctl restart` actua sobre el sistema).
	if d, _ := PolicyFor("bash", `{"command":"systemctl restart foo"}`); d != "ask" {
		t.Fatalf("sense override ha de ser ask=%s", d)
	}
	if d, _ := p.For("bash", `{"command":"halt-now x"}`); d != "deny" {
		t.Fatalf("bash extra deny=%s", d)
	}
	if d, _ := p.For("evil", `{}`); d != "deny" {
		t.Fatalf("desconeguda=%s", d)
	}
}

func TestMCPTools(t *testing.T) {
	p := DefaultPolicy()
	if d, _ := p.For("mcp_srv_eco", `{}`); d != "ask" {
		t.Fatalf("mcp per defecte=%s, volia ask", d)
	}
	if d, _ := p.Decide("chat", "mcp_srv_eco", `{}`); d != "deny" {
		t.Fatalf("mcp en xat=%s, volia deny", d)
	}
	q := &Policy{Tools: map[string]string{"mcp_srv_eco": "allow"}}
	if d, _ := q.For("mcp_srv_eco", `{}`); d != "allow" {
		t.Fatalf("mcp override=%s", d)
	}
	RegisterExtra(llm.ToolSpec{Name: "mcp_srv_eco"}, func(a string) (string, error) {
		return "EXTRA:" + a, nil
	})
	if got := len(SpecsAll()); got != len(Specs())+2+len(serverToolSpecs()) {
		t.Fatalf("specs=%d", got)
	}
	out, _, err := Exec("mcp_srv_eco", `{"x":1}`)
	// El que torna un servidor MCP arriba marcat com a contingut extern.
	if err != nil || out == `EXTRA:{"x":1}` || SenseMarcaExterna(out) != `EXTRA:{"x":1}` {
		t.Fatalf("exec=%q err=%v", out, err)
	}
}

func TestDecideModes(t *testing.T) {
	p := DefaultPolicy()
	for _, n := range []string{"read", "grep", "glob"} {
		if d, _ := p.Decide("chat", n, `{}`); d != "allow" {
			t.Fatalf("chat %s=%s, volia allow", n, d)
		}
	}
	for _, n := range []string{"write", "edit"} {
		if d, _ := p.Decide("chat", n, `{}`); d != "deny" {
			t.Fatalf("chat %s=%s, volia deny", n, d)
		}
		if d, _ := p.Decide("code", n, `{}`); d != "ask" {
			t.Fatalf("code %s=%s, volia ask", n, d)
		}
	}
	if d, _ := p.Decide("chat", "bash", `{"command":"ls"}`); d != "allow" {
		t.Fatalf("chat bash segur=%s", d)
	}
	// A build may create artifacts and run compilers. Keep it in Act.
	for _, mode := range []string{ModeChat, ModeGoal, ModePlan, ModeInspect} {
		if d, _ := p.Decide(mode, "bash", `{"command":"go build ./..."}`); d != "deny" {
			t.Fatalf("%s bash compila=%s, volia deny", mode, d)
		}
	}
	if d, _ := p.Decide("chat", "bash", `{"command":"npm install x"}`); d != "deny" {
		t.Fatalf("chat bash no segur=%s, volia deny", d)
	}
	if d, _ := p.Decide("code", "bash", `{"command":"go build ./..."}`); d != "allow" {
		t.Fatalf("code bash compila=%s", d)
	}
}

func TestExecGrepGlob(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\n// TROBA'M\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, err := Exec("grep", `{"pattern":"TROBA'M","dir":`+quoteJSON(dir)+`}`)
	if err != nil || !strings.Contains(out, "a.go:2") {
		t.Fatalf("exec grep: %q %v", out, err)
	}
	out, _, err = Exec("glob", `{"pattern":"*.go","dir":`+quoteJSON(dir)+`}`)
	if err != nil || !strings.Contains(out, "a.go") {
		t.Fatalf("exec glob: %q %v", out, err)
	}
}
