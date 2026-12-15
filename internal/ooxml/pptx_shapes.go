package ooxml

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
)

// Formes, fons i layouts dibuixats (hero, quote, steps, cards) de les
// diapositives. La vista web (internal/web/app/deck-view.js) els dibuixa
// amb la mateixa geometria: les caixes són fraccions de la diapositiva i
// les mides dels layouts dibuixats surten de LayoutBoxes.

// SlideShape és una forma bàsica, com les de PowerPoint: un rectangle
// (rect), un rectangle arrodonit (rounded), una el·lipse (ellipse), una
// fletxa (arrow, cap a la dreta: rotate la gira) o una línia (line, de dalt
// a l'esquerra a baix a la dreta de la caixa; flip la fa de baix a
// l'esquerra a dalt a la dreta). La caixa (x, y, w, h) és en fraccions de
// la diapositiva, com slide.boxes; una línia pot tenir w o h zero.
type SlideShape struct {
	Motif  string  `json:"motif,omitempty"` // decoració editable de Gregal Docs
	Type   string  `json:"type"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	H      float64 `json:"h"`
	Fill   string  `json:"fill,omitempty"`   // color; "none" = sense farciment; buit = accent (una línia no en té)
	Line   string  `json:"line,omitempty"`   // color del contorn (o de la línia); "none" o buit = sense contorn (la línia, dark)
	Text   string  `json:"text,omitempty"`   // text (markdown) centrat dins de la forma
	Color  string  `json:"color,omitempty"`  // color del text; buit = blanc sobre farciment, text sense
	Rotate float64 `json:"rotate,omitempty"` // graus, en el sentit de les agulles del rellotge
	Flip   bool    `json:"flip,omitempty"`
	Front  bool    `json:"front,omitempty"` // a sobre del contingut del layout; si no, a sota
}

// SlideBackground és el fons d'una diapositiva: un color o una imatge
// (que l'omple sencera, retallant el que en sobra); la imatge va a sobre
// del color.
type SlideBackground struct {
	Color string `json:"color,omitempty"`
	Image string `json:"image,omitempty"`
}

// ShapeTypes són els tipus de forma i la seva geometria de PowerPoint.
var ShapeTypes = map[string]string{"rect": "rect", "rounded": "roundRect", "ellipse": "ellipse", "arrow": "rightArrow", "line": "line"}

// ThemeColors són els noms de color que una forma o un fons poden fer
// servir a més d'un hex RRGGBB: surten del tema del document.
var ThemeColors = []string{"primary", "dark", "accent", "accent2", "light", "text", "muted", "white", "black"}

// NamedColor torna el hex (sense #) d'un color d'una forma o d'un fons:
// un nom de ThemeColors o un hex de sis xifres, amb # o sense.
func (t Theme) NamedColor(c string) (string, bool) {
	c = strings.TrimSpace(c)
	switch strings.ToLower(c) {
	case "primary":
		return t.Primary, true
	case "dark":
		return t.Dark, true
	case "accent":
		return t.Accent, true
	case "accent2":
		return t.Accent2, true
	case "light":
		return t.Light, true
	case "text":
		return t.Text, true
	case "muted":
		return t.Muted, true
	case "white":
		return "FFFFFF", true
	case "black":
		return "000000", true
	}
	h := strings.TrimPrefix(c, "#")
	if len(h) != 6 {
		return "", false
	}
	if _, err := strconv.ParseUint(h, 16, 32); err != nil {
		return "", false
	}
	return strings.ToUpper(h), true
}

func checkColor(what, c string, none bool) error {
	if c == "" || (none && strings.EqualFold(c, "none")) {
		return nil
	}
	if _, ok := (Theme{}).NamedColor(c); !ok {
		extra := ""
		if none {
			extra = ", none"
		}
		return fmt.Errorf("%s %q: use a six-digit hex (#RRGGBB) or %s%s", what, c, strings.Join(ThemeColors, ", "), extra)
	}
	return nil
}

// CheckShapes diu si les formes d'una diapositiva són vàlides.
func CheckShapes(shapes []SlideShape) error {
	if len(shapes) > 50 {
		return fmt.Errorf("slide shapes: at most 50")
	}
	for i, s := range shapes {
		where := fmt.Sprintf("slide shape %d", i+1)
		if _, ok := ShapeTypes[s.Type]; !ok {
			return fmt.Errorf("%s: type %q: use rect, rounded, ellipse, arrow or line", where, s.Type)
		}
		for _, v := range []float64{s.X, s.Y, s.W, s.H, s.Rotate} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("%s: not a number", where)
			}
		}
		const eps = 1e-6
		small := s.W < 0.01 || s.H < 0.01
		if s.Type == "line" {
			small = s.W < -eps || s.H < -eps || s.W+s.H < 0.01
		}
		if small || s.X < -eps || s.Y < -eps || s.X+s.W > 1+eps || s.Y+s.H > 1+eps {
			return fmt.Errorf("%s: x, y, w, h are fractions of the slide (0–1), w and h at least 0.01 (a line may have w or h 0), and the shape inside the slide", where)
		}
		if s.Rotate < -360 || s.Rotate > 360 {
			return fmt.Errorf("%s: rotate is in degrees, -360 to 360", where)
		}
		if err := checkColor(where+" fill", s.Fill, true); err != nil {
			return err
		}
		if err := checkColor(where+" line", s.Line, true); err != nil {
			return err
		}
		if err := checkColor(where+" color", s.Color, false); err != nil {
			return err
		}
	}
	return nil
}

// CheckBackground diu si el fons d'una diapositiva és vàlid.
func CheckBackground(bg *SlideBackground) error {
	if bg == nil {
		return nil
	}
	return checkColor("slide background color", bg.Color, false)
}

// LayoutBoxes són les caixes (fraccions de la diapositiva) on els layouts
// dibuixats posen cada element quan la persona no l'ha mogut. La vista web
// en té la mateixa taula (LAYOUT_BOXES de deck-view.js).
var LayoutBoxes = map[string]map[string]SlideBox{
	"hero": {
		"image":    {X: 0, Y: 0, W: 1, H: 1},
		"title":    {X: 0.075, Y: 0.4, W: 0.75, H: 0.32},
		"subtitle": {X: 0.075, Y: 0.74, W: 0.75, H: 0.14},
	},
	"quote": {
		"title":   {X: 0.0375, Y: 0.06, W: 0.925, H: 0.1},
		"body":    {X: 0.1, Y: 0.16, W: 0.8, H: 0.52},
		"caption": {X: 0.1, Y: 0.72, W: 0.8, H: 0.1},
	},
	// El títol de steps i cards és on el posa el marcador del títol (mX, titleY, contW, titleH).
	"steps": {"title": {X: 0.0375, Y: 0.0554, W: 0.925, H: 0.1458}, "body": {X: 0.0375, Y: 0.3, W: 0.925, H: 0.55}},
	"cards": {"title": {X: 0.0375, Y: 0.0554, W: 0.925, H: 0.1458}, "body": {X: 0.0375, Y: 0.2275, W: 0.925, H: 0.6908}},
}

// drawnBase és el layout de la plantilla sobre el qual es dibuixen els
// layouts propis: el títol de steps i cards va al marcador del títol.
var drawnBase = map[string]string{"hero": "blank", "quote": "blank", "steps": "title_only", "cards": "title_only"}

// SlideItems són els elements d'una diapositiva steps o cards: els punts
// (o, sense punts, les línies del text), cadascun amb un encapçalament (el
// que va abans del primer «: ») i el text de després.
func (s SlideSpec) SlideItems() [][2]string {
	lines := s.Bullets
	if len(lines) == 0 {
		lines = strings.Split(s.Body, "\n")
	}
	var out [][2]string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(l, "- "), "• "))
		if l == "" {
			continue
		}
		if h, t, ok := strings.Cut(l, ": "); ok && strings.TrimSpace(h) != "" {
			out = append(out, [2]string{strings.TrimSpace(h), strings.TrimSpace(t)})
		} else {
			out = append(out, [2]string{l, ""})
		}
	}
	return out
}

// CardGrid són les columnes i les files de les targetes de n elements.
func CardGrid(n int) (cols, rows int) {
	switch {
	case n <= 0:
		return 1, 1
	case n <= 3:
		cols = n
	case n == 4:
		cols = 2
	default:
		cols = 3
	}
	return cols, (n + cols - 1) / cols
}

// ---------- XML ----------

func (p *Pptx) emuBox(b SlideBox) Box {
	w, h := p.slideSize()
	return Box{int(math.Round(b.X * float64(w))), int(math.Round(b.Y * float64(h))), int(math.Round(b.W * float64(w))), int(math.Round(b.H * float64(h)))}
}

func fillXML(hex string) string {
	if hex == "" {
		return `<a:noFill/>`
	}
	return `<a:solidFill><a:srgbClr val="` + hex + `"/></a:solidFill>`
}

func lnXML(hex string, w int) string {
	if hex == "" {
		return `<a:ln><a:noFill/></a:ln>`
	}
	return fmt.Sprintf(`<a:ln w="%d">%s</a:ln>`, w, fillXML(hex))
}

// spPrXML són les propietats d'una forma: posició, gir, geometria
// preset (amb els seus ajustos av), farciment i contorn.
func spPrXML(b Box, rot float64, flipV bool, prst, av, fill, ln string) string {
	xf := `<a:xfrm`
	if rot != 0 {
		xf += fmt.Sprintf(` rot="%d"`, int(math.Round(rot*60000)))
	}
	if flipV {
		xf += ` flipV="1"`
	}
	xf += fmt.Sprintf(`><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, b.X, b.Y, b.CX, b.CY)
	return `<p:spPr>` + xf + `<a:prstGeom prst="` + prst + `"><a:avLst>` + av + `</a:avLst></a:prstGeom>` + fill + ln + `</p:spPr>`
}

