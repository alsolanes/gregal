package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/knowledge"
)

type shelfRequest struct{ Wind, Action, ID, Text string }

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
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := s.winds.ByID(q.Wind); !ok || !validWindSkillName(q.Wind) {
		http.Error(w, "unknown wind", 400)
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
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	now := time.Now()
	if r.Method == http.MethodPost && q.Action != "review" {
		if err := s.applyShelfRequest(q, now); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
	}
	b, err := s.readShelf(q.Wind, now)
	if err != nil {
		http.Error(w, "cannot read knowledge", 500)
		return
	}
	if r.Method == http.MethodPost && q.Action == "review" {
		b.reviewLearning(now)
		if s.storeShelf(q.Wind, b) != nil {
			http.Error(w, "review unavailable", http.StatusInternalServerError)
			return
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

func (s *Server) applyShelfRequest(q shelfRequest, now time.Time) error {
	b, err := s.readShelf(q.Wind, now)
	if err != nil {
		return errShelfConflict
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
