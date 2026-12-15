package gdocs

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
	"gregal/internal/xlsxdoc"
)

type odfAsset struct {
	name, mime string
	data       []byte
	ratio      float64
}

type odfWriter struct {
	paper                 *ooxml.PageSetup
	theme                 ooxml.Theme
	body, auto            strings.Builder
	styles                map[string]string
	resolve               func(string) (string, error)
	pictures              map[string]odfAsset
	files                 []odfAsset
	bytes, tables, charts int
}

func writeOpenDocument(d Doc, mime string, resolve func(string) (string, error)) ([]byte, error) {
	w := odfWriter{paper: d.Paper, theme: ThemeOf(d.Theme), styles: map[string]string{}, resolve: resolve, pictures: map[string]odfAsset{}}
	var part string
	var e error
	switch d.Kind {
	case KindDoc:
		part = "text"
		e = w.document(d.Markdown())
	case KindDeck:
		part = "presentation"
		e = w.presentation(d.Blocks)
	case KindSheet:
		part = "spreadsheet"
		e = w.workbook(d.Blocks)
		w.worksheetViews(d.Blocks)
	default:
		return nil, errors.New("invalid document kind")
	}
	if e != nil {
		return nil, e
	}
	if w.body.Len()+w.auto.Len()+2048 > maxODFXML {
		return nil, errors.New("OpenDocument file too large")
	}
	content := odfXML + `<office:document-content` + odfNS + `><office:automatic-styles>` + w.auto.String() + `</office:automatic-styles><office:body><office:` + part + `>` + w.body.String() + `</office:` + part + `></office:body></office:document-content>`
	styles := odfStyles(d)
	w.files = append(w.files, odfAsset{name: "styles.xml", mime: "text/xml", data: []byte(styles)}, odfAsset{name: "content.xml", mime: "text/xml", data: []byte(content)})
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	// The MIME signature must occupy the first entry without compression,
	// extra fields or a data descriptor so a reader can identify it directly.
	header := &zip.FileHeader{Name: "mimetype", Method: zip.Store, CRC32: crc32.ChecksumIEEE([]byte(mime)), CompressedSize64: uint64(len(mime)), UncompressedSize64: uint64(len(mime)), ReaderVersion: 20, CreatorVersion: 20}
	raw, e := zw.CreateRaw(header)
	if e != nil {
		return nil, e
	}
	if _, e = raw.Write([]byte(mime)); e != nil {
		return nil, e
	}
	add := func(name string, b []byte) error {
		part, e := zw.Create(name)
		if e != nil {
			return e
		}
		_, e = part.Write(b)
		return e
	}
	var manifest strings.Builder
	manifest.WriteString(odfXML + `<manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.3"><manifest:file-entry manifest:full-path="/" manifest:version="1.3" manifest:media-type="` + mime + `"/>`)
	for _, f := range w.files {
		if !strings.HasSuffix(f.name, "/") {
			if e = add(f.name, f.data); e != nil {
				return nil, e
			}
		}
		fmt.Fprintf(&manifest, `<manifest:file-entry manifest:full-path="%s" manifest:media-type="%s"/>`, f.name, f.mime)
	}
	manifest.WriteString("</manifest:manifest>")
	if e = add("META-INF/manifest.xml", []byte(manifest.String())); e != nil {
		return nil, e
	}
	if e = zw.Close(); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}

func (w *odfWriter) photo(src string) (odfAsset, error) {
	if f, ok := w.pictures[src]; ok {
		return f, nil
	}
	path, e := w.resolve(src)
	if e != nil {
		return odfAsset{}, errors.New("the image is unavailable in this document")
	}
	data, e := os.ReadFile(path)
	if e != nil || len(data) > 10<<20 || w.bytes+len(data) > 48<<20 || len(w.files) >= 1000 {
		return odfAsset{}, errors.New("image not found or too large")
	}
	c, kind, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || c.Width <= 0 || c.Height <= 0 || (kind != "png" && kind != "jpeg" && kind != "gif") {
		return odfAsset{}, errors.New("unsupported OpenDocument image")
	}
	f := odfAsset{fmt.Sprintf("Pictures/pic%d.%s", len(w.files)+1, kind), "image/" + kind, data, float64(c.Width) / float64(c.Height)}
	w.files = append(w.files, f)
	w.bytes += len(data)
	w.pictures[src] = f
	return f, nil
}

