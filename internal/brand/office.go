package brand

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gregal/internal/ooxml"
	"gregal/internal/profile"
)

// Temes importats d'Office: la paleta i els tipus de lletra d'un .thmx,
// .dotx/.docx, .potx/.pptx o .xltx/.xlsx, que Gregal Docs ofereix al
// costat dels de sèrie. D'un Word o un PowerPoint també se'n desa el
// fitxer, que fa de plantilla de l'exportació (capçaleres, peus, màsters
// i layouts). Viuen a <dades>/doc-themes: <nom>.json i la plantilla.

// PrefixOffice distingeix els temes importats dels de sèrie i les marques.
const PrefixOffice = "office-"

// MaxOfficeTheme és la mida més gran d'un fitxer que s'importa.
const MaxOfficeTheme = 30 << 20

// OfficeTheme és un tema importat.
type OfficeTheme struct {
	Name  string      `json:"name"`
	Label string      `json:"label"`
	Kind  string      `json:"kind"` // docx, pptx, xlsx, thmx o xml
	Theme ooxml.Theme `json:"theme"`
	// Template és el fitxer de la plantilla (dins la carpeta), "" si no n'hi ha.
	Template string    `json:"template,omitempty"`
	Added    time.Time `json:"added"`
}

// OfficeDir és la carpeta dels temes importats.
func OfficeDir() string { return filepath.Join(profile.DataDir(), "doc-themes") }

// ErrNotImported és un nom que no és d'un tema importat.
var ErrNotImported = errors.New("there is no imported theme with that name")

func officePath(name string) (string, bool) {
	if !strings.HasPrefix(name, PrefixOffice) || Slug(name) != name {
		return "", false
	}
	return filepath.Join(OfficeDir(), name+".json"), true
}

// OfficeThemes són els temes importats, pel nom.
func OfficeThemes() []OfficeTheme {
	ents, err := os.ReadDir(OfficeDir())
	if err != nil {
		return nil
	}
	var out []OfficeTheme
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if t, err := readOffice(strings.TrimSuffix(e.Name(), ".json")); err == nil {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func readOffice(name string) (OfficeTheme, error) {
	p, ok := officePath(name)
	if !ok {
		return OfficeTheme{}, ErrNotImported
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return OfficeTheme{}, ErrNotImported
	}
	if err != nil {
		return OfficeTheme{}, err
	}
	var t OfficeTheme
	if err := json.Unmarshal(raw, &t); err != nil {
		return t, err
	}
	t.Name = name
	t.Theme.Name = name
	t.Theme.Label = t.Label
	return t, nil
}

// ImportOfficeTheme llegeix el tema del fitxer, el desa i el registra.
// filename en dona el nom si el tema no en porta cap.
func ImportOfficeTheme(data []byte, filename string) (OfficeTheme, error) {
	if len(data) > MaxOfficeTheme {
		return OfficeTheme{}, errors.New("file too large (30 MB at most)")
	}
	imp, err := ooxml.ImportOffice(data)
	if err != nil {
		return OfficeTheme{}, err
	}
	base := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	label := strings.TrimSpace(base)
	// El nom del fitxer diu més que el del tema («Office Theme» a la majoria).
	if label == "" || label == "." {
		label = imp.Theme.Label
	}
	if label == "" {
		label = "Office"
	}
	mu.Lock()
	defer mu.Unlock()
	slug := Slug(label)
	if slug == "" {
		slug = "theme"
	}
	name := PrefixOffice + slug
	for i := 2; ; i++ {
		p, _ := officePath(name)
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = PrefixOffice + slug + "-" + strconv.Itoa(i)
	}
	t := OfficeTheme{Name: name, Label: label, Kind: imp.Kind, Theme: imp.Theme, Added: time.Now().UTC()}
	t.Theme.Name, t.Theme.Label = name, label
	t.Theme.Logo, t.Theme.LogoExt = nil, ""
	if err := os.MkdirAll(OfficeDir(), 0o700); err != nil {
		return t, err
	}
	if imp.Template {
		t.Template = name + "." + imp.Kind
		if err := os.WriteFile(filepath.Join(OfficeDir(), t.Template), data, 0o600); err != nil {
			return t, err
		}
	}
	raw, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return t, err
	}
	p, _ := officePath(name)
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		return t, err
	}
	ooxml.RegisterTheme(t.Theme)
	return t, nil
}

// RemoveOfficeTheme esborra un tema importat i la seva plantilla.
func RemoveOfficeTheme(name string) error {
	mu.Lock()
	defer mu.Unlock()
	t, err := readOffice(name)
	if err != nil {
		return err
	}
	p, _ := officePath(name)
	if err := os.Remove(p); err != nil {
		return err
	}
	if t.Template != "" {
		_ = os.Remove(filepath.Join(OfficeDir(), filepath.Base(t.Template)))
	}
	ooxml.UnregisterTheme(name)
	return nil
}

// OfficeTemplate és la ruta de la plantilla d'un tema importat per a un
// tipus de fitxer (docx o pptx); "" si el tema no en té.
func OfficeTemplate(name, kind string) string {
	if !strings.HasPrefix(name, PrefixOffice) {
		return ""
	}
	t, err := readOffice(name)
	if err != nil || t.Template == "" || t.Kind != kind {
		return ""
	}
	p := filepath.Join(OfficeDir(), filepath.Base(t.Template))
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

func registerOffice() {
	for _, t := range OfficeThemes() {
		ooxml.RegisterTheme(t.Theme)
	}
}
