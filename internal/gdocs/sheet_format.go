package gdocs

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"gregal/internal/xlsxdoc"
)

// CellFormat is stored separately so a cell can be styled while empty and
// an agent writing a new value does not erase the person's formatting.
type CellFormat struct {
	Bold      bool   `json:"bold,omitempty"`
	Italic    bool   `json:"italic,omitempty"`
	Underline bool   `json:"underline,omitempty"`
	Border    bool   `json:"border,omitempty"`
	Color     string `json:"color,omitempty"`
	Fill      string `json:"fill,omitempty"`
	Align     string `json:"align,omitempty"`
	Number    string `json:"number,omitempty"`
}
type SheetChart struct {
	Type  string `json:"type"`
	Title string `json:"title,omitempty"`
	Range string `json:"range"`
}
type SheetPatch struct {
	Cells   map[string]string     `json:"cells,omitempty"`
	Formats map[string]CellFormat `json:"formats,omitempty"`
	Charts  *[]SheetChart         `json:"charts,omitempty"`
	Name    string                `json:"name,omitempty"`
	Widths  map[string]int        `json:"widths,omitempty"`
	Frozen  *bool                 `json:"frozen,omitempty"`
}

func (f CellFormat) valid() bool {
	for _, v := range []string{f.Color, f.Fill} {
		if v != "" && (len(v) != 7 || v[0] != '#' || !odfColour.MatchString(v[1:])) {
			return false
		}
	}
	switch f.Align {
	case "", "left", "center", "right":
	default:
		return false
	}
	switch f.Number {
	case "", "integer", "decimal", "currency", "percent", "date":
	default:
		return false
	}
	return true
}
func (c SheetChart) area() (int, int, int, int, error) {
	c0, r0, c1, r1, ok := dimension(c.Range)
	switch c.Type {
	case "bar", "column", "line", "pie":
	default:
		ok = false
	}
	if !ok || c0 < 1 || r0 < 1 || c1 > 16384 || r1 > 1048576 || c1 <= c0 || c1-c0 > 8 || r1 <= r0 || r1-r0 > 500 || utf8.RuneCountInString(c.Title) > 160 {
		return 0, 0, 0, 0, invalid{errors.New("a chart needs a header, labels, 1–8 data columns and 1–500 rows")}
	}
	return c0, r0, c1, r1, nil
}

func cellAddress(coord string) (string, error) {
	col, row, e := excelize.CellNameToCoordinates(strings.TrimSpace(coord))
	if e != nil {
		return "", invalid{fmt.Errorf("cell %q: name cells like B2", coord)}
	}
	value, e := excelize.CoordinatesToCellName(col, row)
	if e != nil {
		return "", invalid{e}
	}
	return value, nil
}

func (s *Store) EditSheet(id, block string, p SheetPatch, author string, base int) (Doc, error) {
	if len(p.Cells)+len(p.Formats)+len(p.Widths) == 0 && p.Name == "" && p.Charts == nil && p.Frozen == nil {
		return Doc{}, invalid{errors.New("empty worksheet edit")}
	}
	if len(p.Cells) > 2*maxSheetCells || len(p.Formats) > 2*maxSheetCells {
		return Doc{}, invalid{errors.New("too many worksheet changes")}
	}
	return s.change(id, func(d *Doc, version int, at time.Time) error {
		return applySheetPatch(d, block, p, author, base, version, at)
	})
}

