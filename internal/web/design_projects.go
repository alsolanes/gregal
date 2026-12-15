package web

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gregal/internal/privatefile"
)

// A project is one atomic file in the user's state directory. A short JSON
// header + LF precedes the portable document. Listing the gallery never reads
// full-resolution pictures. No paths, model calls or tools come from the file.
const (
	designMaxBytes      = 24 << 20
	designHeaderMax     = 96 << 10
	designStorageLimit  = 256 << 20
	designProjectLimit  = 64
	designTemplateLimit = 512
	designSuffix        = ".gregal"
)

var (
	designID = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// All sessions share the same files. Hold only across a local mutation,
	// never during body reads, model calls, thumbnail checks or HTTP writes.
	designWriteMu sync.Mutex
)

type designMeta struct {
	ID       string `json:"id"`
	Revision string `json:"revision"`
	Title    string `json:"title"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Pages    int    `json:"pages,omitempty"`
	Updated  int64  `json:"updated"`
	Bytes    int64  `json:"bytes"`
	Preview  string `json:"preview"`
}

func (s *Server) designsDir() string {
	return filepath.Join(s.windStateDir(), "designs")
}

func readDesignHeader(r *bufio.Reader, id string) (designMeta, error) {
	var m designMeta
	header, err := r.ReadSlice('\n')
	if err != nil || len(header) > designHeaderMax || json.Unmarshal(header, &m) != nil || m.ID != id ||
		!designID.MatchString(m.Revision) || m.Bytes < 1 || m.Bytes > designMaxBytes {
		return designMeta{}, errors.New("invalid project header")
	}
	return m, nil
}

func openDesignFile(path string) (*os.File, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > designMaxBytes+designHeaderMax {
		return nil, os.ErrInvalid
	}
	return os.Open(path)
}

func designHeader(path, id string) (designMeta, error) {
	f, err := openDesignFile(path)
	if err != nil {
		return designMeta{}, err
	}
	defer func() { _ = f.Close() }()
	return readDesignHeader(bufio.NewReaderSize(f, designHeaderMax), id)
}

type designLibrary struct {
	dir       string
	capacity  int
	templates bool
}

func (lib designLibrary) list(previews bool) ([]designMeta, int64, int, error) {
	dir := lib.dir
	items := []designMeta{}
	files, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return items, 0, 0, nil
	}
	if err != nil {
		return nil, 0, 0, err
	}
	var used int64
	var count int
	for _, entry := range files {
		id, ok := strings.CutSuffix(entry.Name(), designSuffix)
		if !ok || !designID.MatchString(id) || !entry.Type().IsRegular() {
			continue
		}
		st, err := entry.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, 0, 0, err
		}
		used += st.Size()
		count++
		if previews && len(items) < lib.capacity {
			if m, err := designHeader(filepath.Join(dir, entry.Name()), id); err == nil {
				if lib.templates {
					m.Preview = "" // load only the visible page after sorting
				}
				items = append(items, m)
			}
		}
	}
	slices.SortFunc(items, func(a, b designMeta) int {
		if a.Updated > b.Updated {
			return -1
		}
		if a.Updated < b.Updated {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return items, used, count, nil
}

func designRevision(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:16])
}

func loadDesign(dir, id string, w http.ResponseWriter) {
	f, err := openDesignFile(filepath.Join(dir, id+designSuffix))
	if err != nil {
		http.Error(w, "missing", 404)
		return
	}
	defer func() { _ = f.Close() }()
	reader := bufio.NewReaderSize(f, designHeaderMax)
	m, err := readDesignHeader(reader, id)
	if err != nil {
		http.Error(w, "invalid", http.StatusUnprocessableEntity)
		return
	}
	data, err := io.ReadAll(io.LimitReader(reader, m.Bytes+1))
	if err != nil || int64(len(data)) != m.Bytes || designRevision(data) != m.Revision || !json.Valid(data) {
		http.Error(w, "invalid", http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("ETag", `"`+m.Revision+`"`)
	_, _ = w.Write(data)
}

// Bound the number of decoded entries, even if a small array of ordinary
// layers is replaced by millions of empty objects.
type designLayerHeader struct {
	Kind   string `json:"kind"`
	Source string `json:"source"`
	Text   string `json:"text"`
}
type designItems[T any] []T

func (items *designItems[T]) UnmarshalJSON(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	token, err := dec.Token()
	if err != nil || token != json.Delim('[') {
		return errors.New("expected design items")
	}
	result := designItems[T]{}
	for dec.More() {
		if len(result) == 128 {
			return errors.New("too many design items")
		}
		var entry T
		if err := dec.Decode(&entry); err != nil {
			return err
		}
		result = append(result, entry)
	}
	*items = result
	return nil
}

type designSurface struct {
	Background string                         `json:"background"`
	Layers     designItems[designLayerHeader] `json:"layers"`
}

type designDocument struct {
	Version int    `json:"version"`
	Title   string `json:"title"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	designSurface
	Pages     designItems[designSurface] `json:"pages"`
	PageIndex *int                       `json:"pageIndex"`
	Images    designItems[string]        `json:"images"`
}

