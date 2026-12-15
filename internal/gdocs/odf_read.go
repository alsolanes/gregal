package gdocs

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
)

func (r *odfReader) picture(n *ooxml.Node) string {
	if n == nil || r.image == nil {
		return ""
	}
	ref, e := url.PathUnescape(strings.TrimPrefix(n.Get("xlink:href"), "./"))
	if e != nil || !strings.HasPrefix(ref, "Pictures/") || path.Clean(ref) != ref || strings.ContainsAny(ref, "\\:") {
		return ""
	}
	if out, ok := r.images[ref]; ok {
		return out
	}
	b, e := r.part(ref, 10<<20)
	if e != nil {
		return ""
	}
	out := r.image(b)
	r.images[ref] = out
	return out
}

func (r *odfReader) inlineStyle(base ooxml.Inline, key string) ooxml.Inline {
	st := r.styles[key].Child("style:text-properties")
	if st == nil {
		return base
	}
	if st.Get("fo:font-weight") == "bold" {
		base.Bold = true
	}
	if st.Get("fo:font-style") == "italic" {
		base.Italic = true
	}
	if v := st.Get("style:text-underline-style"); v != "" && v != "none" {
		base.Underline = true
	}
	if v := st.Get("style:text-line-through-style"); v != "" && v != "none" {
		base.Strike = true
	}
	if v := strings.TrimPrefix(st.Get("fo:color"), "#"); odfColour.MatchString(v) {
		base.Color = v
	}
	if v := strings.TrimPrefix(st.Get("fo:background-color"), "#"); odfColour.MatchString(v) {
		base.Bg = v
	}
	return base
}

func (r *odfReader) pictureMarkdown(n *ooxml.Node, src, align string) string {
	frame := n.Parent
	var alt string
	var width int
	if frame.Is("draw:frame") {
		if title := frame.Child("svg:title"); title != nil {
			alt = strings.TrimSpace(title.InnerText())
		}
		if style := r.styles[frame.Get("draw:style-name")].Child("style:graphic-properties"); style != nil {
			size := style.Get("style:rel-width")
			if strings.HasSuffix(size, "%") {
				width, _ = strconv.Atoi(strings.TrimSuffix(size, "%"))
			}
		}
	}
	return ooxml.ImageMarkdown(src, alt, width, strings.TrimSuffix(strings.TrimPrefix(align, "\n{align="), "}"))
}

// Read explicit spacing, line breaks, styled spans and links. Ignore
// embedded code, tracked deletions, comments and out-of-document content.
func (r *odfReader) paragraph(n *ooxml.Node, md bool) (string, error) {
	var runs []ooxml.Inline
	var read func(*ooxml.Node, ooxml.Inline) error
	read = func(part *ooxml.Node, style ooxml.Inline) error {
		var v string
		switch {
		case part.Kind == ooxml.TextNode:
			v = part.Text
		case part.Name == "text:s":
			count, e := odfCount(part, "text:c", 32767)
			if e != nil {
				return e
			}
			v = strings.Repeat(" ", count)
		case part.Name == "text:tab":
			v = "\t"
		case part.Name == "text:line-break":
			v = "\n"
		case part.Name == "office:annotation" || part.Name == "text:deletion" || part.Name == "draw:frame":
			return nil
		default:
			if part.Name == "text:span" {
				style = r.inlineStyle(style, part.Get("text:style-name"))
			}
			if part.Name == "text:a" && safeDocLink(part.Get("xlink:href")) {
				style.Link = part.Get("xlink:href")
			}
			for _, child := range part.Children {
				if e := read(child, style); e != nil {
					return e
				}
			}
			return nil
		}
		if v != "" {
			r.expanded += len(v) + len(style.Link)
			if r.expanded > maxODFInflated || len(runs) >= 100000 {
				return errors.New("expanded text too large")
			}
			style.Text = v
			runs = append(runs, style)
		}
		return nil
	}
	if e := read(n, ooxml.Inline{}); e != nil {
		return "", e
	}
	if md {
		return ooxml.InlineMarkdown(runs), nil
	}
	return ooxml.InlinesText(runs), nil
}

func (r *odfReader) paragraphs(root *ooxml.Node, md bool) (string, error) {
	var lines []string
	var err error
	root.Walk(func(n *ooxml.Node) bool {
		if err != nil || n.Name == "office:annotation" {
			return false
		}
		if n.Name != "text:p" && n.Name != "text:h" {
			return true
		}
		var text string
		text, err = r.paragraph(n, md)
		lines = append(lines, text)
		return false
	})
	return strings.Join(lines, "\n"), err
}

