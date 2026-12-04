package web

import (
	"reflect"
	"strings"
	"testing"

	"gregal/internal/companion"
)

// Una suposició a la primera volta ja no es converteix en pregunta: la colla
// treballa i la suposició es guarda per al resultat.
func TestCrewSanitiseAssumedDoesNotForceAsk(t *testing.T) {
	members := []companion.Wind{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}
	st := &crewState{Task: "fes una web"}
	d := crewSanitiseDecision(crewDecision{
		Action:      "work",
		Assumed:     []string{"quatre persones"},
		Assignments: []crewAssignment{{Wind: "a", Part: "la pàgina", Files: []string{"index.html"}}},
	}, st, members)
	if d.Action != "work" {
		t.Fatalf("action = %q, want work", d.Action)
	}
	st.Assumed = crewMergeAssumed(st.Assumed, d.Assumed)
	st.Assumed = crewMergeAssumed(st.Assumed, []string{"Quatre persones", "pressupost lliure"})
	if want := []string{"quatre persones", "pressupost lliure"}; !reflect.DeepEqual(st.Assumed, want) {
		t.Fatalf("assumed = %v, want %v", st.Assumed, want)
	}
	msg := crewResultText(crewDecision{Conclusion: "Fet.", Assumed: st.Assumed}, nil, "", true)
	if !strings.Contains(msg, "Hem suposat") || !strings.Contains(msg, "pressupost lliure") {
		t.Fatalf("result does not list assumptions: %s", msg)
	}
}

// Les rutes mal escrites es reparen o es descarten; no fan fallar la volta.
func TestCrewSanitiseRepairsPaths(t *testing.T) {
	members := []companion.Wind{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	d := crewSanitiseDecision(crewDecision{Action: "work", Assignments: []crewAssignment{
		{Wind: "a", Part: "x", Files: []string{"./web/index.html", `web\app.js`, "/etc/passwd", "../fora.txt", "docs/"}},
		{Wind: "b", Part: "y", Files: []string{"web/index.html", "docs/guia.md", "css/site.css"}},
	}}, &crewState{}, members)
	if len(d.Assignments) != 2 {
		t.Fatalf("assignments = %d, want 2", len(d.Assignments))
	}
	if want := []string{"web/index.html", "web/app.js", "docs"}; !reflect.DeepEqual(d.Assignments[0].Files, want) {
		t.Fatalf("first files = %v, want %v", d.Assignments[0].Files, want)
	}
	if want := []string{"css/site.css"}; !reflect.DeepEqual(d.Assignments[1].Files, want) {
		t.Fatalf("second files = %v, want %v", d.Assignments[1].Files, want)
	}
}

// Una paraula com «rejected» dins el lliurable no és un rebuig de la revisió.
func TestCrewRejectedOnlyOnVerdictMarks(t *testing.T) {
	for answer, want := range map[string]bool{
		"The form shows 'request rejected' when the server says no.": false,
		"Estat: no aprovat encara pel client (text de la pàgina).":   false,
		"draft\n\nOutstanding review feedback:\nfix the button":      true,
		`{"approved": false, "feedback": "falta el títol"}`:          true,
	} {
		if got := crewRejected(answer); got != want {
			t.Errorf("crewRejected(%q) = %v, want %v", answer, got, want)
		}
	}
}

// L'estat per membre: el revisor no surt fins que comença, i qui no ha acabat
// quan es tanca la volta consta com a fallat.
func TestCrewJobAgentsPerMember(t *testing.T) {
	flow := crewRoundFlow([]crewAssignment{{Wind: "a", Part: "pàgina", Files: []string{"index.html"}}},
		[]companion.Wind{{ID: "a", Name: "Xaloc"}, {ID: "b", Name: "Mestral"}},
		func(companion.Wind, bool) string { return "" }, true)
	job := &crewJob{}
	job.setAgents(crewFlowAgents(flow, true))
	if shown, _ := job.agentsShown(); len(shown) != 0 {
		t.Fatalf("nobody has started yet, shown = %v", shown)
	}
	job.agentState("build-1", "working")
	shown, v1 := job.agentsShown()
	if len(shown) != 1 || shown[0].Label != "Xaloc" || shown[0].DescCa != "index.html" || shown[0].State != "working" {
		t.Fatalf("builder row = %+v", shown)
	}
	job.agentState("build-1", "done")
	job.agentState("review", "working")
	job.settleAgents()
	shown, v2 := job.agentsShown()
	if len(shown) != 2 || shown[0].State != "done" || shown[1].Label != "Mestral" || shown[1].State != "failed" {
		t.Fatalf("after settle = %+v", shown)
	}
	if v2 == v1 {
		t.Fatal("version must change so the stream re-emits")
	}
	var none *crewJob
	none.setAgents(nil)
	none.agentState("x", "done")
	none.settleAgents()
}