func designPicture(src string) bool {
	return strings.HasPrefix(src, "data:image/jpeg;base64,") || strings.HasPrefix(src, "data:image/png;base64,") || strings.HasPrefix(src, "data:image/webp;base64,")
}

func (p designSurface) valid(refs map[string]bool) bool {
	if len(p.Background) != 7 || p.Background[0] != '#' || p.Layers == nil || len(p.Layers) > 80 {
		return false
	}
	if _, err := hex.DecodeString(p.Background[1:]); err != nil {
		return false
	}
	photos := map[string]bool{}
	for _, l := range p.Layers {
		switch l.Kind {
		case "art", "shape":
		case "text":
			if utf8.RuneCountInString(l.Text) > 2400 {
				return false
			}
		case "photo":
			if (refs == nil && !designPicture(l.Source)) || (refs != nil && !refs[l.Source]) {
				return false
			}
			photos[l.Source] = true
		default:
			return false
		}
	}
	return len(photos) <= 12
}

func designDimensions(w, h int) bool {
	return w >= 128 && h >= 128 && w <= 4096 && h <= 4096 && w*h <= 16_000_000
}

func (d designDocument) valid() bool {
	if utf8.RuneCountInString(d.Title) > 100 || !designDimensions(d.Width, d.Height) {
		return false
	}
	if d.Version == 1 {
		return d.Pages == nil && d.Images == nil && d.PageIndex == nil && d.designSurface.valid(nil)
	}
	return d.Version == 2 && d.validBook()
}

func (d designDocument) validBook() bool {
	if len(d.Pages) < 2 || len(d.Pages) > 64 || d.Images == nil || d.PageIndex == nil || *d.PageIndex < 0 || *d.PageIndex >= len(d.Pages) {
		return false
	}
	refs := make(map[string]bool, len(d.Images))
	for i, src := range d.Images {
		if !designPicture(src) {
			return false
		}
		refs["@"+strconv.Itoa(i)] = true
	}
	for _, p := range d.Pages {
		if !p.valid(refs) {
			return false
		}
	}
	return true
}

