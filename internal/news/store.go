package news

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"gregal/internal/privatefile"
)

const maxSections = 12
const maxSaved = 160
const maxStore = 6 << 20

type Section struct {
	ID          string    `json:"id"`
	Term        string    `json:"term"`
	Edition     string    `json:"edition"`
	Minutes     int       `json:"minutes"`
	Style       string    `json:"style"`
	Paused      bool      `json:"paused"`
	Updated     int64     `json:"updated"`
	Checked     int64     `json:"checked"`
	Next        int64     `json:"next"`
	Unavailable []string  `json:"unavailable,omitempty"`
	Articles    []Article `json:"articles"`
	Busy        bool      `json:"busy,omitempty"`
}

type Desk struct {
	Sections []Section `json:"sections"`
	Saved    []Article `json:"saved"`
	Revision string    `json:"revision"`
}

// A section can start refreshing before its results change on disk.
// Encode that transient bitset in the cache validator, never the topics.
func (d Desk) ETag() string {
	var busy uint16
	for i, s := range d.Sections {
		if s.Busy {
			busy |= 1 << i
		}
	}
	return strconv.Quote(d.Revision + "-" + strconv.FormatUint(uint64(busy), 16))
}

// Reading an item is global to this reader, including bookmarks and
// headlines common to more than one topic.
func (d *Desk) mark(id string, read bool) {
	for _, s := range d.Sections {
		for i := range s.Articles {
			if s.Articles[i].ID == id {
				s.Articles[i].Read = read
			}
		}
	}
	for i := range d.Saved {
		if d.Saved[i].ID == id {
			d.Saved[i].Read = read
		}
	}
}
func (d Desk) readIDs() map[string]bool {
	seen := map[string]bool{}
	for _, s := range d.Sections {
		for _, a := range s.Articles {
			if a.Read {
				seen[a.ID] = true
			}
		}
	}
	for _, a := range d.Saved {
		if a.Read {
			seen[a.ID] = true
		}
	}
	return seen
}

type Command struct {
	Action   string `json:"action"`
	ID       string `json:"id"`
	Term     string `json:"term"`
	Edition  string `json:"edition"`
	Minutes  int    `json:"minutes"`
	Style    string `json:"style"`
	Article  string `json:"article"`
	Revision string `json:"revision"`
}

var (
	ErrInvalid   = errors.New("invalid")
	ErrConflict  = errors.New("changed")
	ErrMissing   = errors.New("missing")
	ErrDuplicate = errors.New("duplicate")
	ErrFull      = errors.New("full")
	ErrCooling   = errors.New("cooldown")
	ErrStorage   = errors.New("storage")
)

type Service struct {
	mu      sync.Mutex
	fetch   Fetcher
	pending map[string]*flight
	slots   chan struct{}
	clock   func() time.Time
}

func New(fetch Fetcher) *Service {
	return &Service{fetch: fetch, pending: map[string]*flight{}, slots: make(chan struct{}, 3), clock: time.Now}
}

type flight struct{ cancel context.CancelFunc }

func load(root string) (Desk, error) {
	var d Desk
	if root == "" || !filepath.IsAbs(root) {
		return d, ErrStorage
	}
	path := filepath.Join(root, "news.json")
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Desk{Sections: []Section{}, Saved: []Article{}}, nil
	}
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxStore {
		return d, ErrStorage
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &d) != nil || len(d.Sections) > maxSections || len(d.Saved) > maxSaved || d.Revision == "" {
		return Desk{}, ErrStorage
	}
	return d, nil
}

func save(root string, d *Desk) error {
	path := filepath.Join(root, "news.json")
	if os.MkdirAll(root, 0700) != nil {
		return ErrStorage
	}
	if info, e := os.Lstat(path); e == nil && !info.Mode().IsRegular() {
		return ErrStorage
	}
	d.Revision = rand.Text()[:16]
	for i := range d.Sections {
		d.Sections[i].Busy = false
	}
	b, err := json.Marshal(d)
	if err != nil || len(b) > maxStore || privatefile.Write(path, b) != nil {
		return ErrStorage
	}
	return nil
}

func position(d Desk, id string) int {
	return slices.IndexFunc(d.Sections, func(s Section) bool { return s.ID == id })
}

func cleanTerm(term string) string {
	term = strings.Join(strings.Fields(term), " ")
	if len(words(term)) == 0 || utf8.RuneCountInString(term) > 100 || strings.ContainsAny(term, "<>") {
		return ""
	}
	for _, r := range term {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return ""
		}
	}
	return term
}

func settings(c Command, d Desk) (Section, error) {
	term := cleanTerm(c.Term)
	if term == "" || !slices.Contains([]string{"ca", "en", "es", "local"}, c.Edition) ||
		!slices.Contains([]int{15, 30, 60, 180, 360, 1440}, c.Minutes) ||
		!slices.Contains([]string{"auto", "world", "tech", "nature", "culture", "sport", "city"}, c.Style) {
		return Section{}, ErrInvalid
	}
	for _, s := range d.Sections {
		if s.ID != c.ID && strings.EqualFold(s.Term, term) && s.Edition == c.Edition {
			return Section{}, ErrDuplicate
		}
	}
	return Section{ID: c.ID, Term: term, Edition: c.Edition, Minutes: c.Minutes, Style: c.Style, Articles: []Article{}}, nil
}

func (s *Service) snapshot(root string, d Desk) Desk {
	for i, v := range d.Sections {
		d.Sections[i].Busy = s.pending[filepath.Join(root, v.ID)] != nil
	}
	return d
}

func (s *Service) cancel(root, id string) {
	key := filepath.Join(root, id)
	if old := s.pending[key]; old != nil {
		old.cancel()
		delete(s.pending, key)
	}
}

