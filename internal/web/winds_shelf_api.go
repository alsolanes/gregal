package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/knowledge"
)

type shelfRequest struct{ Wind, Action, ID, Text, Previous string }

func (s *Server) handleShelf(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	q := shelfRequest{Wind: r.URL.Query().Get("wind")}
	switch r.Method {
	case http.MethodPost:
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10)).Decode(&q) != nil {
			http.Error(w, "invalid request", 400)
			return
		}
	case http.MethodGet:
		if r.URL.Query().Get("summary") == "1" {
			s.writeShelfSummary(w, time.Now())
			return
		}
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := s.winds.ByID(q.Wind); !ok || !validWindSkillName(q.Wind) {
		http.Error(w, "unknown wind", 400)
		return
	}
	if s.shelfDetails(w, r, q) {
		return
	}
	if r.Method == http.MethodPost && q.Action == "review" {
		if q.ID == "" {
			if _, err := s.expireShelf(q.Wind, time.Now()); err != nil {
				http.Error(w, "knowledge unavailable", 500)
				return
			}
		}
		if err := s.reviewShelf(r.Context(), q.Wind, q.ID, time.Now(), true); err != nil {
			http.Error(w, "knowledge review unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	if r.Method == http.MethodGet && r.URL.Query().Get("suggestions") == "1" {
		writeJSON(w, s.skillSuggestions(q.Wind))
		return
	}
	shadows := s.skillShadows()
	now := time.Now()
	b, status, err := s.shelfSnapshot(q, now, r.Method == http.MethodPost, r.URL.Query().Get("compact") == "1")
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	for i, n := range b.Notes {
		if n.Card != nil {
			b.Notes[i].CanTry = n.usable(now.Unix()) && canTrySkill(*n.Card, shadows)
		}
	}
	b.SemanticAvailable = knowledge.Current().EmbeddingsOn()
	if winds, e := s.winds.List(); e == nil {
		for _, w := range winds {
			if w.ID != q.Wind {
				b.Recipients = append(b.Recipients, skillRecipient{w.ID, w.Name})
			}
		}
	}
	writeJSON(w, b)
}

// Never hold the write lock while encoding or waiting for a slow client.
func (s *Server) shelfSnapshot(q shelfRequest, now time.Time, post, compact bool) (*windShelf, int, error) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	review := post && q.Action == "review"
	if post && !review {
		if err := s.applyShelfRequest(q, now); err != nil {
			return nil, http.StatusConflict, err
		}
	}
	b, err := s.shelfView(q.Wind, now, compact && !review)
	if err != nil {
		return nil, 500, errors.New("cannot read knowledge")
	}
	if review {
		b.reviewLearning(now)
		if s.storeShelf(q.Wind, b) != nil {
			return nil, 500, errors.New("review unavailable")
		}
		if compact {
			b.compact = true
			for i := range b.Notes {
				b.Notes[i].compact()
			}
			for i := range b.Archive {
				b.Archive[i].compact()
			}
		}
	}
	return b, http.StatusOK, nil
}

func (s *Server) applyShelfRequest(q shelfRequest, now time.Time) error {
	b, err := s.readShelf(q.Wind, now)
	if err != nil {
		return errShelfConflict
	}
	if q.Action == "skill-cue" {
		return s.setSkillCue(q, b, now)
	}
	if strings.HasPrefix(q.Action, "skill-") {
		return s.changeLearning(b, q, now)
	}
	notes := b.Notes
	switch q.Action {
	case "restore", "delete":
		notes = b.Archive
	case "archive", "pin", "unpin", "edit":
	default:
		return errShelfConflict
	}
	n, err := findShelf(notes, q.ID)
	if err != nil {
		return err
	}
	if q.Action == "delete" {
		b.Archive = removeShelfArchive(b.Archive, q.ID)
		b.record("delete", q.ID, now)
		return s.storeShelf(q.Wind, b)
	}
	if q.Action == "edit" && n.Card == nil && (len(q.Text) > companion.MaxWindKnowledgeBytes || (strings.HasPrefix(n.Text, "- ") && (!strings.HasPrefix(q.Text, "- ") || strings.ContainsAny(q.Text, "\r\n")))) {
		return errShelfConflict
	}
	return s.changeShelf(q.Wind, b, n, q.Action, q.Text, now)
}
func removeShelfArchive(notes []shelfNote, key string) []shelfNote {
	for i, n := range notes {
		if n.ID == key {
			return append(notes[:i], notes[i+1:]...)
		}
	}
	return notes
}
