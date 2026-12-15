package gdocs

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gregal/internal/ooxml"
)

// Header and footer boxes occupy part of the top and bottom margins. ODF
// measures the outside margin to those boxes, Word measures it to the body.
func odfStyles(d Doc) string {
	props := `fo:page-width="21cm" fo:page-height="29.7cm" style:print-orientation="portrait" fo:margin="2.1cm"`
	var styles, extra, master string
	if d.Kind == KindDeck {
		props = `fo:page-width="28cm" fo:page-height="15.75cm" style:print-orientation="landscape" fo:margin="0cm"`
	} else if d.Kind == KindSheet {
		props = `fo:page-width="21cm" fo:page-height="29.7cm" style:print-orientation="portrait" fo:margin="1.45cm" style:scale-to-X="1"`
	} else if p := d.Paper; p != nil && d.Kind == KindDoc {
		w, h := p.Dimensions()
		orientation := "portrait"
		if p.Landscape {
			orientation = "landscape"
		}
		styles = fmt.Sprintf(`<style:default-style style:family="paragraph"><style:paragraph-properties fo:line-height="%d%%"/></style:default-style>`, p.Spacing)
		top, bottom := p.Top, p.Bottom
		running := func(kind, align, line string) {
			styles += fmt.Sprintf(`<style:style style:name="%s" style:family="paragraph"><style:paragraph-properties fo:text-align="%s" fo:line-height="100%%"/><style:text-properties fo:font-size="9pt" fo:color="#627387"/></style:style>`, kind, align)
			extra += fmt.Sprintf(`<style:%[1]s-style><style:header-footer-properties fo:min-height="8mm" style:dynamic-spacing="false"/></style:%[1]s-style>`, kind)
			master += fmt.Sprintf(`<style:%[1]s><text:p text:style-name="%[1]s">%[2]s</text:p></style:%[1]s>`, kind, line)
		}
		if p.Header != "" {
			top -= 8
			running("header", "end", xmlSafe(p.Header))
		}
		if p.Footer != "" || p.Numbered {
			bottom -= 8
			footer := xmlSafe(p.Footer)
			if p.Numbered {
				if footer != "" {
					footer += `<text:s text:c="4"/>`
				}
				footer += `<text:page-number text:select-page="current">1</text:page-number> / <text:page-count>1</text:page-count>`
			}
			running("footer", "center", footer)
		}
		props = fmt.Sprintf(`fo:page-width="%gmm" fo:page-height="%gmm" style:print-orientation="%s" fo:margin-top="%dmm" fo:margin-right="%dmm" fo:margin-bottom="%dmm" fo:margin-left="%dmm"`, w, h, orientation, top, p.Right, bottom, p.Left)
	}
	return odfXML + `<office:document-styles` + odfNS + `><office:styles>` + styles + `</office:styles><office:automatic-styles><style:page-layout style:name="pm1"><style:page-layout-properties ` + props + `/>` + extra + `</style:page-layout></office:automatic-styles><office:master-styles><style:master-page style:name="Standard" style:page-layout-name="pm1">` + master + `</style:master-page></office:master-styles></office:document-styles>`
}

func odfMillimetres(s string) float64 {
	if len(s) < 3 {
		return 0
	}
	v, e := strconv.ParseFloat(s[:len(s)-2], 64)
	if e != nil || v <= 0 || v > 1e5 || math.IsNaN(v) {
		return 0
	}
	switch s[len(s)-2:] {
	case "mm":
		return v
	case "cm":
		return v * 10
	case "in":
		return v * 25.4
	case "pt":
		return v * 25.4 / 72
	case "pc":
		return v * 25.4 / 6
	}
	return 0
}

func (r *odfReader) pageSetup(styles, body *ooxml.Node) *ooxml.PageSetup {
	master := styles.Path("office:master-styles", "style:master-page")
	if master == nil {
		return nil
	}
	var layout *ooxml.Node
	for _, n := range styles.Child("office:automatic-styles").Elems("style:page-layout") {
		if n.Get("style:name") == master.Get("style:page-layout-name") {
			layout = n
			break
		}
	}
	box := layout.Child("style:page-layout-properties")
	if box == nil {
		return nil
	}
	p := ooxml.IdentifyPage(odfMillimetres(box.Get("fo:page-width")), odfMillimetres(box.Get("fo:page-height")))
	if p == nil {
		return nil
	}
	for name, target := range map[string]*int{"top": &p.Top, "right": &p.Right, "bottom": &p.Bottom, "left": &p.Left} {
		s := box.Get("fo:margin-" + name)
		if s == "" {
			s = box.Get("fo:margin")
		}
		if s != "" {
			*target = int(math.Round(odfMillimetres(s)))
		}
	}
	running := func(kind string, margin *int) string {
		part := master.Child("style:" + kind)
		if part == nil || part.Get("style:display") == "false" {
			return ""
		}
		if box := layout.Path("style:"+kind+"-style", "style:header-footer-properties"); box != nil {
			*margin += int(math.Round(max(odfMillimetres(box.Get("fo:min-height")), odfMillimetres(box.Get("svg:height")))))
		}
		var result strings.Builder
		page := false
		part.Walk(func(n *ooxml.Node) bool {
			switch n.Name {
			case "office:annotation", "text:deletion", "draw:frame":
				return false
			case "text:page-number", "text:page-count":
				page = true
				return false
			case "text:tab", "text:s", "text:line-break":
				result.WriteByte(' ')
				return false
			}
			if n.Kind == ooxml.TextNode && !page && result.Len() < 1024 {
				result.WriteString(n.Text)
			}
			return true
		})
		if kind == "footer" {
			p.Numbered = page
		}
		return strings.Join(strings.Fields(result.String()), " ")
	}
	p.Header = running("header", &p.Top)
	p.Footer = running("footer", &p.Bottom)
	// Prefer the first body paragraph's explicit spacing, then its defaults.
	if para := body.First("text:p"); para != nil {
		apply := func(n *ooxml.Node) bool {
			props := n.Child("style:paragraph-properties")
			if props == nil {
				return false
			}
			s := props.Get("fo:line-height")
			if !strings.HasSuffix(s, "%") {
				return false
			}
			v, e := strconv.Atoi(strings.TrimSuffix(s, "%"))
			if e != nil || v < 90 || v > 300 {
				return false
			}
			p.Spacing = v
			return true
		}
		if !apply(r.styles[para.Get("text:style-name")]) {
			for _, style := range styles.Child("office:styles").Elems("style:default-style") {
				if style.Get("style:family") == "paragraph" && apply(style) {
					break
				}
			}
		}
	}
	if p.Validate() != nil {
		return nil
	}
	return p
}
