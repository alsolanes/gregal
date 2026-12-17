package gdocs

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// A named checkpoint is immutable, including when its content is restored.
// Images are immutable assets owned by the document. Reuse those names
// rather than duplicating the blobs for every save.
const (
	maxRevisionCount   = 60
	maxRevisionBytes   = 96 << 20
	maxRevisionContent = 64 << 20
)

type Revision struct {
	ID      string    `json:"id"`
	Label   string    `json:"label"`
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	Blocks  int       `json:"blocks"`
	Bytes   int64     `json:"bytes"`
}

func (s *Store) revisionPath(doc, key string) (string, error) {
	if _, e := s.path(doc); e != nil {
		return "", e
	}
	if len(key) != 16 || strings.IndexFunc(key, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) >= 0 {
		return "", ErrNotFound
	}
	return filepath.Join(s.Dir, doc, "versions", key+".gz"), nil
}

func (s *Store) revisions(id string) ([]Revision, error) {
	folder := filepath.Join(s.Dir, id, "versions")
	files, e := os.ReadDir(folder)
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	out := make([]Revision, 0, len(files))
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".gz") || !f.Type().IsRegular() {
			continue
		}
		key := strings.TrimSuffix(f.Name(), ".gz")
		path, e := s.revisionPath(id, key)
		if e != nil {
			return nil, e
		}
		file, e := os.Open(path)
		if e != nil {
			return nil, e
		}
		head, e := bufio.NewReader(file).ReadSlice('\n')
		if err := file.Close(); err != nil {
			return nil, err
		}
		var rev Revision
		if e != nil || json.Unmarshal(head, &rev) != nil || rev.ID != key {
			return nil, errors.New("invalid revision header")
		}
		stat, e := f.Info()
		if e != nil {
			return nil, e
		}
		rev.Bytes = stat.Size()
		out = append(out, rev)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

func (s *Store) requireFile(id string) error {
	path, e := s.path(id)
	if e != nil {
		return e
	}
	f, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return ErrNotFound
	}
	if e != nil {
		return e
	}
	if !f.Mode().IsRegular() {
		return ErrNotFound
	}
	return nil
}

func (s *Store) Revisions(id string) ([]Revision, error) {
	defer s.lock()()
	if err := s.requireFile(id); err != nil {
		return nil, err
	}
	return s.revisions(id)
}

func (s *Store) SaveRevision(id, label string, base int) (Revision, error) {
	label = strings.TrimSpace(label)
	if label == "" || utf8.RuneCountInString(label) > 100 {
		return Revision{}, invalid{errors.New("give the version a name up to 100 characters")}
	}
	defer s.lock()()
	d, e := s.read(id)
	if e != nil {
		return Revision{}, e
	}
	if base != d.Version {
		return Revision{}, ErrNewerVersion
	}
	items, e := s.revisions(id)
	if e != nil {
		return Revision{}, e
	}
	if len(items) >= maxRevisionCount {
		return Revision{}, invalid{fmt.Errorf("up to %d named versions per document", maxRevisionCount)}
	}
	used := int64(0)
	for _, it := range items {
		used += it.Bytes
	}
	rev := Revision{ID: newID(16), Label: label, Version: d.Version, At: time.Now().UTC(), Blocks: len(d.Blocks)}
	data, e := json.Marshal(d)
	if e != nil {
		return Revision{}, e
	}
	if len(data) > maxRevisionContent {
		return Revision{}, invalid{errors.New("document too large to snapshot")}
	}
	var buf bytes.Buffer
	if e = json.NewEncoder(&buf).Encode(rev); e != nil {
		return Revision{}, e
	}
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if _, e = zw.Write(data); e != nil {
		return Revision{}, e
	}
	if e = zw.Close(); e != nil {
		return Revision{}, e
	}
	rev.Bytes = int64(buf.Len())
	if used+rev.Bytes > maxRevisionBytes {
		return Revision{}, invalid{errors.New("this document's versions would exceed 96 MiB")}
	}
	path, e := s.revisionPath(id, rev.ID)
	if e != nil {
		return Revision{}, e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return Revision{}, e
	}
	if e = writeDocumentFile(path, buf.Bytes()); e != nil {
		return Revision{}, e
	}
	return rev, nil
}

func (s *Store) DropRevision(id, key string) error {
	defer s.lock()()
	if err := s.requireFile(id); err != nil {
		return err
	}
	path, e := s.revisionPath(id, key)
	if e != nil {
		return e
	}
	if e = os.Remove(path); os.IsNotExist(e) {
		return ErrNotFound
	}
	return e
}

func (s *Store) RevisionDoc(id, key string) (Doc, error) {
	defer s.lock()()
	if err := s.requireFile(id); err != nil {
		return Doc{}, err
	}
	path, e := s.revisionPath(id, key)
	if e != nil {
		return Doc{}, e
	}
	file, e := os.Open(path)
	if os.IsNotExist(e) {
		return Doc{}, ErrNotFound
	}
	if e != nil {
		return Doc{}, e
	}
	defer func() { _ = file.Close() }()
	rd := bufio.NewReader(file)
	header, e := rd.ReadSlice('\n')
	var rev Revision
	if e != nil || json.Unmarshal(header, &rev) != nil || rev.ID != key {
		return Doc{}, errors.New("invalid revision metadata")
	}
	gz, e := gzip.NewReader(rd)
	if e != nil {
		return Doc{}, e
	}
	defer func() { _ = gz.Close() }()
	raw, e := io.ReadAll(io.LimitReader(gz, maxRevisionContent+1))
	if e != nil {
		return Doc{}, e
	}
	var d Doc
	if len(raw) > maxRevisionContent || json.Unmarshal(raw, &d) != nil || d.ID != id || d.Version != rev.Version {
		return Doc{}, errors.New("invalid saved version")
	}
	return d, nil
}

// RestoreRevision torna el document a una versió desada. Amb keep, abans
// desa el contingut actual com a versió amb aquest nom, perquè restaurar no
// llenci res: si no s'hi pot desar (límit de versions), no restaura.
// hasRevisionOf diu si el contingut d'aquesta versió ja és a l'historial.
func (s *Store) hasRevisionOf(id string, version int) bool {
	items, _ := s.Revisions(id)
	for _, it := range items {
		if it.Version == version {
			return true
		}
	}
	return false
}

func (s *Store) RestoreRevision(id, key string, base int, keep string) (Doc, error) {
	before, err := s.RevisionDoc(id, key)
	if err != nil {
		return Doc{}, err
	}
	if strings.TrimSpace(keep) != "" && !s.hasRevisionOf(id, base) {
		if _, err = s.SaveRevision(id, keep, base); err != nil {
			return Doc{}, err
		}
	}
	return s.RestoreEdit(before, base)
}