func applySheetPatch(d *Doc, block string, p SheetPatch, author string, base, version int, at time.Time) error {
	if e := sameKind(d, KindSheet); e != nil {
		return e
	}
	i := find(d, block)
	if i < 0 {
		return ErrBlockNotFound
	}
	b := d.Blocks[i]
	if e := conflict(b, author, base); e != nil {
		return e
	}
	if len(p.Cells) > 0 {
		next := make(map[string]string, len(b.Cells))
		maps.Copy(next, b.Cells)
		for key, raw := range p.Cells {
			c, e := cellAddress(key)
			if e != nil {
				return e
			}
			if e = checkFormula(raw); e != nil {
				return invalid{fmt.Errorf("cell %s: %w", c, e)}
			}
			if strings.TrimSpace(raw) == "" {
				delete(next, c)
			} else {
				next[c] = raw
			}
		}
		if len(next) > maxSheetCells {
			return invalid{fmt.Errorf("a sheet holds at most %d cells", maxSheetCells)}
		}
		b.Cells = next
	}
	if len(p.Formats) > 0 {
		next := make(map[string]CellFormat, len(b.Formats))
		maps.Copy(next, b.Formats)
		for key, style := range p.Formats {
			c, e := cellAddress(key)
			if e != nil {
				return e
			}
			if !style.valid() {
				return invalid{fmt.Errorf("unsupported format for %s", c)}
			}
			if style == (CellFormat{}) {
				delete(next, c)
			} else {
				next[c] = style
			}
		}
		if len(next) > maxSheetCells {
			return invalid{errors.New("too many formatted cells")}
		}
		styles := map[CellFormat]bool{}
		for _, style := range next {
			styles[style] = true
		}
		if len(styles) > 1024 {
			return invalid{errors.New("too many distinct formats")}
		}
		b.Formats = next
	}
	if len(p.Widths) > 0 {
		next := map[string]int{}
		maps.Copy(next, b.Widths)
		for k, width := range p.Widths {
			col, e := excelize.ColumnNameToNumber(k)
			if e != nil || col < 1 || col > 16384 || width != 0 && (width < 52 || width > 480) {
				return invalid{errors.New("invalid column or width")}
			}
			key := strings.ToUpper(k)
			if width == 0 {
				delete(next, key)
			} else {
				next[key] = width
			}
		}
		b.Widths = next
	}
	if p.Frozen != nil {
		b.Frozen = *p.Frozen
	}
	if p.Charts != nil {
		if len(*p.Charts) > 12 {
			return invalid{errors.New("at most 12 charts per sheet")}
		}
		for _, chart := range *p.Charts {
			if _, _, _, _, e := chart.area(); e != nil {
				return e
			}
		}
		b.Charts = append([]SheetChart{}, (*p.Charts)...)
	}
	b.Author, b.Updated, b.Version = author, at, version
	d.Blocks[i] = b
	if p.Name != "" && strings.TrimSpace(p.Name) != b.Name {
		name := strings.TrimSpace(p.Name)
		if name == "" || len(name) > 128 {
			return invalid{errors.New("invalid sheet name")}
		}
		d.Blocks[i].Name = name
		for j := range d.Blocks {
			sh := &d.Blocks[j]
			var next map[string]string
			for c, expr := range sh.Cells {
				if !strings.HasPrefix(strings.TrimSpace(expr), "=") {
					continue
				}
				value := renameRef(expr, b.Name, name)
				if value != expr {
					if next == nil {
						next = maps.Clone(sh.Cells)
					}
					next[c] = value
				}
			}
			if next != nil {
				sh.Cells = next
				sh.Author, sh.Updated, sh.Version = author, at, version
			}
		}
	}
	return nil
}

var sheetRef = regexp.MustCompile(`"(?:[^"]|"")*"|('(?:[^']|'')+'|[\p{L}\d_.]+)!`)
var simpleSheetName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func renameRef(expr, old, name string) string {
	if !simpleSheetName.MatchString(name) {
		name = "'" + strings.ReplaceAll(name, "'", "''") + "'"
	}
	return sheetRef.ReplaceAllStringFunc(expr, func(token string) string {
		if token[0] == '"' {
			return token
		}
		ref := strings.TrimSuffix(token, "!")
		if ref[0] == '\'' {
			ref = strings.ReplaceAll(ref[1:len(ref)-1], "''", "'")
		}
		if strings.EqualFold(old, ref) {
			return name + "!"
		}
		return token
	})
}

