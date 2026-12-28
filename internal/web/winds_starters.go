package web

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/skills"
)

// The name is interpolated into a draft, so accept only plain slugs.
// Never copy instructions, descriptions or suggested prompts from imported files.
var starterSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)

func (s *Server) handleWindStarters(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("wind")
	if _, ok := s.winds.ByID(id); !ok || !validWindSkillName(id) {
		http.Error(w, "unknown wind", http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string][]string{"names": s.skillStarters(id, time.Now())})
}

// Only prepare prompts for an unambiguous, currently usable wind skill.
// A project or account document takes precedence when opened by name.
// This read-only check must not create a workspace just to show a profile.
func (s *Server) skillShadows() map[string]bool {
	s.mu.Lock()
	cwd := s.cwd
	s.mu.Unlock()
	if cwd == "" || esRepoGregal(cwd) || esCarpetaMassaAmpla(cwd) {
		cwd = projectesDir()
	}
	shadow := map[string]bool{}
	for _, dir := range agent.DirsSkillsWith(s.userSkillsDirs(), cwd) {
		for _, sk := range skills.HeadersIn(dir) {
			shadow[sk.Nom] = true
		}
	}
	return shadow
}

func canTrySkill(sk skills.Skill, shadows map[string]bool) bool {
	return starterSlug.MatchString(sk.Nom) && sk.Nom != windLessonsSkill && skills.Habilitada(sk.Nom) &&
		!shadows[sk.Nom] && !agent.AppPrefixWorkaround(sk.Nom+" "+sk.Descripcio)
}

// Check the content-bound marks for at most 18 local candidates. Try one
// name per prefix first so numbered variants don't crowd out other topics.
func (s *Server) skillStarters(id string, now time.Time) []string {
	names := []string{}
	dir := s.windSkillsDir(id)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		return names
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return names
	}
	defer func() { _ = root.Close() }()
	d, err := s.procedureShelf(id)
	if err != nil {
		return names
	}
	shadows := s.skillShadows()

	for i, name := range starterNames(entries) {
		if i >= 18 || len(names) == 3 {
			break
		}
		sk, ok := skills.ReadFlat(root, name, maxProcedureSize)
		if !ok || !canTrySkill(sk, shadows) {
			continue
		}
		key := procedureKey(id, sk)
		if d.Marks[key].usable(now.Unix()) {
			names = append(names, name)
		}
	}
	return names
}

func starterNames(entries []os.DirEntry) []string {
	var first, later []string
	seen := map[string]bool{}
	for _, f := range entries {
		name, ok := strings.CutSuffix(f.Name(), ".md")
		if !ok || !f.Type().IsRegular() || !starterSlug.MatchString(name) || name == windLessonsSkill || !skills.Habilitada(name) {
			continue
		}
		prefix, _, _ := strings.Cut(strings.ReplaceAll(name, "_", "-"), "-")
		if seen[prefix] {
			later = append(later, name)
		} else {
			first = append(first, name)
			seen[prefix] = true
		}
	}
	return append(first, later...)
}
