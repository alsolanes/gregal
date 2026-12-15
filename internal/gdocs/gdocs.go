// Package gdocs són els documents vius d'un projecte: blocs de markdown que
// l'agent i la persona editen alhora. Cada canvi d'un bloc en puja la versió
// i la del document i apunta qui l'ha fet. Un document és un JSON a
// <dades>/docs/<hash de l'arrel>/; l'arrel es resol com el backlog.
package gdocs

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"

	"gregal/internal/backlog"
	"gregal/internal/ooxml"
	"gregal/internal/privatefile"
	"gregal/internal/profile"
	"gregal/internal/xlsxdoc"
)

// Qui ha fet un canvi.
const (
	AuthorAgent = "agent"
	AuthorUser  = "user"
)

// Els tipus de document: de text (blocs de markdown), una presentació
// (un bloc per diapositiva) o un full de càlcul (un bloc per full).
const (
	KindDoc   = "doc"
	KindDeck  = "deck"
	KindSheet = "sheet"
)

// Block és un tros de markdown, una diapositiva en una presentació o un
// full en un full de càlcul, amb la versió del document en què va
// canviar per últim cop. Since és la versió en què es va crear: distingeix
// un bloc editat d'un d'inserit des de l'última versió que algú ha vist.
type Block struct {
	ID    string           `json:"id"`
	MD    string           `json:"md"`
	Slide *ooxml.SlideSpec `json:"slide,omitempty"`
	// Un full: el nom, l'entrada de cada cel·la (A1 → número, text o
	// fórmula amb =) i el valor que en surt, calculat pel servidor.
	Name    string                `json:"name,omitempty"`
	Cells   map[string]string     `json:"cells,omitempty"`
	Values  map[string]string     `json:"values,omitempty"`
	Formats map[string]CellFormat `json:"formats,omitempty"`
	Charts  []SheetChart          `json:"charts,omitempty"`
	Widths  map[string]int        `json:"widths,omitempty"`
	Frozen  bool                  `json:"frozen,omitempty"`
	Version int                   `json:"version"`
	Since   int                   `json:"since,omitempty"`
	Author  string                `json:"author"`
	Updated time.Time             `json:"updated"`
}

// Doc és un document viu.
type Doc struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	// Theme és el tema amb què es pinta i s'exporta (ooxml.GetTheme): buit
	// és el per defecte, la marca activa.
	Theme   string           `json:"theme,omitempty"`
	Version int              `json:"version"`
	Created time.Time        `json:"created"`
	Updated time.Time        `json:"updated"`
	Paper   *ooxml.PageSetup `json:"paper,omitempty"`
	Blocks  []Block          `json:"blocks"`
	// Deleted són les làpides dels blocs esborrats: la versió i l'autor
	// de l'esborrat, perquè l'agent sàpiga que la persona n'ha tret un.
	Deleted []Block `json:"deleted,omitempty"`
	// Saved atomically with the text, never sent to readers or copied into revisions.
	receipts    []textReceipt
	suggestions []Suggestion
}

// Markdown és el document sencer, bloc darrere bloc.
func (d Doc) Markdown() string {
	parts := make([]string, len(d.Blocks))
	for i, b := range d.Blocks {
		parts[i] = b.MD
	}
	return strings.Join(parts, "\n\n")
}

// Errors que l'eina i l'API expliquen tal qual.
var (
	ErrNotFound      = errors.New("there is no document with that id in this project")
	ErrBlockNotFound = errors.New("there is no block with that id in the document (read the document for the ids)")
	// ErrInvalid marca una edició que no encaixa amb el document (un altre
	// tipus de bloc, una diapositiva mal feta): les rutes en fan un 400.
	ErrInvalid = errors.New("invalid edit")
)

// invalid porta el missatge d'un error d'aquests i en fa un ErrInvalid.
type invalid struct{ error }

func (e invalid) Unwrap() []error { return []error{e.error, ErrInvalid} }

// ConflictError és una edició d'un bloc que ha canviat després de la
// versió base de qui l'edita; Block és el bloc d'ara.
type ConflictError struct{ Block Block }

func (e *ConflictError) Error() string {
	return fmt.Sprintf("block %s changed after you last read it (now v%d by %s): read the document again before editing this block",
		e.Block.ID, e.Block.Version, e.Block.Author)
}

// conflict fa que ningú no trepitgi un canvi de la persona sense haver-lo
// llegit: una edició de la persona xoca amb qualsevol canvi del bloc
// posterior a base, una de l'agent només amb els de la persona.
func conflict(b Block, author string, base int) error {
	if b.Version > base && (author == AuthorUser || b.Author == AuthorUser) {
		return &ConflictError{Block: b}
	}
	return nil
}

// Store són els documents d'un projecte.
type Store struct {
	Root           string
	Dir            string
	requireID      string
	requireVersion int
}

