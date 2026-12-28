package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

// The library spans live winds and immutable snapshots. Only legacy bulk
// exports retain all bodies. A compact detail keeps per-skill fingerprints
// so a preview can be checked again without sending the entire collection.
type libraryRead struct {
	compact, idsOnly, search bool
	item, name, key          string
}

func (q libraryRead) include(id string) bool { return q.item == "" || q.item == id }
func (q libraryRead) summary() bool          { return q.compact && q.item == "" }

func libraryKey(sk skills.Skill) string {
	return respHash(sk.Nom, sk.Titol, sk.Descripcio, sk.Cos)
}

func (i *windLibraryItem) revision() string {
	keys := i.SkillKeys
	if keys == nil {
		for _, sk := range i.Skills {
			keys = append(keys, libraryKey(sk))
		}
	}
	voice, _ := json.Marshal(i.Wind)
	return respHash(i.ID, i.Kind, string(voice), i.Memory, i.Knowledge, strings.Join(keys, "/"))
}

func (q libraryRead) add(i *windLibraryItem, sk skills.Skill) {
	sk.Font, sk.Dir = "", ""
	if q.compact {
		key := libraryKey(sk)
		if q.key != "" {
			if q.key != key || q.name != sk.Nom {
				return
			}
		} else {
			// The input may be backed by a very large markdown string.
			sk.Cos = ""
			sk.Nom, sk.Titol, sk.Descripcio = strings.Clone(sk.Nom), strings.Clone(sk.Titol), strings.Clone(sk.Descripcio)
		}
		i.SkillKeys = append(i.SkillKeys, key)
	}
	i.Skills = append(i.Skills, sk)
}

func (q libraryRead) finish(i *windLibraryItem) {
	if q.compact {
		i.Compact = true
		i.HasMemory, i.HasKnowledge = i.Memory != "", i.Knowledge != ""
		if q.summary() && !q.search {
			i.Memory, i.Knowledge, i.Wind.Persona = "", "", ""
		}
		if !q.summary() && q.key == "" {
			i.Revision = i.revision()
		}
	}
}

func (q libraryRead) live(s *Server, w companion.Wind, kind string) (windLibraryItem, error) {
	var item windLibraryItem
	if !q.compact {
		item = s.windSnapshot(w, kind)
		item.ID = kind + "-" + w.ID
		item.SkillCount = len(item.Skills)
		for i := range item.Skills {
			item.Skills[i].Font, item.Skills[i].Dir = "", ""
		}
		return item, nil
	}
	item = windLibraryItem{ID: kind + "-" + w.ID, Wind: w, Kind: kind, Created: time.Now().UTC()}
	headers := s.windHeaders(w.ID)
	item.SkillCount = len(headers)
	if q.summary() && !q.search {
		item.Compact = true
		item.Wind.Persona = ""
		item.HasMemory = hasWindText(companion.MemoryDir(s.windStateDir()), w.ID)
		item.HasKnowledge = hasWindText(companion.BrainDir(s.windStateDir()), w.ID)
		return item, nil
	}
	item.Memory = companion.LoadWindMemory(s.windStateDir(), w.ID)
	item.Knowledge = s.windBrain(w.ID)
	if !q.summary() {
		dir := s.windSkillsDir(w.ID)
		for _, h := range headers {
			if q.key != "" && h.Nom != q.name {
				continue
			}
			sk, ok := skills.OpenHeader(dir, h, 0)
			if !ok {
				return item, fmt.Errorf("library changed")
			}
			q.add(&item, sk)
		}
	}
	q.finish(&item)
	return item, nil
}

func hasWindText(dir, id string) bool {
	f, err := os.Lstat(filepath.Join(dir, companion.SlugWind(id)+".md"))
	return err == nil && f.Mode().IsRegular() && f.Size() > 0
}

func (q libraryRead) archive(path string) (windLibraryItem, error) {
	file, err := os.Open(path)
	if err != nil {
		return windLibraryItem{}, err
	}
	defer func() { _ = file.Close() }()
	return q.decodeArchive(file)
}

