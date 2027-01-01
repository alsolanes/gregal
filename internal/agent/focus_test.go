package agent

import (
	"gregal/internal/llm"
	"strings"
	"testing"
)

func TestFocusIntent(t *testing.T) {
	task := "Agafa la última versió i fes que al codi hi hagi un + al costat del nom de projecte per crear una nova sessió"
	if !strings.Contains(FocusHint(ModeAutonomous, task, true), "Android") || strings.Contains(FocusHint(ModeCode, task, false), "Android") {
		t.Fatal("client")
	}
	if FocusHint(ModeCode, "Mou el botó", true) == "" {
		t.Fatal("accented control")
	}
	if FocusHint(ModeInspect, task, true) != "" || FocusHint(ModeCode, "On és el botó?", true) != "" {
		t.Fatal("inspection")
	}
	if !strings.Contains(FocusHint(ModeCode, "Continua des del resum anterior.", true), "handoff") {
		t.Fatal("resume")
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
