package ooxml

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PageSetup is a single printed section. Margins are millimetres and line
// spacing is a percentage of a normal line (150 means one and a half).
type PageSetup struct {
	Size      string `json:"size"`
	Landscape bool   `json:"landscape"`
	Top       int    `json:"top"`
	Right     int    `json:"right"`
	Bottom    int    `json:"bottom"`
	Left      int    `json:"left"`
	Spacing   int    `json:"spacing"`
	Header    string `json:"header"`
	Footer    string `json:"footer"`
	Numbered  bool   `json:"numbered"`
}

var paperSizes = map[string][2]float64{
	"A3": {297, 420}, "A4": {210, 297}, "A5": {148, 210},
	"Letter": {215.9, 279.4}, "Legal": {215.9, 355.6},
}

func (p PageSetup) Dimensions() (w, h float64) {
	dims := paperSizes[p.Size]
	w, h = dims[0], dims[1]
	if p.Landscape {
		w, h = h, w
	}
	return
}

// IdentifyPage accepts the small rounding differences between twips, inches,
// centimetres and the dimensions written by other office applications.
func IdentifyPage(width, height float64) *PageSetup {
	landscape := width > height
	if landscape {
		width, height = height, width
	}
	for name, dims := range paperSizes {
		if math.Abs(width-dims[0]) < 1.6 && math.Abs(height-dims[1]) < 1.6 {
			return &PageSetup{Size: name, Landscape: landscape, Top: 20, Right: 20, Bottom: 20, Left: 20, Spacing: 115}
		}
	}
	return nil
}

func (p PageSetup) Validate() error {
	width, height := p.Dimensions()
	for _, m := range []int{p.Top, p.Right, p.Bottom, p.Left} {
		if m < 5 || m > 70 {
			return errors.New("page margins must be between 5 and 70 mm")
		}
	}
	if width < float64(p.Left+p.Right+50) || height < float64(p.Top+p.Bottom+50) {
		return errors.New("choose a supported page size with at least 50 mm left for text")
	}
	if p.Spacing < 90 || p.Spacing > 300 {
		return errors.New("line spacing must be between 90% and 300%")
	}
	for _, s := range []string{p.Header, p.Footer} {
		if utf8.RuneCountInString(s) > 160 || strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || r == 0xfffe || r == 0xffff }) >= 0 {
			return errors.New("use a single line of up to 160 characters for headers and footers")
		}
	}
	if p.Header != "" && p.Top < 12 || (p.Footer != "" || p.Numbered) && p.Bottom < 12 {
		return errors.New("headers and footers require at least 12 mm of margin")
	}
	return nil
}

func twips(mm float64) int { return int(math.Round(mm * 1440 / 25.4)) }
func asMM(n *Node, attr string) float64 {
	if n == nil {
		return 0
	}
	x, _ := strconv.Atoi(n.Get(attr))
	return float64(x) * 25.4 / 1440
}

// PageSetup reads the final section. Complex fields and external relations
// aren't imported. A bespoke page format leaves the existing default in place.
func (d *Docx) PageSetup() *PageSetup {
	sect := d.Body.Child("w:sectPr")
	size := sect.Child("w:pgSz")
	p := IdentifyPage(asMM(size, "w:w"), asMM(size, "w:h"))
	if p == nil {
		return nil
	}
	margins := sect.Child("w:pgMar")
	for key, dst := range map[string]*int{"top": &p.Top, "right": &p.Right, "bottom": &p.Bottom, "left": &p.Left} {
		if margins != nil && margins.Has("w:"+key) {
			*dst = int(math.Round(asMM(margins, "w:"+key)))
		}
	}
	if sd, e := d.Pkg.XML(d.stylesPart()); e == nil {
		root := sd.Root()
		spacing := root.Path("w:docDefaults", "w:pPrDefault", "w:pPr", "w:spacing")
		for _, style := range root.Elems("w:style") {
			if style.Get("w:styleId") == "Normal" {
				if s := style.Path("w:pPr", "w:spacing"); s != nil && s.Has("w:line") {
					spacing = s
				}
				break
			}
		}
		if spacing != nil && (spacing.Get("w:lineRule") == "auto" || spacing.Get("w:lineRule") == "") {
			v, _ := strconv.Atoi(spacing.Get("w:line"))
			if v >= 216 && v <= 720 {
				p.Spacing = (v*100 + 120) / 240
			}
		}
	}
	p.Header, _ = d.runningText(sect, "header", RelHeader)
	p.Footer, p.Numbered = d.runningText(sect, "footer", RelFooter)
	if p.Validate() != nil {
		return nil
	}
	return p
}

func (d *Docx) runningText(sect *Node, name, typ string) (string, bool) {
	for _, ref := range sect.Elems("w:" + name + "Reference") {
		if ref.Get("w:type") != "default" {
			continue
		}
		target, rel, ok := d.Pkg.RelByID(d.Main, ref.Get("r:id"))
		if !ok || rel.Mode == "External" || rel.Type != typ {
			continue
		}
		x, e := d.Pkg.XML(target)
		if e != nil {
			continue
		}
		var text strings.Builder
		fields := 0
		numbered := false
		check := func(s string) {
			f := strings.Fields(s)
			if len(f) > 0 && strings.EqualFold(f[0], "PAGE") {
				numbered = true
			}
		}
		x.Root().Walk(func(n *Node) bool {
			switch n.Name {
			case "w:fldSimple":
				check(n.Get("w:instr"))
				return false
			case "w:fldChar":
				switch n.Get("w:fldCharType") {
				case "begin":
					fields++
				case "end":
					fields = max(0, fields-1)
				}
			case "w:instrText":
				check(n.InnerText())
				return false
			case "w:t":
				if fields == 0 && !numbered && text.Len() < 1024 {
					text.WriteString(n.InnerText())
				}
				return false
			case "w:del", "w:delText", "w:drawing", "w:object", "w:pict":
				return false
			}
			return true
		})
		return strings.Join(strings.Fields(text.String()), " "), numbered
	}
	return "", false
}
