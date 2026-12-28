package skills

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// ProcedureMatch carries the exact cue, if any, to be checked against the
// chosen revision after permission. It is never part of the model prompt.
type ProcedureMatch struct {
	Skill
	Cue string
}

type ProcedureOptions struct {
	Own    map[string]bool
	Cues   map[string]string
	Review func(Skill) (int, bool)
}

type procedureScore struct {
	match           ProcedureMatch
	priority, score int
}

// MatchProcedures is deliberately stricter than search. Only metadata and
// user-chosen phrases can trigger a read. Body text cannot nominate a file.
func MatchProcedures(cat []Skill, query string, p ProcedureOptions) []ProcedureMatch {
	q := " " + words(query) + " "
	if excludedQuery(q) {
		return nil
	}
	terms := keywords(q)
	frequency := map[string]int{}
	for _, s := range cat {
		for t := range keywords(words(s.Nom + " " + s.Titol + " " + s.SearchTerms + " " + s.Descripcio)) {
			frequency[t]++
		}
	}
	var candidates []procedureScore
	for _, s := range cat {
		if !Habilitada(s.Nom) {
			continue
		}
		hit, ok := p.match(s, q, terms, frequency)
		if ok {
			candidates = append(candidates, hit)
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.priority != b.priority {
			return a.priority > b.priority
		}
		if a.score != b.score {
			return a.score > b.score
		}
		return a.match.Nom < b.match.Nom
	})
	var out []ProcedureMatch
	for i, c := range candidates {
		if i > 0 && (c.priority < candidates[0].priority || c.priority == 0 && c.score < 10) {
			break
		}
		out = append(out, c.match)
		if len(out) == 2 {
			break
		}
	}
	return out
}

func excludedQuery(q string) bool {
	if strings.TrimSpace(q) == "" {
		return true
	}
	for _, exclude := range []string{" sense skills ", " sense cap skill ", " sense fer servir ", " no facis servir ", " no utilitzis ", " no obris ", " no activis ", " no consultis ", " do not use ", " don t use ", " do not open ", " don t open ", " without skills ", " without using ", " sin skills ", " no uses ", " no utilices ", " no abras "} {
		if strings.Contains(q, exclude) {
			return true
		}
	}
	return false
}

// CueKey is shared by the library's validation and the turn matcher. A cue
// is a literal multiword phrase, never a regular expression or instruction.
func CueKey(text string) string {
	key := words(text)
	if len(strings.Fields(key)) < 2 || excludedQuery(" "+key+" ") {
		return ""
	}
	return key
}

func (p ProcedureOptions) match(s Skill, q string, terms map[string]bool, frequency map[string]int) (procedureScore, bool) {
	var hit procedureScore
	name := words(s.Nom)
	if name == "" {
		return hit, false
	}
	named := strings.Contains(q, " "+name+" ")
	cue := p.Cues[s.Nom]
	key := CueKey(cue)
	hit.match.Skill = s
	switch {
	case named && strings.Contains(q, " skill "+name+" "):
		hit.priority = 3
	case p.Own[s.Nom] && key != "" && strings.Contains(q, " "+key+" "):
		hit.priority = 2
		hit.match.Cue = cue
	case named && len(keywords(name)) > 0:
		hit.priority = 1
	}
	score, strong := evidenceScore(s, name, terms, frequency)
	if hit.priority == 0 && !strong {
		return hit, false
	}
	if p.Review != nil {
		quality, usable := p.Review(s)
		if !usable {
			return hit, false
		}
		score += quality
	}
	if p.Own[s.Nom] {
		score += 3
	}
	if hit.priority == 3 {
		score += 100 * len(strings.Fields(name))
	}
	hit.score = score
	return hit, true
}

func evidenceScore(s Skill, name string, terms map[string]bool, frequency map[string]int) (int, bool) {
	title := keywords(name + " " + words(s.Titol+" "+s.SearchTerms))
	aliases := keywords(words(s.SearchTerms))
	desc := keywords(words(s.Descripcio))
	titleHits, hits := 0, 0
	var unique, alias bool
	for term := range terms {
		if !title[term] && !desc[term] {
			continue
		}
		hits++
		if title[term] {
			titleHits++
		}
		if len(aliases) == 1 && aliases[term] && len(term) >= 4 {
			alias = true
		}
		if frequency[term] == 1 && utf8.RuneCountInString(term) >= 4 {
			alias = alias || aliases[term]
			unique = true
		}
	}
	// Avoid opening a procedure on a lone match buried in a long summary.
	strong := unique && (len(title) <= 3 && titleHits == 1 || len(desc) == 1 && hits == 1)
	return titleHits*2 + hits*4, alias || strong || hits >= 2
}

func keywords(text string) map[string]bool {
	out := map[string]bool{}
	for _, t := range strings.Fields(text) {
		switch t {
		case "pdf", "csv", "xml", "sql", "apk", "api", "git", "ssh", "ios", "web", "seo", "css", "crm":
		default:
			if utf8.RuneCountInString(t) < 4 {
				continue
			}
		}
		if strings.Contains(procedureStop, " "+t+" ") {
			continue
		}
		if len(t) > 5 && !strings.HasSuffix(t, "ss") {
			t = strings.TrimSuffix(t, "s")
		}
		out[t] = true
	}
	return out
}

const procedureStop = " skill skills hermes gregal vent vents quan aquest aquesta aquests aquestes cada altres altra altre alguna amb perque sobre despres pots voldria vull saber ajuda ajudar fes preparar prepara crea crear genera generar servir utilitza utilitzar passos procediment necessito revisa revisar cerca buscar consulta informacio arxiu fitxer dades document documents exemple please help this that these those about from into with when using your want need what have does make create review check find search files file data example workflow procedure para como esta esto hacer quiero "