// AtVersion returns a scoped handle for a conversational edit. An independent
// turn reading a newer version must never make this writer current implicitly.
func (s *Store) AtVersion(id string, version int) *Store {
	guarded := *s
	guarded.requireID, guarded.requireVersion = id, version
	return &guarded
}

// Open troba els documents del projecte on és dir.
func Open(dir string) (*Store, error) {
	return OpenAt(backlog.Root(dir))
}

// OpenAt obre els documents de root tal com és, sense pujar a l'arrel del
// repo: les carpetes personals no han de compartir els documents d'un repo
// que les contingui.
func OpenAt(root string) (*Store, error) {
	if root == "" {
		return nil, backlog.ErrNoDir
	}
	h := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root))))
	return &Store{Root: root, Dir: filepath.Join(profile.DataDir(), "docs", hex.EncodeToString(h[:6]))}, nil
}

// Un mutex per arrel: l'eina, el servidor web i els clients escriuen alhora.
var locks sync.Map

func (s *Store) lock() func() {
	m, _ := locks.LoadOrStore(strings.ToLower(s.Root), &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func newID(n int) string { return strings.ToLower(rand.Text()[:n]) }

func (s *Store) path(id string) (string, error) {
	if id == "" || strings.ContainsAny(id, `/\.:`) || !filepath.IsLocal(id) {
		return "", ErrNotFound
	}
	return filepath.Join(s.Dir, id+".json"), nil
}

func (s *Store) read(id string) (Doc, error) {
	var d Doc
	p, err := s.path(id)
	if err != nil {
		return d, err
	}
	if info, e := os.Lstat(p); e == nil && !info.Mode().IsRegular() {
		return d, ErrNotFound
	}
	raw, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return d, ErrNotFound
	}
	if err != nil {
		return d, err
	}
	disk := struct {
		*Doc
		Receipts    []textReceipt `json:"text_receipts,omitempty"`
		Suggestions []Suggestion  `json:"suggestions,omitempty"`
	}{Doc: &d}
	if err = json.Unmarshal(raw, &disk); err != nil {
		return Doc{}, err
	}
	d.receipts = disk.Receipts
	d.suggestions = disk.Suggestions
	if d.ID != id {
		return Doc{}, ErrNotFound
	}
	return d, nil
}

func (s *Store) write(d Doc) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(struct {
		Doc
		Receipts    []textReceipt `json:"text_receipts,omitempty"`
		Suggestions []Suggestion  `json:"suggestions,omitempty"`
	}{d, d.receipts, d.suggestions})
	if err != nil {
		return err
	}
	p, err := s.path(d.ID)
	if err != nil {
		return err
	}
	return writeDocumentFile(p, raw)
}

// The file name belongs to Gregal, unlike a settings path chosen by the user.
// Never follow an unexpected link when replacing a document or its history.
func writeDocumentFile(p string, raw []byte) error {
	if st, e := os.Lstat(p); e == nil && st.Mode()&os.ModeSymlink != 0 {
		return os.ErrPermission
	}
	return privatefile.Write(p, raw)
}

// Get torna un document.
func (s *Store) Get(id string) (Doc, error) {
	defer s.lock()()
	return s.read(id)
}

// AddImage desa una imatge a la carpeta del document id i en torna la ruta
// que va al markdown, images/<nom>. Només PNG, JPEG o GIF: les que el Word i
// el PowerPoint saben posar.
func (s *Store) AddImage(id string, data []byte) (string, error) {
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		return "", invalid{errors.New("image: only PNG, JPEG or GIF images")}
	}
	if _, err := s.Get(id); err != nil {
		return "", err
	}
	return s.saveImage(id, data)
}

// ImagePath és on és al disc la imatge src (images/<nom>) del document id.
// Una imatge d'un document només pot ser de la seva carpeta: una ruta
// absoluta, amb .. o fora d'images és ErrInvalid.
func (s *Store) ImagePath(id, src string) (string, error) {
	name, ok := strings.CutPrefix(src, "images/")
	if _, err := s.path(id); err != nil || !ok || strings.ContainsAny(name, `/\:`) || !filepath.IsLocal(name) {
		return "", invalid{fmt.Errorf("image %q: a document's images are images/<name> in its own folder", src)}
	}
	return filepath.Join(s.Dir, id, "images", name), nil
}

