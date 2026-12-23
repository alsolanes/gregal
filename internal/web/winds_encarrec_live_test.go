package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestEncarrecProgressCountsNewCommandsNotRepeats(t *testing.T) {
	prior := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("1", "bash", `{"command":"./gradlew  assembleDebug"}`)}}}
	cases := []struct {
		name  string
		fresh []llm.Message
		want  bool
	}{
		{"same command again", []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("2", "bash", `{"command":"./gradlew assembleDebug"}`)}}}, false},
		{"only reads", []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("3", "read", `{"path":"a.kt"}`)}}}, false},
		{"a new command", []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("4", "bash", `{"command":"./gradlew test"}`)}}}, true},
		{"an edit", []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{encTC("5", "edit", `{"path":"a.kt"}`)}}}, true},
	}
	for _, c := range cases {
		if encarrecProgress(prior, c.fresh) {
			t.Fatalf("missing result: %s", c.name)
		}
		call := c.fresh[0].ToolCalls[0]
		for _, output := range []string{"ERROR: failed", "NOT RUN"} {
			if encarrecProgress(prior, append(c.fresh, llm.Message{Role: "tool", ToolCallID: call.ID, Content: output})) {
				t.Fatalf("false progress: %s", output)
			}
		}
		c.fresh = append(c.fresh, llm.Message{Role: "tool", ToolCallID: call.ID, Content: "ok"})
		if got := encarrecProgress(prior, c.fresh); got != c.want {
			t.Errorf("%s: progrés %v, volia %v", c.name, got, c.want)
		}
	}
}

func TestEncarrecLiveTracksStepsNowAndTrace(t *testing.T) {
	l := &encarrecLive{}
	gen := l.startLeg(10)
	l.emit("activity", `{"phase":"model","step":1}`)
	l.emit("trace", `{"kind":"thinking","step":1,"text":"primer "}`)
	l.emit("trace", `{"kind":"thinking","step":1,"text":"miro el build"}`)
	l.emit("trace", `{"kind":"tool","step":1,"id":"t1","tool":"bash","args":"{\"command\":\"./gradlew   assembleDebug\"}"}`)
	st := l.state()
	if !st.ok || st.steps != 1 || st.nowTool != "bash" || st.now != "./gradlew assembleDebug" {
		t.Fatalf("estat viu: %+v", st)
	}
	events, seq, _ := l.since(0)
	if len(events) != 2 || events[0].Kind != "thinking" || events[0].Text != "primer miro el build" || events[0].Step != 11 {
		t.Fatalf("el raonament d'un pas va junt i el pas compta els desats: %+v", events)
	}
	l.emit("trace", `{"kind":"tool_result","step":1,"id":"t1","tool":"bash","ok":true,"result":"BUILD SUCCESSFUL"}`)
	l.emit("activity", `{"phase":"tool_done","tool":"bash"}`)
	if more, _, _ := l.since(seq); len(more) != 1 || more[0].Result != "BUILD SUCCESSFUL" {
		t.Fatalf("només el que és nou: %+v", more)
	}
	if st := l.state(); st.nowTool != "" {
		t.Fatalf("acabada l'eina, pensa: %+v", st)
	}
	// El torn en directe acaba després que comenci el de fons: no l'atura.
	l.endLeg(gen - 1)
	if !l.state().ok {
		t.Fatal("un tram vell no tanca el que corre")
	}
	l.endLeg(gen)
	if l.state().ok {
		t.Fatal("tram tancat")
	}
}

func TestEncarrecStuckIsNudgedBeforeGivingUp(t *testing.T) {
	shortEncarrec(t)
	encarrecStuckLegs = 2
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	windChat(t, s, "Fes-me una app SEMPRE")
	rec := waitEncarrec(t, s, true)
	if rec.State != encBlocked || rec.Reason != "stuck" || !rec.Nudged {
		t.Fatalf("abans de rendir-se li demana un altre enfocament: %+v", rec)
	}
	nudged := false
	for _, m := range rec.Hist {
		nudged = nudged || (m.Role == "user" && strings.Contains(m.Content, "take a different approach"))
	}
	if !nudged {
		t.Fatal("el model ha de rebre la petició de canviar d'enfocament")
	}
}

func TestEncarrecTraceIsServedToItsOwner(t *testing.T) {
	shortEncarrec(t)
	encarrecStuckLegs = 2
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	windChat(t, s, "Fes-me una app SEMPRE")
	rec := waitEncarrec(t, s, true)

	w := httptest.NewRecorder()
	s.handleWindEncarrecTrace(w, httptest.NewRequest("GET", "/api/winds/encarrecs/trace?id="+rec.ID, nil))
	var out struct {
		Seq    int `json:"seq"`
		Events []struct {
			Seq  int    `json:"seq"`
			Kind string `json:"kind"`
			Tool string `json:"tool"`
			Args string `json:"args"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	tools := 0
	for _, e := range out.Events {
		if e.Kind == "tool" && e.Tool == "read" && strings.Contains(e.Args, "fitxer-") {
			tools++
		}
	}
	if tools < 2 || out.Seq == 0 {
		t.Fatalf("el rastre dels trams de fons ha de tenir les crides: %s", w.Body)
	}

	list := httptest.NewRecorder()
	s.handleWindEncarrecs(list, httptest.NewRequest("GET", "/api/winds/encarrecs?wind=xaloc", nil))
	if !strings.Contains(list.Body.String(), `"trace":true`) {
		t.Fatalf("la llista diu que hi ha rastre: %s", list.Body)
	}

	missing := httptest.NewRecorder()
	s.handleWindEncarrecTrace(missing, httptest.NewRequest("GET", "/api/winds/encarrecs/trace?id=enc-no-hi-es", nil))
	if missing.Code != 404 {
		t.Fatalf("un encàrrec que no és teu o no existeix: %d", missing.Code)
	}
}

// Reprendre posa els passos del registre a zero, però el rastre continua: els
// números de pas no tornen a començar (els clients ajunten el raonament d'un
// mateix pas).
func TestEncarrecTraceStepsKeepGrowingAfterResume(t *testing.T) {
	l := &encarrecLive{}
	g := l.startLeg(0)
	l.emit("trace", `{"kind":"thinking","step":1,"text":"primer"}`)
	l.emit("trace", `{"kind":"thinking","step":2,"text":"segon"}`)
	l.endLeg(g)
	l.startLeg(0) // reprès: el registre torna a comptar des de zero
	l.emit("trace", `{"kind":"thinking","step":1,"text":"tercer"}`)
	ev, _, _ := l.since(0)
	if len(ev) != 3 || ev[2].Step != 3 || ev[2].Text != "tercer" || ev[0].Text != "primer" {
		t.Fatalf("el tram reprès ha de seguir la numeració: %+v", ev)
	}
}