func (f odfAsset) element() string {
	return `<draw:image xlink:href="` + f.name + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/>`
}

func (w *odfWriter) style(family, properties string) string {
	key := family + ":" + properties
	if id := w.styles[key]; id != "" {
		return id
	}
	id := "S" + strconv.Itoa(len(w.styles)+1)
	w.styles[key] = id
	fmt.Fprintf(&w.auto, `<style:style style:name="%s" style:family="%s">%s</style:style>`, id, family, properties)
	return id
}

func odfText(s string) string {
	var out strings.Builder
	for len(s) > 0 {
		i := strings.IndexAny(s, " \t\r\n")
		if i < 0 {
			out.WriteString(xmlSafe(s))
			break
		}
		if i > 0 {
			out.WriteString(xmlSafe(s[:i]))
			s = s[i:]
		}
		switch s[0] {
		case ' ':
			j := 1
			for j < len(s) && s[j] == ' ' {
				j++
			}
			if i > 0 && j < len(s) && j == 1 {
				out.WriteByte(' ')
			} else if j == 1 {
				out.WriteString("<text:s/>")
			} else {
				fmt.Fprintf(&out, `<text:s text:c="%d"/>`, j)
			}
			s = s[j:]
			continue
		case '\t':
			out.WriteString("<text:tab/>")
		case '\n':
			out.WriteString("<text:line-break/>")
		}
		s = s[1:]
	}
	return out.String()
}

func (w *odfWriter) inline(runs []ooxml.Inline) string {
	var b strings.Builder
	for _, run := range runs {
		props := ""
		if run.Bold {
			props += ` fo:font-weight="bold"`
		}
		if run.Italic {
			props += ` fo:font-style="italic"`
		}
		if run.Underline {
			props += ` style:text-underline-style="solid"`
		}
		if run.Strike {
			props += ` style:text-line-through-style="solid"`
		}
		if run.Code {
			run.Font = "Liberation Mono"
		}
		if run.Font != "" {
			props += ` fo:font-family="` + xmlSafe(run.Font) + `"`
		}
		if run.Size >= 4 && run.Size <= 400 {
			props += fmt.Sprintf(` fo:font-size="%gpt"`, run.Size)
		}
		if odfColour.MatchString(run.Color) {
			props += ` fo:color="#` + run.Color + `"`
		}
		if odfColour.MatchString(run.Bg) {
			props += ` fo:background-color="#` + run.Bg + `"`
		}
		text := odfText(run.Text)
		if props != "" {
			text = `<text:span text:style-name="` + w.style("text", `<style:text-properties`+props+`/>`) + `">` + text + "</text:span>"
		}
		if run.Link != "" && safeDocLink(run.Link) {
			text = `<text:a xlink:type="simple" xlink:href="` + xmlSafe(run.Link) + `">` + text + "</text:a>"
		}
		b.WriteString(text)
	}
	return b.String()
}

func (w *odfWriter) paragraph(text string, level int, align string) string {
	spacing := 132
	if w.paper != nil {
		spacing = w.paper.Spacing
	}
	attrs := fmt.Sprintf(` fo:margin-bottom="0.22cm" fo:line-height="%d%%"`, spacing)
	if align == "right" || align == "left" || align == "center" || align == "justify" {
		attrs += ` fo:text-align="` + align + `"`
	}
	p, extra := "text:p", ""
	font := fmt.Sprintf(` fo:color="#%s" fo:font-size="11pt" fo:font-family="%s"`, xmlSafe(w.theme.Text), xmlSafe(w.theme.BodyFont))
	if level > 0 {
		p = "text:h"
		extra = fmt.Sprintf(` text:outline-level="%d"`, level)
		attrs += ` fo:margin-top="0.32cm" fo:keep-with-next="always"`
		font = fmt.Sprintf(` fo:color="#%s" fo:font-size="%dpt" fo:font-weight="bold" fo:font-family="%s"`, xmlSafe(w.theme.Primary), []int{24, 18, 15, 13, 12, 11}[min(level, 6)-1], xmlSafe(w.theme.HeadingFont))
	}
	id := w.style("paragraph", `<style:paragraph-properties`+attrs+`/><style:text-properties`+font+`/>`)
	return `<` + p + ` text:style-name="` + id + `"` + extra + `>` + text + `</` + p + `>`
}

func (w *odfWriter) document(md string) error {
	w.auto.WriteString(`<style:style style:name="Quote" style:family="paragraph"><style:paragraph-properties fo:margin-left="0.5cm" fo:padding-left="0.3cm" fo:border-left="2pt solid #3689a1" fo:margin-bottom=".22cm"/><style:text-properties fo:font-style="italic"/></style:style>
<style:style style:name="Code" style:family="paragraph"><style:paragraph-properties fo:background-color="#eff3f5" fo:padding="0.3cm"/><style:text-properties fo:font-size="10pt" fo:font-family="Liberation Mono"/></style:style>
<style:style style:name="Rule" style:family="paragraph"><style:paragraph-properties fo:border-bottom="0.7pt solid #aeb8c2"/></style:style>
<style:style style:name="Break" style:family="paragraph"><style:paragraph-properties fo:break-before="page"/></style:style>
<text:list-style style:name="Dots"><text:list-level-style-bullet text:level="1" text:bullet-char="•"><style:list-level-properties text:space-before="0.3cm" text:min-label-width="0.5cm"/></text:list-level-style-bullet></text:list-style>
<text:list-style style:name="Sequence"><text:list-level-style-number text:level="1" style:num-format="1" style:num-suffix="."><style:list-level-properties text:space-before="0.3cm" text:min-label-width="0.5cm"/></text:list-level-style-number></text:list-style>`)
	list := ""
	for _, b := range ooxml.ParseMarkdown(md) {
		if w.body.Len() > maxODFXML {
			return errors.New("document too large")
		}
		kind := ""
		switch b.Kind {
		case ooxml.BBullet:
			kind = "Dots"
		case ooxml.BNumbered:
			kind = "Sequence"
		}
		if kind != list {
			if list != "" {
				w.body.WriteString("</text:list>")
			}
			list = kind
			if list != "" {
				w.body.WriteString(`<text:list text:style-name="` + list + `">`)
			}
		}
		switch b.Kind {
		case ooxml.BBullet, ooxml.BNumbered:
			w.body.WriteString("<text:list-item>" + w.paragraph(w.inline(b.Inlines), 0, "") + "</text:list-item>")
		case ooxml.BTable:
			w.table(b.Rows)
		case ooxml.BQuote:
			w.body.WriteString(`<text:p text:style-name="Quote">` + w.inline(b.Inlines) + `</text:p>`)
		case ooxml.BCode:
			w.body.WriteString(`<text:p text:style-name="Code">` + odfText(b.Text) + `</text:p>`)
		case ooxml.BTOC:
			w.body.WriteString(`<text:table-of-content text:name="Index"><text:table-of-content-source text:outline-level="3"/><text:index-body/></text:table-of-content>`)
		case ooxml.BRule:
			w.body.WriteString(`<text:p text:style-name="Rule"/>`)
		case ooxml.BPageBreak:
			w.body.WriteString(`<text:p text:style-name="Break"/>`)
		case ooxml.BImage:
			f, e := w.photo(b.Image)
			if e != nil {
				return e
			}
			width, available := 16.8, 25.5
			if p := w.paper; p != nil {
				a, h := p.Dimensions()
				width = (a - float64(p.Right+p.Left)) / 10
				available = (h - float64(p.Top+p.Bottom)) / 10
			}
			extra := ""
			if b.ImageWidth > 0 {
				width *= float64(b.ImageWidth) / 100
				id := w.style("graphic", fmt.Sprintf(`<style:graphic-properties style:rel-width="%d%%" style:rel-height="scale"/>`, b.ImageWidth))
				extra = fmt.Sprintf(` draw:style-name="%s"`, id)
			} else {
				width = min(width, 15.6)
			}
			width = min(width, (available-0.8)*f.ratio)
			align := b.ParaAlign
			if align != "right" && align != "left" {
				align = "center"
			}
			content := fmt.Sprintf(`<draw:frame text:anchor-type="as-char"%s svg:width="%.3fcm" svg:height="%.3fcm">%s<svg:title>%s</svg:title></draw:frame>`, extra, width, width/f.ratio, f.element(), xmlSafe(b.Alt))
			w.body.WriteString(w.paragraph(content, 0, align))
		default:
			level := 0
			if b.Kind == ooxml.BHeading {
				level = b.Level
			}
			w.body.WriteString(w.paragraph(w.inline(b.Inlines), level, b.ParaAlign))
		}
	}
	if list != "" {
		w.body.WriteString("</text:list>")
	}
	if w.body.Len() == 0 {
		w.body.WriteString("<text:p/>")
	}
	return nil
}

func (w *odfWriter) table(rows [][][]ooxml.Inline) {
	if len(rows) == 0 {
		return
	}
	w.tables++
	cols := 1
	for _, row := range rows {
		cols = max(cols, len(row))
	}
	fmt.Fprintf(&w.body, `<table:table table:name="Table%d"><table:table-column table:number-columns-repeated="%d"/>`, w.tables, cols)
	for n, row := range rows {
		colour := "FFFFFF"
		if n == 0 {
			colour = w.theme.Light
		}
		id := w.style("table-cell", `<style:table-cell-properties fo:background-color="#`+xmlSafe(colour)+`" fo:padding="0.14cm" fo:border="0.5pt solid #c0cbd2"/>`)
		w.body.WriteString("<table:table-row>")
		for c := 0; c < cols; c++ {
			text := ""
			if c < len(row) {
				text = w.inline(row[c])
			}
			w.body.WriteString(`<table:table-cell table:style-name="` + id + `" office:value-type="string"><text:p>` + text + "</text:p></table:table-cell>")
		}
		w.body.WriteString("</table:table-row>")
	}
	w.body.WriteString("</table:table>")
}

// Emit a sparse sheet in address order. Runs of empty cells/rows stay
// represented by two attributes, including at the far end of a workbook.
func (w *odfWriter) workbook(sheets []Block) error {
	type cell struct {
		coord    string
		col, row int
	}
	w.auto.WriteString(odfNumbers + `<style:style style:name="ChartSheet" style:family="table" style:master-page-name="Standard"/>`)
	for _, s := range sheets {
		cells := make([]cell, 0, len(s.Cells)+len(s.Formats))
		width, height := 1, 0
		add := func(coord string) error {
			c, r, e := excelize.CellNameToCoordinates(coord)
			if e != nil {
				return e
			}
			width, height = max(width, c), max(height, r)
			cells = append(cells, cell{coord, c, r})
			return nil
		}
		for coord := range s.Cells {
			if e := add(coord); e != nil {
				return e
			}
		}
		for coord := range s.Formats {
			if _, present := s.Cells[coord]; !present {
				if e := add(coord); e != nil {
					return e
				}
			}
		}
		for col := range s.Widths {
			if n, e := excelize.ColumnNameToNumber(col); e == nil {
				width = max(width, n)
			}
		}
		sort.Slice(cells, func(i, j int) bool {
			a, b := cells[i], cells[j]
			if a.row == b.row {
				return a.col < b.col
			}
			return a.row < b.row
		})
		page := ""
		if len(s.Charts) > 0 && width <= 9 {
			page = ` table:style-name="ChartSheet"`
		}
		fmt.Fprintf(&w.body, `<table:table table:name="%s"%s>`, xmlSafe(s.Name), page)
		if e := w.sheetCharts(s, height, width); e != nil {
			return e
		}
		w.sheetColumns(width, s.Widths)
		row, col := 0, 0
		for _, c := range cells {
			if w.body.Len() > maxODFXML {
				return errors.New("spreadsheet too large for this format")
			}
			if c.row > row {
				if row > 0 {
					w.body.WriteString("</table:table-row>")
				}
				if c.row > row+1 {
					fmt.Fprintf(&w.body, `<table:table-row table:number-rows-repeated="%d"><table:table-cell/></table:table-row>`, c.row-row-1)
				}
				w.body.WriteString("<table:table-row>")
				row, col = c.row, 0
			}
			if c.col > col+1 {
				fmt.Fprintf(&w.body, `<table:table-cell table:number-columns-repeated="%d"/>`, c.col-col-1)
			}
			col = c.col
			raw, exists := s.Cells[c.coord]
			if !exists || raw == "" {
				w.body.WriteString("<table:table-cell" + w.cellStyle(s.Formats[c.coord]) + "/>")
				continue
			}
			v := strings.TrimPrefix(raw, "'")
			attrs := ""
			formula := strings.HasPrefix(strings.TrimSpace(raw), "=")
			if formula {
				expr, e := odfFormula(raw, true)
				if e != nil {
					return fmt.Errorf("%s %s: %w", s.Name, c.coord, e)
				}
				attrs = ` table:formula="` + xmlSafe(expr) + `"`
				v = s.Values[c.coord]
			}
			style := s.Formats[c.coord]
			if _, pct, ok := xlsxdoc.Number(v); style.Number == "" && ok && pct {
				style.Number = "percent"
			}
			attrs += w.cellStyle(style)
			attrs += odfValue(v, strings.HasPrefix(strings.TrimSpace(raw), "'"), style)
			w.body.WriteString("<table:table-cell" + attrs + "><text:p>" + odfText(v) + "</text:p></table:table-cell>")
		}
		if row == 0 {
			w.body.WriteString("<table:table-row><table:table-cell/>")
		}
		w.body.WriteString("</table:table-row></table:table>")
	}
	return nil
}
