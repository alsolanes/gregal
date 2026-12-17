package ooxml

import (
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Theme és una paleta i una parella de tipus de lletra coherents per a
// docx i pptx. Colors en hex sense «#». Els tipus de lletra són de la
// llista segura (es renderitzen igual a Office i a LibreOffice).
type Theme struct {
	Name string
	// Label és el nom que veu la persona dels temes extres (importats
	// d'Office, marques); els de sèrie el treuen de themeLabels.
	Label       string
	HeadingFont string
	BodyFont    string
	Dark        string // fons fosc / text principal dels títols
	Primary     string // color dominant
	Accent      string // color d'accent (xifres, destacats)
	Accent2     string
	Light       string // fons clar suau (capçaleres de taula, caixes)
	Text        string // text de cos
	Muted       string // text secundari
	// Rules fa decorar amb Accent2: una ratlla curta sota el títol de
	// cada diapositiva, una ratlla sota el títol del docx i els subtítols
	// de les diapositives fosques (on Accent no es llegeix prou).
	Rules bool
	// Logo és la imatge del branding (PNG o JPEG; buit = cap). Va a la
	// capçalera dels docx i a la cantonada de les diapositives.
	Logo    []byte
	LogoExt string // "png" o "jpeg"
}

// extraThemes són els temes dels paquets de branding (internal/brand).
// defaultTheme és el que fa servir una especificació buida: el branding
// actiu, si n'hi ha.
var (
	extraMu      sync.RWMutex
	extraThemes  = map[string]Theme{}
	defaultTheme string
)

// RegisterTheme afegeix o substitueix un tema extra (pel nom, en minúscula).
func RegisterTheme(t Theme) {
	extraMu.Lock()
	defer extraMu.Unlock()
	extraThemes[strings.ToLower(t.Name)] = t
}

// UnregisterTheme esborra un tema extra.
func UnregisterTheme(name string) {
	extraMu.Lock()
	defer extraMu.Unlock()
	delete(extraThemes, strings.ToLower(name))
	if strings.EqualFold(defaultTheme, name) {
		defaultTheme = ""
	}
}

// SetDefaultTheme fixa el tema d'una especificació buida ("" = default).
func SetDefaultTheme(name string) {
	extraMu.Lock()
	defer extraMu.Unlock()
	defaultTheme = strings.ToLower(strings.TrimSpace(name))
}

// DefaultThemeName és el tema que rep una especificació buida.
func DefaultThemeName() string {
	extraMu.RLock()
	defer extraMu.RUnlock()
	if defaultTheme != "" {
		if _, ok := extraThemes[defaultTheme]; ok {
			return defaultTheme
		}
	}
	return "default"
}

func lookupTheme(name string) (Theme, bool) {
	if t, ok := themes[name]; ok {
		return t, true
	}
	extraMu.RLock()
	defer extraMu.RUnlock()
	t, ok := extraThemes[name]
	return t, ok
}

var themes = map[string]Theme{
	"default": {Name: "default", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "1F2A44", Primary: "1F4E79", Accent: "2E86AB", Accent2: "F18F01", Light: "EAF1F8", Text: "222222", Muted: "6B7280"},
	// gregal és la identitat «Instrument» (docs/identitat.md) feta document:
	// grafit i el blau de la marca, títols amb serif i cos net. El blau clar
	// (Accent2) només decora (gràfics, filets); els enllaços i les cites
	// porten el blau fosc, que es llegeix sobre blanc (6,8:1). Tipus de lletra de SafeFonts: el
	// Word i el PowerPoint de qualsevol ordinador els tenen.
	"gregal": {Name: "gregal", HeadingFont: "Georgia", BodyFont: "Calibri",
		Dark: "0D1417", Primary: "1E3640", Accent: "245C9E", Accent2: "7FB2E5", Light: "EEF3F7", Text: "1C2326", Muted: "646E73", Rules: true},
	"modern": {Name: "modern", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "1E1E24", Primary: "2B2D42", Accent: "EF476F", Accent2: "06D6A0", Light: "F1F1F4", Text: "202124", Muted: "6E6E7A"},
	"nature": {Name: "nature", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "1B3A2F", Primary: "2D6A4F", Accent: "2F855A", Accent2: "D4A373", Light: "EEF6F0", Text: "1F2D27", Muted: "667A70"},
	"elegant": {Name: "elegant", HeadingFont: "Cambria", BodyFont: "Calibri",
		Dark: "2B1B24", Primary: "6D213C", Accent: "B08D57", Accent2: "3E5C76", Light: "F6F0EE", Text: "2A2A2A", Muted: "7A6E70"},
	"mono": {Name: "mono", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "111111", Primary: "333333", Accent: "0070C0", Accent2: "7F7F7F", Light: "F2F2F2", Text: "1A1A1A", Muted: "6F6F6F"},
	"minimal": {Name: "minimal", HeadingFont: "Verdana", BodyFont: "Verdana",
		Dark: "000000", Primary: "111111", Accent: "555555", Accent2: "999999", Light: "F5F5F5", Text: "111111", Muted: "707070"},
	"slate": {Name: "slate", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "1E293B", Primary: "334155", Accent: "0284C7", Accent2: "F59E0B", Light: "F1F5F9", Text: "1E293B", Muted: "64748B"},
	"graphite": {Name: "graphite", HeadingFont: "Verdana", BodyFont: "Arial",
		Dark: "1C1C1E", Primary: "3A3A3C", Accent: "C2410C", Accent2: "8E8E93", Light: "F2F2F7", Text: "1C1C1E", Muted: "6E6E73"},
	"academic": {Name: "academic", HeadingFont: "Times New Roman", BodyFont: "Times New Roman",
		Dark: "1A1A1A", Primary: "1F3864", Accent: "833C0B", Accent2: "385623", Light: "F2F2F2", Text: "000000", Muted: "595959"},
	"editorial": {Name: "editorial", HeadingFont: "Georgia", BodyFont: "Georgia",
		Dark: "111111", Primary: "8B0000", Accent: "B22222", Accent2: "4A4A4A", Light: "F7F3EE", Text: "1C1C1C", Muted: "6B6B6B"},
	"regal": {Name: "regal", HeadingFont: "Cambria", BodyFont: "Cambria",
		Dark: "0B1A33", Primary: "14213D", Accent: "9A7209", Accent2: "7A8BA6", Light: "F3F1EA", Text: "1A1A1A", Muted: "6C6F75"},
	"tech": {Name: "tech", HeadingFont: "Arial", BodyFont: "Verdana",
		Dark: "0F172A", Primary: "4F46E5", Accent: "0891B2", Accent2: "F43F5E", Light: "EEF2FF", Text: "111827", Muted: "6B7280"},
	"ocean": {Name: "ocean", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "0B2545", Primary: "13315C", Accent: "0077B6", Accent2: "48CAE4", Light: "E8F4F8", Text: "1B2633", Muted: "5C6B7A"},
	"teal": {Name: "teal", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "0B3C3D", Primary: "0F766E", Accent: "0D9488", Accent2: "F97316", Light: "ECFDF9", Text: "1F2A2A", Muted: "5F7373"},
	"forest": {Name: "forest", HeadingFont: "Georgia", BodyFont: "Calibri",
		Dark: "0F2A1D", Primary: "1E5631", Accent: "3D8B37", Accent2: "C9A227", Light: "EDF5EE", Text: "1C2A20", Muted: "5E6F63"},
	"citrus": {Name: "citrus", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "1F3A0F", Primary: "4D7C0F", Accent: "B45309", Accent2: "0EA5E9", Light: "F7FBEA", Text: "1F2A12", Muted: "6B7558"},
	"lavender": {Name: "lavender", HeadingFont: "Cambria", BodyFont: "Calibri",
		Dark: "2E1A47", Primary: "5B3A8C", Accent: "8A5CC2", Accent2: "E09F3E", Light: "F4EFFA", Text: "2A2333", Muted: "76688A"},
	"berry": {Name: "berry", HeadingFont: "Georgia", BodyFont: "Arial",
		Dark: "3A0A26", Primary: "9D174D", Accent: "DB2777", Accent2: "7C3AED", Light: "FDF2F8", Text: "2A1A22", Muted: "7A6470"},
	"coral": {Name: "coral", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "2D1E2F", Primary: "C2410C", Accent: "0F8B8D", Accent2: "FFC914", Light: "FDF0EC", Text: "2B2B2B", Muted: "76706C"},
	"sunset": {Name: "sunset", HeadingFont: "Georgia", BodyFont: "Calibri",
		Dark: "3D1F1F", Primary: "B03A2E", Accent: "D35400", Accent2: "F4D03F", Light: "FBEFE6", Text: "2B2020", Muted: "7D6B66"},
	"terracotta": {Name: "terracotta", HeadingFont: "Cambria", BodyFont: "Calibri",
		Dark: "3B2418", Primary: "A0522D", Accent: "B5653A", Accent2: "5F7161", Light: "F8EFE8", Text: "2E2420", Muted: "7F6F66"},
	"sand": {Name: "sand", HeadingFont: "Georgia", BodyFont: "Verdana",
		Dark: "3E3428", Primary: "6B5B45", Accent: "A0743B", Accent2: "7D9D9C", Light: "F7F2EA", Text: "2F2A24", Muted: "7A7166"},
}

// builtinOrder és l'ordre en què el selector ensenya els temes de sèrie:
// el de Gregal Docs, després els sobris i al final els de color.
var builtinOrder = []string{
	"gregal", "default", "mono", "minimal", "slate", "graphite", "academic", "editorial", "regal",
	"modern", "tech", "ocean", "teal", "nature", "forest", "citrus",
	"elegant", "lavender", "berry", "coral", "sunset", "terracotta", "sand",
}

// themeLabels són els noms dels temes de sèrie: català i anglès.
var themeLabels = map[string][2]string{
	"gregal":     {"Gregal", "Gregal"},
	"default":    {"Blau corporatiu", "Corporate blue"},
	"mono":       {"Monocrom", "Monochrome"},
	"minimal":    {"Mínim", "Minimal"},
	"slate":      {"Pissarra", "Slate"},
	"graphite":   {"Grafit", "Graphite"},
	"academic":   {"Acadèmic", "Academic"},
	"editorial":  {"Editorial", "Editorial"},
	"regal":      {"Marí i or", "Navy and gold"},
	"modern":     {"Modern", "Modern"},
	"tech":       {"Tecnològic", "Tech"},
	"ocean":      {"Oceà", "Ocean"},
	"teal":       {"Turquesa", "Teal"},
	"nature":     {"Natura", "Nature"},
	"forest":     {"Bosc", "Forest"},
	"citrus":     {"Cítric", "Citrus"},
	"elegant":    {"Elegant", "Elegant"},
	"lavender":   {"Lavanda", "Lavender"},
	"berry":      {"Baia", "Berry"},
	"coral":      {"Corall", "Coral"},
	"sunset":     {"Posta de sol", "Sunset"},
	"terracotta": {"Terracota", "Terracotta"},
	"sand":       {"Sorra", "Sand"},
}

// ThemeLabel és el nom del tema per a la persona, en català o en anglès
// («en»); el nom intern si no en té cap.
func ThemeLabel(t Theme, lang string) string {
	if l, ok := themeLabels[t.Name]; ok {
		if lang == "en" {
			return l[1]
		}
		return l[0]
	}
	if t.Label != "" {
		return t.Label
	}
	return t.Name
}

// BuiltinTheme diu si name és un tema de sèrie.
func BuiltinTheme(name string) bool {
	_, ok := themes[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// HasTheme diu si hi ha un tema amb aquest nom (de sèrie o extra).
func HasTheme(name string) bool {
	_, ok := lookupTheme(strings.ToLower(strings.TrimSpace(name)))
	return ok
}

// AllThemes són tots els temes en l'ordre del selector: els de sèrie i
// després els extres (marques i importats d'Office) pel nom.
func AllThemes() []Theme {
	out := make([]Theme, 0, len(themes))
	for _, n := range builtinOrder {
		out = append(out, themes[n])
	}
	extraMu.RLock()
	var extra []Theme
	for _, t := range extraThemes {
		extra = append(extra, t)
	}
	extraMu.RUnlock()
	sort.Slice(extra, func(i, j int) bool { return extra[i].Name < extra[j].Name })
	return append(out, extra...)
}

// ThemeNames torna els noms disponibles.
func ThemeNames() []string {
	var out []string
	for k := range themes {
		out = append(out, k)
	}
	extraMu.RLock()
	for k := range extraThemes {
		out = append(out, k)
	}
	extraMu.RUnlock()
	sort.Strings(out)
	return out
}

// GetTheme torna el tema pel nom (o el per defecte). Admet sobreescriure
// colors amb «primary=…,accent=…» (hex) i tipus de lletra amb
// «font=Arial» / «heading_font=Cambria».
func GetTheme(spec string) Theme {
	name, rest, _ := strings.Cut(strings.TrimSpace(spec), ":")
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || key == "brand" {
		key = DefaultThemeName()
	}
	t, ok := lookupTheme(key)
	if !ok {
		t, _ = lookupTheme(DefaultThemeName())
		if strings.Contains(name, "=") {
			rest = name
		}
	}
	for _, kv := range strings.Split(rest, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
		if !ok {
			continue
		}
		v = strings.TrimPrefix(strings.TrimSpace(v), "#")
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "primary":
			t.Primary = hexOr(v, t.Primary)
		case "accent":
			t.Accent = hexOr(v, t.Accent)
		case "accent2":
			t.Accent2 = hexOr(v, t.Accent2)
		case "dark":
			t.Dark = hexOr(v, t.Dark)
		case "light":
			t.Light = hexOr(v, t.Light)
		case "text":
			t.Text = hexOr(v, t.Text)
		case "font", "body_font":
			if v != "" {
				t.BodyFont = v
				if strings.ToLower(k) == "font" {
					t.HeadingFont = v
				}
			}
		case "heading_font":
			if v != "" {
				t.HeadingFont = v
			}
		}
	}
	return t
}

func hexOr(v, def string) string {
	if len(v) != 6 {
		return def
	}
	for _, r := range v {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return def
		}
	}
	return strings.ToUpper(v)
}

// PageCSS són les propietats CSS amb què el web dibuixa un document de
// text com la pàgina del docx que n'exporta amb el tema t: les mides en
// punts (sense unitat), els colors amb «#» i els tipus de lletra entre
// cometes. Surt dels mateixos valors que defaultStylesXML i NewDocx.
func PageCSS(t Theme) map[string]string {
	pt := func(n int, per float64) string {
		return strconv.FormatFloat(float64(n)/per, 'f', -1, 64)
	}
	font := func(f string) string { return `"` + strings.ReplaceAll(f, `"`, "") + `"` }
	return map[string]string{
		"--doc-page-w":       pt(a4W, 20),
		"--doc-margin-top":   pt(marginTop, 20),
		"--doc-margin-side":  pt(marginSide, 20),
		"--doc-space-after":  pt(spaceAfter, 20),
		"--doc-body-size":    pt(szBody, 2),
		"--doc-h1-size":      pt(szH1, 2),
		"--doc-h2-size":      pt(szH2, 2),
		"--doc-h3-size":      pt(szH3, 2),
		"--doc-code-size":    pt(szCode, 2),
		"--doc-body-font":    font(t.BodyFont),
		"--doc-heading-font": font(t.HeadingFont),
		"--doc-code-font":    font(codeFont),
		"--doc-text":         "#" + t.Text,
		"--doc-h1-color":     "#" + t.Primary,
		"--doc-h2-color":     "#" + t.Primary,
		"--doc-h3-color":     "#" + t.Dark,
		"--doc-primary":      "#" + t.Primary,
		"--doc-dark":         "#" + t.Dark,
		"--doc-accent2":      "#" + t.Accent2,
		"--doc-accent":       "#" + t.Accent,
		"--doc-muted":        "#" + t.Muted,
		"--doc-light":        "#" + t.Light,
		"--doc-table-border": "#" + tableBorder,
	}
}

// SafeFonts són els tipus de lletra que Office i LibreOffice
// renderitzen igual (la QA visual no enganya).
var SafeFonts = []string{"Arial", "Calibri", "Cambria", "Times New Roman", "Courier New", "Georgia", "Verdana"}
