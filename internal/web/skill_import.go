package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/skills"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type skillBatch struct {
	Confirm, Shared           bool
	Persona, Source, Revision string
	Review                    string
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
	if r.URL.Query().Get("inspect") == "1" {
		s.inspectProfile(w, r)
		return
	}
	var req skillBatch
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&req) != nil {
		http.Error(w, "invalid import", http.StatusBadRequest)
		return
	}
	s.importFromSource(w, r, req)
}

func (s *Server) importFromSource(w http.ResponseWriter, r *http.Request, req skillBatch) {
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
	if err := source.resolveCards(&req); err != nil {
		profileImportError(w, err)
		return
	}
	s.applySkillBatch(w, req, source)
}
func (s *Server) applySkillBatch(w http.ResponseWriter, req skillBatch, source skillSource) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	userSkillsMu.Lock()
	defer userSkillsMu.Unlock()
	if source.ID != "" && req.Revision != "" && req.Revision != source.offer().Revision {
		http.Error(w, "profile changed", http.StatusConflict)
		return
	}
	result, err := s.importSkills(req)
	if errors.Is(err, errSkillReviewChanged) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Confirm && (result.Count > 0 || result.PersonaOnly) && source.ID != "" && req.Revision != "" {
		if err := s.recordProfile(source, req.Revision, result.Wind); err != nil {
			result.NoticePending = true
		}
	}
	writeJSON(w, result)
}

type skillPlan struct {
	PersonaOnly      bool
	Count            int
	Skipped, Changed []string
	Wind             string
	Review           string
	ExternalTools    []string `json:"ExternalTools,omitempty"`
	NoticePending    bool     `json:"NoticePending,omitempty"`
}

var errSkillReviewChanged = errors.New("import selection or destination changed")

// Bind the reviewed selection and collision list to a confirmation. Replaying a
// successful confirmation must never silently create a second suffixed wind.
func importReview(req skillBatch, plan skillPlan) string {
	req.Confirm, req.Review = false, ""
	a, _ := json.Marshal(req)
	b, _ := json.Marshal(plan)
	return respHash(string(a), string(b))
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
	sort.Strings(plan.Skipped)
	sort.Strings(plan.Changed)
	for _, sk := range items {
		if inheritedTools.MatchString(sk.Cos) {
			plan.ExternalTools = append(plan.ExternalTools, sk.Nom)
		}
	}
	plan.Review = importReview(req, plan)
	if req.Confirm && req.Review != "" && plan.Review != req.Review {
		return plan, errSkillReviewChanged
	}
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
		if !ok || len(card.Body) > 256<<10 || !importableCard(sk.Nom, sk.Descripcio) || seen[sk.Nom] {
			return nil, fmt.Errorf("invalid or duplicate SKILL.md: %.100s", card.Name)
		}
		seen[sk.Nom] = true
		items = append(items, sk)
	}
	return items, nil
}

type skillWrite struct{ path, text string }

// Match the normal resolver's precedence without retaining the destination's
// documents. A file that changes while it is being compared remains a conflict.
type importDestination struct {
	header skills.Skill
	root   string
}

func (d importDestination) identical(next skills.Skill) bool {
	if d.header.Descripcio != next.Descripcio {
		return false
	}
	if d.root == "" {
		return d.header.Cos == next.Cos
	}
	old, ok := skills.OpenHeader(d.root, d.header, maxProcedureSize+(64<<10))
	return ok && old.Cos == next.Cos
}

func importDestinations(dirs []string, items []skills.Skill) map[string]importDestination {
	wanted := make(map[string]bool, len(items))
	for _, item := range items {
		wanted[item.Nom] = true
	}
	known := make(map[string]importDestination)
	for _, sk := range skills.Cataleg() {
		if wanted[sk.Nom] {
			known[sk.Nom] = importDestination{header: sk}
		}
	}
	for _, dir := range dirs {
		for _, h := range skills.HeadersIn(dir) {
			if wanted[h.Nom] {
				known[h.Nom] = importDestination{header: h, root: dir}
			}
		}
	}
	return known
}

func (s *Server) planSkillWrites(dirs map[string]string, items []skills.Skill, plan *skillPlan) []skillWrite {
	var writes []skillWrite
	for id, dir := range dirs {
		known := importDestinations(agent.DirsSkillsWith([]string{dir, s.userSkillsDir()}, ""), items)
		for _, sk := range items {
			path := filepath.Join(dir, sk.Nom+".md")
			old, exists := known[sk.Nom]
			_, err := os.Lstat(path)
			if exists || !os.IsNotExist(err) {
				key := id + " · " + sk.Nom
				if exists && old.identical(sk) {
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
	s.invalidateWindSkillIndex()
	return nil
}

func (s *Server) invalidateWindSkillIndex() {
	windNotesMu.Lock()
	for key := range windNotesSnaps {
		if strings.HasPrefix(key, s.windStateDir()+"|") {
			delete(windNotesSnaps, key)
		}
	}
	windNotesMu.Unlock()
}

func (s *Server) listSkillSources(w http.ResponseWriter, r *http.Request) {
	sources := s.skillSources(r)
	if id := r.URL.Query().Get("source"); id != "" {
		for _, src := range sources {
			if src.ID == id {
				revision := src.offer().Revision
				var cards any
				if r.URL.Query().Get("index") == "1" {
					cards = src.catalog()
				} else {
					cards = src.cards()
				}
				persona := src.persona()
				if revision != src.offer().Revision {
					http.Error(w, "profile changed", http.StatusConflict)
					return
				}
				writeJSON(w, map[string]any{"items": cards, "persona": persona, "revision": revision})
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
			o.Wind = s.profileReceipt(src).Wind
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
	// Use the same choices as the wind editor. Keep existing preferences intact.
	palette := [][2]string{{"#8fcabb", "psn"}, {"#b3a3df", "bsn"}, {"#efad85", "eso"}, {"#8eb4d6", "pso"}, {"#d7adba", "bss"}, {"#91c7ac", "psn"}, {"#eebc78", "pso"}}
	usage := map[string]int{}
	existing, _ := s.winds.List()
	for _, w := range existing {
		usage[strings.ToLower(w.Color)]++
	}
	chosen := palette[0]
	for _, look := range palette[1:] {
		if usage[look[0]] < usage[chosen[0]] {
			chosen = look
		}
	}
	fresh.Color, fresh.Style = chosen[0], chosen[1]
	return fresh, id, nil
}
