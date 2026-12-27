package web

import (
	"gregal/internal/companion"
	"gregal/internal/jobs"
	"strings"
	"testing"
)

func TestTradeWatchLifecycle(t *testing.T) {
	s := rutinaTestServer(t)
	w, err := s.winds.Save(companion.Wind{Name: "Cuina", Role: "Cuina", Specialty: "cooking"})
	if err != nil {
		t.Fatal(err)
	}
	wt := tradeKits["cooking"].Watches[0]
	activate := func(prompt string) RutinaInfo {
		t.Helper()
		var out struct{ Job RutinaInfo }
		if rutinaPost(t, s, "/api/winds/rutina", map[string]any{"trade": true, "wind": w.ID, "kind": "daily", "time": "09:00", "prompt": prompt}, &out) != 200 {
			t.Fatal("activation failed")
		}
		return out.Job
	}
	check := func(enabled bool) {
		t.Helper()
		watches := s.tradeProfile(w)["watches"].([]map[string]any)
		if watches[0]["enabled"] != enabled {
			t.Fatal(watches)
		}
	}
	check(false)
	r := activate(wt.PromptCA)
	check(true)
	if activate(wt.PromptEN).ID != r.ID {
		t.Fatal("duplicate")
	}
	j, ok := s.ownWindJob(r.ID)
	if !ok {
		t.Fatal("missing job")
	}
	j.Enabled = false
	j.Howto = "Preserve me"
	if _, err = s.jobs.Save(j); err != nil {
		t.Fatal(err)
	}
	check(false)
	if got := activate(wt.PromptEN); got.ID != r.ID || got.Howto != j.Howto || !got.Enabled {
		t.Fatal(got)
	}
	check(true)
	if err := s.jobs.Delete(r.ID); err != nil {
		t.Fatal(err)
	}
	check(false)
}
func TestTradeWatchLegacy(t *testing.T) {
	s := rutinaTestServer(t)
	wt := tradeKits["sports"].Watches[0]
	list := []jobs.Job{
		{ID: "rutina-1", Wind: "xaloc", Prompt: wt.PromptEN, Enabled: true, WindOwner: "other"},
		{ID: "rutina-2", Wind: "other", Prompt: wt.PromptEN, Enabled: true},
		{ID: "rutina-3", Wind: "xaloc", Prompt: wt.PromptCA, Enabled: false},
		{ID: "rutina-4", Wind: "xaloc", Prompt: wt.PromptEN, Enabled: true},
	}
	if j := s.tradeRoutine(list, "xaloc", wt); j.ID != "rutina-4" {
		t.Fatal(j)
	}
}
func TestExpertStateScopedToAccount(t *testing.T) {
	s := rutinaTestServer(t)
	s.goalDir = t.TempDir()
	e := s.engegaExpert("gregal", "Topic")
	if e == nil || s.engegaExpert("gregal", "Other") != nil {
		t.Fatal("duplicate study")
	}
	e.final(expertFaseError, "try again")
	if e.json()["error"] != "try again" {
		t.Fatal(e.json())
	}
	s.goalDir = t.TempDir()
	if s.expertDe("gregal") != nil {
		t.Fatal("state leaked")
	}
}
func TestExpertRetainsExamples(t *testing.T) {
	_, _, _, body, ok := extrauSkill("---\nnom: demo\ndescripcio: example\n---\nExample\n```go\nfmt.Println(1)\n```\n---END---")
	if !ok || !strings.Contains(body, "```go") {
		t.Fatal(body)
	}
}
