package skills

import (
	"fmt"
	"golang.org/x/text/unicode/norm"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func words(s string) string {
	return strings.Join(strings.FieldsFunc(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s)), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

func ProductGuides() []Skill {
	var guides []Skill
	for _, s := range Integrades() {
		if strings.HasPrefix(s.Nom, "gregal-") {
			guides = append(guides, s)
		}
	}
	return guides
}

// Only the bundled, trusted text may be inserted into the system message.
func ProductBrief(msg string) string { return productBrief(msg, false) }

// ChatProductBrief advertises matching guides by name on ambiguous matches.
// Include the most specific matching guide when it fits. The entire
// guide remains available via the skill tool, never a partial excerpt.
func ChatProductBrief(msg string) string { return productBrief(msg, true) }

const ProductHelpRule = "GREGAL PRODUCT HELP. Distinguish built-in services from chat winds. Use these facts for questions about Gregal. Verify account state separately. Search skill(action=search,name=keywords) before denying a feature. Do not send private questions to the web."

func matchingProductGuides(q string, compact, hasName bool) ([]Skill, map[string]int) {
	var matches []Skill
	score := map[string]int{}
	for _, s := range ProductGuides() {
		for _, a := range strings.Split(s.Descripcio, "|") {
			phrase := words(a)
			// Single triggers like "respon" and "correcció" frequently occur
			// in unrelated requests. Keep specific phrases and explicit help.
			if compact && (phrase == "respon" || !hasName && !strings.Contains(phrase, " ")) {
				continue
			}
			if phrase != "" && strings.Contains(q, " "+phrase+" ") {
				score[s.Nom] = max(score[s.Nom], len(phrase))
			}
		}
		if score[s.Nom] > 0 {
			matches = append(matches, s)
		}
	}
	if compact {
		sort.SliceStable(matches, func(i, j int) bool { return score[matches[i].Nom] > score[matches[j].Nom] })
	}
	return matches, score
}

func productBrief(msg string, compact bool) string {
	q := " " + words(msg) + " "
	hasName := strings.Contains(q, " gregal ")
	matches, score := matchingProductGuides(q, compact, hasName)
	if len(matches) == 0 && !hasName {
		return ""
	}
	var b strings.Builder
	if !compact {
		b.WriteString("\n\n" + ProductHelpRule + "\n")
	}
	for i, s := range matches {
		if i == 3 {
			break
		}
		if compact && i > 0 && score[s.Nom] < score[matches[0].Nom] {
			break
		}
		if compact && (i > 0 || len(s.Cos) > 2600 || !hasName) {
			fmt.Fprintf(&b, "Open skill(name=%q) if relevant.\n", s.Nom)
		} else {
			fmt.Fprintf(&b, "%s: %s\n", s.Nom, s.Cos)
		}
	}
	return b.String()
}

func Search(cat []Skill, query string) string {
	return RankedSearch(cat, query, nil, nil, 8)
}

// RankedSearch keeps the lexical fallback even if the configured embedding
// service is unavailable. Quality can reorder matches but never creates one.
func RankedSearch(cat []Skill, query string, quality, semantic map[string]int, limit int) string {
	terms := strings.Fields(words(query))
	if len(terms) > 12 {
		terms = terms[:12]
	}
	type hit struct {
		Skill
		score int
	}
	var hits []hit
	for _, s := range cat {
		if !Habilitada(s.Nom) {
			continue
		}
		title, desc, body := words(s.Nom+" "+s.Titol+" "+s.SearchTerms), words(s.Descripcio), words(s.Cos)
		score := semantic[s.Nom]
		if words(query) == words(s.Nom) {
			score += 1000
		}
		for _, t := range terms {
			switch {
			case strings.Contains(title, t):
				score += 8
			case strings.Contains(desc, t):
				score += 4
			case strings.Contains(body, t):
				score++
			}
		}
		if score > 0 {
			hits = append(hits, hit{s, score + quality[s.Nom]})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if len(hits) == 0 {
		return "No matching skills."
	}
	var b strings.Builder
	for i, h := range hits {
		if i == limit {
			break
		}
		fmt.Fprintf(&b, "- %.120s: %.240s\n", h.Nom, h.Descripcio)
	}
	return b.String()
}

// Bound the index independently of the model's tokenizer.
func indexBudget() int {
	budget := 4000
	if n, err := strconv.Atoi(os.Getenv("GREGAL_SKILL_INDEX_CHARS")); err == nil && n >= 512 && n <= 32000 {
		budget = n
	}
	return budget
}

func Index(cat []Skill) string { return WindIndex(cat, nil) }

// WindIndex puts a wind's own procedures first, then local and curated
// skills. Product guides have a separate, query-specific ProductBrief. Adding
// new guides must not evict working procedures from the shared budget.
func WindIndex(cat []Skill, own map[string]bool) string {
	budget := indexBudget()
	const header = "SKILLS: open with skill(name). Search all enabled skills with skill(action=search,name=keywords) before guessing. Save reusable procedures with skill(action=save).\n"
	var b strings.Builder
	remaining := budget - len(header) - 48
	omitted := 0
	var groups [4][]Skill
	for _, s := range cat {
		if !Habilitada(s.Nom) {
			continue
		}
		i := 1
		switch {
		case own[s.Nom]:
			i = 0
		case EsCurada(s.Nom):
			i = 2
		case s.Font == "integrada":
			i = 3
		}
		groups[i] = append(groups[i], s)
	}
	reserve := 0
	for _, s := range groups[0] {
		reserve += len([]rune(s.Nom)) + 3
	}
	if reserve > remaining {
		reserve = 0
	}
	for _, group := range groups {
		for _, s := range group {
			line := fmt.Sprintf("- %s: %.100s\n", s.Nom, strings.Join(strings.Fields(s.Descripcio), " "))
			if EsCurada(s.Nom) {
				line = fmt.Sprintf("- %s: %s\n", s.Nom, s.Descripcio)
			}
			n := len([]rune(line))
			if reserve > 0 {
				reserve -= len([]rune(s.Nom)) + 3
			}
			if n > remaining-reserve {
				line = "- " + s.Nom + "\n"
				n = len([]rune(line))
			}
			if n > remaining {
				omitted++
				continue
			}
			remaining -= n
			b.WriteString(line)
		}
	}
	if omitted > 0 {
		fmt.Fprintf(&b, "+ %d more available via search.\n", omitted)
	}
	if b.Len() == 0 {
		return ""
	}
	return header + strings.TrimSpace(b.String())
}
