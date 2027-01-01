package agent

import (
	"gregal/internal/llm"
	"strings"
	"testing"
)

func TestFocusProjectScope(t *testing.T) {
	for _, task := range []string{"C++ parser crash", "Canvia totes les icones del web i el mòbil", "Migrate the storage layer", "Investigate duplicate invoices without editing", "Falla el backend"} {
		for _, mode := range []string{ModeCode, ModeAutonomous, ModeDebug} {
			tn := NouTorn(OpcionsTorn{Mode: mode, Tasca: task, SysPrompt: func() string { return "base" }})
			h := tn.o.SysPrompt()
			if !strings.Contains(h, "dependencies") || strings.Contains(h, "Android") || strings.Contains(h, "edit now") {
				t.Fatal(mode, task, h)
			}
		}
	}
	for _, mode := range []string{ModeChat, ModeInspect, ModePlan} {
		if NouTorn(OpcionsTorn{Mode: mode}).focus.enabled {
			t.Fatal(mode)
		}
	}
}
func TestFocusReuse(t *testing.T) {
	read := cridaProva("r", "read", `{"path":"file","offset":1}`)
	grep := cridaProva("g", "bash", `{"command":"grep -n 'convs.js' internal/web/index.html"}`)
	edit := cridaProva("e", "edit", `{"path":"file"}`)
	d := discovery{enabled: true}
	hist := []llm.Message{ToolMsg(read, "file"), ToolMsg(grep, "result")}
	d.observe([]Execucio{{Call: read, Sortida: "file"}, {Call: grep, Sortida: "result"}})
	check := func(c llm.ToolCall, h []llm.Message, ask, want bool) {
		t.Helper()
		plan := []CallPlan{{Ask: ask}}
		d.filter(h, []llm.ToolCall{c}, plan)
		if (plan[0].Reason == "repetida") != want {
			t.Fatal(c, plan)
		}
	}
	check(read, hist, false, true)
	check(grep, hist, false, true)
	check(read, nil, false, false)
	check(read, []llm.Message{ToolMsg(read, "truncated"+notaRetall)}, false, false)
	check(read, hist, true, false)
	check(cridaProva("2", "read", `{"path":"file","offset":2}`), hist, false, false)
	d.observe([]Execucio{{Call: edit}})
	check(read, hist, false, false)
	d.observe([]Execucio{{Call: read, Sortida: "ERROR: missing"}})
	check(read, hist, false, false)
	if inspection(cridaProva("x", "bash", `{"command":"grep x y && go test"}`)) != "" {
		t.Fatal("compound command")
	}
}
func TestFocusLoopStops(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	for i, id := range []string{"a", "b", "c"} {
		tn.Seguent()
		call := cridaProva(id, "read", `{"path":"file"}`)
		grep := cridaProva(id+"g", "grep", `{"pattern":"foo"}`)
		tn.RepPas("", []llm.ToolCall{call, grep}, nil)
		if i == 0 {
			tn.Seguent()
			tn.RepExecucions([]Execucio{{Call: call, Sortida: "file"}, {Call: grep, Sortida: "no matches"}})
		}
	}
	if tn.StopReason() != "repeated" || tn.Execucions() != 2 || !strings.Contains(tn.finalPrompt(), "handoff") {
		t.Fatal(tn.StopReason(), tn.Execucions())
	}
}

func TestFocusAndroidVisualEvidence(t *testing.T) {
	guide := GuiaVisual([]string{"android/app/src/main/View.kt"})
	if !strings.Contains(guide, "read_image") || !strings.Contains(guide, "report the gap") || !strings.Contains(GuiaVisual([]string{"index.html"}), "target page") {
		t.Fatal(guide)
	}
}

