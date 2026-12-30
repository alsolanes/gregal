// Package session desa i recupera converses a ~/.local/share/gregal/sessions.
package session

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gregal/internal/identity"
	"gregal/internal/llm"
	"gregal/internal/profile"
)

type infoCacheEntry struct {
	modUnix int64
	size    int64
	info    Info
}

var (
	infoCacheMu sync.RWMutex
	infoCache   = map[string]infoCacheEntry{}
)

// Session és una conversa desada.
type Session struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
	// SessionID i LastRunID enllacen la conversa amb el registre durable de
	// torns del servidor web perquè es pugui recuperar després d'un reinici.
	SessionID string `json:"session_id,omitempty"`
	LastRunID int64  `json:"last_run_id,omitempty"`
	// Title és el nom llegible de la conversa, abans tret del primer missatge.
	// Name continua sent l'identificador del fitxer: les sessions d'abans
	// no en tenen i el llistat hi posa el Name.
	Title     string    `json:"title,omitempty"`
	SavedAt   time.Time `json:"saved_at"`
	Role      string    `json:"role"`
	Workspace string    `json:"workspace,omitempty"`
	Pinned    bool      `json:"pinned,omitempty"`
	// Parent és el Name de la conversa que l'ha creada (una sessió oberta
	// des d'una altra, com la d'un worktree nou). La barra lateral la niua
	// a sota de la mare. Buit a les converses d'abans i a les de primer nivell.
	Parent    string `json:"parent,omitempty"`
	Compacted string `json:"compacted,omitempty"`
	// ModelOverrides conserva la tria de model d'aquesta conversa per rol.
	// Buida en sessions antigues; aquestes hereten els valors per defecte.
	ModelOverrides map[string]string `json:"model_overrides,omitempty"`
	Convo          []llm.Message     `json:"convo"`
	Activity       []Activity        `json:"activity,omitempty"`
}