// Check the envelope and bounds before storing. The editor always validates
// exact geometry, fonts, image headers and layer fields again when opening.
func parseDesignUpload(raw []byte) (designMeta, []byte, bool) {
	var input struct {
		Preview  string          `json:"preview"`
		Document json.RawMessage `json:"document"`
	}
	var d designDocument
	if json.Unmarshal(raw, &input) != nil || len(input.Document) > designMaxBytes || len(input.Preview) > designHeaderMax-2048 ||
		json.Unmarshal(input.Document, &d) != nil || !d.valid() {
		return designMeta{}, nil, false
	}
	if input.Preview != "" {
		b, err := base64.StdEncoding.DecodeString(input.Preview)
		if err != nil {
			return designMeta{}, nil, false
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 360 || cfg.Height > 360 {
			return designMeta{}, nil, false
		}
	}
	return designMeta{Title: d.Title, Width: d.Width, Height: d.Height, Pages: len(d.Pages), Updated: time.Now().UnixMilli(),
		Bytes: int64(len(input.Document)), Revision: designRevision(input.Document), Preview: input.Preview}, input.Document, true
}

// An empty id creates a project. Updates and deletes must match the specific
// version the user opened, even when two windows are editing at the same time.
func (lib designLibrary) change(id, revision string, m designMeta, doc []byte) (designMeta, int) {
	dir := lib.dir
	designWriteMu.Lock()
	defer designWriteMu.Unlock()
	creating := id == ""
	var previous int64
	if creating {
		if doc == nil || revision != "" {
			return m, 400
		}
		var key [16]byte
		_, _ = rand.Read(key[:])
		id = hex.EncodeToString(key[:])
	}
	path := filepath.Join(dir, id+designSuffix)
	if !creating {
		size, status := existingDesign(path, id, revision, doc == nil)
		if status != 0 {
			return m, status
		}
		previous = size
	}
	return lib.write(path, id, creating, previous, m, doc)
}

func existingDesign(path, id, revision string, deleting bool) (int64, int) {
	existing, err := designHeader(path, id)
	if err != nil {
		return 0, 404
	}
	if revision != "\""+existing.Revision+"\"" {
		return 0, 412
	}
	if deleting {
		if os.Remove(path) != nil {
			return 0, 500
		}
		return 0, 204
	}
	stat, err := os.Stat(path)
	if err != nil {
		return 0, 500
	}
	return stat.Size(), 0
}

func (lib designLibrary) write(path, id string, creating bool, previous int64, m designMeta, doc []byte) (designMeta, int) {
	dir := lib.dir
	m.ID = id
	header, err := json.Marshal(m)
	if err != nil || len(header) >= designHeaderMax {
		return m, 400
	}
	_, used, count, err := lib.list(false)
	if err != nil {
		return m, 500
	}
	if creating && count >= lib.capacity || used-previous+int64(len(header)+1+len(doc)) > designStorageLimit {
		return m, 507
	}
	if os.MkdirAll(dir, 0700) != nil {
		return m, 500
	}
	var data bytes.Buffer
	data.Grow(len(header) + 1 + len(doc))
	data.Write(header)
	data.WriteByte('\n')
	data.Write(doc)
	if privatefile.Write(path, data.Bytes()) != nil {
		return m, 500
	}
	if creating {
		return m, 201
	}
	return m, 200
}

func (s *Server) handleDesignProjects(w http.ResponseWriter, r *http.Request) {
	designLibrary{dir: s.designsDir(), capacity: designProjectLimit}.serve(w, r)
}

func (s *Server) handleDesignTemplates(w http.ResponseWriter, r *http.Request) {
	designLibrary{dir: filepath.Join(s.designsDir(), "templates"), capacity: designTemplateLimit, templates: true}.serve(w, r)
}

func (lib designLibrary) browse(w http.ResponseWriter, r *http.Request, id string) {
	if id != "" {
		loadDesign(lib.dir, id, w)
		return
	}
	projects, used, _, err := lib.list(true)
	if err != nil {
		http.Error(w, "read failed", 500)
		return
	}
	if lib.templates {
		lib.templatePage(w, r, projects, used)
		return
	}
	writeJSON(w, map[string]any{"projects": projects, "used": used, "limit": designStorageLimit, "max": designProjectLimit})
}

func (lib designLibrary) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	id := r.URL.Query().Get("id")
	if id != "" && !designID.MatchString(id) {
		http.Error(w, "invalid id", 400)
		return
	}
	switch r.Method {
	case http.MethodGet:
		lib.browse(w, r, id)
	case http.MethodPost, http.MethodDelete:
		if lib.templates && r.Method == http.MethodPost && id != "" {
			http.Error(w, "templates are immutable", http.StatusMethodNotAllowed)
			return
		}
		var meta designMeta
		var doc []byte
		if r.Method == http.MethodPost {
			if kind, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); strings.TrimSpace(kind) != "application/json" {
				http.Error(w, "expected json", http.StatusUnsupportedMediaType)
				return
			}
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, designMaxBytes+designHeaderMax))
			if err != nil {
				http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
				return
			}
			var ok bool
			meta, doc, ok = parseDesignUpload(raw)
			if !ok {
				http.Error(w, "invalid design", 400)
				return
			}
		}
		if r.Context().Err() != nil {
			return
		}
		result, status := lib.change(id, r.Header.Get("If-Match"), meta, doc)
		if status >= 400 {
			http.Error(w, http.StatusText(status), status)
			return
		}
		if status == 204 {
			w.WriteHeader(status)
			return
		}
		result.Preview = ""
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(result)
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
