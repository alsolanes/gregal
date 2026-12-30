package agent

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestVisualRequiresCapturedResult(t *testing.T) {
	for _, test := range []struct {
		name, out string
		imgs      []string
	}{
		{"error", "ERROR: no browser", nil},
		{"error with image", "ERROR: permission", []string{"old"}},
		{"missing image", "capture requested", nil},
		{"denial", "TOOL BLOCKED", nil},
		{"valid", "page", []string{"page"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			turn := NouTorn(OpcionsTorn{Mode: ModeCode, Tasca: "Millora la pàgina"})
			turn.RepExecucions([]Execucio{{Call: cridaVis("edit", `{"path":"front.css"}`), Sortida: "edit OK"}})
			turn.RepExecucions([]Execucio{{Call: cridaVis("screenshot", `{"target":"page"}`), Sortida: test.out, Imatges: test.imgs}})
			turn.RepCompactacio(RoomResult{Hist: []llm.Message{{Role: "user", Content: "compact"}}})
			turn.RepPas("Final", nil, nil)
			if turn.Acabat() != (test.name == "valid") {
				t.Fatal("unconfirmed capture or lost after compression")
			}
		})
	}
	var v visualReview
	v.observe(Execucio{Call: cridaVis("edit", `{"path":"index.html"}`), Sortida: "ERROR: edit failed"})
	if len(v.pending) != 0 {
		t.Fatal("failed write caused review")
	}
}

func TestGameReviewScopedAndRetained(t *testing.T) {
	for _, tc := range []struct {
		task, mode       string
		restricted, want bool
	}{
		{"Vull joc final v1 d'això. Crea un prototip jugable.", ModeCode, false, true},
		{"Fes la pantalla de creació de personatge", ModeAutonomous, false, true},
		{"Build a playable 3D game", ModeCode, false, true},
		{"Repara el juego", ModeDebug, false, true},
		{"Explain a game", ModeCode, true, false},
		{"Improve the time display", ModeCode, false, false},
		{"Afegeix un camp\n\n[fitxers actuals: /jocs/]", ModeCode, false, false},
	} {
		turn := NouTorn(OpcionsTorn{Mode: tc.mode, Tasca: tc.task, SenseCaptura: tc.restricted, SysPrompt: func() string { return "rules" }})
		has := func() bool { return strings.Contains(turn.histAmbSys()[0].Content, gameBrief) }
		if has() != tc.want {
			t.Error(tc.task)
		}
		turn.RepCompactacio(RoomResult{Hist: []llm.Message{{Role: "user", Content: "a later summary"}}})
		if has() != tc.want {
			t.Errorf("rules lost: %s", tc.task)
		}
	}
}

func TestGameReviewChecksActualPlayerPath(t *testing.T) {
	v := visualReview{game: true}
	js := Execucio{Call: cridaVis("write", `{"path":"game.js"}`), Sortida: "ok"}
	shot := Execucio{Call: cridaVis("screenshot", `{"target":"page","url":"http://127.0.0.1:8080/test.html?x=1"}`), Sortida: "PASS", Imatges: []string{"image"}}
	v.observe(js)
	v.observe(Execucio{Call: cridaVis("read_image", `{"path":"asset.png"}`), Imatges: []string{"image"}})
	v.observe(shot)
	if !strings.Contains(v.gap(), "self-test") || v.viewed || v.input {
		t.Fatal("accepted test page or detached asset")
	}
	shot.Call = cridaVis("screenshot", `{"target":"page","path":"index.html"}`)
	v.observe(shot)
	if v.gap() == "" || !v.viewed {
		t.Fatal("static page is not gameplay")
	}
	action := cridaVis("browser", `{"action":"batch","steps":[{"action":"click","target":"Play"},{"action":"screenshot"}]}`)
	v.observe(Execucio{Call: action, Sortida: "ERROR: no browser"})
	if v.gap() == "" {
		t.Fatal("failed interaction passed")
	}
	v.observe(Execucio{Call: action, Sortida: "clicked", Imatges: []string{"screen"}})
	if v.gap() != "" || len(v.pending) > 0 {
		t.Fatalf("actual control check not recognized: %+v", v)
	}
	v.observe(js)
	if v.gap() == "" || v.viewed || v.input {
		t.Fatal("reused evidence after changing gameplay")
	}
}

func TestGameReviewBeforeDelivery(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: ModeCode, Tasca: "Fes un joc 3D per a mòbil i envia'm el ZIP"})
	zip := cridaVis("send_file", `{"path":"release.zip"}`)
	pub := cridaVis("publish", `{"dir":"game","name":"game","visibility":"private","preview":true}`)
	if isGameDelivery(cridaVis("send_file", `{"path":"reference.png"}`)) {
		t.Fatal("an unrelated file should pass")
	}
	turn.RepExecucions([]Execucio{{Call: cridaVis("edit", `{"path":"index.html"}`), Sortida: "ok"}})
	turn.RepPas("", []llm.ToolCall{pub, zip}, nil)
	if len(turn.perExecutar) != 0 || len(turn.pendents) > 0 {
		t.Fatal("shipped before verification")
	}
	for _, m := range turn.Hist[len(turn.Hist)-2:] {
		if m.Role != "tool" || !strings.HasPrefix(m.Content, "DEFERRED:") || !strings.Contains(m.Content, "without teleporting") {
			t.Fatal(m.Content)
		}
	}
	// The reminder does not grant authorization or permanently block the user.
	turn.RepPas("", []llm.ToolCall{pub}, nil)
	if len(turn.perExecutar)+len(turn.pendents) != 1 {
		t.Fatal("delivery did not return to the policy")
	}
}

