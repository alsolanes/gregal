package web

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// A model can reserve space for a programme and forget to return its entries.
// Recover explicit time-first lists verbatim. Ambiguous prose and ranges
// stay with the ordinary review path. Never synthesize missing activities.
var (
	agendaTime      = regexp.MustCompile(`(?i)(?:^|[^\pL\d])((?:[01]?\d|2[0-3])(?:[.:][0-5]\d[ \t]*h\b|:[0-5]\d\b|[ \t]*h\b))`)
	agendaSeparator = regexp.MustCompile(`(?i)(?:\s*(?:[,;\n•]|\s+(?:i|y|and)))\s*$`)
	agendaSentence  = regexp.MustCompile(`[.;!?\n](?:\s|$)`)
	agendaLabel     = regexp.MustCompile(`^[\pL\pN«“"‘']`)
	agendaRange     = regexp.MustCompile(`(?i)^(?:a|al|fins|hasta|to|until|i|y|and)\s*$`)
)

func agendaItems(brief string) []string {
	matches := agendaTime.FindAllStringSubmatchIndex(brief, 13)
	if len(matches) < 2 || len(matches) > 12 {
		return nil
	}
	items := make([]string, 0, len(matches))
	for i, m := range matches {
		last := len(brief)
		if i+1 < len(matches) {
			last = matches[i+1][2]
		}
		label := brief[m[3]:last]
		if i+1 < len(matches) {
			if !agendaSeparator.MatchString(label) {
				return nil
			}
			label = agendaSeparator.ReplaceAllString(label, "")
		}
		label = strings.TrimSpace(label)
		if cut := agendaSentence.FindStringIndex(label); cut != nil {
			label = label[:cut[0]]
		}
		label = strings.TrimSpace(strings.TrimLeft(label, "–—-:· "))
		if !agendaLabel.MatchString(label) || agendaRange.MatchString(label) || strings.ContainsAny(label, "|\n") || utf8.RuneCountInString(label) > 96 {
			return nil
		}
		items = append(items, label+" | "+brief[m[2]:m[3]])
	}
	return items
}

func (p *posterPlan) keepAgenda(brief string) {
	items := agendaItems(brief)
	if len(items) == 0 {
		return
	}
	// A full event description in another field should not be printed twice.
	printed := strings.ToLower(p.Title + "\n" + p.Eyebrow + "\n" + p.Subtitle + "\n" + p.Detail)
	for _, item := range items {
		label, _, _ := strings.Cut(item, " | ")
		if strings.Contains(printed, strings.ToLower(label)) {
			return
		}
	}
	p.Items = items
}
