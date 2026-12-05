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
	Name        string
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
	// grafit i ocre, títols amb serif i cos net. L'ocre clar (Accent2) només
	// decora (gràfics, filets); els enllaços i les cites porten l'ocre fosc,
	// que es llegeix sobre blanc (5,2:1). Tipus de lletra de SafeFonts: el
	// Word i el PowerPoint de qualsevol ordinador els tenen.
	"gregal": {Name: "gregal", HeadingFont: "Georgia", BodyFont: "Calibri",
		Dark: "0D1417", Primary: "1E3640", Accent: "9A5F1B", Accent2: "E0A458", Light: "F5EFE4", Text: "1C2326", Muted: "646E73", Rules: true},
	"modern": {Name: "modern", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "1E1E24", Primary: "2B2D42", Accent: "EF476F", Accent2: "06D6A0", Light: "F1F1F4", Text: "202124", Muted: "6E6E7A"},
	"nature": {Name: "nature", HeadingFont: "Calibri", BodyFont: "Calibri",
		Dark: "1B3A2F", Primary: "2D6A4F", Accent: "52B788", Accent2: "D4A373", Light: "EEF6F0", Text: "1F2D27", Muted: "667A70"},
	"elegant": {Name: "elegant", HeadingFont: "Cambria", BodyFont: "Calibri",
		Dark: "2B1B24", Primary: "6D213C", Accent: "B08D57", Accent2: "3E5C76", Light: "F6F0EE", Text: "2A2A2A", Muted: "7A6E70"},
	"mono": {Name: "mono", HeadingFont: "Arial", BodyFont: "Arial",
		Dark: "111111", Primary: "333333", Accent: "0070C0", Accent2: "7F7F7F", Light: "F2F2F2", Text: "1A1A1A", Muted: "6F6F6F"},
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
		"--doc-accent":       "#" + t.Accent,
		"--doc-muted":        "#" + t.Muted,
		"--doc-light":        "#" + t.Light,
		"--doc-table-border": "#" + tableBorder,
	}
}

// SafeFonts són els tipus de lletra que Office i LibreOffice
// renderitzen igual (la QA visual no enganya).
var SafeFonts = []string{"Arial", "Calibri", "Cambria", "Times New Roman", "Courier New", "Georgia", "Verdana"}