// fragNode llegeix un element de PresentationML sense les declaracions
// d'espai de noms (ja són a l'arrel de la diapositiva).
func fragNode(xml string) *Node {
	frag, err := ParseFragment(xml)
	if err != nil {
		panic(err)
	}
	n := frag[0]
	for _, a := range []string{"xmlns:p", "xmlns:a", "xmlns:r"} {
		n.Del(a)
	}
	return n
}

// shapeNode fa una forma (p:sp) amb geometria preset.
func shapeNode(id int, name, prst string, b Box, rot float64, flipV bool, av, fill, ln string) *Node {
	return fragNode(`<p:sp xmlns:p="` + nsP + `" xmlns:a="` + nsA + `">` +
		fmt.Sprintf(`<p:nvSpPr><p:cNvPr id="%d" name="%s %d"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr>`, id, Esc(name), id) +
		spPrXML(b, rot, flipV, prst, av, fill, ln) + `</p:sp>`)
}

// textIn posa un text (markdown) dins d'una forma, amb marges (EMU) i ancoratge.
func textIn(sp *Node, md string, o TextOpts, ins int, anchor string) {
	sp.Append(El("p:txBody").Add(
		El("a:bodyPr", "wrap", "square", "lIns", strconv.Itoa(ins), "tIns", strconv.Itoa(ins), "rIns", strconv.Itoa(ins), "bIns", strconv.Itoa(ins), "rtlCol", "0", "anchor", anchor).Add(El("a:normAutofit")),
		El("a:lstStyle")))
	o.NoBullet = true
	SetText(sp, md, o)
}