func (r *odfReader) document(body *ooxml.Node) (string, error) {
	var parts []string
	var markers []string
	var walk func(*ooxml.Node, int) error
	walk = func(n *ooxml.Node, depth int) error {
		if len(parts) > 20000 {
			return errors.New("too many paragraphs")
		}
		switch n.Name {
		case "text:h", "text:p":
			text, e := r.paragraph(n, true)
			if e != nil {
				return e
			}
			st := n.Get("text:style-name")
			align := ""
			if props := r.styles[st].Child("style:paragraph-properties"); props != nil {
				if props.Get("fo:break-before") == "page" {
					parts = append(parts, "[pagebreak]")
				}
				switch a := props.Get("fo:text-align"); a {
				case "left":
					if n.First("draw:image") != nil {
						align = "\n{align=left}"
					}
				case "center", "right", "justify":
					align = "\n{align=" + a + "}"
				case "end":
					align = "\n{align=right}"
				}
			}
			if strings.TrimSpace(text) != "" {
				if n.Name == "text:h" {
					level, _ := strconv.Atoi(n.Get("text:outline-level"))
					text = strings.Repeat("#", max(1, min(6, level))) + " " + text
				} else if depth > 0 || st == "Bullet" {
					mark := "- "
					if depth > 0 {
						mark = markers[depth-1]
					}
					text = strings.Repeat("  ", max(0, depth-1)) + mark + text
				} else if st == "Quote" {
					text = "> " + text
				} else if st == "Code" {
					text = "\x60\x60\x60\n" + text + "\n\x60\x60\x60"
				}
				parts = append(parts, text+align)
			}
			for _, img := range n.Find("draw:image") {
				if src := r.picture(img); src != "" {
					parts = append(parts, r.pictureMarkdown(img, src, align))
				}
			}
		case "table:table":
			rows, e := r.textTable(n)
			if e != nil {
				return e
			}
			if len(rows) > 0 {
				var lines []string
				for i, row := range rows {
					for j := range row {
						row[j] = strings.NewReplacer("\n", " ", "|", `\|`).Replace(row[j])
					}
					lines = append(lines, "| "+strings.Join(row, " | ")+" |")
					if i == 0 {
						lines = append(lines, "|"+strings.Repeat(" --- |", len(row)))
					}
				}
				parts = append(parts, strings.Join(lines, "\n"))
			}
		case "draw:image":
			if src := r.picture(n); src != "" {
				parts = append(parts, r.pictureMarkdown(n, src, ""))
			}
		case "text:table-of-content":
			parts = append(parts, "[TOC]")
		case "text:list":
			start := len(parts)
			style := r.styles[n.Get("text:style-name")]
			ordered := style.Child("text:list-level-style-number") != nil
			markers = append(markers, "- ")
			ordinal := 0
			for _, child := range n.Elems() {
				if child.Name == "text:list-item" && ordered {
					ordinal++
					if v, err := strconv.Atoi(child.Get("text:start-value")); err == nil && v > 0 && v < 1000000 {
						ordinal = v
					}
					markers[depth] = strconv.Itoa(ordinal) + ". "
				}
				if e := walk(child, depth+1); e != nil {
					return e
				}
			}
			markers = markers[:depth]
			if start < len(parts) {
				parts = append(parts[:start], strings.Join(parts[start:], "\n"))
			}
		case "office:text", "text:list-item", "text:section", "draw:frame", "draw:text-box":
			for _, c := range n.Elems() {
				if e := walk(c, depth); e != nil {
					return e
				}
			}
		}
		return nil
	}
	if e := walk(body, 0); e != nil {
		return "", e
	}
	return strings.Join(parts, "\n\n"), nil
}

func (r *odfReader) textTable(table *ooxml.Node) ([][]string, error) {
	var rows [][]string
	err := r.grid(table, false, func(c *ooxml.Node) (string, error) { return r.paragraphs(c, true) }, func(col, row int, s string, _ *ooxml.Node) error {
		if col > 128 || row > 5000 || col*row > maxSheetCells {
			return errors.New("table too large")
		}
		for len(rows) < row {
			rows = append(rows, nil)
		}
		for len(rows[row-1]) < col {
			rows[row-1] = append(rows[row-1], "")
		}
		rows[row-1][col-1] = s
		return nil
	})
	if err != nil {
		return nil, err
	}
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	if width*len(rows) > maxSheetCells {
		return nil, errors.New("table too large")
	}
	for i := range rows {
		for len(rows[i]) < width {
			rows[i] = append(rows[i], "")
		}
	}
	return rows, nil
}