// List torna els documents del projecte, l'últim canviat primer.
func (s *Store) List() ([]Doc, error) {
	defer s.lock()()
	rutes, err := filepath.Glob(filepath.Join(s.Dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Doc
	for _, r := range rutes {
		d, err := s.read(strings.TrimSuffix(filepath.Base(r), ".json"))
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

// blocks fa blocs nous d'un markdown, a la versió v.
func blocks(md, author string, v int, at time.Time) []Block {
	out := []Block{}
	for _, part := range Split(md) {
		out = append(out, Block{ID: newID(8), MD: part, Version: v, Since: v, Author: author, Updated: at})
	}
	return out
}

// Create fa un document nou amb md partit en blocs.
func (s *Store) Create(title, md, author string) (Doc, error) {
	return s.create(title, KindDoc, func(at time.Time) []Block { return blocks(md, author, 1, at) })
}

// CreateDeck fa una presentació buida; les diapositives hi entren amb
// InsertSlide.
func (s *Store) CreateDeck(title string) (Doc, error) {
	return s.create(title, KindDeck, func(time.Time) []Block { return []Block{} })
}

// CreateSheet fa un full de càlcul amb un full buit que es diu name
// (Sheet1 si és buit).
func (s *Store) CreateSheet(title, name, author string) (Doc, error) {
	if strings.TrimSpace(name) == "" {
		name = "Sheet1"
	}
	return s.create(title, KindSheet, func(at time.Time) []Block {
		return []Block{{ID: newID(8), Name: strings.TrimSpace(name), Version: 1, Since: 1, Author: author, Updated: at}}
	})
}

func (s *Store) create(title, kind string, mk func(at time.Time) []Block) (Doc, error) {
	return s.createWithID(newID(12), title, kind, "", nil, mk)
}

// createWithID fa el document id: un document que s'importa o es duplica
// té les imatges a la carpeta abans de néixer.
func (s *Store) createWithID(id, title, kind, theme string, paper *ooxml.PageSetup, mk func(at time.Time) []Block) (Doc, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Doc{}, errors.New("a document needs a title")
	}
	defer s.lock()()
	now := time.Now().UTC()
	d := Doc{ID: id, Title: title, Kind: kind, Theme: theme, Paper: paper, Blocks: mk(now), Version: 1, Created: now, Updated: now}
	if err := calc(&d); err != nil {
		return Doc{}, err
	}
	return d, s.write(d)
}

// sameKind fa que una edició de text no entri en una presentació ni al revés.
func sameKind(d *Doc, kind string) error {
	if d.Kind != kind {
		return invalid{fmt.Errorf("document %s is a %s: this edit is for a %s (decks take slides, sheets take cells, docs take md)", d.ID, d.Kind, kind)}
	}
	return nil
}

// checkSlide accepta només els layouts que el constructor de presentacions
// coneix: una presentació viva no té plantilla amb layouts propis.
func checkSlide(sl ooxml.SlideSpec) error {
	if !ooxml.SlideLayout(sl.Layout) {
		return invalid{fmt.Errorf("slide layout %q: use %s", sl.Layout, strings.Join(ooxml.DeckLayouts, ", "))}
	}
	if err := ooxml.CheckShapes(sl.Shapes); err != nil {
		return invalid{err}
	}
	if err := ooxml.CheckBackground(sl.Background); err != nil {
		return invalid{err}
	}
	if sl.Chart != nil {
		if err := ooxml.CheckChart(*sl.Chart); err != nil {
			return invalid{err}
		}
	}
	if err := ooxml.CheckBoxes(sl.Boxes); err != nil {
		return invalid{err}
	}
	return nil
}

// Return before mutating d to acknowledge a retry without bumping its version.
var errNoDocChange = errors.New("document already up to date")

// change aplica fn a un document i en puja la versió; fn rep la versió
// nova per als blocs que toca.
func (s *Store) change(id string, fn func(d *Doc, v int, at time.Time) error) (Doc, error) {
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return d, err
	}
	if s.requireID != "" && (id != s.requireID || d.Version != s.requireVersion) {
		return Doc{}, ErrNewerVersion
	}
	// Còpia: Insert i Replace escriuen a l'array de blocs que d comparteix.
	previousTheme := d.Theme
	pending := d.PendingSuggestions()
	previousPaper := d.Paper
	before := append([]Block(nil), d.Blocks...)
	at := time.Now().UTC()
	if err := fn(&d, d.Version+1, at); err != nil {
		if err == errNoDocChange {
			return d, nil
		}
		return Doc{}, err
	}
	if needsCalculation(before, d) {
		if err := calc(&d); err != nil {
			return Doc{}, err
		}
	}
	d.Version++
	d.Updated = at
	if err := s.write(d); err != nil {
		return d, err
	}
	// Dins el bloqueig, perquè els que miren rebin els canvis en ordre de versió.
	events := changes(before, d)
	if d.PendingSuggestions() != pending {
		events = append(events, d.suggestionChange())
	}
	if previousTheme != d.Theme {
		events = append(events, Change{Op: "theme", Theme: d.Theme, Version: d.Version, Author: AuthorAgent})
	}
	if !samePaper(previousPaper, d.Paper) {
		events = append(events, Change{Op: "paper", Paper: d.Paper, Version: d.Version, Author: AuthorUser})
	}
	if len(events) > 32 {
		events = []Change{{Op: "batch", Version: d.Version, Batch: events}}
	}
	s.notify(id, events)
	return d, nil
}

// DefaultTheme és el tema d'un document que no n'ha triat cap: la marca
// activa si n'hi ha una i, si no, «gregal».
func DefaultTheme() string {
	if n := ooxml.DefaultThemeName(); n != "default" {
		return n
	}
	return "gregal"
}

// ThemeOf és el tema amb què es pinta i s'exporta un document que té el
// tema name: un nom buit o desconegut és DefaultTheme.
func ThemeOf(name string) ooxml.Theme {
	if t, ok := paletteTheme(name); ok {
		return t
	}
	if name = strings.ToLower(strings.TrimSpace(name)); name != "" && ooxml.HasTheme(name) {
		return ooxml.GetTheme(name)
	}
	return ooxml.GetTheme(DefaultTheme())
}

func samePaper(a, b *ooxml.PageSetup) bool { return a == b || a != nil && b != nil && *a == *b }

// SetPageSetup changes only the printed section, preserving block versions.
// A nil section restores the theme defaults for older documents.
func (s *Store) SetPageSetup(id string, expected int, paper *ooxml.PageSetup) (Doc, error) {
	if paper != nil {
		if err := paper.Validate(); err != nil {
			return Doc{}, invalid{err}
		}
		copy := *paper
		paper = &copy
	}
	return s.change(id, func(d *Doc, _ int, _ time.Time) error {
		if err := sameKind(d, KindDoc); err != nil {
			return err
		}
		if expected != d.Version {
			return ErrNewerVersion
		}
		if samePaper(d.Paper, paper) {
			return errNoDocChange
		}
		d.Paper = paper
		return nil
	})
}

// SetTheme canvia el tema del document ("" = el per defecte). Qui mira
// el document rep un canvi «theme» sense bloc.
func (s *Store) SetTheme(id, theme, author string) (Doc, error) {
	theme = strings.TrimSpace(theme)
	if theme != "" && !ooxml.HasTheme(theme) {
		return Doc{}, invalid{fmt.Errorf("there is no theme %q (see the themes list)", theme)}
	}
	theme = strings.ToLower(theme)
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return d, err
	}
	if d.Theme == theme {
		return d, nil
	}
	d.Theme = theme
	d.Version++
	d.Updated = time.Now().UTC()
	if err := s.write(d); err != nil {
		return d, err
	}
	s.notify(id, []Change{{Op: "theme", Theme: theme, Version: d.Version, Author: author}})
	return d, nil
}

// Change és el canvi d'un bloc tal com el reben els que miren el document.
// Un bloc esborrat només porta l'id; l'autor surt de la seva làpida.
type Change struct {
	Pending int      `json:"pending_suggestions,omitempty"`
	Batch   []Change `json:"batch,omitempty"`
	Order   []string `json:"order,omitempty"`
	Op      string   `json:"op"` // insert, replace, delete, theme, title o remove
	Block   Block    `json:"block"`
	// Theme és el tema nou d'un canvi «theme» ("" = el per defecte).
	Theme string           `json:"theme,omitempty"`
	Paper *ooxml.PageSetup `json:"paper,omitempty"`
	// Title és el títol nou d'un canvi «title».
	Title   string `json:"title,omitempty"`
	After   string `json:"after,omitempty"`
	Version int    `json:"version"`
	Author  string `json:"author"`
}

// deletedBy és l'autor de l'última làpida del bloc.
func deletedBy(d Doc, block string) string {
	for i := len(d.Deleted) - 1; i >= 0; i-- {
		if d.Deleted[i].ID == block {
			return d.Deleted[i].Author
		}
	}
	return ""
}

// changes compara els blocs d'abans del canvi amb el document d'ara.
func changes(before []Block, d Doc) []Change {
	var out []Change
	old, now := map[string]bool{}, map[string]bool{}
	previous := make(map[string]int, len(before))
	values := map[string]map[string]string{}
	for i, b := range before {
		previous[b.ID] = i
		old[b.ID] = true
		values[b.ID] = b.Values
	}
	prev := ""
	for _, b := range d.Blocks {
		now[b.ID] = true
		switch {
		case !old[b.ID]:
			out = append(out, Change{Op: "insert", Block: b, After: prev, Version: d.Version, Author: b.Author})
		// Un full que no s'ha tocat també canvia si les seves fórmules
		// miren cel·les d'un altre que sí.
		case b.Version == d.Version, !maps.Equal(values[b.ID], b.Values):
			out = append(out, Change{Op: "replace", Block: b, Version: d.Version, Author: b.Author})
		}
		prev = b.ID
	}
	for _, b := range before {
		if !now[b.ID] {
			out = append(out, Change{Op: "delete", Block: Block{ID: b.ID}, Version: d.Version, Author: deletedBy(d, b.ID)})
		}
	}
	// Moving blocks (or restoring content from a different order) needs
	// an explicit permutation after inserts and deletes.
	last := -1
	for _, b := range d.Blocks {
		if pos, ok := previous[b.ID]; ok {
			if pos < last {
				order := make([]string, len(d.Blocks))
				for i, item := range d.Blocks {
					order[i] = item.ID
				}
				out = append(out, Change{Op: "order", Order: order, Version: d.Version, Author: AuthorUser})
				break
			}
			last = pos
		}
	}
	return out
}

// Els que miren cada document, per carpeta del projecte i id.
var (
	watchMu  sync.Mutex
	watchers = map[string]map[chan Change]bool{}
)

// Watch rep els canvis del document id d'ara endavant, fins que es crida
// stop. Si qui mira no buida el canal a temps, se li tanca: ha de tornar a
// llegir el document sencer.
func (s *Store) Watch(id string) (<-chan Change, func()) {
	k := filepath.Join(s.Dir, id)
	ch := make(chan Change, 64)
	watchMu.Lock()
	if watchers[k] == nil {
		watchers[k] = map[chan Change]bool{}
	}
	watchers[k][ch] = true
	watchMu.Unlock()
	return ch, func() {
		watchMu.Lock()
		defer watchMu.Unlock()
		if watchers[k][ch] {
			delete(watchers[k], ch)
			close(ch)
		}
		if len(watchers[k]) == 0 {
			delete(watchers, k)
		}
	}
}

func (s *Store) notify(id string, cs []Change) {
	k := filepath.Join(s.Dir, id)
	watchMu.Lock()
	defer watchMu.Unlock()
	for ch := range watchers[k] {
		if !send(ch, cs) {
			delete(watchers[k], ch)
			close(ch)
		}
	}
}

// send no espera mai: un client lent no pot aturar els que escriuen.
func send(ch chan Change, cs []Change) bool {
	for _, c := range cs {
		select {
		case ch <- c:
		default:
			return false
		}
	}
	return true
}

func find(d *Doc, block string) int {
	for i := range d.Blocks {
		if d.Blocks[i].ID == block {
			return i
		}
	}
	return -1
}

// Insert posa els blocs de md després del bloc after ("" = al principi).
func (s *Store) Insert(id, after, md, author string) (Doc, error) {
	return s.insert(id, after, KindDoc, func(v int, at time.Time) []Block { return blocks(md, author, v, at) })
}

// InsertSlide posa una diapositiva després del bloc after ("" = al principi).
func (s *Store) InsertSlide(id, after string, sl ooxml.SlideSpec, author string) (Doc, error) {
	return s.InsertSlides(id, after, []ooxml.SlideSpec{sl}, author)
}

// InsertSlides creates one edition and validates all slides before writing.
func (s *Store) InsertSlides(id, after string, slides []ooxml.SlideSpec, author string) (Doc, error) {
	if len(slides) == 0 || len(slides) > 50 {
		return Doc{}, invalid{errors.New("insert 1 to 50 slides at a time")}
	}
	for i, slide := range slides {
		if e := checkSlide(slide); e != nil {
			return Doc{}, invalid{fmt.Errorf("slide %d: %w", i+1, e)}
		}
	}
	return s.insert(id, after, KindDeck, func(v int, at time.Time) []Block {
		blocks := make([]Block, len(slides))
		for i := range slides {
			blocks[i] = Block{ID: newID(8), Slide: &slides[i], Version: v, Since: v, Author: author, Updated: at}
		}
		return blocks
	})
}

// InsertSheet posa un full buit que es diu name després del bloc after.
func (s *Store) InsertSheet(id, after, name, author string) (Doc, error) {
	return s.insert(id, after, KindSheet, func(v int, at time.Time) []Block {
		return []Block{{ID: newID(8), Name: strings.TrimSpace(name), Version: v, Since: v, Author: author, Updated: at}}
	})
}

func (s *Store) insert(id, after, kind string, mk func(v int, at time.Time) []Block) (Doc, error) {
	return s.change(id, func(d *Doc, v int, at time.Time) error {
		if err := sameKind(d, kind); err != nil {
			return err
		}
		nous := mk(v, at)
		if len(nous) == 0 {
			return errors.New("nothing to insert")
		}
		i := 0
		if after != "" {
			if i = find(d, after) + 1; i == 0 {
				return ErrBlockNotFound
			}
		}
		d.Blocks = append(d.Blocks[:i], append(nous, d.Blocks[i:]...)...)
		return nil
	})
}

// Replace canvia el markdown d'un bloc; base és la versió del document
// que l'autor ha llegit (vegeu conflict).
func (s *Store) Replace(id, block, md, author string, base int) (Doc, error) {
	if strings.TrimSpace(md) == "" {
		return Doc{}, invalid{errors.New("md is empty: delete the block instead")}
	}
	return s.replace(id, block, KindDoc, author, base, Block{MD: strings.TrimSpace(md)})
}

// ReplaceSlide canvia una diapositiva sencera; base com a Replace.
func (s *Store) ReplaceSlide(id, block string, sl ooxml.SlideSpec, author string, base int) (Doc, error) {
	if err := checkSlide(sl); err != nil {
		return Doc{}, err
	}
	return s.replace(id, block, KindDeck, author, base, Block{Slide: &sl})
}

// replace posa el contingut de nou al bloc block.
func (s *Store) replace(id, block, kind, author string, base int, nou Block) (Doc, error) {
	return s.change(id, func(d *Doc, v int, at time.Time) error {
		if err := sameKind(d, kind); err != nil {
			return err
		}
		i := find(d, block)
		if i < 0 {
			return ErrBlockNotFound
		}
		if err := conflict(d.Blocks[i], author, base); err != nil {
			return err
		}
		nou.ID, nou.Version, nou.Since, nou.Author, nou.Updated = block, v, d.Blocks[i].Since, author, at
		d.Blocks[i] = nou
		return nil
	})
}

// SetCells escriu cel·les d'un full: cel·la → entrada; una entrada buida
// buida la cel·la. base com a Replace.
func (s *Store) SetCells(id, block string, cells map[string]string, author string, base int) (Doc, error) {
	return s.EditSheet(id, block, SheetPatch{Cells: cells}, author, base)
}

// Límits d'un full: les fórmules venen del model o de qualsevol persona, i
// es calculen amb el document bloquejat.
const (
	maxRangeCells = 100_000         // cel·les d'un rang A1:B2 d'una fórmula
	maxSheetCells = 50_000          // cel·les amb contingut d'un full
	maxValue      = 32_767          // caràcters d'un valor, el límit d'Excel
	calcDeadline  = 3 * time.Second // el recàlcul sencer; després, #CALC!
)

// Workbook fa el llibre d'Excel d'un full de càlcul, amb les fórmules i el
// valor calculat de les numèriques, perquè un visor que no recalcula no les
// ensenyi buides; Excel el recalcula igualment en obrir-lo. excelize no deixa
// desar un valor de text al costat d'una fórmula.
func Workbook(d Doc) (*excelize.File, error) { return buildWorkbook(d, true) }

func buildWorkbook(d Doc, visual bool) (*excelize.File, error) {
	remaining := maxExcelSlots
	last := make([]string, len(d.Blocks))
	for i, b := range d.Blocks {
		k, e := capacityOf(b, visual, &remaining)
		if e != nil {
			return nil, e
		}
		last[i] = k
	}
	f := excelize.NewFile()
	noms := map[string]bool{}
	for i, b := range d.Blocks {
		if noms[strings.ToLower(b.Name)] {
			return nil, errors.Join(fmt.Errorf("there is already a sheet named %q", b.Name), f.Close())
		}
		noms[strings.ToLower(b.Name)] = true
		var err error
		if i == 0 {
			err = f.SetSheetName("Sheet1", b.Name)
		} else {
			_, err = f.NewSheet(b.Name)
		}
		if err != nil {
			return nil, errors.Join(fmt.Errorf("sheet %q: %w", b.Name, err), f.Close())
		}
		// Preallocate through the last row first. Otherwise each newly
		// created row inherits the width of the previous last row, which is
		// unbounded for a sparse ledger entered in random map order.
		if last[i] != "" {
			if e := f.SetCellDefault(b.Name, last[i], ""); e != nil {
				return nil, errors.Join(e, f.Close())
			}
		}
		for c, in := range b.Cells {
			if err := setCell(f, b, c, in); err != nil {
				return nil, errors.Join(fmt.Errorf("%s!%s: %w", b.Name, c, err), f.Close())
			}
		}
		if visual {
			if err := formatWorksheet(f, b); err != nil {
				return nil, errors.Join(err, f.Close())
			}
		}
	}
	yes := true
	if err := f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &yes}); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

