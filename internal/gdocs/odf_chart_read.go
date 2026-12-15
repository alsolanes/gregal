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
		sub, chart := r.chartPart(obj, seen)
		if chart == nil {
			continue
		}
		if c, ok := sub.readChart(chart, name); ok {
			out = append(out, c)
		}
	}
	return out
}

// Read an embedded chart with its own style dictionary and the archive's
// shared expansion budget. Never resolve a URL or traverse the file system.
func (r *odfReader) chartPart(obj *ooxml.Node, seen map[string]bool) (*odfReader, *ooxml.Node) {
	raw := strings.TrimPrefix(obj.Get("xlink:href"), "./")
	part, e := url.PathUnescape(raw)
	if e != nil || part == "" || strings.HasPrefix(part, ".") || strings.ContainsAny(part, "/\\:\x00") || len(part) > 256 || seen[part] {
		return nil, nil
	}
	path := part + "/content.xml"
	entry := r.parts[path]
	if entry == nil || entry.UncompressedSize64 > 2<<20 || r.expanded+int(entry.UncompressedSize64) > maxODFInflated {
		return nil, nil
	}
	seen[part] = true
	sub := *r
	sub.styles = map[string]*ooxml.Node{}
	doc, e := sub.tree(path)
	r.expanded = sub.expanded
	if e != nil {
		return nil, nil
	}
	return &sub, doc.Path("office:body", "office:chart", "chart:chart")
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
	return r.readPlot(chart, sheet, false)
}

func (r *odfReader) plotKind(plot *ooxml.Node, class string, local bool) string {
	switch class {
	case "chart:bar":
		style := r.styles[plot.Get("chart:style-name")]
		if props := style.Child("style:chart-properties"); props != nil && props.Get("chart:vertical") == "true" {
			return "bar"
		}
		return "column"
	case "chart:line":
		return "line"
	case "chart:circle":
		return "pie"
	case "chart:ring":
		if local {
			return "pie"
		}
	}
	return ""
}

func plotSeries(s *ooxml.Node, sheet, kind string, x, y, yy int) bool {
	class := s.Get("chart:class")
	if class != "" && class != kind && (kind != "chart:ring" || class != "chart:circle") {
		return false
	}
	v, lo, hi, valid := chartCells(s.Get("chart:values-cell-range-address"), sheet)
	if !valid || lo != y || hi != yy || v != x {
		return false
	}
	col, a, b, valid := chartCells(s.Get("chart:label-cell-address"), sheet)
	return valid && col == x && a == b && a == y-1
}

func (r *odfReader) readPlot(chart *ooxml.Node, sheet string, local bool) (c SheetChart, ok bool) {
	plot := chart.Child("chart:plot-area")
	if plot == nil {
		return
	}
	class := chart.Get("chart:class")
	c.Type = r.plotKind(plot, class, local)
	if c.Type == "" {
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
		if !plotSeries(s, sheet, class, x+1+i, y, yy) {
			return
		}
	}
	start, _ := excelize.CoordinatesToCellName(x, y-1)
	end, _ := excelize.CoordinatesToCellName(x+len(series), yy)
	c.Range = start + ":" + end
	_, _, _, _, e := c.area()
	if chart.Get("chart:class") == "chart:ring" {
		c.Type = "doughnut"
	}
	return c, e == nil
}