func (r *odfReader) grid(table *ooxml.Node, keepStyles bool, value func(*ooxml.Node) (string, error), put func(int, int, string, *ooxml.Node) error) error {
	row, used, empty, total := 1, 0, 0, 0
	for _, tr := range table.Find("table:table-row") {
		rows, e := odfCount(tr, "table:number-rows-repeated", 1048576)
		if e != nil || row+rows > 1048577 {
			return errors.New("invalid or excessive row count")
		}
		col := 1
		for _, td := range tr.Elems() {
			if td.Name != "table:table-cell" && td.Name != "table:covered-table-cell" {
				continue
			}
			cols, e := odfCount(td, "table:number-columns-repeated", 16384)
			if e != nil || col+cols > 16385 {
				return errors.New("invalid or excessive column count")
			}
			v, e := value(td)
			if e != nil {
				return e
			}
			// A repeated blank cell can cover the entire remainder of a
			// worksheet. Preserve individual formatting without materializing
			// those unused rows or spending the cells-with-content allowance.
			styled := keepStyles && v == "" && rows <= (maxSheetCells-empty)/cols && r.cellStyle(td) != (CellFormat{})
			if styled || v != "" {
				if !styled && (len(v) > maxValue || rows > (maxSheetCells-used)/cols) {
					return errors.New("expanded spreadsheet too large")
				}
				if styled {
					empty += rows * cols
				} else {
					used += rows * cols
				}
				total += len(v) * rows * cols
				if total > maxODFXML {
					return errors.New("expanded cell data too large")
				}
				for y := 0; y < rows; y++ {
					for x := 0; x < cols; x++ {
						if e := put(col+x, row+y, v, td); e != nil {
							return e
						}
					}
				}
			}
			col += cols
		}
		row += rows
	}
	return nil
}

func (r *odfReader) cell(n *ooxml.Node) (string, error) {
	if f := n.Get("table:formula"); f != "" {
		v, err := odfFormula(f, false)
		if err != nil {
			return "", err
		}
		return v, checkFormula(v)
	}
	switch n.Get("office:value-type") {
	case "float", "percentage", "currency":
		v := n.Get("office:value")
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			return "", errors.New("bad OpenDocument number")
		}
		return v, nil
	case "date":
		return n.Get("office:date-value"), nil
	case "time":
		return n.Get("office:time-value"), nil
	case "boolean":
		return n.Get("office:boolean-value"), nil
	}
	if n.Has("office:string-value") {
		return literalCell(n.Get("office:string-value")), nil
	}
	v, e := r.paragraphs(n, false)
	return literalCell(v), e
}

func (r *odfReader) sheets(body *ooxml.Node) ([]Block, error) {
	var out []Block
	total := 0
	for _, table := range body.Elems("table:table") {
		name := table.Get("table:name")
		if len(out) >= 100 || name == "" {
			return nil, errors.New("invalid spreadsheet sheets")
		}
		b := Block{Name: name, Cells: map[string]string{}, Formats: map[string]CellFormat{}}
		e := r.grid(table, true, r.cell, func(col, row int, v string, td *ooxml.Node) error {
			total += len(v)
			if total > maxODFXML {
				return errors.New("expanded workbook too large")
			}
			key, e := excelize.CoordinatesToCellName(col, row)
			if e != nil {
				return e
			}
			if v != "" {
				b.Cells[key] = v
			}
			if style := r.cellStyle(td); style != (CellFormat{}) && len(b.Formats) < maxSheetCells {
				b.Formats[key] = style
			}
			return nil
		})
		if e != nil {
			return nil, fmt.Errorf("sheet %s: %w", name, e)
		}
		b.Charts = r.sheetCharts(table, name)
		b.Widths = r.sheetWidths(table)
		out = append(out, b)
	}
	if len(out) == 0 {
		return nil, errors.New("no worksheets")
	}
	return out, nil
}

func (r *odfReader) slideDrawing(n *ooxml.Node, text string) (ooxml.SlideShape, bool) {
	s, ok := ooxml.NamedDrawing(n.Get("draw:name"))
	if !ok {
		return s, false
	}
	mm := func(key string) float64 { return odfMillimetres(n.Get("svg:" + key)) }
	s.Text = text
	if s.Type == "line" {
		s.X, s.Y = mm("x1")/280, mm("y1")/157.5
		s.W, s.H = mm("x2")/280-s.X, mm("y2")/157.5-s.Y
	} else {
		s.X, s.Y = mm("x")/280, mm("y")/157.5
		s.W, s.H = mm("width")/280, mm("height")/157.5
	}
	if props := r.styles[n.Get("draw:style-name")].Child("style:graphic-properties"); props != nil {
		s.Fill = props.Get("draw:fill-color")
		if props.Get("draw:fill") == "none" {
			s.Fill = "none"
		}
		s.Line = props.Get("svg:stroke-color")
	}
	return s, ooxml.CheckShapes([]ooxml.SlideShape{s}) == nil
}