// setCell escriu una cel·la del full b; d'una fórmula amb valor numèric,
// primer el valor: SetCellFormula manté el que ja hi ha a la cel·la.
func setCell(f *excelize.File, b Block, c, in string) error {
	if v, err := strconv.ParseFloat(b.Values[c], 64); err == nil && strings.HasPrefix(strings.TrimSpace(in), "=") {
		if err := f.SetCellFloat(b.Name, c, v, -1, 64); err != nil {
			return err
		}
	}
	return xlsxdoc.SetString(f, b.Name, c, in)
}

// valorDe és el valor calculat d'una cel·la, o l'error que hi posaria Excel.
func valorDe(f *excelize.File, sheet, cell string) string {
	v, err := f.CalcCellValue(sheet, cell)
	if err != nil {
		v = err.Error()
		// excelize diu «not support X function» d'una funció que
		// no coneix; Excel hi posa #NAME?, com a un full que no hi és.
		if !strings.HasPrefix(v, "#") {
			v = "#NAME?"
		}
	}
	if len(v) > maxValue {
		v = strings.ToValidUTF8(v[:maxValue], "")
	}
	return v
}

// calc calcula amb excelize el valor de cada cel·la dels fulls, perquè
// tothom vegi el mateix resultat; refusa un nom de full que Excel no admet.
func calc(d *Doc) error {
	if d.Kind != KindSheet {
		return nil
	}
	type valor struct {
		i              int
		sheet, cell, v string
	}
	// Most cells are literals. Resolve them in one pass, skip the workbook
	// entirely if possible, and reserve the calculation budget for formulas.
	names := make(map[string]bool, len(d.Blocks))
	var cells []valor
	for i := range d.Blocks {
		b := &d.Blocks[i]
		key := strings.ToLower(b.Name)
		if names[key] || b.Name == "" || strings.ContainsAny(b.Name, ":\\/?*[]") || strings.HasPrefix(b.Name, "'") || strings.HasSuffix(b.Name, "'") || len(utf16.Encode([]rune(b.Name))) > excelize.MaxSheetNameLength {
			return invalid{fmt.Errorf("invalid or duplicate sheet name %q", b.Name)}
		}
		names[key] = true
		b.Values = make(map[string]string, len(b.Cells))
		for c, raw := range b.Cells {
			if v, ok := xlsxdoc.DisplayInput(raw); ok {
				if len(v) > maxValue {
					v = strings.ToValidUTF8(v[:maxValue], "")
				}
				b.Values[c] = v
				continue
			}
			b.Values[c] = "#CALC!"
			cells = append(cells, valor{i: i, sheet: b.Name, cell: c})
		}
	}
	if len(cells) == 0 {
		return nil
	}
	if issues := formulaErrors(d); len(issues) > 0 {
		remaining := cells[:0]
		for _, cl := range cells {
			col, row, _ := excelize.CellNameToCoordinates(cl.cell)
			if message := issues[cela{strings.ToLower(cl.sheet), col, row}]; message != "" {
				d.Blocks[cl.i].Values[cl.cell] = message
			} else {
				remaining = append(remaining, cl)
			}
		}
		cells = remaining
		if len(cells) == 0 {
			return nil
		}
	}
	f, err := buildWorkbook(*d, false)
	if err != nil {
		return invalid{err}
	}
	// CalcCellValue no es pot aturar a mitges: si passa del termini, la
	// cel·la que calcula acaba de fons (amb prou lloc al canal per no
	// quedar penjada, i sense tocar d), no se'n comencen més, i les que no
	// han arribat queden en #CALC!.
	out := make(chan valor, len(cells))
	prou := make(chan struct{})
	defer close(prou)
	id := d.ID
	go func() {
		defer close(out)
		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("gdocs: tancar el llibre de %s: %v", id, err)
			}
		}()
		for _, cl := range cells {
			select {
			case <-prou:
				return
			default:
			}
			cl.v = valorDe(f, cl.sheet, cl.cell)
			out <- cl
		}
	}()
	termini := time.After(calcDeadline)
	for {
		select {
		case r, ok := <-out:
			if !ok {
				return nil
			}
			d.Blocks[r.i].Values[r.cell] = r.v
		case <-termini:
			return nil
		}
	}
}

