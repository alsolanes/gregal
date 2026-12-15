package gdocs

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// Comments live with their document. A quote remains readable even when its
// block has been rewritten. An annotation never overwrites a text edit.
type Comment struct {
	ID       string    `json:"id"`
	Block    string    `json:"block,omitempty"`
	Quote    string    `json:"quote,omitempty"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
	Resolved bool      `json:"resolved,omitempty"`
}
type CommentEdit struct {
	Op    string `json:"op"`
	ID    string `json:"id"`
	Block string `json:"block"`
	Quote string `json:"quote"`
	Text  string `json:"text"`
}

func (s *Store) comments(id string) ([]Comment, error) {
	if e := s.requireFile(id); e != nil {
		return nil, e
	}
	out := []Comment{}
	data, e := os.ReadFile(filepath.Join(s.Dir, id, "comments.json"))
	if os.IsNotExist(e) {
		return out, nil
	}
	if e != nil {
		return nil, e
	}
	e = json.Unmarshal(data, &out)
	return out, e
}

func (s *Store) Comments(id string) ([]Comment, error) {
	defer s.lock()()
	return s.comments(id)
}

func (s *Store) Annotate(id string, op CommentEdit) ([]Comment, error) {
	defer s.lock()()
	items, e := s.comments(id)
	if e != nil {
		return nil, e
	}
	d, e := s.read(id)
	if e != nil {
		return nil, e
	}
	switch op.Op {
	case "add":
		op.Text = strings.TrimSpace(op.Text)
		op.Quote = strings.TrimSpace(op.Quote)
		if op.Text == "" || utf8.RuneCountInString(op.Text) > 2400 || utf8.RuneCountInString(op.Quote) > 480 || len(items) >= 500 {
			return nil, invalid{errors.New("use 1–2400 characters, a selection of up to 480 characters, and at most 500 comments")}
		}
		if op.Block != "" && find(&d, op.Block) < 0 {
			return nil, ErrBlockNotFound
		}
		items = append(items, Comment{ID: newID(16), Block: op.Block, Text: op.Text, Quote: op.Quote, At: time.Now().UTC()})
	case "resolve", "reopen", "delete":
		index := -1
		for i, item := range items {
			if item.ID == op.ID {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, ErrNotFound
		}
		if op.Op == "delete" {
			items = append(items[:index], items[index+1:]...)
		} else {
			items[index].Resolved = op.Op == "resolve"
		}
	default:
		return nil, invalid{errors.New("unknown comment operation")}
	}
	file := filepath.Join(s.Dir, id, "comments.json")
	if e = os.MkdirAll(filepath.Dir(file), 0700); e != nil {
		return nil, e
	}
	data, e := json.Marshal(items)
	if e != nil {
		return nil, e
	}
	if e = writeDocumentFile(file, data); e != nil {
		return nil, e
	}
	s.notify(id, []Change{{Op: "comments", Version: d.Version, Author: AuthorUser}})
	return items, nil
}