func workbookStyle(style CellFormat) *excelize.Style {
	s := &excelize.Style{}
	if style.Bold || style.Italic || style.Underline || style.Color != "" {
		s.Font = &excelize.Font{Bold: style.Bold, Italic: style.Italic, Color: strings.TrimPrefix(style.Color, "#")}
		if style.Underline {
			s.Font.Underline = "single"
		}
	}
	if style.Fill != "" {
		s.Fill = excelize.Fill{Type: "pattern", Color: []string{strings.TrimPrefix(style.Fill, "#")}, Pattern: 1}
	}
	if style.Align != "" {
		s.Alignment = &excelize.Alignment{Horizontal: style.Align, Vertical: "center"}
	}
	if style.Border {
		for _, edge := range []string{"left", "right", "top", "bottom"} {
			s.Border = append(s.Border, excelize.Border{Type: edge, Color: "ADB8C6", Style: 1})
		}
	}
	s.NumFmt = map[string]int{"decimal": 4, "integer": 3, "percent": 10, "date": 14}[style.Number]
	if style.Number == "currency" {
		v := `#,##0.00" €"`
		s.CustomNumFmt = &v
	}
	return s
}

func formatWorksheet(f *excelize.File, b Block) error {
	styles := map[CellFormat]int{}
	for key, format := range b.Formats {
		if format.Number == "" && strings.HasSuffix(strings.TrimSpace(b.Cells[key]), "%") {
			format.Number = "percent"
		}
		id, ok := styles[format]
		if !ok {
			value, e := f.NewStyle(workbookStyle(format))
			if e != nil {
				return e
			}
			id = value
			styles[format] = id
		}
		if e := f.SetCellStyle(b.Name, key, key, id); e != nil {
			return e
		}
	}
	for col, pixels := range b.Widths {
		if e := f.SetColWidth(b.Name, col, col, float64(pixels)/7); e != nil {
			return e
		}
	}
	if b.Frozen {
		if e := f.SetPanes(b.Name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); e != nil {
			return e
		}
	}
	width, height := worksheetBounds(b)
	if err := worksheetPaper(f, b.Name, width, height, len(b.Charts)); err != nil {
		return err
	}
	for i, chart := range b.Charts {
		c0, r0, c1, r1, e := chart.area()
		if e != nil {
			return e
		}
		at := chartAnchor(width, height, i)
		if chart.Type == "pie" {
			c1 = c0 + 1
		}
		if e = xlsxdoc.AddRangeChart(f, b.Name, xlsxdoc.ChartSpec{Type: chart.Type, Title: chart.Title, Cell: at}, c0, r0, c1, r1); e != nil {
			return e
		}
	}
	return nil
}

// A chart's source range can be a small part of a larger table. Leave the
// entire used area visible, including formulas to the right of that range.
func worksheetBounds(b Block) (width, height int) {
	note := func(key string) {
		c, r, _ := excelize.CellNameToCoordinates(key)
		width, height = max(width, c), max(height, r)
	}
	for key := range b.Cells {
		note(key)
	}
	for key := range b.Formats {
		note(key)
	}
	return width, height
}

func chartAnchor(width, height, index int) string {
	col, row := width+2, 1
	if height <= 25 || col > 16370 {
		col, row = 1, min(height+2, 1048300)
	}
	at, _ := excelize.CoordinatesToCellName(col, row+index*19)
	return at
}

// Keep summaries one page wide, with as many pages vertically as necessary.
// Avoid shrinking unusually wide worksheets to unreadable type.
func worksheetPaper(f *excelize.File, name string, width, height, charts int) error {
	if width > 14 {
		return nil
	}
	orientation := "portrait"
	if width > 7 || (charts > 0 && height > 25) {
		orientation = "landscape"
	}
	one, zero, fit := 1, 0, true
	if err := f.SetPageLayout(name, &excelize.PageLayoutOptions{Orientation: &orientation, FitToWidth: &one, FitToHeight: &zero}); err != nil {
		return err
	}
	return f.SetSheetProps(name, &excelize.SheetPropsOptions{FitToPage: &fit})
}

func needsCalculation(before []Block, d Doc) bool {
	if d.Kind != KindSheet {
		return false
	}
	if len(before) != len(d.Blocks) {
		return true
	}
	for i, b := range d.Blocks {
		old := before[i]
		if old.Name != b.Name || old.ID != b.ID || !maps.Equal(old.Cells, b.Cells) {
			return true
		}
	}
	return false
}