// rangRe troba els rangs de cel·la a cel·la d'una fórmula (A1:B20, $a$1:$b$20).
var rangRe = regexp.MustCompile(`(?i)\$?([A-Z]{1,3})\$?(\d+):\$?([A-Z]{1,3})\$?(\d+)`)

// checkFormula refusa una fórmula amb un rang massa gran per calcular-lo:
// excelize només retalla a l'àrea usada els rangs que acaben a l'última
// fila o columna (A:A, 1:1), no un A1:Z1000000.
func checkFormula(in string) error {
	if !strings.HasPrefix(strings.TrimSpace(in), "=") {
		return nil
	}
	if len(in) > 4*maxValue {
		return errors.New("formula too long")
	}
	in = textRe.ReplaceAllString(in, " ")
	if unsafeFormula(in) {
		return errors.New("external services are not supported in spreadsheet formulas")
	}
	for _, m := range rangRe.FindAllStringSubmatch(in, -1) {
		c0, r0, err0 := excelize.CellNameToCoordinates(m[1] + m[2])
		c1, r1, err1 := excelize.CellNameToCoordinates(m[3] + m[4])
		if err0 != nil || err1 != nil {
			continue // no és un rang de cel·les, p. ex. dins d'un text
		}
		if (max(c0, c1)-min(c0, c1)+1)*(max(r0, r1)-min(r0, r1)+1) > maxRangeCells {
			return fmt.Errorf("range %s:%s covers more than %d cells", m[1]+m[2], m[3]+m[4], maxRangeCells)
		}
	}
	return nil
}