// A new snapshot writes its timestamp and count before skills. Older JSON
// may have the array first. Decode those entries one by one to bound memory.
func (q libraryRead) decodeArchive(r io.Reader) (windLibraryItem, error) {
	var i windLibraryItem
	d := json.NewDecoder(r)
	if err := libraryDelim(d, '{'); err != nil {
		return i, err
	}
	fields := map[string]any{
		"id": &i.ID, "kind": &i.Kind, "wind": &i.Wind, "created": &i.Created,
		"origin": &i.Origin, "memory": &i.Memory, "knowledge": &i.Knowledge, "skillCount": &i.SkillCount,
	}
	counted := false
	for d.More() {
		tok, err := d.Token()
		if err != nil {
			return i, err
		}
		key, _ := tok.(string)
		if key == "skills" {
			if q.summary() && counted && i.indexed() {
				q.finish(&i)
				return i, nil
			}
			if err = q.archiveSkills(d, &i); err != nil {
				return i, err
			}
			continue
		}
		if err = libraryField(d, fields[key]); err != nil {
			return i, err
		}
		counted = counted || key == "skillCount"
		if q.skipArchive(i) {
			return i, nil
		}
	}
	if err := libraryDelim(d, '}'); err != nil {
		return i, err
	}
	if _, end := d.Token(); !i.hasIdentity() || end != io.EOF {
		return i, fmt.Errorf("invalid archive identity")
	}
	q.finish(&i)
	return i, nil
}

func (i *windLibraryItem) indexed() bool {
	return i.hasIdentity() && !i.Created.IsZero() && i.SkillCount >= 0
}
func (i *windLibraryItem) hasIdentity() bool { return i.ID != "" && i.Kind != "" && i.Wind.ID != "" }
func (q libraryRead) skipArchive(i windLibraryItem) bool {
	return i.hasIdentity() && (q.idsOnly || !q.include(i.ID))
}

func libraryField(d *json.Decoder, field any) error {
	if field == nil {
		field = &json.RawMessage{}
	}
	return d.Decode(field)
}

func libraryDelim(d *json.Decoder, expected json.Delim) error {
	tok, err := d.Token()
	if err != nil {
		return err
	}
	if tok != expected {
		return fmt.Errorf("invalid wind archive")
	}
	return nil
}

func (q libraryRead) archiveSkills(d *json.Decoder, i *windLibraryItem) error {
	tok, err := d.Token()
	if err != nil {
		return err
	}
	i.SkillCount = 0
	if tok == nil {
		return nil
	}
	if tok != json.Delim('[') {
		return fmt.Errorf("invalid archived skills")
	}
	for d.More() {
		if q.summary() {
			if err = d.Decode(&struct{}{}); err != nil {
				return err
			}
		} else {
			var sk skills.Skill
			if err = d.Decode(&sk); err != nil {
				return err
			}
			q.add(i, sk)
		}
		i.SkillCount++
	}
	return libraryDelim(d, ']')
}

func (s *Server) publicLibrary(q libraryRead) ([]windLibraryItem, error) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	return s.readLibrary(q)
}

func (s *Server) showWindLibrary(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	export := params.Get("export")
	q := libraryRead{compact: params.Get("compact") == "1", item: params.Get("item"), name: params.Get("name"), key: params.Get("skill")}
	if export != "" {
		q = libraryRead{item: export}
	}
	if q.key != "" && (q.item == "" || q.name == "" || !q.compact) {
		http.Error(w, "invalid skill", http.StatusBadRequest)
		return
	}
	items, err := s.publicLibrary(q)
	if err != nil {
		http.Error(w, "could not read wind library", http.StatusInternalServerError)
		return
	}
	if q.item != "" && len(items) != 1 {
		http.Error(w, "unknown archive", http.StatusNotFound)
		return
	}
	if export != "" {
		w.Header().Set("Content-Disposition", "attachment; filename=wind-information.json")
		writeJSON(w, items[0])
		return
	}
	if q.key != "" {
		if len(items[0].Skills) != 1 {
			http.Error(w, "library_changed", http.StatusConflict)
			return
		}
		writeJSON(w, map[string]any{"item": q.item, "skill": q.key, "text": items[0].Skills[0].Cos})
		return
	}
	writeJSON(w, map[string]any{"items": items})
}

func (s *Server) searchWindLibrary(w http.ResponseWriter, query string) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 512 {
		http.Error(w, "invalid query", http.StatusBadRequest)
		return
	}
	items, err := s.publicLibrary(libraryRead{compact: true, search: true})
	if err != nil {
		http.Error(w, "could not read wind library", http.StatusInternalServerError)
		return
	}
	needle := foldText(query)
	matches := []string{}
	for _, i := range items {
		if strings.Contains(foldText(i.Wind.Name+" "+i.Memory+" "+i.Knowledge), needle) {
			matches = append(matches, i.ID)
		}
	}
	writeJSON(w, map[string]any{"matches": matches})
}
