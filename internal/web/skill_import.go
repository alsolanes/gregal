package web

import (
	"encoding/json"
	"fmt"
	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/skills"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type skillBatch struct {
	Confirm, Shared           bool
	Persona, Source, Revision string
	Dismiss                   bool
	Create                    string
	Winds                     []string
	Items                     []skillCard
}

func (s *Server) handleSkillImport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodGet {
		s.listSkillSources(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	var req skillBatch
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&req) != nil {
		http.Error(w, "invalid import", http.StatusBadRequest)
		return
	}
	var source skillSource
	if req.Source != "" || req.Dismiss {
		for _, src := range s.skillSources(r) {
			if src.ID == req.Source {
				source = src
				break
			}
		}
		if source.ID == "" {
			http.Error(w, "unknown source", http.StatusNotFound)
			return
		}
		if !req.Dismiss && len(req.Items) == 0 && source.persona() == "" {
			http.Error(w, "missing profile instructions", http.StatusBadRequest)
			return
		}
		if req.Dismiss {
			if s.dismissProfile(source, req.Revision) != nil {
				http.Error(w, "profile changed", http.StatusConflict)
				return
			}
			writeJSON(w, map[string]bool{"ok": true})
			return
		}
	}
	s.applySkillBatch(w, req, source)
}
func (s *Server) applySkillBatch(w http.ResponseWriter, req skillBatch, source skillSource) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	userSkillsMu.Lock()
	defer userSkillsMu.Unlock()
	result, err := s.importSkills(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Confirm && (result.Count > 0 || result.PersonaOnly) && source.ID != "" && req.Revision != "" {
		_ = s.dismissProfile(source, req.Revision)
	}
	writeJSON(w, result)
}

type skillPlan struct {
	PersonaOnly      bool
	Count            int
	Skipped, Changed []string
	Wind             string
}

func (s *Server) importSkills(req skillBatch) (skillPlan, error) {
	var plan skillPlan
	plan.PersonaOnly = len(req.Items) == 0 && req.Source != "" && req.Create != "" && strings.TrimSpace(req.Persona) != ""
	if (!plan.PersonaOnly && len(req.Items) == 0) || len(req.Items) > 500 || len(req.Winds) > 50 {
		return plan, fmt.Errorf("invalid selection")
	}
	dirs, fresh, err := s.importDestinations(req, &plan)
	if err != nil {
		return plan, err
	}
	items, err := parseImportCards(req.Items)
	if err != nil {
		return plan, err
	}
	writes := s.planSkillWrites(dirs, items, &plan)
	plan.Count = len(writes)
	if !req.Confirm || (plan.Count == 0 && !plan.PersonaOnly) {
		return plan, nil
	}
	return plan, s.commitSkillWrites(writes, fresh, plan.Wind)
}

func (s *Server) importDestinations(req skillBatch, plan *skillPlan) (map[string]string, companion.Wind, error) {
	dirs := map[string]string{}
	var fresh companion.Wind
	switch {
	case req.Shared && req.Create == "" && len(req.Winds) == 0:
		dir := s.userSkillsDir()
		if dir == "" {
			local := agent.DirsSkills("")
			if len(local) == 0 {
				return nil, fresh, fmt.Errorf("missing skills directory")
			}
			dir = local[0]
		}
		dirs["*"] = dir
	case !req.Shared && req.Create != "" && len(req.Winds) == 0:
		var id string
		var err error
		fresh, id, err = s.importWind(req)
		if err != nil {
			return nil, fresh, err
		}
		plan.Wind = id
		dirs[id] = s.windSkillsDir(id)
	case !req.Shared && req.Create == "" && len(req.Winds) > 0:
		for _, id := range req.Winds {
			if _, ok := s.winds.ByID(id); !ok {
				return nil, fresh, fmt.Errorf("unknown wind")
			}
			dirs[id] = s.windSkillsDir(id)
		}
	default:
		return nil, fresh, fmt.Errorf("choose one destination")
	}
	return dirs, fresh, nil
}