// Delete treu un bloc i en deixa la làpida; base com a Replace.
func (s *Store) Delete(id, block, author string, base int) (Doc, error) {
	return s.change(id, func(d *Doc, v int, at time.Time) error {
		i := find(d, block)
		if i < 0 {
			return ErrBlockNotFound
		}
		if err := conflict(d.Blocks[i], author, base); err != nil {
			return err
		}
		l := d.Blocks[i]
		l.Version, l.Author, l.Updated = v, author, at
		d.Deleted = append(d.Deleted, l)
		d.Blocks = append(d.Blocks[:i], d.Blocks[i+1:]...)
		return nil
	})
}

// seenPath és el registre d'una sessió: quina versió de cada document ha
// vist el seu agent. Va en un subdirectori perquè List no el prengui per
// un document.
func (s *Store) seenPath(session string) string {
	h := sha256.Sum256([]byte(session))
	return filepath.Join(s.Dir, "seen", hex.EncodeToString(h[:6])+".json")
}

func (s *Store) seen(session string) (map[string]int, error) {
	m := map[string]int{}
	raw, err := os.ReadFile(s.seenPath(session))
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(raw, &m)
}

// Seen torna, per id de document, l'última versió que l'agent de la sessió
// ha llegit o escrit. Un document que no hi és, la sessió no l'ha tocat.
func (s *Store) Seen(session string) (map[string]int, error) {
	defer s.lock()()
	return s.seen(session)
}

