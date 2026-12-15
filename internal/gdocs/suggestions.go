package gdocs

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// A suggestion contains the exact visible text to change, never a document
// supplied at acceptance time. Start is the byte offset in the stored block.
// Position is an editor hint. The editor checks the parsed text and marks
// before offering acceptance. Only the server performs the substitution.
type Suggestion struct {
	ID       string    `json:"id"`
	Block    string    `json:"block"`
	Base     int       `json:"base_version"`
	Start    int       `json:"start"`
	Position int       `json:"position"`
	Quote    string    `json:"quote"`
	Text     string    `json:"text"`
	Note     string    `json:"note,omitempty"`
	At       time.Time `json:"at"`
	State    string    `json:"state"`
	Applied  int       `json:"applied,omitempty"`
	Stale    bool      `json:"stale,omitempty"` // computed on a copy
}

type SuggestionEdit struct {
	Op       string `json:"op"`
	ID       string `json:"id,omitempty"`
	Block    string `json:"block,omitempty"`
	Base     int    `json:"base_version,omitempty"`
	Start    int    `json:"start,omitempty"`
	Position int    `json:"position,omitempty"`
	Quote    string `json:"quote,omitempty"`
	Text     string `json:"text,omitempty"`
	Note     string `json:"note,omitempty"`
}

func (item Suggestion) replace(b Block, reverse bool) (string, bool) {
	version, before, after := item.Base, item.Quote, item.Text
	if reverse {
		version, before, after = item.Applied, item.Text, item.Quote
	}
	if b.Version != version || item.Start < 0 || item.Start > len(b.MD) || !strings.HasPrefix(b.MD[item.Start:], before) {
		return "", false
	}
	text := b.MD[:item.Start] + after + b.MD[item.Start+len(before):]
	return text, strings.TrimSpace(text) != ""
}

func (d Doc) PendingSuggestions() int {
	n := 0
	for _, item := range d.suggestions {
		if item.State == "pending" {
			n++
		}
	}
	return n
}

func (d Doc) suggestionChange() Change {
	return Change{Op: "suggestions", Version: d.Version, Author: AuthorUser, Pending: d.PendingSuggestions()}
}

func (d Doc) listSuggestions() []Suggestion {
	items := append([]Suggestion{}, d.suggestions...)
	versions := make(map[string]int, len(items))
	if len(items) > 0 {
		for _, b := range d.Blocks {
			versions[b.ID] = b.Version
		}
	}
	for i, item := range items {
		current := versions[item.Block]
		items[i].Stale = (item.State == "pending" && current != item.Base) || (item.State == "accepted" && current != item.Applied)
	}
	return items
}

func (s *Store) Suggestions(id string) ([]Suggestion, error) {
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return nil, err
	}
	if err = sameKind(&d, KindDoc); err != nil {
		return nil, err
	}
	return d.listSuggestions(), nil
}

func singleLine(text string, limit int) bool {
	return strings.TrimSpace(text) != "" && utf8.ValidString(text) && utf8.RuneCountInString(text) <= limit &&
		strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }) < 0
}

func (d Doc) suggestion(id string) int {
	for i, q := range d.suggestions {
		if q.ID == id {
			return i
		}
	}
	return -1
}

// Acceptance and its receipt share a single atomic write, including undo.
// Submitting or declining a suggestion never advances the content revision.
func (s *Store) Suggest(id string, q SuggestionEdit) ([]Suggestion, error) {
	if q.Op == "accept" || q.Op == "undo" {
		undo := q.Op == "undo"
		d, err := s.change(id, func(d *Doc, v int, at time.Time) error {
			if err := sameKind(d, KindDoc); err != nil {
				return err
			}
			i := d.suggestion(q.ID)
			if i < 0 {
				return ErrNotFound
			}
			item := &d.suggestions[i]
			k := find(d, item.Block)
			if k < 0 || (undo && item.State != "accepted") || (!undo && item.State != "pending") {
				return ErrNewerVersion
			}
			b := &d.Blocks[k]
			md, ok := item.replace(*b, undo)
			if !ok {
				return ErrNewerVersion
			}
			b.MD, b.Author, b.Version, b.Updated = md, AuthorUser, v, at
			if undo {
				item.State = "undone"
			} else {
				item.State, item.Applied = "accepted", v
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		return d.listSuggestions(), nil
	}
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return nil, err
	}
	if err = sameKind(&d, KindDoc); err != nil {
		return nil, err
	}
	switch q.Op {
	case "propose":
		q.Note = strings.TrimSpace(q.Note)
		if q.ID != "" || q.Position < 1 || q.Position > 1<<24 || q.Start < 0 || q.Base < 1 ||
			!singleLine(q.Text, 1200) || !singleLine(q.Quote, 480) || !utf8.ValidString(q.Note) ||
			utf8.RuneCountInString(q.Note) > 1200 || q.Quote == q.Text || len(d.suggestions) >= 200 {
			return nil, invalid{errors.New("use a selection of up to 480 characters, a change and optional note of up to 1200 characters each, and at most 200 suggestions")}
		}
		item := Suggestion{ID: newID(16), Block: q.Block, Base: q.Base, Start: q.Start, Position: q.Position,
			Quote: q.Quote, Text: q.Text, Note: q.Note, At: time.Now().UTC(), State: "pending"}
		k := find(&d, item.Block)
		if k < 0 {
			return nil, ErrBlockNotFound
		}
		if _, ok := item.replace(d.Blocks[k], false); !ok {
			return nil, ErrNewerVersion
		}
		// A lost response followed by a retry must not duplicate a proposal.
		for _, other := range d.suggestions {
			if other.State == "pending" && item.Block == other.Block && item.Base == other.Base && item.Start == other.Start &&
				item.Quote == other.Quote && item.Text == other.Text && item.Position == other.Position && item.Note == other.Note {
				return d.listSuggestions(), nil
			}
		}
		d.suggestions = append(d.suggestions, item)
	case "decline", "delete":
		i := d.suggestion(q.ID)
		if i < 0 {
			return nil, ErrNotFound
		}
		if q.Op == "decline" {
			if d.suggestions[i].State != "pending" {
				return nil, ErrNewerVersion
			}
			d.suggestions[i].State = "declined"
		} else {
			if d.suggestions[i].State == "pending" {
				return nil, ErrNewerVersion
			}
			d.suggestions = append(d.suggestions[:i], d.suggestions[i+1:]...)
		}
	default:
		return nil, invalid{errors.New("unknown suggestion action")}
	}
	if err = s.write(d); err != nil {
		return nil, err
	}
	s.notify(id, []Change{d.suggestionChange()})
	return d.listSuggestions(), nil
}
