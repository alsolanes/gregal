package web

import (
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func TestClockExample(t *testing.T) {
	for in, out := range map[string]string{
		"val total = (elapsedSeconds * 2).toInt()": "40 updates of 1/4 second gives 0 units in total. Converting 10 seconds once gives 20",
		"count += Math.floor(delta_secs * 4)":      "100 updates of 1/10 second gives 0",
		"n = int(dtSeconds * 30.0)":                "gives 280 units in total. Converting 10 seconds once gives 300",
		"counter += (elapsed_sec * 3f).toLong()":   "30",
	} {
		if s := clockExample(in); !strings.Contains(s, out) || strings.Contains(s, in) || !strings.Contains(s, "not a test result") {
			t.Errorf("%s: %s", in, s)
		}
	}
	for _, s := range []string{"(elapsedSeconds * 60).toInt()", "(deltaSeconds * rate).toInt()", "Math.floor(elapsedSeconds * 2 + remainder)", "elapsedSeconds * 10", "// (elapsedSeconds * 12).toInt()", `print("int(elapsedSeconds * 5)")`, "height // int(elapsedSec * 5)", "int(elapsedSeconds * 1.3)", "Math.floor(deltaMs * 4)", "# int(dt_sec * 1)", "int(3 + elapsedSec * 4)"} {
		if clockExample(s) != "" {
			t.Error(s)
		}
	}
}

func TestGameRemindersAreTransient(t *testing.T) {
	task := "Fes un joc Android"
	c := newCodeReview(task, agent.ModeCode, true)
	h := []llm.Message{{Role: "user", Content: task}, {Role: "tool", Content: "observed"}}
	raw, _ := json.Marshal(map[string]string{"path": "game.kt", "content": "fun move() {\n val step = (elapsedSeconds * 2).toInt()\n}"})
	edit := reviewTool("write", "success")
	edit.Call.Function.Arguments = string(raw)
	tap := deliveryTool("bash", "adb -s emulator-5599 shell input tap 37 81", "done")
	tap.DeviceInput = true
	check := func(clock, gesture bool) {
		t.Helper()
		p := c.prompt(h)
		note := p[1].Content
		if h[1].Content != "observed" || strings.Contains(p[0].Content, "Clock arithmetic") || strings.Contains(note, "5599") || strings.Contains(note, "Clock arithmetic") != clock || strings.Contains(note, "same shell call") != gesture {
			t.Fatal(note)
		}
	}
	c.observe(edit)
	c.observeResult(tap, "", "1")
	check(true, false)
	c.observe(edit)
	c.observeResult(tap, "", "0")
	check(false, true)
	c.observeResult(tap, "", "0")
	check(false, false)
	c = newCodeReview("Fes una web", agent.ModeCode, true)
	c.observe(edit)
	c.observeResult(tap, "", "0")
	check(false, false)
	c = newCodeReview(task, agent.ModeCode, true)
	c.observe(edit)
	c.steer("Ara només revisa la icona")
	check(false, false)
}

func TestGameObservationOnlyEditedSource(t *testing.T) {
	var g gameObservation
	s := "x = int(elapsedSec * 3)"
	g.timing(reviewArgs{Path: "doc.md", Content: s})
	if g.next != "" {
		t.Error("not code")
	}
	g.timing(reviewArgs{Path: "app.py", Edits: []struct{ New string }{{New: "pass"}, {New: s}}})
	if !g.clock || g.next == "" {
		t.Error("missing patch")
	}
}

func TestGameObservationUsesAuthorizedReadOnly(t *testing.T) {
	c := newCodeReview("Revisa i millora el joc", agent.ModeCode, true)
	read := reviewTool("read", "ERROR: int(elapsedSec * 5)")
	read.Call.Function.Arguments = `{"path":"game.py"}`
	c.observe(read)
	if c.play.clock {
		t.Error("error used as code")
	}
	read.Sortida = "15 | score += int(elapsedSec * 5)"
	c.observe(read)
	if !c.play.clock || !strings.Contains(c.play.next, "gives 50") {
		t.Error(c.play.next)
	}
}