func TestGameReviewIgnoresTestPageInput(t *testing.T) {
	v := visualReview{game: true, changed: true}
	input := func(args string) {
		v.observe(Execucio{Call: cridaVis("browser", args), Sortida: "ok", Imatges: []string{"page"}})
	}
	input(`{"action":"batch","steps":[{"action":"open","url":"http://localhost/test.html"},{"action":"click","target":"Simulate"},{"action":"screenshot"}]}`)
	input(`{"action":"click","target":"Run again"}`)
	if v.gap() == "" || !v.selfTest || v.input || v.viewed {
		t.Fatal("self-test interaction counted as gameplay")
	}
	input(`{"action":"open","url":"http://localhost/index.html"}`)
	input(`{"action":"click","target":"Play"}`)
	if v.gap() != "" {
		t.Fatal(v.gap())
	}
}

func TestGameReviewSameBatch(t *testing.T) {
	for _, checked := range []bool{false, true} {
		v := visualReview{game: true, changed: checked, input: checked, viewed: checked}
		edit := cridaVis("edit", `{"path":"game.js"}`)
		zip := cridaVis("send_file", `{"path":"release.zip"}`)
		if v.deliveryGap([]llm.ToolCall{zip, edit}) == "" {
			t.Fatal("simultaneous delivery accepted")
		}
		if len(v.pending) != 0 || v.changed != checked || v.gap() != "" {
			t.Fatal("speculative edit changed evidence")
		}
		if v.deliveryGap([]llm.ToolCall{zip, cridaVis("edit", `{"path":"README.md"}`)}) != "" {
			t.Fatal("unrelated change deferred delivery")
		}
	}
}

func TestGameReviewFinalOneChance(t *testing.T) {
	turn := NouTorn(OpcionsTorn{Mode: ModeCode, Tasca: "Fes un joc"})
	turn.RepExecucions([]Execucio{{Call: cridaVis("edit", `{"path":"game.js"}`), Sortida: "ok"}, {Call: cridaVis("screenshot", `{"target":"page","path":"qa.html"}`), Sortida: "PASS", Imatges: []string{"PASS"}}})
	if !strings.Contains(turn.finalPrompt(), "No direct browser input") {
		t.Fatal("no evidence in forced synthesis")
	}
	turn.RepPas("Fet", nil, nil)
	last := turn.Hist[len(turn.Hist)-1]
	if turn.Acabat() || !EsGuiaInterna(last.Content) || !strings.Contains(last.Content, "self-test") {
		t.Fatalf("accepted self-report: %+v", last)
	}
	turn.RepPas("És una versió provisional. El recorregut tàctil queda pendent.", nil, nil)
	if !turn.Acabat() {
		t.Fatal("no exit after explicit limitation")
	}
}

func TestGameReviewUnfinishedAfterInput(t *testing.T) {
	v := visualReview{game: true, changed: true, viewed: true, input: true}
	r := Execucio{Call: cridaVis("screenshot", `{"target":"page","path":"qa.html"}`), Sortida: "page · title «Provant…»\n- Self-test unfinished or failed.", Imatges: []string{"test"}}
	v.observe(r)
	if !strings.Contains(v.gap(), "still running") {
		t.Fatal("input cleared a failed test")
	}
	r.Sortida = "page · title «PASS»"
	v.observe(r)
	if v.gap() != "" {
		t.Fatal(v.gap())
	}
}

func TestGameReviewMissingAssetsInvalidatePlay(t *testing.T) {
	v := visualReview{game: true, changed: true, viewed: true, input: true}
	r := Execucio{Call: cridaVis("screenshot", `{"target":"page","path":"test.html"}`), Sortida: "page · title «PASS»\n- Failed local assets: GLB 404", Imatges: []string{"test"}}
	v.observe(r)
	if !strings.Contains(v.gap(), "missing assets") || v.input || v.viewed {
		t.Fatal("fallback counted as playable")
	}
	r.Sortida = "page · title «PASS»"
	v.observe(r)
	if v.gap() == "" {
		t.Fatal("self-test alone cleared missing assets")
	}
	v.observe(Execucio{Call: cridaVis("browser", `{"action":"tap","target":"Play"}`), Sortida: "ok", Imatges: []string{"play"}})
	if v.gap() != "" {
		t.Fatal(v.gap())
	}
}