func odfFrameBox(node *ooxml.Node) ooxml.SlideBox {
	return ooxml.SlideBox{X: odfMillimetres(node.Get("svg:x")) / 280, Y: odfMillimetres(node.Get("svg:y")) / 157.5, W: odfMillimetres(node.Get("svg:width")) / 280, H: odfMillimetres(node.Get("svg:height")) / 157.5}
}

func (r *odfReader) slides(body *ooxml.Node) ([]Block, error) {
	var out []Block
	for _, page := range body.Elems("draw:page") {
		if len(out) >= 1000 {
			return nil, errors.New("too many slides")
		}
		slide := ooxml.SlideSpec{Layout: "content"}
		_, hint, gregal := strings.Cut(page.Get("draw:name"), " · Gregal ")
		if props := r.styles[page.Get("draw:style-name")].Child("style:drawing-page-properties"); props != nil {
			color := props.Get("draw:fill-color")
			if color != "" && color != "#FFFFFF" && ooxml.CheckBackground(&ooxml.SlideBackground{Color: color}) == nil {
				slide.Background = &ooxml.SlideBackground{Color: color}
			}
		}
		var bodyParts []string
		objects := map[string]bool{}
		for _, node := range page.Elems() {
			if node.Name == "presentation:notes" {
				text, e := r.paragraphs(node, false)
				if e != nil {
					return nil, e
				}
				slide.Notes = strings.TrimSpace(text)
				continue
			}
			if node.Get("presentation:placeholder") == "true" {
				continue
			}
			if img := node.First("draw:image"); img != nil && node.Get("draw:name") == "background" {
				if slide.Background == nil {
					slide.Background = &ooxml.SlideBackground{}
				}
				slide.Background.Image = r.picture(img)
				continue
			}
			if _, role, manual := ooxml.FrameRole(node.Get("draw:name")); role == "visual" && manual {
				slide.SetNamedBox(role, odfFrameBox(node))
			}
			if obj := node.Child("draw:object"); obj != nil && slide.Chart == nil && len(objects) < 12 {
				if sub, chart := r.chartPart(obj, objects); chart != nil {
					if slide.Chart = sub.slideChart(chart); slide.Chart != nil {
						continue
					}
				}
			}
			if img := node.First("draw:image"); img != nil && slide.Image == "" {
				slide.Image = r.picture(img)
			}
			if table := node.First("table:table"); table != nil {
				rows, e := r.textTable(table)
				if e != nil {
					return nil, e
				}
				slide.Table = rows
				continue
			}
			text, e := r.paragraphs(node, false)
			if e != nil {
				return nil, e
			}
			if shape, ok := r.slideDrawing(node, text); ok && len(slide.Shapes) < 50 {
				slide.Shapes = append(slide.Shapes, shape)
				continue
			}
			if strings.TrimSpace(text) == "" {
				continue
			}
			role := node.Get("presentation:class")
			if role == "" {
				role = node.Get("draw:name")
			}
			if layout, key, moved := ooxml.FrameRole(role); key != "" {
				role = key
				hint, gregal = layout, true
				if moved {
					slide.SetNamedBox(role, odfFrameBox(node))
				}
			}
			switch role {
			case "title":
				slide.Title = text
			case "subtitle":
				slide.Subtitle = text
			case "left_title":
				slide.LeftTitle = text
			case "right_title":
				slide.RightTitle = text
			case "left":
				slide.Left = text
			case "right":
				slide.Right = text
			case "number":
				slide.Number = text
			case "caption":
				slide.Caption = text
			default:
				if slide.Title == "" && len(bodyParts) == 0 && role != "body" {
					slide.Title = text
				} else {
					bodyParts = append(bodyParts, text)
				}
			}
		}
		slide.Body = strings.Join(bodyParts, "\n")
		if gregal {
			slide.RestoreBullets()
		}
		switch {
		case slide.Left != "" || slide.Right != "":
			slide.Layout = "two_columns"
		case slide.Number != "":
			slide.Layout = "big_number"
		case slide.Image != "":
			slide.Layout = "image"
		case slide.Subtitle != "" && slide.Body == "":
			slide.Layout = "title"
		}
		if gregal && ooxml.SlideLayout(hint) {
			switch hint {
			case "title", "section", "closing", "title_only", "comparison", "blank":
				slide.Layout = hint
			}
		}
		if !ooxml.SlideLayout(slide.Layout) {
			slide.Layout = "content"
		}
		if e := checkSlide(slide); e != nil {
			return nil, e
		}
		out = append(out, Block{Slide: &slide})
	}
	if len(out) == 0 {
		return nil, errors.New("no presentation slides")
	}
	return out, nil
}