// headPara posa un encapçalament (text pla, amb el seu format) abans del
// text d'una forma; si la forma no tenia text, queda sol.
func headPara(sp *Node, head string, o TextOpts, onlyHead bool) {
	tb := sp.Child("p:txBody")
	paras := tb.Elems("a:p")
	nodes := slideParas(Block{Kind: BPara, Inlines: PlainInlines(head)}, o)
	if onlyHead {
		for _, x := range paras {
			x.Remove()
		}
		tb.Append(nodes...)
		return
	}
	paras[0].InsertBefore(nodes...)
	// Una mica d'aire entre l'encapçalament i el text.
	if ppr := paras[0].Child("a:pPr"); ppr != nil {
		ppr.Prepend(El("a:spcBef").Add(El("a:spcPts", "val", "600")))
	} else {
		paras[0].Prepend(El("a:pPr").Add(El("a:spcBef").Add(El("a:spcPts", "val", "600"))))
	}
}

// addShapes posa les formes de la diapositiva del davant (front) o del darrere.
func (p *Pptx) addShapes(slide string, s SlideSpec, front bool) error {
	tree, err := p.slideTree(slide)
	if err != nil {
		return err
	}
	// Les del darrere van abans de tot el que hi ha d'haver a sobre: després
	// de l'últim element que no és un marcador (el vel del hero, o l'inici
	// de l'arbre), perquè els marcadors es posen abans del número de
	// diapositiva.
	var after *Node
	if !front {
		for _, e := range tree.Elems() {
			if _, _, ok := phOf(e); !ok {
				after = e
			}
		}
	}
	put := func(n *Node) {
		if after != nil {
			after.InsertAfter(n)
			after = n
		} else {
			tree.Append(n)
		}
	}
	for _, sh := range s.Shapes {
		if sh.Front != front {
			continue
		}
		prst, ok := ShapeTypes[sh.Type]
		if !ok {
			continue
		}
		b := p.emuBox(SlideBox{sh.X, sh.Y, sh.W, sh.H})
		id := p.nextShapeID(tree)
		col := func(c, def string) string {
			if strings.EqualFold(c, "none") {
				return ""
			}
			if v, ok := p.Theme.NamedColor(firstNonEmpty(c, def)); ok {
				return v
			}
			return ""
		}
		if sh.Type == "line" {
			put(fragNode(`<p:cxnSp xmlns:p="` + nsP + `" xmlns:a="` + nsA + `">` +
				fmt.Sprintf(`<p:nvCxnSpPr><p:cNvPr id="%d" name="%s %d"/><p:cNvCxnSpPr/><p:nvPr/></p:nvCxnSpPr>`, id, Esc(sh.DrawingName()), id) +
				spPrXML(b, sh.Rotate, sh.Flip, "line", "", "", lnXML(col(sh.Line, "dark"), 25400)) + `</p:cxnSp>`))
			continue
		}
		av := ""
		if prst == "roundRect" {
			av = `<a:gd name="adj" fmla="val 16667"/>`
		}
		fill := col(sh.Fill, "accent")
		sp := shapeNode(id, sh.DrawingName(), prst, b, sh.Rotate, false, av, fillXML(fill), lnXML(col(sh.Line, "none"), 12700))
		if sh.Text != "" {
			tc := "FFFFFF"
			if fill == "" {
				tc = p.Theme.Text
			}
			if v, ok := p.Theme.NamedColor(sh.Color); ok {
				tc = v
			}
			textIn(sp, sh.Text, TextOpts{Size: 1800, Color: tc, Align: "ctr"}, 91440, "ctr")
		}
		put(sp)
	}
	return nil
}