// Network I/O is outside the lock. Merge into the *current* desk so a read,
// bookmark, edit or deletion made during the request is never undone.
func (s *Service) refresh(parent context.Context, root string, sec Section) bool {
	key := filepath.Join(root, sec.ID)
	if s.pending[key] != nil {
		return true
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return false
	}
	ctx, cancel := context.WithTimeout(parent, 18*time.Second)
	work := &flight{cancel}
	s.pending[key] = work
	go func() {
		defer func() { <-s.slots; cancel() }()
		articles, failed := s.fetch(ctx, sec, s.clock())
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.pending[key] != work {
			return
		}
		delete(s.pending, key)
		if parent.Err() != nil {
			return
		}
		d, err := load(root)
		if err != nil {
			return
		}
		i := position(d, sec.ID)
		if i < 0 {
			return
		}
		item := &d.Sections[i]
		if item.Term != sec.Term || item.Edition != sec.Edition {
			return
		}
		now := s.clock().UTC()
		item.Checked = now.Unix()
		item.Unavailable = failed
		interval := item.Minutes
		if len(failed) < 2 {
			seen := d.readIDs()
			item.Articles = merge(articles, item.Articles, now)
			for j, a := range item.Articles {
				if seen[a.ID] {
					item.Articles[j].Read = true
				}
			}
			item.Updated = now.Unix()
		} else {
			// Keep the last good edition intact while offline.
			interval = min(interval, 30)
		}
		item.Next = now.Add(time.Duration(interval) * time.Minute).Unix()
		_ = save(root, &d)
	}()
	return true
}

func (s *Service) Read(root string) (Desk, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := load(root)
	if err != nil {
		return Desk{}, err
	}
	return s.snapshot(root, d), nil
}

// Due performs no network access for an empty, paused or up-to-date desk.
// Each section is fetched at most once concurrently across all tabs.
func (s *Service) Due(ctx context.Context, root string) {
	_, _ = s.Open(ctx, root)
}

// Open combines the refresh check and snapshot under a single lock and
// reads the private archive just once, including on conditional requests.
func (s *Service) Open(ctx context.Context, root string) (Desk, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := load(root)
	if err != nil {
		return Desk{}, err
	}
	now := s.clock().Unix()
	for _, v := range d.Sections {
		if !v.Paused && now >= v.Next && ctx.Err() == nil {
			if !s.refresh(ctx, root, v) {
				break
			}
		}
	}
	return s.snapshot(root, d), nil
}

func (s *Service) Change(root string, c Command) (Desk, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := load(root)
	if err != nil {
		return Desk{}, err
	}
	i := position(d, c.ID)
	bookmark := c.ID == "" && (c.Action == "read" || c.Action == "unread")
	if c.Action != "add" && c.Action != "unsave" && i < 0 && !bookmark {
		return Desk{}, ErrMissing
	}
	var cancel, start bool
	now := s.clock()
	switch c.Action {
	case "add":
		if len(d.Sections) >= maxSections {
			return Desk{}, ErrFull
		}
		c.ID = rand.Text()[:18]
		v, e := settings(c, d)
		if e != nil {
			return Desk{}, e
		}
		i = len(d.Sections)
		d.Sections = append(d.Sections, v)
		start = true
	case "edit", "remove":
		if d.Revision != c.Revision {
			return Desk{}, ErrConflict
		}
		if c.Action == "remove" {
			d.Sections = slices.Delete(d.Sections, i, i+1)
			cancel = true
			break
		}
		next, e := settings(c, d)
		if e != nil {
			return Desk{}, e
		}
		old := d.Sections[i]
		if old.Term == next.Term && old.Edition == next.Edition {
			old.Style, old.Minutes = next.Style, next.Minutes
			old.Next = old.Checked + int64(old.Minutes*60)
			d.Sections[i] = old
		} else {
			next.Paused = old.Paused
			d.Sections[i] = next
			cancel, start = true, !next.Paused
		}
	case "pause", "resume":
		p := c.Action == "pause"
		d.Sections[i].Paused = p
		cancel = p
		start = !p && now.Unix() >= d.Sections[i].Next
	case "refresh":
		v := d.Sections[i]
		if v.Checked != 0 && now.Unix()-v.Checked < 30 {
			return Desk{}, ErrCooling
		}
		if !s.refresh(context.Background(), root, v) {
			return Desk{}, ErrCooling
		}
		return s.snapshot(root, d), nil
	case "read", "unread", "save":
		list := d.Saved
		if !bookmark {
			list = d.Sections[i].Articles
		}
		j := slices.IndexFunc(list, func(a Article) bool { return a.ID == c.Article })
		if j < 0 {
			return Desk{}, ErrMissing
		}
		if c.Action == "save" {
			if !slices.ContainsFunc(d.Saved, func(a Article) bool { return a.ID == c.Article }) {
				if len(d.Saved) >= maxSaved {
					return Desk{}, ErrFull
				}
				d.Saved = append([]Article{list[j]}, d.Saved...)
			}
		} else {
			d.mark(c.Article, c.Action == "read")
		}
	case "unsave":
		d.Saved = slices.DeleteFunc(d.Saved, func(a Article) bool { return a.ID == c.Article })
	case "read_all":
		for _, a := range d.Sections[i].Articles {
			d.mark(a.ID, true)
		}
	case "pin":
		entry := d.Sections[i]
		copy(d.Sections[1:i+1], d.Sections[:i])
		d.Sections[0] = entry
	default:
		return Desk{}, ErrInvalid
	}
	if save(root, &d) != nil {
		return Desk{}, ErrStorage
	}
	if cancel {
		s.cancel(root, c.ID)
	}
	if start {
		s.refresh(context.Background(), root, d.Sections[i])
	}
	return s.snapshot(root, d), nil
}
