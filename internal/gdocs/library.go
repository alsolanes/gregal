package gdocs

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// Summary is deliberately independent of the content. The home screen
// should not allocate every workbook or parse every slide just to list files.
type Summary struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Kind    string    `json:"kind"`
	Version int       `json:"version"`
	Updated time.Time `json:"updated"`
}

func (s *Store) Summaries() ([]Summary, error) {
	defer s.lock()()
	entries, e := os.ReadDir(s.Dir)
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	out := make([]Summary, 0, len(entries))
	buf := make([]byte, 4096)
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || !entry.Type().IsRegular() {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		file, e := s.path(id)
		if e != nil {
			return nil, e
		}
		v, e := readSummary(file, buf)
		if e != nil {
			return nil, e
		}
		if v.ID != id {
			return nil, ErrNotFound
		}
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

// Summary checks membership and reads just the metadata when opening a
// side panel. Do not follow links outside the document store.
func (s *Store) Summary(id string) (Summary, error) {
	defer s.lock()()
	name, e := s.path(id)
	if e != nil {
		return Summary{}, e
	}
	info, e := os.Lstat(name)
	if os.IsNotExist(e) || e == nil && !info.Mode().IsRegular() {
		return Summary{}, ErrNotFound
	}
	if e != nil {
		return Summary{}, e
	}
	item, e := readSummary(name, make([]byte, 4096))
	if e == nil && item.ID != id {
		return Summary{}, ErrNotFound
	}
	return item, e
}

func readSummary(filename string, buf []byte) (Summary, error) {
	f, e := os.Open(filename)
	if e != nil {
		return Summary{}, e
	}
	defer func() { _ = f.Close() }()
	n, e := io.ReadFull(f, buf)
	if e != nil && !errors.Is(e, io.ErrUnexpectedEOF) && !errors.Is(e, io.EOF) {
		return Summary{}, e
	}
	var v Summary
	// New compact files put all metadata before the first block. Older
	// versions stored the date at the end. Read those with a normal decoder.
	if i := bytes.Index(buf[:n], []byte(`,"blocks":`)); i > 0 {
		buf[i] = '}'
		if json.Unmarshal(buf[:i+1], &v) == nil && v.Version != 0 && !v.Updated.IsZero() {
			return v, nil
		}
	}
	if _, e = f.Seek(0, 0); e != nil {
		return v, e
	}
	e = json.NewDecoder(f).Decode(&v)
	return v, e
}

// ReadAndWatch has no gap between the initial document and the first event.
// It holds the same project lock as change until the subscription exists.
func (s *Store) ReadAndWatch(id string) (Doc, <-chan Change, func(), error) {
	defer s.lock()()
	doc, e := s.read(id)
	if e != nil {
		return Doc{}, nil, nil, e
	}
	events, stop := s.Watch(id)
	return doc, events, stop, nil
}

func (s *Store) MoveBlock(id, block, after string, base int) (Doc, error) {
	return s.change(id, func(d *Doc, version int, at time.Time) error {
		if base != d.Version {
			return ErrNewerVersion
		}
		if d.Kind == KindDoc || block == after {
			return invalid{errors.New("select a different slide or sheet")}
		}
		i := find(d, block)
		if i < 0 {
			return ErrBlockNotFound
		}
		b := d.Blocks[i]
		rows := append(d.Blocks[:i], d.Blocks[i+1:]...)
		atIndex := 0
		if after != "" {
			d.Blocks = rows
			j := find(d, after)
			if j < 0 {
				return ErrBlockNotFound
			}
			atIndex = j + 1
		}
		rows = append(rows, Block{})
		copy(rows[atIndex+1:], rows[atIndex:])
		b.Author, b.Updated, b.Version = AuthorUser, at, version
		rows[atIndex] = b
		d.Blocks = rows
		return nil
	})
}
