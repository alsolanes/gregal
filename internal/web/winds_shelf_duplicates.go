package web

import (
	"regexp"
	"strings"
	"time"
)

// Similarity selects comparison material only. Never remove by similarity alone.
var shelfWord = regexp.MustCompile(`[\p{L}\p{N}]+`)
var shelfDetail = regexp.MustCompile(`https?://[^\s]+|\[[^\]]+\]|[-+−]?\d+(?:[.,:/-]\d+)*%?`)

func shelfTerms(text string) map[string]bool {
	terms := map[string]bool{}
	for _, w := range shelfWord.FindAllString(foldText(text), -1) {
		if len(w) >= 4 {
			terms[w] = true
		}
	}
	return terms
}
func shelfOverlap(a, b map[string]bool) int {
	hits := 0
	for w := range a {
		if b[w] {
			hits++
		}
	}
	if hits < 2 {
		return 0
	}
	return 200 * hits / (len(a) + len(b))
}

// Cluster related bullets before the model's twelve-note batch boundary.
func groupShelfNotes(notes []shelfNote) {
	terms := make([]map[string]bool, len(notes))
	for i, n := range notes {
		if plainShelfBullet(n) {
			terms[i] = shelfTerms(n.Text)
		}
	}
	for i := 1; i < len(notes); i++ {
		if len(terms[i-1]) == 0 {
			continue
		}
		best, score := i, 34
		for j := i; j < len(notes); j++ {
			if v := shelfOverlap(terms[i-1], terms[j]); v > score {
				best, score = j, v
			}
		}
		if best != i {
			n, t := notes[best], terms[best]
			copy(notes[i+1:best+1], notes[i:best])
			copy(terms[i+1:best+1], terms[i:best])
			notes[i], terms[i] = n, t
		}
	}
}

type shelfReference struct{ ID, Text string }

// Previously reviewed notes are read-only context, never additional verdicts.
func (s *Server) shelfReferences(id string, items []shelfNote, now time.Time) []shelfReference {
	var queries []map[string]bool
	seen := map[string]bool{}
	for _, n := range items {
		seen[n.ID] = true
		if plainShelfBullet(n) {
			queries = append(queries, shelfTerms(n.Text))
		}
	}
	if len(queries) == 0 {
		return nil
	}
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	b, err := s.readShelf(id, now)
	if err != nil {
		return nil
	}
	var out []shelfReference
	for _, q := range queries {
		best := shelfReference{}
		score := 34
		for _, n := range b.Notes {
			if seen[n.ID] || n.Pinned || n.Kind != "stable" || !plainShelfBullet(n) {
				continue
			}
			if v := shelfOverlap(q, shelfTerms(n.Text)); v > score {
				best, score = shelfReference{n.ID, n.Text}, v
			}
		}
		if best.ID != "" {
			out = append(out, best)
			seen[best.ID] = true
		}
		if len(out) == 6 {
			break
		}
	}
	return out
}

func shelfDuplicate(n, keep shelfNote) bool {
	if n.ID == keep.ID || !plainShelfBullet(n) || !plainShelfBullet(keep) || keep.Pinned {
		return false
	}
	if keep.Kind != "stable" && keep.Kind != "pending" {
		return false
	}
	if keep.Kind == "pending" && !strings.HasPrefix(keep.Text, n.Text+" ") {
		return false
	}
	a, b := foldText(n.Text), foldText(keep.Text)
	for _, neg := range []string{"no", "mai", "sense", "not", "never", "without", "sin", "nunca"} {
		if strings.Contains(" "+a+" ", " "+neg+" ") != strings.Contains(" "+b+" ", " "+neg+" ") {
			return false
		}
	}
	details := map[string]int{}
	for _, x := range shelfDetail.FindAllString(keep.Text, -1) {
		details[x]++
	}
	for _, x := range shelfDetail.FindAllString(n.Text, -1) {
		details[x]--
		if details[x] < 0 {
			return false
		}
	}
	return strings.HasPrefix(keep.Text, n.Text+" ") || shelfOverlap(shelfTerms(a), shelfTerms(b)) >= 45
}
