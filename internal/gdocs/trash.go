package gdocs

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// A trash entry owns a document plus the complete side directory: images,
// comments and revisions. The opaque key is scoped to one project/profile.
// Older releases used only the timestamp, without the random suffix.
type RemovedDoc struct {
	Summary
	Key     string    `json:"key"`
	Removed time.Time `json:"removed"`
}

const removedDate = "20060102T150405"

var removedKey = regexp.MustCompile(`^([a-z0-9]{1,64})-([0-9]{8}T[0-9]{6})(?:-[a-z0-9]{8})?$`)

func realFolder(path string, create bool) error {
	if create {
		if err := os.MkdirAll(path, 0700); err != nil {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) trashEntry(key string, buf []byte) (RemovedDoc, error) {
	parts := removedKey.FindStringSubmatch(key)
	if parts == nil || parts[1] == "trash" {
		return RemovedDoc{}, ErrNotFound
	}
	id := parts[1]
	at, e := time.Parse(removedDate, parts[2])
	if e != nil {
		return RemovedDoc{}, ErrNotFound
	}
	dir := filepath.Join(s.Dir, "trash", key)
	if realFolder(dir, false) != nil {
		return RemovedDoc{}, ErrNotFound
	}
	filename := filepath.Join(dir, id+".json")
	file, e := os.Lstat(filename)
	if e != nil || !file.Mode().IsRegular() {
		return RemovedDoc{}, ErrNotFound
	}
	v, e := readSummary(filename, buf)
	if e != nil || v.ID != id || v.Version < 1 {
		return RemovedDoc{}, ErrNotFound
	}
	return RemovedDoc{Summary: v, Key: key, Removed: at}, nil
}

func (s *Store) Trash() ([]RemovedDoc, error) {
	defer s.lock()()
	dir := filepath.Join(s.Dir, "trash")
	out := []RemovedDoc{}
	if err := realFolder(dir, false); os.IsNotExist(err) {
		return out, nil
	} else if err != nil {
		return nil, err
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	buf := make([]byte, 4096)
	for _, f := range entries {
		if !f.IsDir() {
			continue
		}
		v, e := s.trashEntry(f.Name(), buf)
		if e != nil {
			continue
		}
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Removed.After(out[j].Removed) })
	return out, nil
}

// With the store locked, move assets before publishing the new JSON name.
// Do not merge directories or replace any file already at the destination.
// A failed final rename puts the original directory back in place.
func moveStoredDoc(id, source, dest string) error {
	from, to := filepath.Join(source, id), filepath.Join(dest, id)
	for _, p := range []string{to, to + ".json"} {
		if _, e := os.Lstat(p); e == nil {
			return ErrNewerVersion
		} else if !os.IsNotExist(e) {
			return e
		}
	}
	info, e := os.Lstat(from + ".json")
	if e != nil || !info.Mode().IsRegular() {
		return ErrNotFound
	}
	var assets bool
	if err := realFolder(from, false); err == nil {
		if err = os.Rename(from, to); err != nil {
			return err
		}
		assets = true
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(from+".json", to+".json"); err != nil {
		if assets {
			return errors.Join(err, os.Rename(to, from))
		}
		return err
	}
	return nil
}

// RemoveAt rejects a stale library action while keeping older clients which
// pass no document version compatible.
func (s *Store) RemoveAt(id, author string, version int) error {
	defer s.lock()()
	key := id + "-" + time.Now().UTC().Format(removedDate) + "-" + newID(8)
	if id == "trash" || !removedKey.MatchString(key) {
		return ErrNotFound
	}
	d, err := s.read(id)
	if err != nil {
		return err
	}
	if version != 0 && version != d.Version {
		return ErrNewerVersion
	}
	base := filepath.Join(s.Dir, "trash")
	if err := realFolder(base, true); err != nil {
		return err
	}
	dir := filepath.Join(base, key)
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := moveStoredDoc(id, s.Dir, dir); err != nil {
		_ = os.Remove(dir) // empty directories only
		return err
	}
	s.notify(id, []Change{{Op: "remove", Version: d.Version + 1, Author: author}})
	s.closeWatchers(id)
	return nil
}

func (s *Store) RestoreRemoved(key string) (Summary, error) {
	defer s.lock()()
	if realFolder(filepath.Join(s.Dir, "trash"), false) != nil {
		return Summary{}, ErrNotFound
	}
	v, e := s.trashEntry(key, make([]byte, 4096))
	if e != nil {
		return Summary{}, e
	}
	// Keep the ID (links, comment anchors and image paths depend on it).
	// Refuse to reintroduce a link or other special file through a side folder.
	source := *s
	source.Dir = filepath.Join(s.Dir, "trash", v.Key)
	if err := filepath.WalkDir(source.Dir, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && !d.Type().IsRegular() || d.Type()&os.ModeSymlink != 0 {
			return ErrNotFound
		}
		return nil
	}); err != nil {
		return Summary{}, err
	}
	for _, name := range []string{v.ID, v.ID + ".json"} {
		if _, e := os.Lstat(filepath.Join(s.Dir, name)); e == nil {
			return Summary{}, ErrNewerVersion
		} else if !os.IsNotExist(e) {
			return Summary{}, e
		}
	}
	d, e := source.read(v.ID)
	if e != nil {
		return Summary{}, e
	}
	if d.Version != v.Version || d.Version < 1 || strings.TrimSpace(d.Title) == "" {
		return Summary{}, ErrNotFound
	}
	// Invalidate pre-deletion writes and receipts, including stale per-block
	// edits from a suspended tab. The remove event already consumed N+1.
	d.Version += 2
	d.Updated = time.Now().UTC()
	d.receipts = nil
	for i := range d.Blocks {
		d.Blocks[i].Version = d.Version
	}
	if e = source.write(d); e != nil {
		return Summary{}, e
	}
	if e = moveStoredDoc(v.ID, source.Dir, s.Dir); e != nil {
		return Summary{}, e
	}
	_ = os.Remove(source.Dir)
	v.Version = d.Version
	v.Updated = d.Updated
	return v.Summary, nil
}