func TestFocusRetryRouting(t *testing.T) {
	const task = "Resolve the queue worker crash and preserve retries"
	const retry = "Torna a intentar-ho"
	h := []llm.Message{{Role: "user", Content: task + "\n\n" + MarcaContext + "context"}, {Role: "tool", Content: "edit web"}, {Role: "assistant", Content: "updated"}, {Role: "user", Content: "Try again!"}, {Role: "user", Content: retry}}
	got := CodeObjective(ModeAutonomous, retry, h)
	tn := NouTorn(OpcionsTorn{Mode: ModeAutonomous, Tasca: retry, Hist: h, SysPrompt: func() string { return "base" }})
	hint := tn.Hist[len(h)-1].Content
	if h[len(h)-1].Content != retry || strings.Contains(tn.o.SysPrompt(), task) {
		t.Fatal("request leaked")
	}
	if got != task || !strings.Contains(hint, task) || !strings.Contains(hint, "prerequisites") {
		t.Fatal(got, hint)
	}
	h[len(h)-1].Content = hint
	if CodeObjective(ModeCode, retry, h) != task {
		t.Fatal("hint polluted task")
	}
	for _, s := range []string{"Continua però no editis", "Retry with web only", "Continua\n\n[no editis]"} {
		if CodeObjective(ModeCode, s, h) != s {
			t.Fatal(s)
		}
	}
	if CodeObjective(ModeInspect, retry, h) != retry || CodeObjective(ModeCode, retry, h[1:]) != retry {
		t.Fatal("invented objective")
	}

}
func TestFocusShell(t *testing.T) {
	cmd := func(s string) llm.ToolCall { return cridaProva("s", "bash", `{"command":"`+s+`"}`) }
	key := func(s string) string { return inspection(cmd(s)) }
	if key("cat  a") != key("cat a") || key("cat a") == "" || key("grep 'a  b' f") == key("grep 'a b' f") {
		t.Fatal("space")
	}
	for _, s := range []string{"rg --pre foo bar", "sed -i s/a/b/ f", "cat a > b", "grep foo f | tail"} {
		if key(s) != "" {
			t.Fatal(s)
		}
	}
	d := discovery{enabled: true}
	for i := 0; i < 14; i++ {
		r := Execucio{Call: cridaProva("r", "read", `{"path":"file"}`), Sortida: strings.Repeat("x", i+1)}
		if g := d.observe([]Execucio{r}); g != "" {
			t.Fatal("interrupted productive reads", g)
		}
	}
	r := Execucio{Call: cmd("cd lib && sed -n 1,80p file"), Sortida: "same evidence"}
	for i := 0; i < 4; i++ {
		g := d.observe([]Execucio{r})
		if (g != "") != (i == 3) {
			t.Fatal(i, g)
		}
	}
	d.observe([]Execucio{{Diff: "x"}})
	if d.reads != 0 || len(d.last) != 0 {
		t.Fatal("edit did not reset discovery")
	}
}
func TestFocusBudget(t *testing.T) {
	d := discovery{enabled: true}
	s := strings.Repeat("à", 50000)
	h := []llm.Message{{Role: "user", Content: "original"}, {Role: "tool", Name: "read", ToolCallID: "old", Content: s}}
	for i := 0; i < KeepRecentToolOutputs; i++ {
		h = append(h, llm.Message{Role: "tool", Content: s})
	}
	got := d.lighten(h)
	if len(got) != len(h) || got[0].Content != "original" || !jaPodada(got[1].Content) || got[1].ToolCallID != "old" || got[2].Content != s || h[1].Content != s {
		t.Fatal("mask")
	}
	if &d.lighten(got)[0] != &got[0] {
		t.Fatal("prefix churn")
	}
	r := Execucio{Call: cridaProva("g", "grep", `{"pattern":"a"}`), Sortida: s + "end"}
	if out := d.output(r); !strings.Contains(out, "omitted") || !strings.HasSuffix(out, "end") {
		t.Fatal("search")
	}
	d.observe([]Execucio{r})
	if len(d.seen) != 0 {
		t.Fatal("partial result reused")
	}
	r.Call.Function.Name = "read"
	if d.output(r) != r.Sortida {
		t.Fatal("explicit read")
	}
}

func TestEarlyPruningPreservesDiagnostics(t *testing.T) {
	d := discovery{enabled: true}
	s := strings.Repeat("output", 20000)
	q := cridaProva("q", "bash", `{"command":"rg thing"}`)
	build := cridaProva("b", "bash", `{"command":"make test"}`)
	h := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{q, build}}, ToolMsg(q, s), ToolMsg(build, s), {Role: "tool", Name: "grep", Content: "ERROR:" + s}, {Role: "tool", Name: "read", Content: s, Images: []string{"img"}}}
	for i := 0; i < KeepRecentToolOutputs; i++ {
		h = append(h, llm.Message{Role: "tool", Content: "ok"})
	}
	got := d.lighten(h)
	if !jaPodada(got[1].Content) || got[2].Content != s || got[3].Content != h[3].Content || len(got[4].Images) == 0 {
		t.Fatal("lost build or error evidence")
	}
}
