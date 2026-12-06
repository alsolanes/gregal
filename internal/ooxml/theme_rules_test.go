package ooxml

import (
	"fmt"
	"strings"
	"testing"
)

// Un tema amb Rules (gregal) posa una ratlla d'Accent2 sota els títols de
// les diapositives i del docx, i els subtítols foscos en Accent2; els altres
// temes queden com eren.
func TestRulesDecorateTitles(t *testing.T) {
	layouts := func(th Theme) (rules int, title string) {
		pk := NewPptxPackage(th, "x")
		for i := 1; i <= len(layoutDefs(th)); i++ {
			b, _ := pk.Raw(fmt.Sprintf("ppt/slideLayouts/slideLayout%d.xml", i))
			if strings.Contains(string(b), `name="Rule"`) {
				rules++
			}
			if i == 1 {
				title = string(b)
			}
		}
		return rules, title
	}
	n, title := layouts(GetTheme("gregal"))
	if n != len(layoutDefs(GetTheme("gregal")))-1 {
		t.Fatalf("totes les diapositives menys la buida porten ratlla: %d", n)
	}
	if !strings.Contains(title, `<a:schemeClr val="accent3"/></a:solidFill></a:defRPr>`) {
		t.Fatalf("el subtítol de la portada fosca és Accent2 (accent3): %s", title)
	}
	if !strings.Contains(defaultStylesXML(GetTheme("gregal")), `<w:bottom w:val="single" w:sz="12" w:space="10" w:color="E0A458"/>`) {
		t.Fatal("el títol del docx porta la ratlla ocre")
	}

	if n, title := layouts(GetTheme("modern")); n != 0 || strings.Contains(title, `val="accent3"/></a:solidFill></a:defRPr>`) {
		t.Fatalf("modern no porta ratlles (%d) ni subtítols en accent3", n)
	}
	if strings.Contains(defaultStylesXML(GetTheme("modern")), `w:color="06D6A0"/></w:pBdr>`) {
		t.Fatal("el títol del docx de modern no porta ratlla")
	}
}
