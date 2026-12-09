package ooxml

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"
)

// Temes d'Office: llegir la paleta i els tipus de lletra d'un tema
// (theme1.xml) de qualsevol fitxer d'Office (.thmx, .dotx/.docx,
// .potx/.pptx, .xltx/.xlsx) i escriure un tema de Gregal com a .thmx, que
// Word, PowerPoint i Excel obren des de «Disseny › Temes › Cerca temes».

const (
	ctThemeManager  = "application/vnd.openxmlformats-officedocument.themeManager+xml"
	themeManagerXML = xmlHead + `<a:themeManager xmlns:a="` + nsA + `"/>`
	thmxManager     = "theme/theme/themeManager.xml"
	thmxTheme       = "theme/theme/theme1.xml"
)

// latinFont és el tipus de lletra llatí de l'esquema de lletra font
// (a:majorFont o a:minorFont) d'un tema d'Office, o "".
func latinFont(root *Node, font string) string {
	if f := root.First(font); f != nil {
		if l := f.Child("a:latin"); l != nil {
			return l.Get("typeface")
		}
	}
	return ""
}

// ThemeFromXML llegeix un tema de DrawingML (<a:theme>). Els colors que no
// hi són surten del tema de sèrie per defecte, no de la marca activa:
// el resultat només depèn del fitxer.
func ThemeFromXML(doc *Node) (Theme, bool) {
	t := themes["default"]
	t.Name = "template"
	if doc == nil {
		return t, false
	}
	root := doc.Root()
	cs := root.First("a:clrScheme")
	if cs == nil {
		return t, false
	}
	get := func(name string) string {
		n := cs.Child(name)
		if n == nil {
			return ""
		}
		if c := n.Child("a:srgbClr"); c != nil {
			return hexOr(c.Get("val"), "")
		}
		if c := n.Child("a:sysClr"); c != nil {
			return hexOr(c.Get("lastClr"), "")
		}
		return ""
	}
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	set(&t.Text, get("a:dk1"))
	set(&t.Dark, get("a:dk2"))
	set(&t.Primary, get("a:accent1"))
	set(&t.Accent, get("a:accent2"))
	set(&t.Accent2, get("a:accent3"))
	// La capçalera de les taules i els blocs de codi volen un fons gairebé
	// blanc, i el text secundari un gris llegible: es fan del primari i del
	// text, no de lt2 ni accent4, que a molts temes són colors plens.
	t.Light = tint(t.Primary)
	t.Muted = mixWhite(t.Text, .45)
	set(&t.HeadingFont, latinFont(root, "a:majorFont"))
	set(&t.BodyFont, latinFont(root, "a:minorFont"))
	t.Label = strings.TrimSpace(root.Get("name"))
	if n := strings.TrimSpace(cs.Get("name")); n != "" && (t.Label == "" || t.Label == "Office Theme") {
		t.Label = n
	}
	return t, true
}

// mixWhite acosta un color al blanc (f = 0 el deixa, 1 el fa blanc).
func mixWhite(hex string, f float64) string {
	v, err := strconv.ParseUint(hex, 16, 32)
	if len(hex) != 6 || err != nil {
		return "6B7280"
	}
	mix := func(c uint64) uint64 { return c + uint64(float64(255-c)*f+.5) }
	return fmt.Sprintf("%02X%02X%02X", mix((v>>16)&0xFF), mix((v>>8)&0xFF), mix(v&0xFF))
}

// OfficeImport és el que se n'ha tret d'un fitxer d'Office.
type OfficeImport struct {
	Theme Theme
	// Kind és el tipus de fitxer: docx, pptx, xlsx (o les seves
	// plantilles), thmx o xml (un theme1.xml tal qual).
	Kind string
	// Template diu si el fitxer pot fer de plantilla de l'exportació
	// (capçaleres, peus, màsters i layouts): un Word o un PowerPoint.
	Template bool
}

// ErrNoTheme vol dir que el fitxer no porta cap tema d'Office.
var ErrNoTheme = errors.New("the file has no Office theme (theme1.xml)")

// ImportOffice llegeix el tema d'un fitxer d'Office. D'un Word en pren
// també els colors dels títols, si els estils en porten de propis.
func ImportOffice(data []byte) (OfficeImport, error) {
	trim := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF")))
	if bytes.HasPrefix(trim, []byte("<")) {
		doc, err := Parse(trim)
		if err != nil {
			return OfficeImport{}, err
		}
		t, ok := ThemeFromXML(doc)
		if !ok {
			return OfficeImport{}, ErrNoTheme
		}
		return OfficeImport{Theme: t, Kind: "xml"}, nil
	}
	pk, err := OpenBytes(data)
	if err != nil {
		return OfficeImport{}, err
	}
	part, kind := officeThemePart(pk)
	if part == "" {
		return OfficeImport{}, ErrNoTheme
	}
	doc, err := pk.XML(part)
	if err != nil {
		return OfficeImport{}, err
	}
	t, ok := ThemeFromXML(doc)
	if !ok {
		return OfficeImport{}, ErrNoTheme
	}
	imp := OfficeImport{Theme: t, Kind: kind, Template: kind == "docx" || kind == "pptx"}
	if kind == "docx" {
		if d, err := OpenDocx(pk); err == nil {
			imp.Theme = d.stylesOver(t)
			imp.Theme.Label = t.Label
		}
	}
	return imp, nil
}

// officeThemePart és el tema principal del paquet i de quin tipus és el
// fitxer: el del màster en una presentació, el del document en un Word o
// un Excel, el del gestor de temes en un .thmx.
func officeThemePart(pk *Package) (string, string) {
	main := pk.MainPart()
	kind := ""
	switch {
	case strings.HasPrefix(main, "word/"):
		kind = "docx"
	case strings.HasPrefix(main, "ppt/"):
		kind = "pptx"
		if ms := pk.ByType(main, RelSlideMaster); len(ms) > 0 {
			if th := pk.ByType(ms[0], RelTheme); len(th) > 0 && pk.Has(th[0]) {
				return th[0], kind
			}
		}
	case strings.HasPrefix(main, "xl/"):
		kind = "xlsx"
	case strings.HasPrefix(main, "theme/"):
		kind = "thmx"
	}
	if main != "" {
		if th := pk.ByType(main, RelTheme); len(th) > 0 && pk.Has(th[0]) {
			return th[0], kind
		}
	}
	for _, n := range pk.Names() {
		if path.Base(n) == "theme1.xml" {
			if kind == "" {
				kind = "thmx"
			}
			return n, kind
		}
	}
	return "", kind
}

// OfficeThemeXML és el theme1.xml d'un tema de Gregal.
func OfficeThemeXML(t Theme) string {
	name := t.Label
	if name == "" {
		name = ThemeLabel(t, "en")
	}
	return themeXML(t, "Gregal "+name)
}

// ThmxBytes és el tema t com a fitxer .thmx d'Office.
func ThmxBytes(t Theme) ([]byte, error) {
	pk := New()
	pk.Put(ctPart, []byte(xmlHead+`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`+
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`+
		`<Default Extension="xml" ContentType="application/xml"/></Types>`))
	pk.Put(thmxManager, []byte(themeManagerXML))
	pk.SetOverride(thmxManager, ctThemeManager)
	pk.Put(thmxTheme, []byte(OfficeThemeXML(t)))
	pk.SetOverride(thmxTheme, ctTheme)
	pk.AddRel("", RelOfficeDoc, thmxManager)
	pk.AddRel(thmxManager, RelTheme, thmxTheme)
	return pk.Bytes()
}