// coverFill és el fillRect que fa que una imatge ompli una caixa sense
// deformar-se, centrada: la imatge s'estira enllà de la caixa pel costat
// que en sobra (com object-fit: cover).
func coverFill(cfg image.Config, b Box) string {
	if cfg.Width <= 0 || cfg.Height <= 0 || b.CX <= 0 || b.CY <= 0 {
		return `<a:fillRect/>`
	}
	ar, box := float64(cfg.Width)/float64(cfg.Height), float64(b.CX)/float64(b.CY)
	if ar > box {
		o := int(math.Round((ar/box - 1) / 2 * 100000))
		return fmt.Sprintf(`<a:fillRect l="%d" r="%d"/>`, -o, -o)
	}
	o := int(math.Round((box/ar - 1) / 2 * 100000))
	return fmt.Sprintf(`<a:fillRect t="%d" b="%d"/>`, -o, -o)
}

// setBackground posa el fons propi de la diapositiva (p:bg). Torna un
// avís si la imatge no s'hi ha pogut posar.
func (p *Pptx) setBackground(slide string, bg SlideBackground) string {
	doc, err := p.Pkg.XML(slide)
	if err != nil {
		return err.Error()
	}
	csld := doc.Root().Child("p:cSld")
	fill, warn := "", ""
	if hex, ok := p.Theme.NamedColor(bg.Color); ok {
		fill = fillXML(hex)
	}
	if bg.Image != "" {
		w, h := p.slideSize()
		if rid, cfg, _, err := p.embedImage(slide, bg.Image); err != nil {
			warn = "fons: " + err.Error()
		} else {
			// Al fons, el retall va com a fillRect negatiu (la imatge surt de
			// la diapositiva): LibreOffice no llegeix el srcRect d'un fons.
			fill = `<a:blipFill dpi="0" rotWithShape="1"><a:blip r:embed="` + rid + `"/><a:stretch>` + coverFill(cfg, Box{0, 0, w, h}) + `</a:stretch></a:blipFill>`
		}
	}
	if fill == "" {
		return warn
	}
	if old := csld.Child("p:bg"); old != nil {
		old.Remove()
	}
	csld.Prepend(fragNode(`<p:bg xmlns:p="` + nsP + `" xmlns:a="` + nsA + `" xmlns:r="` + nsR + `"><p:bgPr>` + fill + `<a:effectLst/></p:bgPr></p:bg>`))
	return warn
}

