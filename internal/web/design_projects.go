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
	designMaxBytes     = 24 << 20
	designHeaderMax    = 96 << 10
	designStorageLimit = 256 << 20
	designProjectLimit = 64
	designSuffix       = ".gregal"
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

func listDesigns(dir string, previews bool) ([]designMeta, int64, int, error) {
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
		if previews && len(items) < designProjectLimit {
			if m, err := designHeader(filepath.Join(dir, entry.Name()), id); err == nil {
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
type designLayers []designLayerHeader

func (layers *designLayers) UnmarshalJSON(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	token, err := dec.Token()
	if err != nil || token != json.Delim('[') {
		return errors.New("expected layers")
	}
	result := designLayers{}
	for dec.More() {
		if len(result) == 80 {
			return errors.New("too many layers")
		}
		var entry designLayerHeader
		if err := dec.Decode(&entry); err != nil {
			return err
		}
		result = append(result, entry)
	}
	*layers = result
	return nil
}

// Check the envelope and bounds before storing. The editor always validates
// exact geometry, fonts, image headers and layer fields again when opening.
func parseDesignUpload(raw []byte) (designMeta, []byte, bool) {
	var input struct {
		Preview  string          `json:"preview"`
		Document json.RawMessage `json:"document"`
	}
	var d struct {
		Version    int          `json:"version"`
		Title      string       `json:"title"`
		Width      int          `json:"width"`
		Height     int          `json:"height"`
		Background string       `json:"background"`
		Layers     designLayers `json:"layers"`
	}
	if json.Unmarshal(raw, &input) != nil || len(input.Document) > designMaxBytes || len(input.Preview) > designHeaderMax-2048 ||
		json.Unmarshal(input.Document, &d) != nil || d.Version != 1 || utf8.RuneCountInString(d.Title) > 100 ||
		d.Width < 128 || d.Width > 4096 || d.Height < 128 || d.Height > 4096 || d.Width*d.Height > 16_000_000 ||
		len(d.Background) != 7 || d.Background[0] != '#' || d.Layers == nil || len(d.Layers) > 80 {
		return designMeta{}, nil, false
	}
	if _, err := hex.DecodeString(d.Background[1:]); err != nil {
		return designMeta{}, nil, false
	}
	photos := map[string]bool{}
	for _, l := range d.Layers {
		switch l.Kind {
		case "art", "shape":
		case "text":
			if utf8.RuneCountInString(l.Text) > 2400 {
				return designMeta{}, nil, false
			}
		case "photo":
			if !strings.HasPrefix(l.Source, "data:image/jpeg;base64,") && !strings.HasPrefix(l.Source, "data:image/png;base64,") && !strings.HasPrefix(l.Source, "data:image/webp;base64,") {
				return designMeta{}, nil, false
			}
			photos[l.Source] = true
			if len(photos) > 12 {
				return designMeta{}, nil, false
			}
		default:
			return designMeta{}, nil, false
		}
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
	return designMeta{Title: d.Title, Width: d.Width, Height: d.Height, Updated: time.Now().UnixMilli(),
		Bytes: int64(len(input.Document)), Revision: designRevision(input.Document), Preview: input.Preview}, input.Document, true
}

// An empty id creates a project. Updates and deletes must match the specific
// version the user opened, even when two windows are editing at the same time.
func changeDesign(dir, id, revision string, m designMeta, doc []byte) (designMeta, int) {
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
		existing, err := designHeader(path, id)
		if err != nil {
			return m, 404
		}
		if revision != "\""+existing.Revision+"\"" {
			return m, 412
		}
		if doc == nil {
			if os.Remove(path) != nil {
				return m, 500
			}
			return m, 204
		}
		stat, err := os.Stat(path)
		if err != nil {
			return m, 500
		}
		previous = stat.Size()
	}
	m.ID = id
	header, err := json.Marshal(m)
	if err != nil || len(header) >= designHeaderMax {
		return m, 400
	}
	_, used, count, err := listDesigns(dir, false)
	if err != nil {
		return m, 500
	}
	if creating && count >= designProjectLimit || used-previous+int64(len(header)+1+len(doc)) > designStorageLimit {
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
	w.Header().Set("Cache-Control", "private, no-store")
	dir := s.designsDir()
	id := r.URL.Query().Get("id")
	if id != "" && !designID.MatchString(id) {
		http.Error(w, "invalid id", 400)
		return
	}
	switch r.Method {
	case http.MethodGet:
		if id != "" {
			loadDesign(dir, id, w)
			return
		}
		projects, used, _, err := listDesigns(dir, true)
		if err != nil {
			http.Error(w, "read failed", 500)
			return
		}
		writeJSON(w, map[string]any{"projects": projects, "used": used, "limit": designStorageLimit, "max": designProjectLimit})
	case http.MethodPost, http.MethodDelete:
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
		result, status := changeDesign(dir, id, r.Header.Get("If-Match"), meta, doc)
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