func parseImportCards(cards []skillCard) ([]skills.Skill, error) {
	var items []skills.Skill
	seen := map[string]bool{}
	for _, card := range cards {
		sk, ok := skills.ParseNamed(card.Body, "", card.Name)
		if !ok || len(card.Body) > 256<<10 || !validWindSkillName(sk.Nom) || !filepath.IsLocal(sk.Nom+".md") || strings.ContainsAny(sk.Nom+sk.Descripcio, "\r\n") || len(sk.Descripcio) > 4096 || seen[sk.Nom] {
			return nil, fmt.Errorf("invalid or duplicate SKILL.md: %.100s", card.Name)
		}
		seen[sk.Nom] = true
		items = append(items, sk)
	}
	return items, nil
}

type skillWrite struct{ path, text string }

func (s *Server) planSkillWrites(dirs map[string]string, items []skills.Skill, plan *skillPlan) []skillWrite {
	var writes []skillWrite
	for id, dir := range dirs {
		known := map[string]skills.Skill{}
		for _, sk := range skills.Cataleg(agent.DirsSkillsWith([]string{dir, s.userSkillsDir()}, "")...) {
			known[sk.Nom] = sk
		}
		for _, sk := range items {
			path := filepath.Join(dir, sk.Nom+".md")
			old, exists := known[sk.Nom]
			_, err := os.Lstat(path)
			if exists || !os.IsNotExist(err) {
				key := id + " · " + sk.Nom
				if exists && old.Cos == sk.Cos && old.Descripcio == sk.Descripcio {
					plan.Skipped = append(plan.Skipped, key)
				} else {
					plan.Changed = append(plan.Changed, key)
				}
				continue
			}
			text := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n%s\n", sk.Nom, sk.Descripcio, sk.Cos)
			writes = append(writes, skillWrite{path, text})
		}
	}
	return writes
}

func (s *Server) commitSkillWrites(writes []skillWrite, fresh companion.Wind, wind string) error {
	var added []string
	rollback := func() {
		for _, p := range added {
			_ = os.Remove(p)
		}
	}
	for _, file := range writes {
		if err := os.MkdirAll(filepath.Dir(file.path), 0700); err != nil {
			rollback()
			return fmt.Errorf("cannot create skills directory")
		}
		f, err := os.OpenFile(file.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			rollback()
			return fmt.Errorf("cannot create skill")
		}
		added = append(added, file.path)
		_, err = f.WriteString(file.text)
		if closeErr := f.Close(); err != nil || closeErr != nil {
			rollback()
			return fmt.Errorf("cannot write skill")
		}
	}
	if wind != "" {
		if _, err := s.winds.SaveNew(fresh, wind); err != nil {
			rollback()
			return err
		}
	}
	windNotesMu.Lock()
	for key := range windNotesSnaps {
		if strings.HasPrefix(key, s.windStateDir()+"|") {
			delete(windNotesSnaps, key)
		}
	}
	windNotesMu.Unlock()
	return nil
}

func (s *Server) listSkillSources(w http.ResponseWriter, r *http.Request) {
	sources := s.skillSources(r)
	if id := r.URL.Query().Get("source"); id != "" {
		for _, src := range sources {
			if src.ID == id {
				writeJSON(w, map[string]any{"items": src.cards(), "persona": src.persona(), "revision": src.offer().Revision})
				return
			}
		}
		http.Error(w, "unknown source", http.StatusNotFound)
		return
	}
	if r.URL.Query().Get("offers") == "1" {
		writeJSON(w, map[string]any{"offers": s.profileOffers(sources)})
		return
	}
	var found []profileOffer
	for _, src := range sources {
		o := src.offer()
		if o.Count > 0 || hasSoul(src.home) {
			found = append(found, o)
		}
	}
	writeJSON(w, map[string]any{"sources": found})
}

func (s *Server) importWind(req skillBatch) (companion.Wind, string, error) {
	var fresh companion.Wind
	if len(req.Persona) > 16<<10 || strings.ContainsRune(req.Persona, 0) {
		return fresh, "", fmt.Errorf("invalid persona")
	}
	fresh.Persona = strings.TrimSpace(req.Persona)
	fresh.Name = strings.TrimSpace(req.Create)
	if fresh.Name == "" || len([]rune(fresh.Name)) > 80 {
		return fresh, "", fmt.Errorf("invalid name")
	}
	id, ok := s.freshWindID(fresh, true)
	if !ok {
		return fresh, "", fmt.Errorf("invalid wind")
	}
	return fresh, id, nil
}