// group posa formes en un grup (p:grpSp) que ocupa b, perquè es moguin juntes.
func (p *Pptx) group(slide, name string, b Box, kids func(next func() int) []*Node) error {
	tree, err := p.slideTree(slide)
	if err != nil {
		return err
	}
	id := p.nextShapeID(tree)
	n := id
	next := func() int { n++; return n }
	g := fragNode(`<p:grpSp xmlns:p="` + nsP + `" xmlns:a="` + nsA + `">` +
		fmt.Sprintf(`<p:nvGrpSpPr><p:cNvPr id="%d" name="%s %d"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>`, id, Esc(name), id) +
		fmt.Sprintf(`<p:grpSpPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/><a:chOff x="%d" y="%d"/><a:chExt cx="%d" cy="%d"/></a:xfrm></p:grpSpPr></p:grpSp>`, b.X, b.Y, b.CX, b.CY, b.X, b.Y, b.CX, b.CY))
	g.Append(kids(next)...)
	tree.Append(g)
	return nil
}

// heroBackdrop posa el fons d'una diapositiva hero: la imatge, que omple
// la seva caixa (tota la diapositiva si no s'ha mogut) retallant el que en
// sobra, i un vel fosc a baix perquè el text s'hi llegeixi.
func (p *Pptx) heroBackdrop(slide string, s SlideSpec, b Box) []string {
	var warns []string
	if s.Image != "" {
		if err := p.addPicture(slide, s.Image, b, true); err != nil {
			warns = append(warns, "imatge: "+err.Error())
		}
	}
	tree, err := p.slideTree(slide)
	if err != nil {
		return append(warns, err.Error())
	}
	w, h := p.slideSize()
	scrim := `<a:gradFill rotWithShape="1"><a:gsLst><a:gs pos="30000"><a:srgbClr val="000000"><a:alpha val="0"/></a:srgbClr></a:gs><a:gs pos="100000"><a:srgbClr val="000000"><a:alpha val="70000"/></a:srgbClr></a:gs></a:gsLst><a:lin ang="5400000" scaled="0"/></a:gradFill>`
	tree.Append(shapeNode(p.nextShapeID(tree), "Scrim", "rect", Box{0, 0, w, h}, 0, false, "", scrim, lnXML("", 0)))
	return warns
}

