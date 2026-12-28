package web

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

// The original Markdown remains canonical. The sidecar only stores metadata
// for active notes. A content change invalidates any outstanding review.
type shelfMark struct {
	// HeaderID is a lookup hint only. Decisions still require the full revision.
	HeaderID       string `json:",omitempty"`
	Cue, CueFor    string `json:",omitempty"`
	Kind           string
	Pinned         bool
	Study          bool `json:",omitempty"`
	Checked, Due   int64
	Reason, Source string
}
type shelfNote struct {
	ID, Text string
	Card     *skills.Skill `json:",omitempty"`
	shelfMark
	Until    int64
	Deferred bool `json:",omitempty"`
	CanTry   bool `json:",omitempty"`
}
type shelfEvent struct {
	At         int64
	Action, ID string
}
type windShelf struct {
	Learning          skillLearning
	SemanticAvailable bool
	Recipients        []skillRecipient     `json:",omitempty"`
	Marks             map[string]shelfMark `json:"-"`
	Notes             []shelfNote
	Archive           []shelfNote
	Activity          []shelfEvent
	raw               string
	compact           bool
}
type shelfDisk struct {
	Learning skillLearning
	Marks    map[string]shelfMark
	Archive  []shelfNote
	Activity []shelfEvent
}

func (s *Server) shelfPath(id string) string {
	return filepath.Join(s.windStateDir(), "wind-shelves", id+".json")
}
func (s *Server) loadShelfState(id string, now time.Time) (*windShelf, error) {
	raw, err := os.ReadFile(s.shelfPath(id))
	var d shelfDisk
	if err == nil {
		err = json.Unmarshal(raw, &d)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	b := &windShelf{Learning: d.Learning, Marks: d.Marks, Activity: d.Activity}
	for _, n := range d.Archive {
		if n.Until > now.Unix() {
			b.Archive = append(b.Archive, n)
		}
	}
	return b, nil
}
func (s *Server) readShelf(id string, now time.Time) (*windShelf, error) {
	return s.shelfView(id, now, false)
}

// Compact views are read-only responses. Only complete shelves may be saved.
func (s *Server) shelfView(id string, now time.Time, compact bool) (*windShelf, error) {
	b, err := s.loadShelfState(id, now)
	if err != nil {
		return nil, err
	}
	b.compact = compact
	marks := b.Marks
	b.Marks = map[string]shelfMark{}
	b.raw = s.windBrain(id)
	if err := b.collect(s, id, marks, compact); err != nil {
		return nil, err
	}
	if compact {
		for i := range b.Archive {
			b.Archive[i].compact()
		}
	}
	b.pruneLearning(now)
	return b, nil
}
func (b *windShelf) collect(s *Server, id string, marks map[string]shelfMark, compact bool) error {
	add := func(n shelfNote, key string) {
		n.ID = respHash(id, key, n.Text)
		if _, seen := b.Marks[n.ID]; seen {
			return
		}
		n.shelfMark = marks[n.ID]
		n.HeaderID = "" // internal index, never part of a card or an archive
		if n.Kind == "" {
			n.Kind = "pending"
		}
		b.Marks[n.ID] = n.shelfMark
		if compact {
			n.compact()
		}
		b.Notes = append(b.Notes, n)
	}
	for _, line := range shelfLines(b.raw) {
		if strings.TrimSpace(line) != "" {
			add(shelfNote{Text: line}, "")
		}
	}
	return s.visitShelfCards(id, func(sk skills.Skill) error {
		add(shelfNote{Text: sk.Cos, Card: &sk}, procedureHeader(sk))
		return nil
	})
}

// Do not split prose, code or nested Markdown. Old auto-notes were flat bullets.
func shelfLines(raw string) []string {
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "- ") {
			return []string{raw}
		}
	}
	return lines
}
func (b *windShelf) record(action, key string, now time.Time) {
	b.Activity = append([]shelfEvent{{now.Unix(), action, key}}, b.Activity...)
	b.Activity = b.Activity[:min(len(b.Activity), 80)]
}
func (s *Server) storeShelf(id string, b *windShelf) error {
	if b.compact {
		return errShelfConflict
	}
	p := s.shelfPath(id)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	// A metadata-only write has no Notes and keeps the existing index.
	for _, n := range b.Notes {
		if m, ok := b.Marks[n.ID]; ok {
			m.HeaderID = "memory"
			if n.Card != nil {
				m.HeaderID = procedureHeader(*n.Card)
			}
			b.Marks[n.ID] = m
		}
	}
	raw, err := json.Marshal(shelfDisk{b.Learning, b.Marks, b.Archive, b.Activity})
	if err != nil {
		return err
	}
	return writeFileAtomic(p, raw)
}

var errShelfConflict = errors.New("knowledge changed, reload the profile")

func findShelf(notes []shelfNote, key string) (shelfNote, error) {
	for _, n := range notes {
		if n.ID == key {
			return n, nil
		}
	}
	return shelfNote{}, errShelfConflict
}

