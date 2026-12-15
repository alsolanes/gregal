package ooxml

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Importar fitxers d'Office com a documents vius (internal/gdocs): un Word
// es torna el markdown dels blocs (amb l'extensió de format: subratllat,
// colors i alineació), un PowerPoint, diapositives SlideSpec. Les imatges
// les desa qui crida, amb ImageFunc.

// ImageFunc desa una imatge d'un fitxer que s'importa i en torna la ruta
// que va al document (images/<nom>), o "" si no s'hi pot posar (un format
// que el document no admet, com un EMF).
type ImageFunc func(data []byte) string

// ---------- inline: trossos de text amb format → markdown ----------

// mdStyle és el format d'un tros de text que el markdown dels blocs sap dir.
type mdStyle struct {
	link                            string
	color, bg                       string
	bold, italic, strike, underline bool
}

// mdRun és un tros de text amb el seu format; code, un tros de codi.
type mdRun struct {
	text string
	code bool
	st   mdStyle
}

// marker és una marca de format oberta: la clau la distingeix d'una altra
// del mateix tipus amb un altre valor (dos enllaços seguits).
type marker struct{ key, open, close string }

// markers són les marques d'un format, de fora a dins.
func markers(st mdStyle) []marker {
	var m []marker
	if st.link != "" {
		m = append(m, marker{"l" + st.link, "[", "](" + mdURL(st.link) + ")"})
	}
	var attrs []string
	if st.color != "" && st.link == "" {
		attrs = append(attrs, "color=#"+st.color)
	}
	if st.bg != "" {
		attrs = append(attrs, "bg=#"+st.bg)
	}
	if len(attrs) > 0 {
		a := strings.Join(attrs, " ")
		m = append(m, marker{"s" + a, "[", "]{" + a + "}"})
	}
	if st.bold {
		m = append(m, marker{"b", "**", "**"})
	}
	if st.italic {
		m = append(m, marker{"i", "*", "*"})
	}
	if st.strike {
		m = append(m, marker{"s", "~~", "~~"})
	}
	if st.underline {
		m = append(m, marker{"u", "++", "++"})
	}
	return m
}

// mdURL fa que una adreça no talli l'enllaç: espais i parèntesis escapats.
func mdURL(u string) string {
	return strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(u)
}

// inlineMD escriu els trossos com a markdown. Les marques s'obren just
// abans del text i es tanquen just després (els espais queden fora, que el
// markdown no admet «** text**»), i dues marques seguides del mateix
// format no es tanquen i es tornen a obrir.
func inlineMD(runs []mdRun) string {
	var b strings.Builder
	var open []marker
	pending := ""
	for _, r := range runs {
		if r.text == "" {
			continue
		}
		core, lead, trail := r.text, "", ""
		if !r.code {
			t := strings.TrimLeftFunc(core, unicode.IsSpace)
			lead = core[:len(core)-len(t)]
			core = strings.TrimRightFunc(t, unicode.IsSpace)
			trail = t[len(core):]
		}
		if core == "" {
			pending += lead + trail
			continue
		}
		want := markers(r.st)
		n := 0
		for n < len(open) && n < len(want) && open[n].key == want[n].key {
			n++
		}
		for i := len(open) - 1; i >= n; i-- {
			b.WriteString(open[i].close)
		}
		b.WriteString(pending + lead)
		for _, m := range want[n:] {
			b.WriteString(m.open)
		}
		open = want
		if r.code {
			b.WriteString(codeSpan(core))
		} else {
			b.WriteString(escapeMD(core))
		}
		pending = trail
	}
	for i := len(open) - 1; i >= 0; i-- {
		b.WriteString(open[i].close)
	}
	return strings.TrimSpace(b.String() + pending)
}

// codeSpan posa text entre accents greus, prou per no tallar-se amb els seus.
func codeSpan(s string) string {
	ticks := "`"
	for strings.Contains(s, ticks) {
		ticks += "`"
	}
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		return ticks + " " + s + " " + ticks
	}
	return ticks + s + ticks
}

// escapeMD escapa el que el markdown llegiria com a format. Un _ o un *
// enmig d'una paraula (snake_case) no fa res i es deixa tal qual.
func escapeMD(s string) string {
	rs := []rune(s)
	var b strings.Builder
	word := func(i int) bool {
		return i >= 0 && i < len(rs) && (unicode.IsLetter(rs[i]) || unicode.IsDigit(rs[i]))
	}
	for i, c := range rs {
		switch c {
		case '\\', '`', '[', ']', '<', '~':
			b.WriteByte('\\')
		case '_', '*':
			if !word(i-1) || !word(i+1) {
				b.WriteByte('\\')
			}
		case '+':
			if i+1 < len(rs) && rs[i+1] == '+' || i > 0 && rs[i-1] == '+' {
				b.WriteByte('\\')
			}
		}
		b.WriteRune(c)
	}
	return b.String()
}

