package web

import (
	"gregal/internal/skills"
	"strings"
)

// Opt-in local review of this wind's current thread. Never persist excerpts.
type skillSuggestions struct{ Duplicates, Repeated, Gaps []string }

func (s *Server) skillSuggestions(id string) skillSuggestions {
	var out skillSuggestions
	bodies := map[string]string{}
	for _, sk := range s.windSkills(id) {
		body := strings.Join(strings.Fields(sk.Cos), " ")
		if old, ok := bodies[body]; ok {
			out.Duplicates = append(out.Duplicates, old+" / "+sk.Nom)
		}
		bodies[body] = sk.Nom
	}
	return s.recentSkillSuggestions(id, out)
}

func (s *Server) recentSkillSuggestions(id string, out skillSuggestions) skillSuggestions {
	hist := windHistory(s, id)
	hist.mu.Lock()
	var recent []string
	for i := len(hist.messages) - 1; i >= 0 && len(recent) < 80; i-- {
		m := hist.messages[i]
		if m.Role == "user" && len(m.Content) <= 512 {
			recent = append(recent, m.Content)
		}
	}
	hist.mu.Unlock()
	seen := map[string]int{}
	for _, q := range recent {
		key := strings.ToLower(strings.Join(strings.Fields(q), " "))
		seen[key]++
		if len(key) > 20 && seen[key] == 2 && len(out.Repeated) < 5 {
			out.Repeated = append(out.Repeated, oneLine(q, 120))
		}
		if seen[key] == 1 && len(out.Gaps) < 5 && strings.Contains(key, "gregal") && strings.Contains(key, "?") && !strings.Contains(skills.ProductBrief(key), "\ngregal-") {
			out.Gaps = append(out.Gaps, oneLine(q, 120))
		}
	}
	return out
}
