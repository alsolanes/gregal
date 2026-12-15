package gdocs

import (
	"errors"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Each Calc chart is a subdocument. Its series and labels point to the
// parent sheet so Calc recalculates the graph after a cell is edited.
const chartMime = "application/vnd.oasis.opendocument.chart"

func localChartRef(col string, top, bottom int) string {
	a := fmt.Sprintf("local-table.$%s$%d", col, top)
	if top != bottom {
		a += fmt.Sprintf(":.$%s$%d", col, bottom)
	}
	return a
}

func (w *odfWriter) sheetCharts(s Block, height, width int) error {
	if len(s.Charts) == 0 {
		return nil
	}
	if len(s.Charts) > 12 {
		return errors.New("too many worksheet charts")
	}
	x, y := 0.1, 0.2
	// Keep small summaries and charts together on paper. Put graphs for long
	// datasets beside the table so they are visible from the first row.
	if height <= 18 {
		y += 0.63 * float64(height+1)
	} else {
		x += float64(width) * 3
		for _, px := range s.Widths {
			x += float64(px)*2.54/96 - 3
		}
	}
	across := 1
	ww, hh := 15.3, 8.35
	if len(s.Charts) > 2 {
		across = 2
		ww, hh = 7.9, 6.65
	}
	w.body.WriteString(`<table:shapes>`)
	for i, c := range s.Charts {
		data, list, e := odfChart(s.Name, c, ww, hh)
		if e != nil {
			return e
		}
		id, e := w.chartAsset(data)
		if e != nil {
			return e
		}
		fmt.Fprintf(&w.body, `<draw:frame draw:z-index="%d" draw:name="%s" svg:width="%.3fcm" svg:height="%.3fcm" svg:x="%.3fcm" svg:y="%.3fcm"><draw:object draw:notify-on-update-of-ranges="%s" xlink:href="./%s" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame>`, i, id, ww, hh, x+float64(i%across)*(ww+0.32), y+float64(i/across)*(hh+0.4), xmlSafe(list), id)
	}
	w.body.WriteString(`</table:shapes>`)
	return nil
}

func (w *odfWriter) chartAsset(data []byte) (string, error) {
	if len(data) > 2<<20 || w.bytes+len(data) > 48<<20 || len(w.files) >= 2996 {
		return "", errors.New("too much embedded chart data")
	}
	w.charts++
	id := fmt.Sprintf("Chart%d", w.charts)
	w.files = append(w.files, odfAsset{name: id + "/", mime: chartMime}, odfAsset{name: id + "/content.xml", mime: "text/xml", data: data})
	w.bytes += len(data)
	return id, nil
}

func odfChart(sheet string, c SheetChart, width, height float64) ([]byte, string, error) {
	return chartDocument(sheet, c, width, height, "")
}

// A presentation chart has an internal table, unlike a linked Calc chart.
// Ring charts in Impress use a circle series with a ring chart class.
func chartDocument(sheet string, c SheetChart, width, height float64, table string) ([]byte, string, error) {
	root, source := "", ".."
	if table != "" {
		source = "."
		if c.Type == "doughnut" {
			root, c.Type = "ring", "pie"
		}
	}
	x1, y1, x2, y2, e := c.area()
	if e != nil {
		return nil, "", e
	}
	class := map[string]string{"column": "bar", "bar": "bar", "line": "line", "pie": "circle"}[c.Type]
	if root == "" {
		root = class
	}
	if c.Type == "pie" {
		x2 = x1 + 1
	}
	var xml strings.Builder
	xml.WriteString(odfXML + `<office:document-content` + odfNS + `><office:automatic-styles>`)
	xml.WriteString(`<style:style style:name="title" style:family="chart"><style:text-properties fo:font-size="12pt" fo:font-weight="bold" fo:color="#17394B"/></style:style>`)
	xml.WriteString(`<style:style style:name="label" style:family="chart"><style:chart-properties chart:display-label="true"/><style:graphic-properties draw:stroke="none" draw:fill="none"/><style:text-properties fo:font-size="8pt" fo:color="#3C5360"/></style:style><style:style style:name="paper" style:family="chart"><style:graphic-properties draw:stroke="none" draw:fill="solid" draw:fill-color="#FFFFFF"/></style:style>`)
	xml.WriteString(`<style:style style:name="grid" style:family="chart"><style:graphic-properties draw:stroke="solid" svg:stroke-color="#E1E9EB" svg:stroke-width="0.015cm"/></style:style>`)
	xml.WriteString(`<style:style style:name="plot" style:family="chart"><style:chart-properties chart:auto-position="true" chart:auto-size="true"`)
	if c.Type == "bar" {
		xml.WriteString(` chart:vertical="true"`)
	}
	xml.WriteString(`/></style:style>`)
	palette := []string{"#087872", "#E27A41", "#4D6BAF", "#D5A334", "#765293", "#3595AE", "#558351", "#C65668"}
	for i, color := range palette {
		props := `<style:graphic-properties draw:stroke="none" draw:fill="solid" draw:fill-color="` + color + `"/>`
		if c.Type == "line" {
			props = `<style:chart-properties chart:symbol-type="automatic"/><style:graphic-properties draw:stroke="solid" svg:stroke-width="0.065cm" svg:stroke-color="` + color + `" draw:fill-color="` + color + `"/>`
		}
		fmt.Fprintf(&xml, `<style:style style:name="s%d" style:family="chart">%s</style:style>`, i, props)
	}
	fmt.Fprintf(&xml, `</office:automatic-styles><office:body><office:chart><chart:chart svg:width="%.3fcm" svg:height="%.3fcm" xlink:href="%s" xlink:type="simple" chart:style-name="paper" chart:class="chart:%s">`, width, height, source, root)
	if c.Title != "" {
		xml.WriteString(`<chart:title chart:style-name="title"><text:p>` + odfText(c.Title) + `</text:p></chart:title>`)
	}
	xml.WriteString(`<chart:legend chart:legend-position="bottom" chart:legend-align="center" chart:style-name="label"/><chart:plot-area chart:style-name="plot">`)
	var update []string
	prefix := "'" + strings.ReplaceAll(sheet, "'", "''") + "'."
	ref := func(x, top, bottom int) string {
		col, _ := excelize.ColumnNumberToName(x)
		if table != "" {
			return localChartRef(col, top, bottom)
		}
		a := fmt.Sprintf("%s%s%d", prefix, col, top)
		b := fmt.Sprintf("%s%s%d", prefix, col, bottom)
		update = append(update, a+":"+b)
		if top == bottom {
			return xmlSafe(a)
		}
		return xmlSafe(a + ":" + b)
	}
	fmt.Fprintf(&xml, `<chart:axis chart:dimension="x" chart:name="primary-x" chart:style-name="label"><chart:categories table:cell-range-address="%s"/></chart:axis>`, ref(x1, y1+1, y2))
	xml.WriteString(`<chart:axis chart:dimension="y" chart:name="primary-y" chart:style-name="label"><chart:grid chart:class="major" chart:style-name="grid"/></chart:axis>`)
	for x := x1 + 1; x <= x2; x++ {
		fmt.Fprintf(&xml, `<chart:series chart:style-name="s%d" chart:class="chart:%s" chart:label-cell-address="%s" chart:values-cell-range-address="%s">`, x-x1-1, class, ref(x, y1, y1), ref(x, y1+1, y2))
		if c.Type == "pie" {
			for i := 0; i < y2-y1; i++ {
				fmt.Fprintf(&xml, `<chart:data-point chart:style-name="s%d"/>`, i%len(palette))
			}
		} else {
			fmt.Fprintf(&xml, `<chart:data-point chart:repeated="%d"/>`, y2-y1)
		}
		xml.WriteString(`</chart:series>`)
	}
	xml.WriteString(`<chart:wall chart:style-name="paper"/></chart:plot-area>` + table + `</chart:chart></office:chart></office:body></office:document-content>`)
	return []byte(xml.String()), strings.Join(update, " "), nil
}