// buildDrawn fa el contingut dels layouts dibuixats (hero, quote, steps,
// cards). at dona la caixa de cada rol (la manual o la del layout).
func (p *Pptx) buildDrawn(slide, kind string, s SlideSpec, at func(string) Box) ([]string, error) {
	var warns []string
	t := p.Theme
	sw, _ := p.slideSize()
	switch kind {
	case "hero":
		if s.Title != "" {
			p.AddTextBox(slide, at("title"), s.Title, TextOpts{Size: 4800, Bold: true, Color: "FFFFFF", Anchor: "b"})
		}
		if sub := firstNonEmpty(s.Subtitle, s.bodyMD()); sub != "" {
			p.AddTextBox(slide, at("subtitle"), sub, TextOpts{Size: 2000, Color: "F2F2F2"})
		}
	case "quote":
		if s.Title != "" {
			p.AddTextBox(slide, at("title"), s.Title, TextOpts{Size: 2000, Bold: true, Color: t.Primary})
		}
		if q := s.bodyMD(); q != "" {
			sp, err := p.AddTextBox(slide, at("body"), q, TextOpts{Size: 3200, Italic: true, Color: t.Dark, Align: "ctr", Anchor: "ctr"})
			if err != nil {
				return nil, err
			}
			// La cometa gran va dins del mateix quadre: es mou amb la cita.
			mark := slideParas(Block{Kind: BPara, Inlines: PlainInlines("“")}, TextOpts{Size: 9600, Bold: true, Color: t.Accent, Align: "ctr"})
			for _, m := range mark {
				m.Child("a:pPr").Prepend(El("a:lnSpc").Add(El("a:spcPct", "val", "60000")))
			}
			sp.Child("p:txBody").Elems("a:p")[0].InsertBefore(mark...)
		}
		if s.Caption != "" {
			p.AddTextBox(slide, at("caption"), "— "+s.Caption, TextOpts{Size: 1800, Color: t.Muted, Align: "ctr"})
		}
	case "steps":
		items := s.SlideItems()
		if len(items) == 0 {
			break
		}
		b := at("body")
		n := len(items)
		g := sw * 2 / 100
		colW := (b.CX - (n-1)*g) / n
		d := min(sw*7/100, colW*6/10)
		below := sw * 25 / 1000
		err := p.group(slide, "Steps", b, func(next func() int) []*Node {
			var out []*Node
			if n > 1 {
				y := b.Y + d/2
				out = append(out, shapeNode(next(), "Connector", "rect", Box{b.X + colW/2, y - 9525, b.CX - colW, 19050}, 0, false, "", fillXML(t.Muted), lnXML("", 0)))
			}
			for i, it := range items {
				x := b.X + i*(colW+g)
				dot := shapeNode(next(), "Step", "ellipse", Box{x + (colW-d)/2, b.Y, d, d}, 0, false, "", fillXML(t.Accent), lnXML("", 0))
				textIn(dot, strconv.Itoa(i+1), TextOpts{Size: 2000, Bold: true, Color: "FFFFFF", Align: "ctr"}, 0, "ctr")
				txt := shapeNode(next(), "Step text", "rect", Box{x, b.Y + d + below, colW, max(b.CY-d-below, 1)}, 0, false, "", fillXML(""), lnXML("", 0))
				textIn(txt, it[1], TextOpts{Size: 1500, Color: t.Text, Align: "ctr"}, 0, "t")
				headPara(txt, it[0], TextOpts{Size: 2000, Bold: true, Color: t.Dark, Align: "ctr"}, it[1] == "")
				out = append(out, dot, txt)
			}
			return out
		})
		if err != nil {
			return nil, err
		}
	case "cards":
		items := s.SlideItems()
		if len(items) == 0 {
			break
		}
		b := at("body")
		cols, rows := CardGrid(len(items))
		g := sw * 2 / 100
		cw, ch := (b.CX-(cols-1)*g)/cols, (b.CY-(rows-1)*g)/rows
		err := p.group(slide, "Cards", b, func(next func() int) []*Node {
			var out []*Node
			for i, it := range items {
				x, y := b.X+(i%cols)*(cw+g), b.Y+(i/cols)*(ch+g)
				card := shapeNode(next(), "Card", "roundRect", Box{x, y, cw, ch}, 0, false, `<a:gd name="adj" fmla="val 8000"/>`, fillXML(t.Light), lnXML("", 0))
				textIn(card, it[1], TextOpts{Size: 1500, Color: t.Text}, sw*15/1000, "t")
				headPara(card, it[0], TextOpts{Size: 2000, Bold: true, Color: t.Primary}, it[1] == "")
				out = append(out, card)
			}
			return out
		})
		if err != nil {
			return nil, err
		}
	}
	return warns, nil
}
