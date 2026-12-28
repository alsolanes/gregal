package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

// No prompts, titles, instructions, or account-level knowledge in the directory.
// Counts refer to locally stored, flat wind skills, not their enabled state.
type shelfSummary struct {
	Skills int
	Drafts int
}

func (s *Server) writeShelfSummary(w http.ResponseWriter, now time.Time) {
	winds, err := s.winds.List()
	if err != nil {
		http.Error(w, "directory unavailable", http.StatusServiceUnavailable)
		return
	}
	summary := make(map[string]shelfSummary)
	for _, wind := range winds {
		if !validWindSkillName(wind.ID) {
			continue
		}
		if row, ok := s.shelfCounts(wind.ID, now); ok {
			summary[wind.ID] = row
		}
	}
	writeJSON(w, summary)
}

func (s *Server) shelfCounts(id string, now time.Time) (shelfSummary, bool) {
	var out shelfSummary
	// Listing the managed files must never open (or preload) their bodies.
	files, err := os.ReadDir(s.windSkillsDir(id))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return out, false
	}
	for _, f := range files {
		name, ok := strings.CutSuffix(f.Name(), ".md")
		if ok && f.Type().IsRegular() && validWindSkillName(name) {
			out.Skills++
		}
	}
	file, err := os.Open(s.shelfPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return out, true
	}
	if err != nil {
		return out, false
	}
	defer func() { _ = file.Close() }()
	var index struct {
		Learning struct{ Drafts []struct{ Created int64 } }
	}
	if err = json.NewDecoder(file).Decode(&index); err != nil {
		return out, false
	}
	cutoff := now.AddDate(0, 0, -30).Unix()
	for _, draft := range index.Learning.Drafts {
		if draft.Created > cutoff {
			out.Drafts++
		}
	}
	return out, true
}