// Activity desa la vista estructurada d'eines sense lligar session amb el TUI.
// Els camps nous són opcionals perquè les sessions antigues continuïn obrint.
type Activity struct {
	Name   string `json:"name"`
	Args   string `json:"args,omitempty"`
	Output string `json:"output,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	Done   bool   `json:"done,omitempty"`
}

// Info resumeix una sessió per llistats.
type Info struct {
	Name      string
	Title     string
	SavedAt   time.Time
	Msgs      int
	Workspace string
	Pinned    bool
	Parent    string
}

var titleLink = regexp.MustCompile(`(?i)https?://[^\s<>"]+`)

// A photo sent in the chat and the path that lets the model open it.
var titlePhoto = regexp.MustCompile(`!\[[^\]\n]*\]\(gregal-image:[^)\s]+\)[ \t]*(?:@\S+[ \t]*)?`)

// StripPhotos is the text without the photos it carries.
func StripPhotos(text string) string { return titlePhoto.ReplaceAllString(text, "") }

var privateTitlePath = regexp.MustCompile(`^(?:p|w|wp|f|apps|share)/`)
var titlePage = regexp.MustCompile(`^\pL[\pL0-9._-]{0,22}$`)

// CompactTitleLinks keeps a useful source name before a generated title
// is truncated. Never put URL credentials, queries or preview IDs in it.
func CompactTitleLinks(text string) string {
	return titleLink.ReplaceAllStringFunc(text, func(raw string) string {
		link := strings.TrimRight(raw, ".,;:!?»”'*`_)]}…")
		u, err := url.Parse(link)
		if err != nil || u.Hostname() == "" {
			return "…"
		}
		host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		path := strings.Trim(u.EscapedPath(), "/")
		page := path[strings.LastIndexByte(path, '/')+1:]
		if titlePage.MatchString(page) && !privateTitlePath.MatchString(path) && !strings.HasPrefix(page, "index.") {
			if host == "localhost" || host == "127.0.0.1" || host == "::1" {
				host = page
			} else {
				host += "/" + page
			}
		}
		return host + raw[len(link):]
	})
}

// TitleFrom tria el títol d'una conversa a partir del primer missatge de
// l'usuari, com fan ChatGPT i Claude: una conversa sense nom no es torna a
// obrir mai perquè no saps quina és.
func TitleFrom(convo []llm.Message) string {
	for _, m := range convo {
		if m.Role != "user" {
			continue
		}
		t := strings.TrimSpace(StripPhotos(m.Content))
		// Les mencions expandides i els blocs adjunts van a part: el títol
		// surt de la primera línia del que va escriure la persona.
		if i := strings.Index(t, "\n\n[@"); i > 0 {
			t = t[:i]
		}
		if i := strings.IndexByte(t, '\n'); i > 0 {
			t = t[:i]
		}
		t = CompactTitleLinks(strings.TrimSpace(strings.TrimPrefix(t, "🤖 ")))
		if t == "" {
			continue
		}
		r := []rune(t)
		if len(r) > 60 {
			return strings.TrimSpace(string(r[:59])) + "…"
		}
		return t
	}
	return ""
}

// DefaultDir retorna ~/.local/share/gregal/sessions.
func DefaultDir() string {
	return filepath.Join(baseDataDir(), "sessions")
}

// DirFor retorna la carpeta de converses d'un usuari. Cada usuari veu
// només les seves: sense això, dues persones comparteixen llista i es
// poden reprendre converses l'una de l'altra.
//
// Només el nom buit significa mode local. La identitat autenticada exacta
// no es normalitza. Els slugs antics no acrediten el propietari (Anna/anna,
// anna_b/anna-b): queden intactes per a una migració manual verificada.
func DirFor(user string) string {
	if user == "" {
		return DefaultDir()
	}
	return filepath.Join(DefaultDir(), ".identity-v1", identity.Key(user))
}

func baseDataDir() string {
	// GREGAL_DATA_DIR permet apuntar-ho tot (converses, tokens,
	// contrasenyes) a un altre lloc: és el que fan les proves per no
	// embrutar les converses de debò, i serveix per tenir dues instàncies.
	return profile.DataDir()
}

func slugify(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ', r == '-', r == '_':
			b.WriteRune('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "sessio"
	}
	return s
}

var (
	newNameMu   sync.Mutex
	newNameLast time.Time
)

// NewName genera un nom de sessió «sessio-AAAAMMDD-HHMMSS-mmm». Dins el
// procés no en repeteix mai cap: si el mil·lisegon ja s'ha donat, avança al
// següent. Abans dues converses desades per primer cop dins el mateix
// mil·lisegon rebien el mateix nom i la segona sobreescrivia la primera.
func NewName() string {
	return NewNameIn("")
}

// NewNameIn és NewName que, a més, salta els noms que ja tenen fitxer a
// dir: així tampoc no xoca amb una conversa desada per un altre procés (o
// amb el rellotge enrere). Amb dir buit no mira el disc.
func NewNameIn(dir string) string {
	newNameMu.Lock()
	defer newNameMu.Unlock()
	t := time.Now().Truncate(time.Millisecond)
	if !t.After(newNameLast) {
		t = newNameLast.Add(time.Millisecond)
	}
	name := nameAt(t)
	for dir != "" {
		if _, err := os.Stat(filepath.Join(dir, name+".json")); err != nil {
			break
		}
		t = t.Add(time.Millisecond)
		name = nameAt(t)
	}
	newNameLast = t
	return name
}

func nameAt(t time.Time) string {
	return fmt.Sprintf("sessio-%s-%03d", t.Format("20060102-150405"), t.Nanosecond()/1_000_000)
}

// SaveSession desa la sessió de manera atòmica i retorna la ruta.
func SaveSession(dir string, s Session) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	slug := slugify(s.Name)
	if slug == "sessio" || s.Name == "" {
		slug = NewNameIn(dir)
	}
	s.Name = slug
	if s.Version == 0 {
		s.Version = 1
	}
	if s.Title == "" {
		s.Title = SubjectFrom(s.Convo)
	}
	if s.SavedAt.IsZero() {
		s.SavedAt = time.Now()
	}
	path := filepath.Join(dir, slug+".json")
	tmpPath := filepath.Join(dir, fmt.Sprintf(".%s.%d.tmp", slug, time.Now().UnixNano()))

	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(tmpPath, raw, 0o600); err != nil {
		return "", err
	}
	// Escriptura atòmica via rename
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(path)
		if err2 := os.Rename(tmpPath, path); err2 != nil {
			_ = os.Remove(tmpPath)
			return "", err2
		}
	}
	return path, nil
}

