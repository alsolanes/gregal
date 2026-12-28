package web

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"gregal/internal/skills"
)

// The shelf manages only flat files named after the declared skill. Visit
// them one at a time, in name order, so a short listing need not retain the
// complete library in memory just to compute the content-bound IDs.
func (s *Server) visitShelfCards(id string, visit func(skills.Skill) error) error {
	root, err := os.OpenRoot(s.windSkillsDir(id))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	files, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	var names []string
	for _, f := range files {
		name, ok := strings.CutSuffix(f.Name(), ".md")
		if ok && f.Type().IsRegular() && validWindSkillName(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		sk, ok := skills.ReadFlat(root, name, 0)
		if !ok {
			continue
		}
		sk.Font = ""
		if err := visit(sk); err != nil {
			return err
		}
	}
	return nil
}

const shelfPreviewBytes = 768

func (n *shelfNote) compact() {
	if n.Card == nil {
		return
	}
	// Parsed fields can be substrings of the original file. Keep only labels.
	c := *n.Card
	c.Nom, c.Titol, c.Descripcio = strings.Clone(c.Nom), strings.Clone(c.Titol), strings.Clone(c.Descripcio)
	c.Cos, c.Font, c.Dir = "", "", ""
	n.Card = &c
	if len(n.Text) > shelfPreviewBytes {
		n.Deferred = true
		n.Text = trimTrace(n.Text, shelfPreviewBytes)
	}
}

func (s *Server) shelfEntry(id, name, key string, archive bool, now time.Time) (string, error) {
	if !validWindSkillName(name) || key == "" {
		return "", errShelfConflict
	}
	if archive {
		b, err := s.loadShelfState(id, now)
		if err != nil {
			return "", err
		}
		n, err := findShelf(b.Archive, key)
		if err != nil || n.Card == nil || n.Card.Nom != name || respHash(id, procedureHeader(*n.Card), n.Text) != key {
			return "", errShelfConflict
		}
		return n.Text, nil
	}
	root, err := os.OpenRoot(s.windSkillsDir(id))
	if err != nil {
		return "", errShelfConflict
	}
	defer func() { _ = root.Close() }()
	sk, ok := skills.ReadFlat(root, name, 0)
	if !ok || procedureKey(id, sk) != key {
		return "", errShelfConflict
	}
	return sk.Cos, nil
}

// A search never sends instructions, query text or matching excerpts back
// to the client or to a model. Local filtering handles labels and short notes.
func (s *Server) searchShelf(ctx context.Context, id, term string, now time.Time) ([]string, error) {
	term = foldText(strings.TrimSpace(term))
	keys := []string{}
	err := s.visitShelfCards(id, func(sk skills.Skill) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if strings.Contains(foldText(sk.Cos), term) {
			keys = append(keys, procedureKey(id, sk))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	b, err := s.loadShelfState(id, now)
	if err != nil {
		return nil, err
	}
	for _, n := range b.Archive {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if n.Card != nil && strings.Contains(foldText(n.Text), term) {
			keys = append(keys, n.ID)
		}
	}
	return keys, nil
}

func (s *Server) shelfDetails(w http.ResponseWriter, r *http.Request, q shelfRequest) bool {
	params := r.URL.Query()
	key := params.Get("entry")
	if params.Has("entry") {
		if r.Method != http.MethodGet || key == "" || params.Has("search") {
			http.Error(w, "invalid request", 400)
			return true
		}
		body, err := s.shelfEntry(q.Wind, params.Get("name"), key, params.Get("archive") == "1", time.Now())
		if err != nil {
			http.Error(w, errShelfConflict.Error(), http.StatusConflict)
			return true
		}
		writeJSON(w, map[string]string{"ID": key, "Text": body})
		return true
	}
	if !params.Has("search") {
		return false
	}
	if r.Method != http.MethodPost || params.Get("search") != "1" || q.Action != "" || strings.TrimSpace(q.Text) == "" || len(q.Text) > 512 {
		http.Error(w, "invalid request", 400)
		return true
	}
	keys, err := s.searchShelf(r.Context(), q.Wind, q.Text, time.Now())
	if err != nil {
		http.Error(w, "cannot read knowledge", 500)
		return true
	}
	writeJSON(w, map[string][]string{"IDs": keys})
	return true
}
