package agent

import (
	"gregal/internal/llm"
	"regexp"
	"strings"
	"time"
)

var (
	citedURL    = regexp.MustCompile(`https?://(?:[^\s<>\x22\x60\]()]+|\([^()\s]*\))+`)
	searchEntry = regexp.MustCompile(`(?m)^\d+\. ([^\n]*)\n   (https?://\S+)[^\n]*(?:\n   ([^\n]*))?`)
	fetchedPage = regexp.MustCompile(`(?m)^(?:# ([^\n]*)\n)?(https?://\S+) · [^\n]*\n\n`)
)

func usableWebResult(body string) bool {
	return !notExecuted(body) && !strings.HasPrefix(body, "ERROR:") && !strings.HasPrefix(body, "NOT RUN")
}

// DatedWebCitations returns the publication day for each cited URL, or
// an empty day for unverified links. Never take dates from query strings,
// snippets, or generated text. Prefer page metadata over search indexing.
func DatedWebCitations(turn []llm.Message, answer string) map[string]string {
	dates := make(map[string]string)
	for _, raw := range citedURL.FindAllString(answer, -1) {
		dates[strings.TrimRight(raw, ".,;:")] = ""
	}
	for _, m := range turn {
		if m.Role != "tool" || (m.Name != "web_search" && m.Name != "web_fetch") {
			continue
		}
		body := SenseMarcaExterna(m.Content)
		if !usableWebResult(body) {
			continue
		}
		record := func(url, meta string, fetched bool) {
			prev, cited := dates[url]
			if !cited || (!fetched && prev != "") {
				return
			}
			day, _, _ := strings.Cut(meta, " · ")
			if _, err := time.Parse(time.DateOnly, day); err == nil {
				dates[url] = day
			}
		}
		if m.Name == "web_search" {
			for _, hit := range searchEntry.FindAllStringSubmatch(body, -1) {
				_, rest, _ := strings.Cut(hit[0], "\n   "+hit[2]+" · ")
				meta, _, _ := strings.Cut(rest, "\n")
				record(hit[2], meta, false)
			}
		} else if page := fetchedPage.FindStringSubmatch(body); page != nil {
			_, meta, _ := strings.Cut(page[0], page[2]+" · data ")
			record(page[2], meta, true)
		}
	}
	return dates
}