// blockStart són els començaments de línia que el markdown llegiria com un
// altre bloc (títol, cita, llista, taula…).
var blockStart = regexp.MustCompile(`^(#|>|[-+=|]|\d+[.)](\s|$)|\{align=)`)

var leadingDigits = regexp.MustCompile(`^\d+`)

// runsText és el text dels trossos, sense format.
func runsText(runs []mdRun) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.text)
	}
	return b.String()
}

// escapeLines escapa el començament de cada línia d'un paràgraf.
func escapeLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		t := strings.TrimLeft(l, " ")
		if blockStart.MatchString(t) {
			if m := leadingDigits.FindString(t); m != "" {
				t = m + `\` + t[len(m):]
			} else {
				t = `\` + t
			}
		}
		lines[i] = t
	}
	return strings.Join(lines, "\n")
}

// hexColor torna RRGGBB d'un color d'Office, o "" si és automàtic.
func hexColor(v string) string {
	v = strings.ToUpper(strings.TrimPrefix(v, "#"))
	if len(v) != 6 || strings.Trim(v, "0123456789ABCDEF") != "" {
		return ""
	}
	return v
}

// highlightHex són els colors amb nom del ressaltat del Word.
var highlightHex = map[string]string{
	"yellow": "FFFF00", "green": "00FF00", "cyan": "00FFFF", "magenta": "FF00FF", "blue": "0000FF", "red": "FF0000",
	"darkBlue": "000080", "darkCyan": "008080", "darkGreen": "008000", "darkMagenta": "800080", "darkRed": "800000",
	"darkYellow": "808000", "darkGray": "808080", "lightGray": "C0C0C0", "black": "000000", "white": "FFFFFF",
}

// monoFonts són els tipus de lletra que fan d'un tros de text codi.
var monoFonts = map[string]bool{
	"consolas": true, "courier new": true, "courier": true, "menlo": true, "monaco": true, "lucida console": true,
	"cascadia code": true, "cascadia mono": true, "source code pro": true, "fira code": true, "jetbrains mono": true,
}

// on diu si un interruptor de format (w:b, w:i…) és encès.
func on(n *Node) bool {
	if n == nil {
		return false
	}
	switch strings.ToLower(n.Get("w:val")) {
	case "0", "false", "off", "none":
		return false
	}
	return true
}

// ---------- Word → markdown ----------

// docxConv converteix el cos d'un Word en blocs de markdown.
type docxConv struct {
	pk    *Package
	main  string
	image ImageFunc
	// estils: id → nom canònic en minúscules, i el seu nivell d'esquema.
	styleName map[string]string
	styleOutl map[string]int
	styleNum  map[string]bool // l'estil porta numeració (List Bullet…)
	// numeració: numId → abstractNumId, i abstractNumId → format per nivell.
	numAbs map[string]string
	absFmt map[string]map[int]string

	blocks []string
	list   []string
	listW  [10]int // amplada de la marca de l'últim element de cada nivell
	listID string  // la numeració de la llista oberta (numId, o l'estil)
	code   []string
	// lastImage és l'índex a blocks de l'última imatge, per posar-li el
	// peu (l'estil Caption que el Word posa just després).
	lastImage int
}

// DocxMarkdown converteix un Word en el markdown dels blocs d'un document
// viu: títols, paràgrafs amb negreta, cursiva, ratllat, subratllat, color i
// enllaços, llistes (amb nivells), cites, codi, taules i imatges.
func DocxMarkdown(pk *Package, image ImageFunc) (string, error) {
	d, err := OpenDocx(pk)
	if err != nil {
		return "", err
	}
	return d.Markdown(image), nil
}

// Markdown converts a document that is already open (e.g. to read its page settings).
func (d *Docx) Markdown(image ImageFunc) string {
	pk := d.Pkg
	c := &docxConv{pk: pk, main: d.Main, image: image, lastImage: -1,
		styleName: map[string]string{}, styleOutl: map[string]int{}, styleNum: map[string]bool{},
		numAbs: map[string]string{}, absFmt: map[string]map[int]string{}}
	if sd, err := pk.XML(d.stylesPart()); err == nil {
		for _, s := range sd.Root().Elems("w:style") {
			id := s.Get("w:styleId")
			if n := s.Child("w:name"); n != nil {
				c.styleName[id] = strings.ToLower(n.Get("w:val"))
			}
			if ol := s.Path("w:pPr", "w:outlineLvl"); ol != nil {
				if v, err := strconv.Atoi(ol.Get("w:val")); err == nil && v < 9 {
					c.styleOutl[id] = v + 1
				}
			}
			c.styleNum[id] = s.Path("w:pPr", "w:numPr") != nil
		}
	}
	if np := pk.ByType(d.Main, RelNumbering); len(np) > 0 {
		if nd, err := pk.XML(np[0]); err == nil {
			for _, n := range nd.Root().Elems("w:num") {
				if a := n.Child("w:abstractNumId"); a != nil {
					c.numAbs[n.Get("w:numId")] = a.Get("w:val")
				}
			}
			for _, a := range nd.Root().Elems("w:abstractNum") {
				lv := map[int]string{}
				for _, l := range a.Elems("w:lvl") {
					i, _ := strconv.Atoi(l.Get("w:ilvl"))
					if f := l.Child("w:numFmt"); f != nil {
						lv[i] = f.Get("w:val")
					}
				}
				c.absFmt[a.Get("w:abstractNumId")] = lv
			}
		}
	}
	c.body(d.Body)
	c.flush()
	return strings.Join(c.blocks, "\n\n")
}

// flush tanca la llista o el bloc de codi oberts.
func (c *docxConv) flush() {
	if len(c.list) > 0 {
		c.blocks = append(c.blocks, strings.Join(c.list, "\n"))
		c.list = nil
		c.listW = [10]int{}
		c.listID = ""
	}
	if len(c.code) > 0 {
		c.blocks = append(c.blocks, "```\n"+strings.Join(c.code, "\n")+"\n```")
		c.code = nil
	}
}

func (c *docxConv) add(md string) {
	c.flush()
	if md != "" {
		c.blocks = append(c.blocks, md)
	}
}

func (c *docxConv) body(n *Node) {
	if n == nil {
		return
	}
	for _, ch := range n.Elems() {
		switch ch.Name {
		case "w:p":
			c.para(ch)
		case "w:tbl":
			c.add(c.table(ch))
		case "w:sdt":
			c.body(ch.Child("w:sdtContent"))
		case "w:customXml", "w:ins":
			c.body(ch)
		}
	}
}

// pStyle és l'estil d'un paràgraf: el seu id i el nom canònic.
func (c *docxConv) pStyle(p *Node) (string, string) {
	if ps := p.Path("w:pPr", "w:pStyle"); ps != nil {
		id := ps.Get("w:val")
		return id, c.styleName[id]
	}
	return "", ""
}

func hasPageBreak(p *Node) bool {
	for _, r := range p.Elems("w:r") {
		for _, br := range r.Elems("w:br") {
			if br.Get("w:type") == "page" {
				return true
			}
		}
	}
	return false
}

func (c *docxConv) para(p *Node) {
	// Writer turns a standalone manual page break into pageBreakBefore.
	if br := p.Path("w:pPr", "w:pageBreakBefore"); br != nil && on(br) || hasPageBreak(p) {
		c.flush()
		c.blocks = append(c.blocks, "[pagebreak]")
	}
	id, name := c.pStyle(p)
	if strings.HasPrefix(name, "toc") {
		return // l'índex el refà el Word des dels títols
	}
	var runs []mdRun
	var imgs []string
	c.runs(p, mdStyle{}, &runs, &imgs)
	switch name {
	case "code", "source code", "html preformatted", "plain text":
		if len(c.list) > 0 {
			c.flush()
		}
		var t strings.Builder
		for _, r := range runs {
			t.WriteString(r.text)
		}
		c.code = append(c.code, t.String())
		return
	case "caption":
		// El peu d'una imatge és el seu text alternatiu, com en exportar.
		if c.lastImage == len(c.blocks)-1 && c.lastImage >= 0 && len(c.list) == 0 && len(c.code) == 0 {
			alt := strings.TrimSpace(runsText(runs))
			if alt != "" && strings.HasPrefix(c.blocks[c.lastImage], "![](") {
				c.blocks[c.lastImage] = "![" + escapeAlt(alt) + "]" + strings.TrimPrefix(c.blocks[c.lastImage], "![]")
				return
			}
		}
	}
	text := inlineMD(runs)
	align := ""
	if jc := p.Path("w:pPr", "w:jc"); jc != nil {
		align = map[string]string{"center": "center", "right": "right", "end": "right", "both": "justify", "distribute": "justify"}[jc.Get("w:val")]
	}
	level := 0
	switch {
	case name == "title":
		level = 1
	case strings.HasPrefix(name, "heading "):
		level, _ = strconv.Atoi(strings.TrimPrefix(name, "heading "))
	case c.styleOutl[id] > 0:
		level = c.styleOutl[id]
	}
	if ol := p.Path("w:pPr", "w:outlineLvl"); ol != nil {
		if v, err := strconv.Atoi(ol.Get("w:val")); err == nil && v < 9 {
			level = v + 1
		}
	}
	if lvl, num, ok := c.listItem(p, id, name); ok && level == 0 {
		// Una altra llista (una altra numeració o un altre tipus) fa un bloc nou.
		key := fmt.Sprint(c.numID(p), num)
		if len(c.code) > 0 || lvl == 0 && c.listID != "" && c.listID != key {
			c.flush()
		}
		if lvl == 0 || c.listID == "" {
			c.listID = key
		}
		if text != "" {
			mark := "- "
			if num {
				mark = "1. "
			}
			indent := 0
			for i := 0; i < lvl; i++ {
				if c.listW[i] == 0 {
					c.listW[i] = 2
				}
				indent += c.listW[i]
			}
			c.listW[lvl] = len(mark)
			for i := lvl + 1; i < len(c.listW); i++ {
				c.listW[i] = 0
			}
			c.list = append(c.list, strings.Repeat(" ", indent)+mark+strings.ReplaceAll(escapeLines(text), "\n", " "))
		}
		c.images(p, imgs)
		return
	}
	var md string
	switch {
	case text == "":
	case level > 0:
		md = strings.Repeat("#", min(level, 6)) + " " + strings.ReplaceAll(text, "\n", " ")
	case name == "quote" || name == "intense quote" || name == "block text":
		md = "> " + strings.ReplaceAll(escapeLines(text), "\n", "\n> ")
	default:
		md = escapeLines(text)
	}
	if md != "" && align != "" {
		md += "\n{align=" + align + "}"
	}
	c.add(md)
	c.images(p, imgs)
}

// listItem diu si el paràgraf és un element de llista: el nivell i si és
// numerada.
func (c *docxConv) listItem(p *Node, id, name string) (int, bool, bool) {
	np := p.Path("w:pPr", "w:numPr")
	if np == nil {
		switch {
		case strings.HasPrefix(name, "list bullet"):
			return 0, false, true
		case strings.HasPrefix(name, "list number"):
			return 0, true, true
		}
		return 0, false, false
	}
	numID := ""
	if n := np.Child("w:numId"); n != nil {
		numID = n.Get("w:val")
	}
	if numID == "0" || numID == "" && !c.styleNum[id] {
		return 0, false, false // numId 0 treu la numeració que l'estil hi posaria
	}
	lvl := 0
	if l := np.Child("w:ilvl"); l != nil {
		lvl, _ = strconv.Atoi(l.Get("w:val"))
	}
	lvl = max(0, min(lvl, 8))
	f := c.absFmt[c.numAbs[numID]][lvl]
	return lvl, f != "" && f != "bullet" && f != "none", true
}

// numID és la numeració d'un paràgraf de llista: el seu numId o el del seu estil.
func (c *docxConv) numID(p *Node) string {
	if n := p.Path("w:pPr", "w:numPr", "w:numId"); n != nil {
		return n.Get("w:val")
	}
	id, _ := c.pStyle(p)
	return "style:" + id
}

// images posa cada imatge del paràgraf en un bloc seu.
func (c *docxConv) images(p *Node, srcs []string) {
	width := 0
	align := ""
	if len(srcs) == 1 {
		if info := p.First("wp:docPr"); info != nil && strings.HasPrefix(info.Get("name"), "Gregal image ") {
			if _, w, ok := strings.Cut(info.Get("name"), " ("); ok {
				width = imageWidth(strings.TrimSuffix(w, ")"))
			}
			if jc := p.Path("w:pPr", "w:jc"); jc != nil {
				align = map[string]string{"left": "left", "start": "left", "right": "right", "end": "right", "center": "center"}[jc.Get("w:val")]
			}
		}
	}
	for _, src := range srcs {
		c.add(ImageMarkdown(src, "", width, align))
		c.lastImage = len(c.blocks) - 1
	}
}

// ImageMarkdown records optional sizing in the standard Markdown title slot.
func ImageMarkdown(src, alt string, width int, align string) string {
	title := ""
	if width >= 10 && width <= 100 {
		title = " \"width=" + strconv.Itoa(width) + "%\""
	}
	md := "![" + escapeAlt(alt) + "](" + mdURL(src) + title + ")"
	if align == "left" || align == "center" || align == "right" {
		md += "\n{align=" + align + "}"
	}
	return md
}

func escapeAlt(s string) string {
	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, "\n", " ").Replace(s)
}

// runs recull els trossos de text d'un paràgraf (o d'un enllaç, una
// inserció…) i les imatges que hi ha.
func (c *docxConv) runs(n *Node, st mdStyle, out *[]mdRun, imgs *[]string) {
	for _, ch := range n.Elems() {
		switch ch.Name {
		case "w:r":
			c.run(ch, st, out, imgs)
		case "w:hyperlink":
			s := st
			if id := ch.Get("r:id"); id != "" {
				if _, rel, ok := c.pk.RelByID(c.main, id); ok && rel.Mode == "External" {
					s.link = rel.Target
				}
			}
			c.runs(ch, s, out, imgs)
		case "w:ins", "w:smartTag", "w:fldSimple", "w:customXml", "w:bdo", "w:dir":
			c.runs(ch, st, out, imgs)
		case "w:sdt":
			if sc := ch.Child("w:sdtContent"); sc != nil {
				c.runs(sc, st, out, imgs)
			}
		}
	}
}

func (c *docxConv) run(r *Node, st mdStyle, out *[]mdRun, imgs *[]string) {
	code := false
	if rp := r.Child("w:rPr"); rp != nil {
		if on(rp.Child("w:vanish")) {
			return
		}
		if rs := rp.Child("w:rStyle"); rs != nil {
			n := c.styleName[rs.Get("w:val")]
			switch {
			case strings.Contains(n, "code") || strings.Contains(n, "verbatim"):
				code = true
			case n == "strong":
				st.bold = true
			case n == "emphasis":
				st.italic = true
			}
		}
		if f := rp.Child("w:rFonts"); f != nil && monoFonts[strings.ToLower(f.Get("w:ascii"))] {
			code = true
		}
		st.bold = st.bold || on(rp.Child("w:b"))
		st.italic = st.italic || on(rp.Child("w:i"))
		st.strike = on(rp.Child("w:strike")) || on(rp.Child("w:dstrike"))
		st.underline = on(rp.Child("w:u"))
		if col := rp.Child("w:color"); col != nil {
			if h := hexColor(col.Get("w:val")); h != "" && h != "000000" {
				st.color = h
			}
		}
		if sh := rp.Child("w:shd"); sh != nil {
			st.bg = hexColor(sh.Get("w:fill"))
		}
		if hl := rp.Child("w:highlight"); hl != nil {
			st.bg = highlightHex[hl.Get("w:val")]
		}
	}
	var t strings.Builder
	for _, ch := range r.Children {
		if ch.Kind != ElemNode {
			continue
		}
		switch ch.Name {
		case "w:t":
			t.WriteString(ch.InnerText())
		case "w:tab":
			t.WriteString(" ")
		case "w:br":
			if ty := ch.Get("w:type"); ty == "" || ty == "textWrapping" {
				t.WriteString("\n")
			}
		case "w:cr":
			t.WriteString("\n")
		case "w:noBreakHyphen":
			t.WriteString("-")
		case "w:drawing", "w:pict", "mc:AlternateContent", "w:object":
			c.drawing(ch, imgs)
		}
	}
	if t.Len() > 0 {
		*out = append(*out, mdRun{text: t.String(), code: code, st: st})
	}
}

// drawing desa les imatges d'un dibuix (o d'una imatge VML antiga).
func (c *docxConv) drawing(n *Node, imgs *[]string) {
	// D'un mc:AlternateContent, només l'opció moderna: el Fallback repeteix la imatge.
	if n.Name == "mc:AlternateContent" {
		if ch := n.Child("mc:Choice"); ch != nil {
			n = ch
		}
	}
	var ids []string
	for _, b := range n.Find("a:blip") {
		ids = append(ids, b.Get("r:embed"))
	}
	for _, v := range n.Find("v:imagedata") {
		ids = append(ids, v.Get("r:id"))
	}
	for _, id := range ids {
		if src := partImage(c.pk, c.main, id, c.image); src != "" {
			*imgs = append(*imgs, src)
		}
	}
}

// partImage desa la imatge de la relació id del part i en torna la ruta.
func partImage(pk *Package, part, id string, image ImageFunc) string {
	if id == "" || image == nil {
		return ""
	}
	target, rel, ok := pk.RelByID(part, id)
	if !ok || rel.Mode == "External" {
		return ""
	}
	data, ok := pk.Raw(target)
	if !ok {
		return ""
	}
	return image(data)
}

// table fa una taula GFM: la primera fila és la capçalera, com en exportar.
func (c *docxConv) table(tbl *Node) string {
	var rows [][]string
	cols := 0
	for ri, tr := range tbl.Elems("w:tr") {
		var row []string
		for _, tc := range tr.Elems("w:tc") {
			var parts []string
			for _, p := range tc.Find("w:p") {
				var runs []mdRun
				var imgs []string
				c.runs(p, mdStyle{}, &runs, &imgs)
				// Els colors d'una taula són del seu disseny, i la capçalera
				// ja és en negreta: només hi queda el format del text.
				for i := range runs {
					runs[i].st.color, runs[i].st.bg = "", ""
					if ri == 0 {
						runs[i].st.bold = false
					}
				}
				if t := inlineMD(runs); t != "" {
					parts = append(parts, t)
				}
			}
			cell := strings.ReplaceAll(strings.ReplaceAll(strings.Join(parts, " "), "\n", " "), "|", `\|`)
			row = append(row, cell)
			if gs := tc.Path("w:tcPr", "w:gridSpan"); gs != nil {
				if n, err := strconv.Atoi(gs.Get("w:val")); err == nil {
					for i := 1; i < n; i++ {
						row = append(row, "")
					}
				}
			}
		}
		cols = max(cols, len(row))
		rows = append(rows, row)
	}
	return gfmTable(rows, cols)
}

// gfmTable escriu files de cel·les com una taula GFM.
func gfmTable(rows [][]string, cols int) string {
	if len(rows) == 0 || cols == 0 {
		return ""
	}
	var b strings.Builder
	line := func(cells []string) {
		for len(cells) < cols {
			cells = append(cells, "")
		}
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	line(rows[0])
	b.WriteString("|" + strings.Repeat(" --- |", cols) + "\n")
	for _, r := range rows[1:] {
		line(r)
	}
	return strings.TrimRight(b.String(), "\n")
}

// ---------- PowerPoint → diapositives ----------

// PptxSlides converteix les diapositives d'un PowerPoint en les
// diapositives d'un document viu: el layout que s'hi assembla més (portada,
// secció, contingut, dues columnes, comparació, imatge, només títol o en
// blanc), els textos amb el seu format i les vinyetes, la primera imatge,
// la primera taula, el primer gràfic (barres, columnes, línies, pastís o
// anell) i les notes.
func PptxSlides(pk *Package, image ImageFunc) ([]SlideSpec, error) {
	p, err := OpenPptx(pk)
	if err != nil {
		return nil, err
	}
	var out []SlideSpec
	for _, s := range p.SlideParts() {
		out = append(out, p.importSlide(s, image))
	}
	return out, nil
}

// slideText és el text d'una forma i on és.
type slideText struct {
	md  string
	box Box
}

func (p *Pptx) importSlide(slide string, image ImageFunc) SlideSpec {
	var sl SlideSpec
	l, _ := p.layoutOf(slide)
	ctr := false
	var texts []slideText
	var visual *Box // on és la taula o el gràfic
	shapes := p.Shapes(slide)
	for _, sh := range shapes {
		if shape, ok := p.drawingShape(sh); ok && len(sl.Shapes) < 50 {
			sl.Shapes = append(sl.Shapes, shape)
			continue
		}
		switch sh.Kind {
		case "text":
			switch sh.PhType {
			case "title", "ctrTitle":
				ctr = ctr || sh.PhType == "ctrTitle"
				sl.Title = strings.Join(strings.Fields(sh.Text), " ")
			case "subTitle":
				sl.Subtitle = p.textMD(slide, sh.Node, false)
			case "dt", "ftr", "sldNum", "hdr":
			default:
				_, _, ph := phOf(sh.Node)
				if md := p.textMD(slide, sh.Node, ph); md != "" {
					texts = append(texts, slideText{md, sh.Box})
				}
			}
		case "group":
			for _, sp := range sh.Node.Find("p:sp") {
				if md := p.textMD(slide, sp, false); md != "" {
					texts = append(texts, slideText{md, sh.Box})
				}
			}
			if sl.Image == "" {
				for _, b := range sh.Node.Find("a:blip") {
					if sl.Image = partImage(p.Pkg, slide, b.Get("r:embed"), image); sl.Image != "" {
						break
					}
				}
			}
		case "picture":
			if b := sh.Node.First("a:blip"); b != nil && sl.Image == "" {
				sl.Image = partImage(p.Pkg, slide, b.Get("r:embed"), image)
			}
		case "table":
			if len(sl.Table) == 0 {
				visual = &sh.Box
				for _, tr := range sh.Node.Find("a:tr") {
					var row []string
					for _, tc := range tr.Elems("a:tc") {
						var parts []string
						for _, ap := range tc.Find("a:p") {
							if t := strings.TrimSpace(ParaText(ap)); t != "" {
								parts = append(parts, t)
							}
						}
						row = append(row, strings.Join(parts, " "))
					}
					sl.Table = append(sl.Table, row)
				}
			}
		case "chart":
			if sl.Chart == nil {
				if sl.Chart = readChart(p.Pkg, slide, sh.Node); sl.Chart != nil {
					visual = &sh.Box
				}
			}
		}
	}
	// L'ordre de lectura: de dalt a baix i d'esquerra a dreta.
	sort.SliceStable(texts, func(i, j int) bool {
		if texts[i].box.Y != texts[j].box.Y {
			return texts[i].box.Y < texts[j].box.Y
		}
		return texts[i].box.X < texts[j].box.X
	})
	joined := func(ts []slideText) string {
		parts := make([]string, len(ts))
		for i, t := range ts {
			parts[i] = t.md
		}
		return strings.Join(parts, "\n\n")
	}
	body := joined(texts)
	switch {
	case l.Type == "title" || ctr:
		sl.Layout = "title"
		sl.Subtitle = strings.TrimSpace(strings.Join([]string{sl.Subtitle, body}, "\n\n"))
	case l.Type == "secHead":
		sl.Layout = "section"
		sl.Subtitle = strings.TrimSpace(strings.Join([]string{sl.Subtitle, body}, "\n\n"))
	case sl.Image != "":
		sl.Layout = "image"
		sl.Body = body
	case visual != nil && len(texts) > 0 && sideBySide([]slideText{texts[0], {box: *visual}}):
		// Text a un costat i la taula o el gràfic a l'altre.
		sl.Layout = "two_columns"
		sl.Left = body
	case visual != nil:
		sl.Layout = "content"
		sl.Body = body
	case len(texts) == 4 && l.Type == "twoTxTwoObj":
		// Comparació: dos títols a dalt i les dues columnes a sota.
		sl.Layout = "comparison"
		top, low := []slideText{texts[0], texts[1]}, []slideText{texts[2], texts[3]}
		sort.SliceStable(top, func(i, j int) bool { return top[i].box.X < top[j].box.X })
		sort.SliceStable(low, func(i, j int) bool { return low[i].box.X < low[j].box.X })
		sl.LeftTitle, sl.RightTitle = plainMD(top[0].md), plainMD(top[1].md)
		sl.Left, sl.Right = low[0].md, low[1].md
	case len(texts) >= 2 && sideBySide(texts):
		sl.Layout = "two_columns"
		byX := append([]slideText(nil), texts...)
		sort.SliceStable(byX, func(i, j int) bool { return byX[i].box.X < byX[j].box.X })
		sl.Left, sl.Right = byX[0].md, joined(byX[1:])
	case body != "":
		sl.Layout = "content"
		sl.Body = body
	case sl.Title != "":
		sl.Layout = "title_only"
	default:
		sl.Layout = "blank"
	}
	if sl.Subtitle != "" && sl.Layout != "title" && sl.Layout != "section" && sl.Layout != "closing" {
		sl.Body = strings.TrimSpace(sl.Subtitle + "\n\n" + sl.Body)
		sl.Subtitle = ""
	}
	if ns := p.Pkg.ByType(slide, RelNotesSlide); len(ns) > 0 {
		if nd, err := p.Pkg.XML(ns[0]); err == nil {
			if tree := nd.Root().Path("p:cSld", "p:spTree"); tree != nil {
				for _, sp := range tree.Elems("p:sp") {
					if t, _, ok := phOf(sp); ok && t == "body" {
						var lines []string
						for _, ap := range sp.Find("a:p") {
							lines = append(lines, ParaText(ap))
						}
						sl.Notes = strings.TrimSpace(strings.Join(lines, "\n"))
					}
				}
			}
		}
	}
	p.importSlideRoles(slide, shapes, &sl)
	return sl
}

// sideBySide diu si els dos primers textos (per l'esquerra) són columnes:
// un comença on l'altre ja ha passat de la meitat i tots dos es veuen a la
// mateixa alçada.
func sideBySide(ts []slideText) bool {
	byX := append([]slideText(nil), ts...)
	sort.SliceStable(byX, func(i, j int) bool { return byX[i].box.X < byX[j].box.X })
	a, b := byX[0].box, byX[1].box
	return b.X >= a.X+a.CX/2 && b.Y < a.Y+a.CY && a.Y < b.Y+b.CY
}

// plainMD treu les vinyetes d'un text d'una línia (el títol d'una columna).
func plainMD(md string) string {
	return strings.TrimPrefix(strings.ReplaceAll(md, "\n", " "), "- ")
}

// textMD fa el markdown del text d'una forma. Els paràgrafs d'un
// marcador de cos porten vinyeta llevat que diguin buNone; els d'un quadre
// de text, només si en porten una.
func (p *Pptx) textMD(slide string, sp *Node, bulleted bool) string {
	tb := sp.Child("p:txBody")
	if tb == nil {
		return ""
	}
	var parts []string
	inList := false
	for _, ap := range tb.Elems("a:p") {
		var runs []mdRun
		p.aRuns(slide, ap, &runs)
		text := inlineMD(runs)
		if text == "" {
			inList = false
			continue
		}
		lvl, bullet, num := 0, bulleted, false
		if ppr := ap.Child("a:pPr"); ppr != nil {
			lvl, _ = strconv.Atoi(ppr.Get("lvl"))
			switch {
			case ppr.Child("a:buNone") != nil:
				bullet = false
			case ppr.Child("a:buAutoNum") != nil:
				bullet, num = true, true
			case ppr.Child("a:buChar") != nil || ppr.Child("a:buBlip") != nil:
				bullet = true
			}
		}
		if !bullet {
			parts = append(parts, escapeLines(text))
			inList = false
			continue
		}
		mark := "- "
		if num {
			mark = "1. "
		}
		item := strings.Repeat("  ", max(0, min(lvl, 8))) + mark + strings.ReplaceAll(escapeLines(text), "\n", " ")
		if inList {
			parts[len(parts)-1] += "\n" + item
		} else {
			parts = append(parts, item)
		}
		inList = true
	}
	return strings.Join(parts, "\n\n")
}

// aRuns recull els trossos de text d'un paràgraf de DrawingML.
func (p *Pptx) aRuns(slide string, ap *Node, out *[]mdRun) {
	for _, r := range ap.Elems() {
		switch r.Name {
		case "a:r", "a:fld":
			var st mdStyle
			code := false
			if rp := r.Child("a:rPr"); rp != nil {
				st.bold = rp.Get("b") == "1" || rp.Get("b") == "true"
				st.italic = rp.Get("i") == "1" || rp.Get("i") == "true"
				st.underline = rp.Get("u") != "" && rp.Get("u") != "none"
				st.strike = rp.Get("strike") != "" && rp.Get("strike") != "noStrike"
				if h := rp.Child("a:hlinkClick"); h != nil {
					if _, rel, ok := p.Pkg.RelByID(slide, h.Get("r:id")); ok && rel.Mode == "External" {
						st.link = rel.Target
					}
				}
				if f := rp.Child("a:latin"); f != nil && monoFonts[strings.ToLower(f.Get("typeface"))] {
					code = true
				}
			}
			if t := r.Child("a:t"); t != nil {
				*out = append(*out, mdRun{text: t.InnerText(), code: code, st: st})
			}
		case "a:br":
			*out = append(*out, mdRun{text: "\n"})
		}
	}
}

// readChart llegeix el gràfic d'un marc: el primer tipus que el
// constructor de presentacions sap fer, amb les categories, les sèries i el
// títol de la memòria cau del gràfic. nil si no se'n pot fer res.
func readChart(pk *Package, slide string, frame *Node) *ChartSpec {
	cn := frame.First("c:chart")
	if cn == nil {
		return nil
	}
	part, _, ok := pk.RelByID(slide, cn.Get("r:id"))
	if !ok || part == "" {
		return nil
	}
	doc, err := pk.XML(part)
	if err != nil {
		return nil
	}
	pa := doc.Root().First("c:plotArea")
	if pa == nil {
		return nil
	}
	c := &ChartSpec{}
	var plot *Node
	for _, ch := range pa.Elems() {
		switch ch.Name {
		case "c:barChart", "c:bar3DChart":
			c.Type = "column"
			if d := ch.Child("c:barDir"); d != nil && d.Get("val") == "bar" {
				c.Type = "bar"
			}
		case "c:lineChart", "c:line3DChart":
			c.Type = "line"
		case "c:pieChart", "c:pie3DChart":
			c.Type = "pie"
		case "c:doughnutChart":
			c.Type = "doughnut"
		default:
			continue
		}
		plot = ch
		break
	}
	if plot == nil {
		return nil
	}
	if t := doc.Root().Path("c:chart", "c:title"); t != nil {
		var parts []string
		for _, x := range t.Find("a:t") {
			parts = append(parts, x.InnerText())
		}
		c.Title = strings.TrimSpace(strings.Join(parts, ""))
	}
	for i, ser := range plot.Elems("c:ser") {
		name := ""
		if tx := ser.Child("c:tx"); tx != nil {
			if v := tx.First("c:v"); v != nil {
				name = v.InnerText()
			}
		}
		if i == 0 {
			c.Categories = cachePoints(ser.Child("c:cat"))
		}
		var vals FlexNumbers
		for _, v := range cachePoints(ser.Child("c:val")) {
			f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
			vals = append(vals, f)
		}
		if name == "" {
			name = fmt.Sprintf("Series %d", i+1)
		}
		c.Series = append(c.Series, ChartSeries{Name: name, Values: vals})
	}
	if CheckChart(*c) != nil {
		return nil
	}
	return c
}

// cachePoints són els valors de la memòria cau d'una referència d'un
// gràfic (c:cat o c:val), al seu lloc segons idx.
func cachePoints(n *Node) []string {
	if n == nil {
		return nil
	}
	cache := n.First("c:strCache")
	if cache == nil {
		cache = n.First("c:numCache")
	}
	if cache == nil {
		return nil
	}
	count := 0
	if pc := cache.Child("c:ptCount"); pc != nil {
		count, _ = strconv.Atoi(pc.Get("val"))
	}
	pts := cache.Elems("c:pt")
	count = min(max(count, len(pts)), 10_000)
	out := make([]string, count)
	for i, pt := range pts {
		idx, err := strconv.Atoi(pt.Get("idx"))
		if err != nil || idx < 0 || idx >= count {
			idx = i
		}
		if idx < count {
			if v := pt.Child("c:v"); v != nil {
				out[idx] = v.InnerText()
			}
		}
	}
	return out
}

// LiteralMarkdown escapes plain text so importing a .txt file cannot
// silently turn its punctuation into a heading, image, link or emphasis.
func LiteralMarkdown(text string) string { return escapeLines(escapeMD(text)) }

// InlineMarkdown preserves adjacent styles and whitespace when importing
// styled text runs from other editable document formats.
func InlineMarkdown(items []Inline) string {
	runs := make([]mdRun, 0, len(items))
	for _, it := range items {
		runs = append(runs, mdRun{text: it.Text, code: it.Code, st: mdStyle{
			link: it.Link, bold: it.Bold, italic: it.Italic, strike: it.Strike, underline: it.Underline, color: it.Color, bg: it.Bg,
		}})
	}
	return inlineMD(runs)
}