// Save desa la conversa i retorna la ruta (mantenint retrocompatibilitat).
func Save(dir, name, role string, convo []llm.Message) (string, error) {
	return SaveSession(dir, Session{
		Name:  name,
		Role:  role,
		Convo: convo,
	})
}

// List retorna sessions ordenades (recents primer).
func List(dir string) ([]Info, error) {
	return ListMatching(dir, nil)
}

// ListMatching filters session names before reading their conversation files.
func ListMatching(dir string, match func(string) bool) ([]Info, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Info
	add := func(i Info) {
		// The sessions folder also holds other state (winds-*.json): no name, no session.
		if i.Name != "" {
			out = append(out, i)
		}
	}
	for _, f := range files {
		if match != nil && !match(strings.TrimSuffix(filepath.Base(f), ".json")) {
			continue
		}
		st, statErr := os.Stat(f)
		if statErr == nil {
			infoCacheMu.RLock()
			cached, ok := infoCache[f]
			infoCacheMu.RUnlock()
			if ok && cached.modUnix == st.ModTime().UnixNano() && cached.size == st.Size() {
				add(cached.info)
				continue
			}
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var s Session
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		title := s.Title
		// Old saves carry the very first prompt. Refresh the display
		// label without rewriting files or overriding a custom title.
		if title == "" || title == TitleFrom(s.Convo) {
			title = SubjectFrom(s.Convo)
		}
		info := Info{
			Name:      s.Name,
			Title:     title,
			SavedAt:   s.SavedAt,
			Msgs:      len(s.Convo),
			Workspace: s.Workspace,
			Pinned:    s.Pinned,
			Parent:    s.Parent,
		}
		if statErr == nil {
			infoCacheMu.Lock()
			infoCache[f] = infoCacheEntry{modUnix: st.ModTime().UnixNano(), size: st.Size(), info: info}
			infoCacheMu.Unlock()
		}
		add(info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SavedAt.After(out[j].SavedAt) })
	return out, nil
}

// Load carrega una sessió per nom (amb o sense .json).
func Load(dir, name string) (Session, error) {
	name = strings.TrimSuffix(slugify(name), ".json")
	raw, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if err != nil {
		return Session{}, fmt.Errorf("sessió %q no trobada", name)
	}
	var s Session
	if err := json.Unmarshal(raw, &s); err != nil {
		return Session{}, fmt.Errorf("sessió %q corrupta: %w", name, err)
	}
	return s, nil
}

// Delete esborra una sessió per nom (amb o sense .json).
func Delete(dir, name string) error {
	name = strings.TrimSuffix(slugify(name), ".json")
	path := filepath.Join(dir, name+".json")
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("sessió %q no trobada", name)
	}
	return os.Remove(path)
}

// HistoryPath retorna <dades>/history: ~/.local/share/gregal/history, o a
// GREGAL_DATA_DIR com la resta de dades. Abans sempre anava al home, i les
// proves (i qualsevol instància aïllada) reescrivien l'historial de debò.
func HistoryPath() string {
	return filepath.Join(baseDataDir(), "history")
}

// MaxHistory és el topall d'entrades desades.
const MaxHistory = 500

// LoadHistory llegeix l'historial (una entrada per línia, sense buides).
func LoadHistory() []string {
	raw, err := os.ReadFile(HistoryPath())
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	if len(out) > MaxHistory {
		out = out[len(out)-MaxHistory:]
	}
	return out
}

// SaveHistory desa l'historial (retalla a MaxHistory).
func SaveHistory(entries []string) error {
	if len(entries) > MaxHistory {
		entries = entries[len(entries)-MaxHistory:]
	}
	if err := os.MkdirAll(filepath.Dir(HistoryPath()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(HistoryPath(), []byte(strings.Join(entries, "\n")+"\n"), 0o600)
}