// MarkSeen apunta que l'agent de la sessió ha vist el document a la versió
// v. Mai no tira enrere: una lectura vella que arriba tard no torna a fer
// veure canvis ja vistos.
func (s *Store) MarkSeen(session, id string, v int) error {
	defer s.lock()()
	m, err := s.seen(session)
	if err != nil {
		return err
	}
	if m[id] >= v {
		return nil
	}
	m[id] = v
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	p := s.seenPath(session)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(p+".tmp", raw, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// Split parteix markdown en blocs: a cada línia en blanc i a cada títol
// (que queda sol en el seu bloc). Un bloc de codi no es parteix.
// alineacio és la línia {align=…} d'un bloc (format ampliat, 078).
var alineacio = regexp.MustCompile(`^\{align=(left|center|right|justify)\}$`)

func Split(md string) []string {
	var out, cur []string
	tanca := func() {
		if t := strings.TrimSpace(strings.Join(cur, "\n")); t != "" {
			out = append(out, t)
		}
		cur = nil
	}
	codi := false
	titol := false // el bloc obert és un títol: només hi pot anar la seva alineació
	for _, l := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		if titol {
			titol = false
			if alineacio.MatchString(t) {
				cur = append(cur, l)
				tanca()
				continue
			}
			tanca()
		}
		switch {
		case strings.HasPrefix(t, "```"):
			if !codi {
				tanca()
			}
			cur = append(cur, l)
			if codi {
				tanca()
			}
			codi = !codi
		case codi:
			cur = append(cur, l)
		case t == "":
			tanca()
		case strings.HasPrefix(t, "#"):
			tanca()
			cur = append(cur, l)
			titol = true
		default:
			cur = append(cur, l)
		}
	}
	tanca()
	return out
}

var ErrNewerVersion = errors.New("document changed since this edit")

// RestoreEdit desfà un torn de l'assistent com una edició nova. La comprovació
// i l'escriptura comparteixen el mateix bloqueig que les edicions manuals.
func (s *Store) RestoreEdit(before Doc, expected int) (Doc, error) {
	return s.change(before.ID, func(d *Doc, v int, at time.Time) error {
		if d.Version != expected || d.Kind != before.Kind || !d.Created.Equal(before.Created) {
			return ErrNewerVersion
		}
		deleted := append([]Block(nil), before.Deleted...)
		kept := make(map[string]bool, len(before.Blocks))
		for _, b := range before.Blocks {
			kept[b.ID] = true
		}
		for _, b := range d.Blocks {
			if !kept[b.ID] {
				b.Version, b.Updated, b.Author = v, at, AuthorUser
				deleted = append(deleted, b)
			}
		}
		d.Theme = before.Theme
		d.Paper = before.Paper
		d.Deleted = deleted
		d.Blocks = append([]Block(nil), before.Blocks...)
		for i := range d.Blocks {
			b := &d.Blocks[i]
			b.Version, b.Updated, b.Author = v, at, AuthorUser
		}
		return nil
	})
}
