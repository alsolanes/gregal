package gdocs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Organization is per account and per document store. Filing a shared
// document must not move any actual files, reorder the other readers'
// favorites, change its content version or send spurious editor events.
type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Placement struct {
	Folder  string `json:"folder,omitempty"`
	Starred bool   `json:"starred,omitempty"`
}
type Catalog struct {
	Revision int                  `json:"revision"`
	Folders  []Folder             `json:"folders"`
	Files    map[string]Placement `json:"files"`
}
type OrganizeRequest struct {
	Base    *int     `json:"base_revision"`
	Op      string   `json:"op"`
	Name    string   `json:"name"`
	Folder  string   `json:"folder"`
	IDs     []string `json:"ids"`
	Starred *bool    `json:"starred"`
}

const maxCatalog = 4 << 20

func (s *Store) catalog(owner string) (Catalog, string, error) {
	c := Catalog{Folders: []Folder{}, Files: map[string]Placement{}}
	key := sha256.Sum256([]byte(owner))
	dir := filepath.Join(s.Dir, ".library")
	file := filepath.Join(dir, hex.EncodeToString(key[:16])+".json")
	if err := realFolder(dir, false); os.IsNotExist(err) {
		return c, file, nil
	} else if err != nil {
		return c, file, err
	}
	f, err := os.Lstat(file)
	if os.IsNotExist(err) {
		return c, file, nil
	}
	if err != nil {
		return c, file, err
	}
	if !f.Mode().IsRegular() || f.Size() > maxCatalog {
		return c, file, ErrNotFound
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return c, file, err
	}
	if json.Unmarshal(data, &c) != nil || c.Files == nil || c.Revision < 0 {
		return Catalog{}, file, errors.New("invalid library file")
	}
	return c, file, nil
}
func (s *Store) Catalog(owner string) (Catalog, error) {
	defer s.lock()()
	c, _, e := s.catalog(owner)
	return c, e
}

func (s *Store) Organize(owner string, q OrganizeRequest) (Catalog, error) {
	defer s.lock()()
	c, path, e := s.catalog(owner)
	if e != nil {
		return Catalog{}, e
	}
	bad := func(reason string) (Catalog, error) { return Catalog{}, invalid{errors.New(reason)} }
	if q.Base == nil {
		return bad("base_revision is required")
	}
	if *q.Base != c.Revision {
		return Catalog{}, ErrNewerVersion
	}
	if len(q.IDs) > 200 {
		return bad("select at most 200 documents")
	}
	for _, id := range q.IDs {
		if e := s.requireFile(id); e != nil {
			return Catalog{}, e
		}
	}
	idx := -1
	name := strings.TrimSpace(q.Name)
	for i, f := range c.Folders {
		if f.ID == q.Folder {
			idx = i
		}
		if (q.Op == "create" || q.Op == "rename" && q.Folder != f.ID) && strings.EqualFold(name, f.Name) {
			return bad("a folder with that name already exists")
		}
	}
	if q.Op == "create" || q.Op == "rename" {
		if name == "" || utf8.RuneCountInString(name) > 72 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return bad("use a folder name with 1 to 72 characters")
		}
	}
	set := func(id string, v Placement) {
		if v == (Placement{}) {
			delete(c.Files, id)
		} else {
			c.Files[id] = v
		}
	}
	switch q.Op {
	case "create":
		if len(c.Folders) >= 200 || q.Folder != "" {
			return bad("cannot create folder")
		}
		q.Folder = newID(12)
		c.Folders = append(c.Folders, Folder{ID: q.Folder, Name: name})
	case "rename", "remove":
		if len(q.IDs) != 0 {
			return bad("folder operation does not accept document ids")
		}
		if idx < 0 {
			return Catalog{}, ErrNotFound
		}
		if q.Op == "rename" {
			c.Folders[idx].Name = name
		} else {
			c.Folders = append(c.Folders[:idx], c.Folders[idx+1:]...)
			for id, v := range c.Files {
				if v.Folder == q.Folder {
					v.Folder = ""
					set(id, v)
				}
			}
		}
	case "move":
		if len(q.IDs) == 0 {
			return bad("select a document")
		}
		if idx < 0 && q.Folder != "" {
			return Catalog{}, ErrNotFound
		}
	case "star":
		if q.Starred == nil || len(q.IDs) == 0 {
			return bad("select a document and set starred")
		}
	default:
		return bad("unknown library operation")
	}
	for _, id := range q.IDs {
		v := c.Files[id]
		if q.Op == "star" {
			v.Starred = *q.Starred
		} else {
			v.Folder = q.Folder
		}
		set(id, v)
	}
	c.Revision++
	data, e := json.Marshal(c)
	if e != nil {
		return Catalog{}, e
	}
	if len(data) > maxCatalog {
		return bad("library is full")
	}
	if e = realFolder(filepath.Dir(path), true); e != nil {
		return Catalog{}, e
	}
	if e = writeDocumentFile(path, data); e != nil {
		return Catalog{}, e
	}
	return c, nil
}
