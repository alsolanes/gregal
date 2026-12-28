package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/skillimport"
	"gregal/internal/skills"
)

const (
	maxProfileCard  = 256 << 10
	maxProfileBatch = 8 << 20
)

var (
	errProfileSize    = errors.New("profile selection exceeds 8 MiB")
	errProfileChanged = errors.New("profile changed")
	errCardSelection  = errors.New("invalid profile selection")
	inheritedTools    = regexp.MustCompile(`(?i)\b(?:skill_view|skill_manage|skills_list|execute_code|delegate_task|send_message)\b|\$HERMES_HOME`)
)

// The UI sees descriptive fields and opaque references. Paths are computed
// exclusively during server-side discovery under this account's profile.
type profileSkillEntry struct {
	skillCard
	rel string
}

func (src skillSource) catalog() []profileSkillEntry {
	dir := filepath.Join(src.home, "skills")
	if !profileDir(dir) {
		return nil
	}
	found, _ := skillimport.Discover(src.home)
	var out []profileSkillEntry
	for _, f := range found {
		if f.State == "archived" || !importableCard(f.Name, f.Description) {
			continue
		}
		rel, err := filepath.Rel(dir, filepath.Join(f.Dir, "SKILL.md"))
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		info, err := os.Lstat(filepath.Join(dir, rel))
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxProfileCard {
			continue
		}
		category := filepath.Dir(filepath.Dir(rel))
		if category == "." {
			category = ""
		}
		token := respHash(src.ID, rel, f.Name, f.Description, fmt.Sprint(f.ByAgent, f.Bundled))
		out = append(out, profileSkillEntry{skillCard: skillCard{Name: f.Name, Description: f.Description,
			Category: filepath.ToSlash(category), Learned: f.ByAgent, Bundled: f.Bundled, Ref: token, Size: info.Size()}, rel: rel})
	}
	return out
}

func importableCard(name, description string) bool {
	return validWindSkillName(name) && filepath.IsLocal(name+".md") &&
		!strings.ContainsAny(description, "\r\n") && len(description) <= 4096
}

func (item profileSkillEntry) read(root *os.Root) (string, error) {
	info, err := root.Lstat(item.rel)
	if err != nil || !info.Mode().IsRegular() || info.Size() != item.Size {
		return "", errProfileChanged
	}
	f, err := root.Open(item.rel)
	if err != nil {
		return "", errProfileChanged
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxProfileCard+1))
	if err != nil || int64(len(raw)) != item.Size {
		return "", errProfileChanged
	}
	text := string(raw)
	sk, ok := skills.ParseNamed(text, "", filepath.Base(filepath.Dir(item.rel)))
	if !ok || sk.Nom != item.Name || sk.Descripcio != item.Description {
		return "", errProfileChanged
	}
	return text, nil
}

type profileInspection struct {
	Source, Revision, Ref, Query string
	Cursor                       int
}

func (s *Server) inspectProfile(w http.ResponseWriter, r *http.Request) {
	var req profileInspection
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil ||
		req.Source == "" || req.Revision == "" || (req.Ref == "") == (strings.TrimSpace(req.Query) == "") ||
		len(req.Query) > 256 || req.Cursor < 0 {
		http.Error(w, errCardSelection.Error(), http.StatusBadRequest)
		return
	}
	for _, src := range s.skillSources(r) {
		if src.ID != req.Source {
			continue
		}
		data, err := src.inspect(r.Context(), req)
		if err != nil {
			http.Error(w, errProfileChanged.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, data)
		return
	}
	http.Error(w, "unknown source", http.StatusNotFound)
}

func (src skillSource) inspect(ctx context.Context, req profileInspection) (map[string]any, error) {
	if src.offer().Revision != req.Revision {
		return nil, errProfileChanged
	}
	root, err := os.OpenRoot(filepath.Join(src.home, "skills"))
	if err != nil {
		return nil, errProfileChanged
	}
	defer func() { _ = root.Close() }()
	index := src.catalog()
	if req.Ref != "" {
		for _, c := range index {
			if c.Ref != req.Ref {
				continue
			}
			raw, err := c.read(root)
			if err != nil || src.offer().Revision != req.Revision {
				return nil, errProfileChanged
			}
			return map[string]any{"body": raw, "digest": respHash(raw), "providerTools": inheritedTools.MatchString(raw)}, nil
		}
		return nil, errProfileChanged
	}
	matches, next, err := searchCards(ctx, root, index, req)
	if err != nil || src.offer().Revision != req.Revision {
		return nil, errProfileChanged
	}
	return map[string]any{"matches": matches, "next": next}, nil
}

// Search on explicit request. Each page inspects at most 8 MiB sequentially,
// does not retain instructions and sends only identifiers to the client.
func searchCards(ctx context.Context, root *os.Root, index []profileSkillEntry, req profileInspection) ([]string, int, error) {
	matches := []string{}
	query := foldText(strings.TrimSpace(req.Query))
	var size int64
	for i := req.Cursor; i < len(index); i++ {
		c := index[i]
		if size += c.Size; size > maxProfileBatch {
			return matches, i, nil
		}
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		raw, err := c.read(root)
		if err != nil {
			return nil, 0, err
		}
		if strings.Contains(foldText(raw), query) {
			matches = append(matches, c.Ref)
		}
	}
	return matches, 0, nil
}

// Resolve references from the authorized source on both preview and commit.
// Never join a submitted key or name onto the filesystem. Bind an opened
// preview to its exact bytes even if a sync preserved file size and time.
func (src skillSource) resolveCards(req *skillBatch) error {
	byRef := false
	for _, c := range req.Items {
		byRef = byRef || c.Ref != "" || c.Digest != ""
	}
	if !byRef {
		return nil
	}
	if src.ID == "" || src.ID != req.Source || req.Revision == "" || len(req.Items) > 500 {
		return errCardSelection
	}
	if req.Confirm && req.Review == "" {
		return errSkillReviewChanged
	}
	if src.offer().Revision != req.Revision {
		return errProfileChanged
	}
	return src.readSelection(req)
}

func (src skillSource) readSelection(req *skillBatch) error {
	entries := map[string]profileSkillEntry{}
	for _, c := range src.catalog() {
		entries[c.Ref] = c
	}
	root, err := os.OpenRoot(filepath.Join(src.home, "skills"))
	if err != nil {
		return errProfileChanged
	}
	defer func() { _ = root.Close() }()
	var size int64
	for i, c := range req.Items {
		entry, ok := entries[c.Ref]
		if !ok || entry.Name != c.Name || c.Body != "" {
			return errProfileChanged
		}
		if size += entry.Size; size > maxProfileBatch {
			return errProfileSize
		}
		raw, err := entry.read(root)
		if err != nil || c.Digest != "" && c.Digest != respHash(raw) {
			return errProfileChanged
		}
		req.Items[i] = skillCard{Name: entry.Name, Ref: entry.Ref, Body: raw}
	}
	return nil
}

func profileImportError(w http.ResponseWriter, err error) {
	status := http.StatusConflict
	if errors.Is(err, errCardSelection) {
		status = http.StatusBadRequest
	}
	if errors.Is(err, errProfileSize) {
		status = http.StatusRequestEntityTooLarge
	}
	http.Error(w, err.Error(), status)
}
