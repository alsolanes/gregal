package gdocs

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
	"gregal/internal/ooxml"
)

// Impress stores the editable data in the chart itself. Keep every value
// as a number, including zeros, and use plain string cells for the labels.
func localChartTable(c *ooxml.ChartSpec) (string, error) {
	var out strings.Builder
	fmt.Fprintf(&out, `<table:table table:name="local-table"><table:table-header-columns><table:table-column/></table:table-header-columns><table:table-columns><table:table-column table:number-columns-repeated="%d"/></table:table-columns><table:table-header-rows><table:table-row><table:table-cell><text:p/></table:table-cell>`, len(c.Series))
	label := func(s string) {
		out.WriteString(`<table:table-cell office:value-type="string"><text:p>` + odfText(s) + `</text:p></table:table-cell>`)
	}
	for _, series := range c.Series {
		label(series.Name)
	}
	out.WriteString(`</table:table-row></table:table-header-rows><table:table-rows>`)
	for i, name := range c.Categories {
		out.WriteString(`<table:table-row>`)
		label(name)
		for _, series := range c.Series {
			v := series.Values[i]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return "", errors.New("invalid slide chart number")
			}
			n := strconv.FormatFloat(v, 'g', -1, 64)
			fmt.Fprintf(&out, `<table:table-cell office:value-type="float" office:value="%s"><text:p>%s</text:p></table:table-cell>`, n, n)
		}
		out.WriteString(`</table:table-row>`)
	}
	out.WriteString(`</table:table-rows></table:table>`)
	return out.String(), nil
}

// Fall back to an editable data table for plots outside the supported
// rectangular limits, preserving all series instead of truncating the data.
func (w *odfWriter) deckChart(c *ooxml.ChartSpec, box ooxml.SlideBox, role string) (bool, error) {
	if err := ooxml.CheckChart(*c); err != nil {
		return false, err
	}
	end, err := excelize.CoordinatesToCellName(1+len(c.Series), 1+len(c.Categories))
	if err != nil {
		return false, err
	}
	plot := SheetChart{Title: c.Title, Range: "A1:" + end, Type: c.Type}
	if plot.Type == "doughnut" {
		plot.Type = "pie"
	}
	if _, _, _, _, err = plot.area(); err != nil || plot.Type == "pie" && len(c.Series) > 1 {
		return false, nil
	}
	plot.Type = c.Type
	table, err := localChartTable(c)
	if err != nil {
		return false, err
	}
	data, _, err := chartDocument("local-table", plot, box.W*28, box.H*15.75, table)
	if err != nil {
		return false, err
	}
	id, err := w.chartAsset(data)
	if err != nil {
		return false, err
	}
	fmt.Fprintf(&w.body, `<draw:frame draw:name="%s" %s><draw:object xlink:href="./%s" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame>`, xmlSafe(role), boxAttrs(box), id)
	return true, nil
}

func (r *odfReader) chartValue(n *ooxml.Node) (string, error) {
	if n.Has("table:formula") {
		return "", errors.New("unsupported chart formula")
	}
	if n.Has("office:value") {
		return n.Get("office:value"), nil
	}
	if n.Has("office:string-value") {
		return n.Get("office:string-value"), nil
	}
	return r.paragraphs(n, false)
}

func chartNumber(value string) (float64, error) {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, errors.New("invalid chart value")
	}
	return n, nil
}

func (r *odfReader) slideChart(chart *ooxml.Node) *ooxml.ChartSpec {
	if href := chart.Get("xlink:href"); href != "" && href != "." {
		return nil
	}
	table := chart.Child("table:table")
	if table == nil || table.Get("table:name") == "" || len(chart.Elems("table:table")) != 1 {
		return nil
	}
	plot, ok := r.readPlot(chart, table.Get("table:name"), true)
	if !ok {
		return nil
	}
	return r.localData(table, plot)
}

func (r *odfReader) localData(table *ooxml.Node, plot SheetChart) *ooxml.ChartSpec {
	x, y, xx, yy, ok := dimension(plot.Range)
	if !ok {
		return nil
	}
	c := &ooxml.ChartSpec{Type: plot.Type, Title: plot.Title, Categories: make([]string, yy-y), Series: make([]ooxml.ChartSeries, xx-x)}
	for i := range c.Series {
		c.Series[i].Values = make(ooxml.FlexNumbers, yy-y)
	}
	count := 0
	err := r.grid(table, false, r.chartValue, func(col, row int, v string, _ *ooxml.Node) error {
		if col < x || col > xx || row < y || row > yy {
			return nil
		}
		switch {
		case row == y && col == x:
		case row == y:
			c.Series[col-x-1].Name = v
		case col == x:
			c.Categories[row-y-1] = v
		default:
			n, err := chartNumber(v)
			if err != nil {
				return err
			}
			c.Series[col-x-1].Values[row-y-1] = n
			count++
		}
		return nil
	})
	// Missing numeric cells are gaps, not zeros. Leave such a plot to the
	// fallback preview in the source file when it cannot be represented.
	if err != nil || count != (xx-x)*(yy-y) {
		return nil
	}
	return c
}