// Caller holds windLibraryMu. An archive must reach disk BEFORE any removal.
func (s *Server) changeShelf(id string, b *windShelf, n shelfNote, action, text string, now time.Time) error {
	switch action {
	case "pin", "unpin":
		n.Pinned = action == "pin"
		b.Marks[n.ID] = n.shelfMark
	case "restore":
		if err := s.restoreShelf(id, b, n); err != nil {
			return err
		}
		b.Archive = slices.DeleteFunc(b.Archive, func(x shelfNote) bool { return x.ID == n.ID })
		if err := s.markEdited(id, b, "edit", now); err != nil {
			return err
		}
		b.Marks[n.ID] = shelfMark{Pinned: true, Kind: "stable"}
	case "edit", "archive", "expire", "duplicate", "obsolete", "update", "merge":
		if err := s.replaceShelf(id, b, n, action, text, now); err != nil {
			return err
		}
	default:
		return errors.New("unknown action")
	}
	b.record(action, n.ID, now)
	return s.storeShelf(id, b)
}

func (s *Server) restoreShelf(id string, b *windShelf, n shelfNote) error {
	if _, err := findShelf(b.Notes, n.ID); err == nil {
		return errShelfConflict
	}
	if n.Card == nil {
		return companion.ReplaceWindBrain(s.windStateDir(), id, strings.TrimLeft(b.raw+"\n"+n.Text, "\n"))
	}
	sk := *n.Card
	if !validWindSkillName(sk.Nom) {
		return errShelfConflict
	}
	if _, err := os.Stat(filepath.Join(s.windSkillsDir(id), sk.Nom+".md")); !errors.Is(err, os.ErrNotExist) {
		sk.Nom = "restored-" + n.ID
		if _, err := os.Stat(filepath.Join(s.windSkillsDir(id), sk.Nom+".md")); !errors.Is(err, os.ErrNotExist) {
			return errShelfConflict
		}
	}
	return s.saveWindSkill(id, sk)
}

func (s *Server) replaceShelf(id string, b *windShelf, n shelfNote, action, text string, now time.Time) error {
	edit := action == "edit" || action == "update"
	if edit && (strings.TrimSpace(text) == "" || text == n.Text) {
		return errors.New("empty or unchanged text")
	}
	if !edit {
		text = ""
	}
	previous := slices.Clone(b.Archive)
	if err := s.archiveBeforeEdit(id, b, n, now); err != nil {
		return err
	}
	if err := s.writeShelfNote(id, b, n, text); err != nil {
		b.Archive = previous
		return errors.Join(err, s.storeShelf(id, b))
	}
	if n.Card != nil && action == "edit" {
		q := b.Learning.Quality[n.ID]
		q.Corrections++
		b.Learning.Quality[n.ID] = q
	}
	delete(b.Marks, n.ID)
	if edit {
		return s.markEdited(id, b, action, now)
	}
	return nil
}

func (s *Server) archiveBeforeEdit(id string, b *windShelf, n shelfNote, now time.Time) error {
	n.Until = now.Add(30 * 24 * time.Hour).Unix()
	b.Archive = slices.DeleteFunc(b.Archive, func(x shelfNote) bool { return x.ID == n.ID })
	b.Archive = append(b.Archive, n)
	return s.storeShelf(id, b)
}

func (s *Server) writeShelfNote(id string, b *windShelf, n shelfNote, text string) error {
	if n.Card != nil {
		sk := *n.Card
		if text == "" {
			return os.Remove(filepath.Join(s.windSkillsDir(id), sk.Nom+".md"))
		}
		sk.Cos = text
		return s.saveWindSkill(id, sk)
	}
	lines := shelfLines(b.raw)
	var kept []string
	for _, line := range lines {
		if line != n.Text {
			kept = append(kept, line)
		} else if text != "" {
			kept = append(kept, text)
			text = ""
		}
	}
	return companion.ReplaceWindBrain(s.windStateDir(), id, strings.Join(kept, "\n"))
}

func (s *Server) markEdited(id string, b *windShelf, action string, now time.Time) error {
	after, err := s.readShelf(id, now)
	if err != nil {
		return err
	}
	for _, x := range after.Notes {
		if _, ok := b.Marks[x.ID]; !ok {
			b.Marks[x.ID] = shelfMark{Kind: "stable", Pinned: action == "edit"}
		}
	}
	return nil
}

// Manual saves through the original profile editors are pinned too.
func (s *Server) protectShelf(id, card string, forget bool) error {
	now := time.Now()
	b, err := s.readShelf(id, now)
	if err != nil {
		return err
	}
	for _, n := range b.Notes {
		if shelfCard(n) == card {
			b.Marks[n.ID] = shelfMark{Kind: "stable", Pinned: true}
		}
	}
	if forget {
		b.Archive = slices.DeleteFunc(b.Archive, func(n shelfNote) bool { return shelfCard(n) == card })
	}
	b.record("edit", respHash(card), now)
	return s.storeShelf(id, b)
}
func shelfCard(n shelfNote) string {
	if n.Card != nil {
		return n.Card.Nom
	}
	return ""
}
