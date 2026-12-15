package gdocs

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"
	"gregal/internal/ooxml"
)

// A chart can be anchored to the sheet or to a cell. Only inline ZIP
// members are eligible. External links and unrelated embedded objects
// (including OLE) are never opened.
func (r *odfReader) sheetCharts(table *ooxml.Node, name string) []SheetChart {
	var out []SheetChart
	seen := map[string]bool{}
	for _, obj := range table.Find("draw:object") {
		if len(seen) >= 12 {
			break
		}
		raw := strings.TrimPrefix(obj.Get("xlink:href"), "./")
		part, e := url.PathUnescape(raw)
		if e != nil || part == "" || strings.HasPrefix(part, ".") || strings.ContainsAny(part, "/\\:\x00") || len(part) > 256 || seen[part] {
			continue
		}
		path := part + "/content.xml"
		entry := r.parts[path]
		if entry == nil || entry.UncompressedSize64 > 2<<20 {
			continue
		}
		seen[part] = true
		// Embedded objects have their own style dictionaries, but share the
		// workbook's decompressed byte limit.
		sub := *r
		sub.styles = map[string]*ooxml.Node{}
		doc, e := sub.tree(path)
		r.expanded = sub.expanded
		if e != nil {
			continue
		}
		chart := doc.Path("office:body", "office:chart", "chart:chart")
		if chart == nil {
			continue
		}
		if c, ok := sub.readChart(chart, name); ok {
			out = append(out, c)
		}
	}
	return out
}

var odfCellRef = regexp.MustCompile(`^\$?([A-Za-z]{1,3})\$?([1-9][0-9]{0,6})$`)

// ODF uses a dot before a coordinate and quotes sheet names with doubled
// apostrophes. A series bound to another sheet cannot be represented by
// this editor's single rectangular local range, so do not rebind it.
func chartCells(address, sheet string) (x, y, yy int, ok bool) {
	if len(address) > 1024 {
		return
	}
	parse := func(s string, second bool) (int, int, bool) {
		s = strings.TrimPrefix(s, "$")
		if i := strings.LastIndexByte(s, '.'); i >= 0 {
			tab := s[:i]
			if tab != sheet && tab != "'"+strings.ReplaceAll(sheet, "'", "''")+"'" && (!second || tab != "") {
				return 0, 0, false
			}
			s = s[i+1:]
		} else if !second {
			return 0, 0, false
		}
		match := odfCellRef.FindStringSubmatch(s)
		if match == nil {
			return 0, 0, false
		}
		col, row, e := excelize.CellNameToCoordinates(match[1] + match[2])
		return col, row, e == nil && col <= 16384 && row <= 1048576
	}
	a, b, pair := strings.Cut(address, ":")
	x, y, ok = parse(a, false)
	if !ok {
		return
	}
	yy = y
	if pair {
		var col int
		col, yy, ok = parse(b, true)
		ok = ok && col == x && yy >= y
	}
	return
}

func (r *odfReader) readChart(chart *ooxml.Node, sheet string) (c SheetChart, ok bool) {
	plot := chart.Child("chart:plot-area")
	if plot == nil {
		return
	}
	switch chart.Get("chart:class") {
	case "chart:bar":
		c.Type = "column"
		if st := r.styles[plot.Get("chart:style-name")]; st != nil {
			if p := st.Child("style:chart-properties"); p != nil && p.Get("chart:vertical") == "true" {
				c.Type = "bar"
			}
		}
	case "chart:line":
		c.Type = "line"
	case "chart:circle":
		c.Type = "pie"
	default:
		return
	}
	if title := chart.Child("chart:title"); title != nil {
		c.Title = strings.TrimSpace(title.InnerText())
	}
	labels := plot.First("chart:categories")
	if labels == nil {
		return
	}
	x, y, yy, found := chartCells(labels.Get("table:cell-range-address"), sheet)
	if !found || y < 2 || yy-y >= 500 {
		return
	}
	series := plot.Elems("chart:series")
	if len(series) == 0 || len(series) > 8 || c.Type == "pie" && len(series) != 1 {
		return
	}
	for i, s := range series {
		if class := s.Get("chart:class"); class != "" && class != chart.Get("chart:class") {
			return
		}
		v, lo, hi, valid := chartCells(s.Get("chart:values-cell-range-address"), sheet)
		if !valid || lo != y || hi != yy || v != x+1+i {
			return
		}
		col, a, b, valid := chartCells(s.Get("chart:label-cell-address"), sheet)
		if !valid || col != v || a != b || a != y-1 {
			return
		}
	}
	start, _ := excelize.CoordinatesToCellName(x, y-1)
	end, _ := excelize.CoordinatesToCellName(x+len(series), yy)
	c.Range = start + ":" + end
	_, _, _, _, e := c.area()
	return c, e == nil
}
