package gdocs

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
)

// Walk only worksheet cells actually represented by a <c> record. This
// includes formulas without cached results and avoids scanning a huge,
// mostly empty rectangle just because its last used row is far away.
func readWorkbook(data []byte) ([]Block, error) {
	pk, e := ooxml.OpenBytes(data)
	if e != nil {
		return nil, invalid{e}
	}
	f, e := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: 192 << 20, UnzipXMLSizeLimit: 32 << 20})
	if e != nil {
		return nil, invalid{fmt.Errorf("not a valid Excel file: %v", e)}
	}
	defer func() { _ = f.Close() }()
	part := pk.MainPart()
	if part == "" {
		part = "xl/workbook.xml"
	}
	book, e := pk.XML(part)
	if e != nil {
		return nil, invalid{e}
	}
	var out []Block
	remaining := maxExcelSlots
	for _, sh := range localDescendants(book, "sheet") {
		if len(out) >= 100 {
			return nil, invalid{errors.New("too many worksheets")}
		}
		name := sh.Get("name")
		rid := sh.Get("r:id")
		if rid == "" {
			for _, a := range sh.Attrs {
				if strings.HasSuffix(a.Name, ":id") {
					rid = a.Value
					break
				}
			}
		}
		filename, rel, ok := pk.RelByID(part, rid)
		if !ok || filename == "" || !strings.HasSuffix(rel.Type, "/worksheet") {
			continue
		}
		raw, ok := pk.Raw(filename)
		if !ok {
			return nil, invalid{errors.New("missing worksheet")}
		}
		b, e := readWorksheet(f, name, raw, &remaining)
		if e != nil {
			return nil, invalid{fmt.Errorf("sheet %q: %w", name, e)}
		}
		b.Charts = readSheetCharts(pk, filename, name)
		out = append(out, b)
	}
	if len(out) == 0 {
		return nil, invalid{errors.New("the Excel file has no worksheets")}
	}
	return out, nil
}

