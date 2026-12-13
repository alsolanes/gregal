package web

import (
	"sort"
	"strings"
	"time"
	"unicode"
)

// Keep only aggregate topic scores in memory. Votes remain editable on the
// account's own Today cards. No conversation or browsing history is used.
func (s *Server) localScores(st localSettings, now time.Time) map[string]int {
	scores := map[string]int{}
	if !st.Learn {
		return scores
	}
	avuiMu.ReadLock()
	cards := loadAvui(s)
	avuiMu.ReadUnlock()
	cutoff := now.AddDate(0, 0, -30).Unix()
	for _, c := range cards {
		if c.Source != localSourceName || c.Created < cutoff || !localTopicKnown(c.Topic) {
			continue
		}
		switch c.Feedback {
		case "useful":
			scores[c.Topic]++
		case "notuseful":
			scores[c.Topic]--
		}
	}
	return scores
}

func localWords(v string) string {
	words := strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	return " " + strings.Join(words, " ") + " "
}

func localMatches(text, terms string) bool {
	for _, term := range strings.FieldsFunc(terms, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		if key := localWords(term); key != "  " && strings.Contains(text, key) {
			return true
		}
	}
	return false
}

func localPriority(item localItem, st localSettings, scores map[string]int) int {
	score := scores[item.Topic]
	if localMatches(localWords(item.Title+" "+item.Detail), st.Interests) {
		score += 100
	}
	return score
}

func localRank(items []localItem, st localSettings, scores map[string]int) []localItem {
	out := make([]localItem, 0, len(items))
	for _, it := range items {
		if !localMatches(localWords(it.Title+" "+it.Detail), st.Avoid) {
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return localPriority(out[i], st, scores) > localPriority(out[j], st, scores)
	})
	return localPick(out, st)
}

func localAlert(st localSettings, items []localItem, scores map[string]int, now time.Time, quiet bool) bool {
	if quiet || !st.Voice || len(items) == 0 {
		return false
	}
	if !st.Smart {
		return true
	}
	last := time.Unix(st.LastAlert, 0).In(now.Location())
	if last.Year() == now.Year() && last.YearDay() == now.YearDay() {
		return false
	}
	return localPriority(items[0], st, scores) > 0
}
