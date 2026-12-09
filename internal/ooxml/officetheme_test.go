package ooxml

import (
	"math"
	"strconv"
	"testing"
)

func luminance(hex string) float64 {
	v, _ := strconv.ParseUint(hex, 16, 32)
	ch := func(c uint64) float64 {
		s := float64(c) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*ch((v>>16)&0xFF) + 0.7152*ch((v>>8)&0xFF) + 0.0722*ch(v&0xFF)
}

func contrastOnWhite(hex string) float64 { return 1.05 / (luminance(hex) + 0.05) }

// Tots els temes de sèrie surten al selector, amb nom en les dues
// llengües, i els colors que fan de text es llegeixen sobre blanc.
func TestBuiltinThemesCatalog(t *testing.T) {
	if len(builtinOrder) != len(themes) {
		t.Fatalf("builtinOrder té %d temes, themes %d", len(builtinOrder), len(themes))
	}
	for _, n := range builtinOrder {
		th, ok := themes[n]
		if !ok || th.Name != n {
			t.Fatalf("%s: no és a themes o té un altre nom", n)
		}
		if _, ok := themeLabels[n]; !ok {
			t.Errorf("%s: sense nom per a la persona", n)
		}
		for role, c := range map[string]string{"primary": th.Primary, "accent": th.Accent, "text": th.Text, "dark": th.Dark} {
			if r := contrastOnWhite(c); r < 3 {
				t.Errorf("%s.%s %s: contrast %.2f sobre blanc", n, role, c, r)
			}
		}
		if r := contrastOnWhite(th.Text); r < 7 {
			t.Errorf("%s: text de cos %s amb contrast %.2f", n, th.Text, r)
		}
	}
}

func checkSameColors(t *testing.T, got, want Theme) {
	t.Helper()
	if got.Primary != want.Primary || got.Accent != want.Accent || got.Accent2 != want.Accent2 ||
		got.Dark != want.Dark || got.Text != want.Text || got.HeadingFont != want.HeadingFont || got.BodyFont != want.BodyFont {
		t.Fatalf("tema llegit %+v, volia els colors i lletres de %+v", got, want)
	}
}

// Un tema de Gregal fa la volta sencera per Office: .thmx, .pptx i .docx
// exportats es tornen a llegir amb els mateixos colors i lletres.
// importPkg importa el tema del paquet pk i en comprova el tipus.
func importPkg(t *testing.T, pk *Package, kind string) OfficeImport {
	t.Helper()
	raw, err := pk.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	imp, err := ImportOffice(raw)
	if err != nil || imp.Kind != kind || !imp.Template {
		t.Fatalf("%s: %+v %v", kind, imp, err)
	}
	return imp
}

func TestImportOfficeRoundTripThmx(t *testing.T) {
	ocean := GetTheme("ocean")
	thmx, err := ThmxBytes(ocean)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := ImportOffice(thmx)
	if err != nil || imp.Kind != "thmx" || imp.Template {
		t.Fatalf("thmx: %+v %v", imp, err)
	}
	checkSameColors(t, imp.Theme, ocean)
	if imp.Theme.Label != "Gregal Ocean" {
		t.Errorf("label del thmx: %q", imp.Theme.Label)
	}
}

func TestImportOfficeRoundTripTemplates(t *testing.T) {
	imp := importPkg(t, NewPptx(GetTheme("berry"), "x").Pkg, "pptx")
	checkSameColors(t, imp.Theme, GetTheme("berry"))

	imp = importPkg(t, NewDocx(DocxOptions{Title: "x", Theme: GetTheme("forest")}).Pkg, "docx")
	if imp.Theme.HeadingFont != "Georgia" || imp.Theme.Primary != GetTheme("forest").Primary {
		t.Fatalf("docx: %+v", imp.Theme)
	}

	imp, err := ImportOffice([]byte(OfficeThemeXML(GetTheme("sand"))))
	if err != nil || imp.Kind != "xml" {
		t.Fatalf("xml: %+v %v", imp, err)
	}
	checkSameColors(t, imp.Theme, GetTheme("sand"))
}

func TestImportOfficeErrors(t *testing.T) {
	if _, err := ImportOffice([]byte("no és un zip")); err == nil {
		t.Fatal("un fitxer qualsevol no pot ser un tema")
	}
	if _, err := ImportOffice([]byte(`<a:theme xmlns:a="` + nsA + `"/>`)); err != ErrNoTheme {
		t.Fatalf("un tema sense colors: %v", err)
	}
}

// Un nom de lletra amb caràcters d'XML no trenca el tema.
func TestThemeXMLEscapesFonts(t *testing.T) {
	th := GetTheme("mono")
	th.HeadingFont = `A&B "Sans"`
	if _, err := Parse([]byte(OfficeThemeXML(th))); err != nil {
		t.Fatal(err)
	}
}