func readWorksheet(f *excelize.File, name string, raw []byte, remaining *int) (Block, error) {
	b := Block{Name: name, Cells: map[string]string{}, Formats: map[string]CellFormat{}, Widths: map[string]int{}}
	// Inspect the indices before any call that materialises this sheet.
	var space sheetCapacity
	type entry struct {
		key, kind string
		col       int
	}
	var records []entry
	decoder := xml.NewDecoder(bytes.NewReader(raw))
	styles := map[int]CellFormat{}
	columns := map[int]bool{}
	count, depth := 0, 0
	inSheet := false
	row, column := 0, 0
	for {
		token, e := decoder.Token()
		if errors.Is(e, io.EOF) {
			break
		}
		if e != nil {
			return Block{}, e
		}
		if end, ok := token.(xml.EndElement); ok {
			depth--
			if end.Name.Local == "sheetData" {
				inSheet = false
			}
			continue
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		depth++
		if depth > 96 {
			return Block{}, errors.New("excessive XML nesting")
		}
		if start.Name.Local == "sheetData" {
			inSheet = true
		}
		if !inSheet {
			continue
		}
		if start.Name.Local == "row" {
			row++
			column = 0
			for _, a := range start.Attr {
				if a.Name.Local == "r" {
					if _, err := fmt.Sscan(a.Value, &row); err != nil {
						return Block{}, err
					}
				}
			}
			if e := space.note(0, row, ""); e != nil {
				return Block{}, e
			}
			continue
		}
		if start.Name.Local != "c" {
			continue
		}
		count++
		if count > 4*maxSheetCells {
			return Block{}, errors.New("too many cell records")
		}
		column++
		coord, kind := "", ""
		for _, attr := range start.Attr {
			switch attr.Name.Local {
			case "r":
				coord = attr.Value
			case "t":
				kind = attr.Value
			}
		}
		if coord == "" {
			coord, e = excelize.CoordinatesToCellName(column, row)
			if e != nil {
				return Block{}, e
			}
		}
		c, r, err := excelize.CellNameToCoordinates(coord)
		if err != nil {
			return Block{}, err
		}
		column = c
		coord, err = excelize.CoordinatesToCellName(c, r)
		if err != nil {
			return Block{}, err
		}
		if err = space.note(c, r, coord); err != nil {
			return Block{}, err
		}
		records = append(records, entry{coord, kind, c})
	}
	if e := space.take(remaining); e != nil {
		return Block{}, e
	}
	if panes, e := f.GetPanes(name); e == nil {
		b.Frozen = panes.Freeze && panes.YSplit >= 1
	}
	for _, record := range records {
		coord, kind, c := record.key, record.kind, record.col
		formula, err := f.GetCellFormula(name, coord)
		if err != nil {
			return Block{}, err
		}
		value := ""
		if strings.TrimSpace(formula) != "" {
			expr := "=" + strings.TrimPrefix(formula, "=")
			if checkFormula(expr) == nil {
				value = expr
			}
		}
		if value == "" {
			value, err = f.GetCellValue(name, coord, excelize.Options{RawCellValue: true})
			if err != nil {
				return Block{}, err
			}
			if kind == "s" || kind == "str" || kind == "inlineStr" || strings.HasPrefix(strings.TrimSpace(value), "=") {
				value = literalCell(value)
			}
			if kind == "b" {
				switch value {
				case "1":
					value = "TRUE"
				case "0":
					value = "FALSE"
				}
			}
		}
		if strings.TrimSpace(value) != "" {
			if len(b.Cells) >= maxSheetCells {
				return Block{}, fmt.Errorf("more than %d cells", maxSheetCells)
			}
			if len(value) > maxValue {
				value = strings.ToValidUTF8(value[:maxValue], "")
			}
			b.Cells[coord] = value
		}
		if id, e := f.GetCellStyle(name, coord); e == nil && id > 0 && len(b.Formats) < maxSheetCells {
			style, ok := styles[id]
			if !ok && len(styles) < 1024 {
				if rawStyle, e := f.GetStyle(id); e == nil {
					style = readCellFormat(rawStyle)
				}
				styles[id] = style
			}
			if style != (CellFormat{}) {
				b.Formats[coord] = style
			}
		}
		if !columns[c] && len(columns) < 1024 {
			columns[c] = true
			col, _ := excelize.ColumnNumberToName(c)
			if w, e := f.GetColWidth(name, col); e == nil && w >= 7.4 && w <= 69 && math.Abs(w-9.14) > .1 {
				b.Widths[col] = max(52, min(480, int(math.Round(w*7))))
			}
		}
	}
	return b, nil
}
func xlsxColor(v string) string {
	v = strings.TrimPrefix(v, "#")
	if len(v) == 8 {
		v = v[2:]
	}
	if odfColour.MatchString(v) {
		return "#" + strings.ToUpper(v)
	}
	return ""
}
func readCellFormat(s *excelize.Style) CellFormat {
	var out CellFormat
	if s == nil {
		return out
	}
	if s.Font != nil {
		out.Bold = s.Font.Bold
		out.Italic = s.Font.Italic
		out.Underline = s.Font.Underline != "" && s.Font.Underline != "none"
		if s.Font.ColorTheme == nil {
			out.Color = xlsxColor(s.Font.Color)
		}
	}
	if s.Alignment != nil {
		switch s.Alignment.Horizontal {
		case "left", "center", "right":
			out.Align = s.Alignment.Horizontal
		}
	}
	if len(s.Fill.Color) > 0 && s.Fill.Pattern == 1 {
		out.Fill = xlsxColor(s.Fill.Color[0])
	}
	for _, border := range s.Border {
		if border.Style > 0 {
			out.Border = true
			break
		}
	}
	switch s.NumFmt {
	case 1, 3:
		out.Number = "integer"
	case 2, 4:
		out.Number = "decimal"
	case 5, 6, 7, 8, 42, 44:
		out.Number = "currency"
	case 9, 10:
		out.Number = "percent"
	case 14, 15, 16, 17, 22:
		out.Number = "date"
	}
	if s.CustomNumFmt != nil {
		fmtCode := strings.ToLower(*s.CustomNumFmt)
		switch {
		case strings.Contains(fmtCode, "€"):
			out.Number = "currency"
		case strings.Contains(fmtCode, "%"):
			out.Number = "percent"
		case strings.Contains(fmtCode, "yy") && strings.Contains(fmtCode, "d"):
			out.Number = "date"
		}
	}
	return out
}

func localDescendants(root *ooxml.Node, name string) []*ooxml.Node {
	if root == nil {
		return nil
	}
	var matches []*ooxml.Node
	root.Walk(func(n *ooxml.Node) bool {
		if n.Name == name || strings.HasSuffix(n.Name, ":"+name) {
			matches = append(matches, n)
			return false
		}
		return true
	})
	return matches
}
func firstLocal(root *ooxml.Node, name string) *ooxml.Node {
	if m := localDescendants(root, name); len(m) > 0 {
		return m[0]
	}
	return nil
}

// Import a rectangular native chart only when it refers to this sheet.
// Neither chart strings nor external workbook references are evaluated.
func readSheetCharts(pk *ooxml.Package, part, name string) []SheetChart {
	var charts []SheetChart
	for _, rel := range pk.Rels(part) {
		if rel.Mode == "External" || !strings.HasSuffix(rel.Type, "/drawing") {
			continue
		}
		drawing := ooxml.RelTarget(part, rel.Target)
		for _, obj := range pk.Rels(drawing) {
			if len(charts) >= 12 {
				return charts
			}
			if obj.Mode == "External" || !strings.HasSuffix(obj.Type, "/chart") {
				continue
			}
			path := ooxml.RelTarget(drawing, obj.Target)
			if raw, _ := pk.Raw(path); len(raw) > 4<<20 {
				continue
			}
			root, e := pk.XML(path)
			if e != nil {
				continue
			}
			if chart, ok := readSheetChart(root, name); ok {
				charts = append(charts, chart)
			}
		}
	}
	return charts
}
func readSheetChart(root *ooxml.Node, name string) (SheetChart, bool) {
	var c SheetChart
	switch {
	case firstLocal(root, "lineChart") != nil:
		c.Type = "line"
	case firstLocal(root, "pieChart") != nil:
		c.Type = "pie"
	case firstLocal(root, "barChart") != nil:
		c.Type = "column"
		if dir := firstLocal(root, "barDir"); dir != nil && dir.Get("val") == "bar" {
			c.Type = "bar"
		}
	default:
		return c, false
	}
	if title := firstLocal(root, "title"); title != nil {
		for _, item := range localDescendants(title, "t") {
			c.Title += item.InnerText()
		}
	}
	area := func(n *ooxml.Node) (int, int, int, int, bool) {
		value := firstLocal(n, "f")
		if value == nil {
			return 0, 0, 0, 0, false
		}
		source, ref, ok := strings.Cut(value.InnerText(), "!")
		if !ok || !strings.EqualFold(name, strings.ReplaceAll(strings.Trim(source, "'"), "''", "'")) {
			return 0, 0, 0, 0, false
		}
		return dimension(strings.ReplaceAll(ref, "$", ""))
	}
	series := localDescendants(root, "ser")
	if len(series) == 0 || len(series) > 8 {
		return c, false
	}
	c0, r0, cc, r1, ok := area(firstLocal(series[0], "cat"))
	if !ok || c0 != cc || r0 <= 1 {
		return c, false
	}
	for i, ser := range series {
		a, b, d, e, ok := area(firstLocal(ser, "val"))
		if !ok || a != d || a != c0+i+1 || b != r0 || e != r1 {
			return c, false
		}
	}
	first, _ := excelize.CoordinatesToCellName(c0, r0-1)
	last, _ := excelize.CoordinatesToCellName(c0+len(series), r1)
	c.Range = first + ":" + last
	_, _, _, _, err := c.area()
	return c, err == nil
}
