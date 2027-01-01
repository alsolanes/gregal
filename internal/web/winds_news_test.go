package web

import (
	"gregal/internal/agent"
	"gregal/internal/llm"
	"testing"
	"time"
)

func datedWatchResult(text, day string) exploracio {
	const url = "https://example.org/article"
	return exploracio{text: text + "\n" + day + " [font](" + url + ")", hist: []llm.Message{{Role: "tool", Name: "web_search", Content: agent.MarcaExtern("web_search", "1. Article\n   "+url+" · "+day+"\n   Detalls")}}}
}

func TestWindNewsDates(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 5, 0, 0, time.FixedZone("CET", 3600))
	good := datedWatchResult("Obre la línia.", "2026-12-31")
	if got := windWatchText(good, now); got != good.text {
		t.Fatal(got)
	}
	old := datedWatchResult("Obre la línia.", "2025-01-01")
	stale := exploracio{text: good.text, hist: old.hist}
	page := func(day string) llm.Message {
		return llm.Message{Role: "tool", Name: "web_fetch", Content: "# Article\nhttps://example.org/article · data " + day + " · 40 paraules\n\nNotícia"}
	}
	for name, r := range map[string]exploracio{
		"stale source":          stale,
		"old event":             {text: old.text, hist: good.hist},
		"future":                datedWatchResult("Demà", "2027-01-02"),
		"no date":               datedWatchResult("Obre la línia.", ""),
		"no evidence":           {text: good.text},
		"partial":               {text: good.text, hist: good.hist, parcial: true},
		"recap":                 {text: "Res de nou. " + good.text, hist: good.hist},
		"wrong article":         {text: good.text, hist: []llm.Message{{Role: "tool", Name: "web_search", Content: "1. Article\n   https://example.org/other · 2026-12-31\n   Detalls"}}},
		"fetch overrides index": {text: good.text, hist: append(good.hist, page("2020-01-01"))},
	} {
		if got := windWatchText(r, now); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	good.hist = []llm.Message{page("2027-01-01")}
	if windWatchText(good, now) == "" {
		t.Fatal("valid fetch")
	}
	r := responsabilitat{Log: []respAct{{Kind: "prepared", Result: good.text}}}
	if !r.reportedArticle(datedWatchResult("La línia ja funciona.", "2026-12-31").text) || r.reportedArticle(datedWatchResult("Un canvi.", "2027-01-01").text) {
		t.Fatal("article deduplication")
	}
}

func TestWindFollowExpiry(t *testing.T) {
	now := time.Now()
	n := followNews{Title: "Partit", When: now.Add(-time.Hour).Format(time.RFC3339), URL: "https://example.org/article"}
	if freshFollow("team", n, now) || freshFollow("other", n, now) {
		t.Fatal("past event")
	}
	n.News = true
	if !freshFollow("other", n, now) || freshFollow("other", n, now.Add(73*time.Hour)) {
		t.Fatal("expired news")
	}
}

func TestWindLatestLookup(t *testing.T) {
	for _, q := range []string{"Novetats del projecte?", "Novetats de la setmana?", "Latest news from 2021", "Sense internet, últimes notícies"} {
		if _, ok := windNewsTurn([]llm.Message{{Role: "user", Content: q}}); ok {
			t.Error(q)
		}
	}
	now := madridTime(time.Now())
	res := datedWatchResult("Un canvi.", now.Format(time.DateOnly))
	turn, ok := windNewsTurn(append([]llm.Message{{Role: "user", Content: "Últimes notícies del Barça"}, {Role: "assistant"}}, res.hist...))
	if !ok || !currentNewsVerified(turn, res.text, now) || currentNewsVerified(turn, "Ha guanyat.", now) {
		t.Fatal("news lookup")
	}
	if currentNewsVerified(datedWatchResult("Antic.", "2001-01-01").hist, res.text, now) {
		t.Fatal("accepted old news")
	}
}
