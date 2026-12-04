package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/team"
)

func TestCrewPrepareRoundDropsDirsAndMixedOwnership(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := crewPrepareRound(dir, []crewAssignment{
		{Wind: "a", Part: "pàgina", Files: []string{"web", "web/index.html"}},
		{Wind: "b", Part: "estils", Files: []string{"estils.css"}},
	})
	if len(got[0].Files) != 1 || got[0].Files[0] != "web/index.html" {
		t.Fatalf("the directory must be dropped: %v", got[0].Files)
	}
	// Un membre amb fitxers i un altre sense: tothom a la carpeta compartida.
	got = crewPrepareRound(dir, []crewAssignment{
		{Wind: "a", Part: "pàgina", Files: []string{"web/index.html"}},
		{Wind: "b", Part: "textos"},
	})
	if len(got[0].Files) != 0 || len(got[1].Files) != 0 || !strings.Contains(got[0].Part, "web/index.html") {
		t.Fatalf("mixed round must run shared and keep the guidance: %+v", got)
	}
}

func TestCrewAutoCheckFindsMissingLinksAndBadJSON(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("site/index.html", `<link rel="stylesheet" href="estils.css"><script src="app.js"></script>
<a href="https://example.com">x</a><a href="mailto:a@b.c">m</a><a href="#top">t</a><img src="img/logo.png">`)
	write("site/app.js", "")
	write("dades.json", `{"a": 1,}`)
	got := strings.Join(crewAutoCheck(dir, []string{"site/index.html", "dades.json"}), "\n")
	for _, want := range []string{"links estils.css", "links img/logo.png", "dades.json is not valid JSON"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "app.js") || strings.Contains(got, "example.com") || strings.Contains(got, "mailto") {
		t.Errorf("false positive in:\n%s", got)
	}
}

func TestCrewReviewerSeesPartsAndBefore(t *testing.T) {
	assign := []crewAssignment{{Wind: "a", Part: "fes la pàgina", Files: []string{"index.html"}}}
	flow := crewRoundFlow(assign, []companion.Wind{{ID: "a", Name: "Xaloc"}, {ID: "b", Name: "Mestral"}},
		func(companion.Wind, bool) string { return "" }, true)
	crewReviewerBefore(&flow, assign, "\n--- index.html: did not exist before this round (new file)\n")
	var review team.FlowNode
	for _, n := range flow.Nodes {
		if n.Role == "reviewer" {
			review = n
		}
	}
	for _, want := range []string{"Xaloc: fes la pàgina", "[files: index.html]", "did not exist before"} {
		if !strings.Contains(review.Instruction, want) {
			t.Errorf("reviewer instruction lacks %q:\n%s", want, review.Instruction)
		}
	}
	if got := crewOpenFeedback("draft\n\nOutstanding review feedback:\n- falta el CSS"); got != "- falta el CSS" {
		t.Errorf("open feedback = %q", got)
	}
}

func TestRotllanaLabelledMarksOtherSpeakers(t *testing.T) {
	conv := []llm.Message{
		{Role: "user", Content: "hola"},
		{Role: "assistant", Content: "sóc jo", SpeakerID: "a", SpeakerName: "Xaloc"},
		{Role: "assistant", Content: "i jo", SpeakerID: "b", SpeakerName: "Mestral"},
	}
	got := rotllanaLabelled(conv, companion.Wind{ID: "a", Name: "Xaloc"})
	if got[1].Content != "sóc jo" || got[2].Content != "Mestral: i jo" || conv[2].Content != "i jo" {
		t.Fatalf("labelled = %+v (original %+v)", got, conv)
	}
}
