package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/skills"
)

// Archives belong to the user, independently of the active wind catalogue.
var windLibraryMu sync.Mutex

type windLibraryItem struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Wind      companion.Wind `json:"wind"`
	Memory    string         `json:"memory"`
	Knowledge string         `json:"knowledge"`
	Created   time.Time      `json:"created"`
	Origin    string         `json:"origin,omitempty"`

	SkillCount   int      `json:"skillCount"`
	Compact      bool     `json:"compact,omitempty"`
	HasMemory    bool     `json:"hasMemory,omitempty"`
	HasKnowledge bool     `json:"hasKnowledge,omitempty"`
	Revision     string   `json:"revision,omitempty"`
	SkillKeys    []string `json:"skillKeys,omitempty"`
	// Leave the large array last so list views can stop at its opening key.
	Skills []skills.Skill `json:"skills"`
}

func windRecordID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func writeWindJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if item, ok := value.(windLibraryItem); ok {
		item.SkillCount = len(item.Skills)
		value = item
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".record-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0o600); err == nil {
		_, err = f.Write(raw)
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err != nil {
		return err
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func (s *Server) windArchiveDir() string {
	return filepath.Join(s.windStateDir(), "wind-library", "archives")
}
func (s *Server) windSnapshot(w companion.Wind, kind string) windLibraryItem {
	return windLibraryItem{ID: windRecordID(), Kind: kind, Wind: w, Memory: companion.LoadWindMemory(s.windStateDir(), w.ID), Knowledge: s.windBrain(w.ID), Skills: s.windSkills(w.ID), Created: time.Now().UTC()}
}
func (s *Server) saveWindSnapshot(w companion.Wind, kind string) (windLibraryItem, error) {
	item := s.windSnapshot(w, kind)
	return item, writeWindJSON(filepath.Join(s.windArchiveDir(), item.ID+".json"), item)
}
func (s *Server) archivedWinds() ([]windLibraryItem, error) {
	return s.archiveViews(libraryRead{})
}

func (s *Server) archiveViews(q libraryRead) ([]windLibraryItem, error) {
	entries, err := os.ReadDir(s.windArchiveDir())
	if os.IsNotExist(err) {
		return []windLibraryItem{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []windLibraryItem{}
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		item, err := q.archive(filepath.Join(s.windArchiveDir(), e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out, nil
}
func (s *Server) windLibrary() ([]windLibraryItem, error) {
	return s.readLibrary(libraryRead{})
}

func (s *Server) readLibrary(q libraryRead) ([]windLibraryItem, error) {
	winds, err := s.winds.List()
	if err != nil {
		return nil, err
	}
	archives, err := s.archiveViews(q)
	if err != nil {
		return nil, err
	}
	out := []windLibraryItem{}
	seen := map[string]bool{}
	for _, w := range winds {
		if q.include("active-" + w.ID) {
			item, err := q.live(s, w, "active")
			if err != nil {
				return nil, err
			}
			out = append(out, item)
		}
		seen[w.ID] = true
	}
	for _, item := range archives {
		if q.include(item.ID) {
			out = append(out, item)
		}
		if item.Kind == "archived" || item.Kind == "recovered" {
			seen[item.Wind.ID] = true
		}
	}
	return s.recoverLibrary(q, seen, out)
}

func (s *Server) recoverLibrary(q libraryRead, seen map[string]bool, out []windLibraryItem) ([]windLibraryItem, error) {
	// Recover orphaned legacy files left by catalogue-only deletion.
	for _, dir := range []string{companion.MemoryDir(s.windStateDir()), companion.BrainDir(s.windStateDir()), filepath.Join(s.windStateDir(), "wind-skills")} {
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			id := e.Name()
			if !e.IsDir() {
				if !strings.HasSuffix(id, ".md") {
					continue
				}
				id = strings.TrimSuffix(id, ".md")
			}
			if id == "" || companion.SlugWind(id) != id || seen[id] {
				continue
			}
			seen[id] = true
			if !q.include("recovered-" + id) {
				continue
			}
			item, err := q.live(s, companion.Wind{ID: id, Name: id, Color: "#C1B4DE", Style: "pso"}, "recovered")
			if err != nil {
				return nil, err
			}
			out = append(out, item)
		}
	}
	return out, nil
}
func (s *Server) archiveWind(id string) error {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	w, ok := s.winds.ByID(id)
	if !ok {
		return fmt.Errorf("unknown wind")
	}
	if _, err := s.saveWindSnapshot(w, "archived"); err != nil {
		return err
	}
	// Invalidate background extractions captured before the archive.
	if err := companion.ReplaceWindMemory(s.windStateDir(), id, companion.LoadWindMemory(s.windStateDir(), id)); err != nil {
		return err
	}
	if err := companion.ReplaceWindBrain(s.windStateDir(), id, s.windBrain(id)); err != nil {
		return err
	}
	return s.winds.Delete(id)
}
func mergeWindText(existing, incoming string) string {
	// Preserve prose, code blocks, case and repeated structural lines verbatim.
	// Reassigning the same complete block is idempotent; partial overlap is kept
	// rather than risking removal of information from either source.
	if strings.TrimSpace(incoming) == "" {
		return existing
	}
	if strings.TrimSpace(existing) == "" {
		return incoming
	}
	if strings.Contains(existing, strings.TrimSpace(incoming)) {
		return existing
	}
	return strings.TrimRight(existing, "\r\n") + "\n\n" + incoming
}

func (s *Server) applyWindInformation(source windLibraryItem, target companion.Wind, memory, knowledge bool) error {
	before := s.windSnapshot(target, "version")
	mem, brain := before.Memory, before.Knowledge
	if memory {
		mem = mergeWindText(mem, source.Memory)
	}
	if knowledge {
		brain = mergeWindText(brain, source.Knowledge)
	} else {
		source.Skills = nil
	}
	if len(mem) > companion.MaxWindMemoryBytes || len(brain) > companion.MaxWindKnowledgeBytes {
		return fmt.Errorf("combined information is too large; select or edit the information first")
	}
	return s.storeWindInformation(source, before, mem, brain)
}

func (s *Server) storeWindInformation(source, before windLibraryItem, mem, brain string) error {
	target := before.Wind
	existing := map[string]skills.Skill{}
	for _, sk := range before.Skills {
		existing[sk.Nom] = sk
	}
	changed := mem != before.Memory || brain != before.Knowledge
	for _, sk := range source.Skills {
		if !validWindSkillName(sk.Nom) {
			return fmt.Errorf("invalid knowledge name")
		}
		if old, ok := existing[sk.Nom]; !ok {
			changed = true
		} else if old.Cos != sk.Cos || old.Descripcio != sk.Descripcio || old.Titol != sk.Titol {
			return fmt.Errorf("knowledge conflict: %s; rename it before assigning", sk.Nom)
		}
	}
	// A repeated assignment after a lost response must not accumulate
	// copies of the destination. Restores also change the wind directory.
	if !changed && source.Wind.ID != target.ID {
		return nil
	}
	before.Origin = source.ID
	if err := writeWindJSON(filepath.Join(s.windArchiveDir(), before.ID+".json"), before); err != nil {
		return err
	}
	created := []string{}
	rollback := func() {
		_ = companion.ReplaceWindMemory(s.windStateDir(), target.ID, before.Memory)
		_ = companion.ReplaceWindBrain(s.windStateDir(), target.ID, before.Knowledge)
		for _, p := range created {
			_ = os.Remove(p)
		}
	}
	if err := companion.ReplaceWindMemory(s.windStateDir(), target.ID, mem); err != nil {
		return err
	}
	if err := companion.ReplaceWindBrain(s.windStateDir(), target.ID, brain); err != nil {
		rollback()
		return err
	}
	for _, sk := range source.Skills {
		if _, ok := existing[sk.Nom]; ok {
			continue
		}
		if err := s.saveWindSkill(target.ID, sk); err != nil {
			rollback()
			return err
		}
		created = append(created, filepath.Join(s.windSkillsDir(target.ID), sk.Nom+".md"))
	}
	return nil
}

type libraryRequest struct {
	Action        string  `json:"action"`
	Source        string  `json:"source"`
	Target        string  `json:"target"`
	TargetCreated *string `json:"targetCreated"`
	Memory        bool    `json:"memory"`
	Knowledge     bool    `json:"knowledge"`
	Review        string  `json:"review"`
	Query         string  `json:"query"`
}

func (s *Server) handleWindLibrary(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.showWindLibrary(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var req libraryRequest
	if !decodeSmall(w, r, &req) {
		return
	}
	if req.Action == "search" {
		s.searchWindLibrary(w, req.Query)
		return
	}
	if req.Source == "" {
		http.Error(w, "unknown source", http.StatusNotFound)
		return
	}
	if code, msg := s.applyLibraryRequest(req); code != 0 {
		http.Error(w, msg, code)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) applyLibraryRequest(req libraryRequest) (int, string) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	items, err := s.readLibrary(libraryRead{item: req.Source})
	if err != nil {
		return http.StatusInternalServerError, "could not read wind library"
	}
	if len(items) != 1 {
		return http.StatusNotFound, "unknown source"
	}
	source := &items[0]
	if req.Review != "" && source.revision() != req.Review {
		return http.StatusConflict, "library_changed"
	}
	return s.transferLibraryItem(req, source)
}

func (s *Server) transferLibraryItem(req libraryRequest, source *windLibraryItem) (int, string) {
	var err error
	switch req.Action {
	case "restore":
		if source.Kind != "archived" && source.Kind != "recovered" {
			return http.StatusBadRequest, "only archived winds can be restored"
		}
		if _, ok := s.winds.ByID(source.Wind.ID); ok {
			return http.StatusConflict, "a wind with this identity is active; assign its information instead"
		}
		// Files are retained on archive. Restore the captured contents as well as identity.
		if err = s.applyWindInformation(*source, source.Wind, true, true); err == nil {
			err = s.winds.Restore(source.Wind)
		}
	case "assign":
		target, ok := s.winds.ByID(req.Target)
		if !ok || (!req.Memory && !req.Knowledge) {
			return http.StatusBadRequest, "choose a target and information"
		}
		if req.TargetCreated != nil && *req.TargetCreated != target.Created {
			return http.StatusConflict, "library_changed"
		}
		if target.ID == source.Wind.ID {
			return http.StatusBadRequest, "choose another wind"
		}
		err = s.applyWindInformation(*source, target, req.Memory, req.Knowledge)
	default:
		return http.StatusBadRequest, "unknown action"
	}
	if err != nil {
		return http.StatusConflict, err.Error()
	}
	return 0, ""
}
