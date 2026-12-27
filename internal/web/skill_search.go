package web

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/knowledge"
	"gregal/internal/skills"
	"gregal/internal/transcript"
)

func (s *Server) searchWindSkills(ctx context.Context, cwd, args string, dirs []string) (string, bool) {
	var a struct{ Action, Name, Nom string }
	if json.Unmarshal([]byte(args), &a) != nil || !strings.EqualFold(strings.TrimSpace(a.Action), "search") {
		return "", false
	}
	id := s.windOfTurn(ctx)
	if id == "" {
		return "", false
	}
	query := strings.TrimSpace(a.Name)
	if query == "" {
		query = strings.TrimSpace(a.Nom)
	}
	cat := skills.Cataleg(agent.DirsSkillsWith(dirs, cwd)...)
	var d shelfDisk
	if raw, err := os.ReadFile(s.shelfPath(id)); err == nil {
		if json.Unmarshal(raw, &d) != nil {
			d = shelfDisk{}
		}
	}
	allowed, own, quality := s.rankableSkills(id, cat, d)
	var semantic map[string]int
	if d.Learning.Semantic && knowledge.Current().EmbeddingsOn() && query != "" {
		semantic = s.semanticSkills(ctx, query, own)
	}
	return skills.RankedSearch(allowed, query, quality, semantic, 3), true
}

func (s *Server) rankableSkills(id string, cat []skills.Skill, d shelfDisk) (allowed, own []skills.Skill, quality map[string]int) {
	quality = map[string]int{}
	now := time.Now().Unix()
	for _, sk := range cat {
		if !skills.Habilitada(sk.Nom) {
			continue
		}
		if sk.Font == filepath.Join(s.windSkillsDir(id), sk.Nom+".md") {
			key := respHash(id, respHash(sk.Nom, sk.Titol, sk.Descripcio), sk.Cos)
			if !d.Marks[key].usable(now) {
				continue
			}
			quality[sk.Nom] = d.Learning.Quality[key].score()
			own = append(own, sk)
		}
		allowed = append(allowed, sk)
	}
	return
}

// Only opted-in procedure metadata goes to the configured embedder. Never send
// another wind's catalog, the user's shared files, skill bodies or chat history.
func (s *Server) semanticSkills(ctx context.Context, query string, own []skills.Skill) map[string]int {
	opts := s.redactOptions(true)
	names := make([]string, 0, len(own))
	for _, sk := range own {
		names = append(names, transcript.Redact(sk.Nom+" "+trimTrace(sk.Descripcio, 240), opts))
		if len(names) == 256 {
			break
		}
	}
	child, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	scores := knowledge.Similarities(child, transcript.Redact(trimTrace(query, 240), opts), names)
	ranking := map[string]int{}
	for i, score := range scores {
		if score >= 0.55 {
			ranking[own[i].Nom] = int(8 * score)
		}
	}
	return ranking
}
