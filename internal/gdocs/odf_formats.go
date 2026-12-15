package gdocs

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
	"gregal/internal/xlsxdoc"
)

const odfNumbers = `<number:number-style style:name="Ninteger"><number:number number:decimal-places="0" number:min-integer-digits="1" number:grouping="true"/></number:number-style>
<number:number-style style:name="Ndecimal"><number:number number:decimal-places="2" number:min-decimal-places="2" number:min-integer-digits="1" number:grouping="true"/></number:number-style>
<number:currency-style style:name="Ncurrency"><number:number number:decimal-places="2" number:min-decimal-places="2" number:min-integer-digits="1" number:grouping="true"/><number:text> </number:text><number:currency-symbol>€</number:currency-symbol></number:currency-style>
<number:percentage-style style:name="Npercent"><number:number number:decimal-places="2" number:min-integer-digits="1"/><number:text>%</number:text></number:percentage-style>
<number:date-style style:name="Ndate"><number:day number:style="long"/><number:text>/</number:text><number:month number:style="long"/><number:text>/</number:text><number:year number:style="long"/></number:date-style>`

func (w *odfWriter) cellStyle(style CellFormat) string {
	if style == (CellFormat{}) || !style.valid() {
		return ""
	}
	var td, p, span, number string
	if style.Number != "" {
		number = ` style:data-style-name="N` + style.Number + `"`
	}
	if style.Fill != "" {
		td += ` fo:background-color="` + style.Fill + `"`
	}
	if style.Border {
		td += ` fo:border="0.5pt solid #adb8c6"`
	}
	if style.Align != "" {
		p += ` fo:text-align="` + style.Align + `"`
	}
	if style.Color != "" {
		span += ` fo:color="` + style.Color + `"`
	}
	if style.Bold {
		span += ` fo:font-weight="bold"`
	}
	if style.Italic {
		span += ` fo:font-style="italic"`
	}
	if style.Underline {
		span += ` style:text-underline-style="solid"`
	}
	props := `<style:table-cell-properties` + td + `/><style:paragraph-properties` + p + `/><style:text-properties` + span + `/>`
	key := "grid:" + number + props
	id := w.styles[key]
	if id == "" {
		id = "Cell" + strconv.Itoa(len(w.styles)+1)
		w.styles[key] = id
		fmt.Fprintf(&w.auto, `<style:style style:name="%s" style:family="table-cell"%s>%s</style:style>`, id, number, props)
	}
	return ` table:style-name="` + id + `"`
}

func (w *odfWriter) sheetColumns(width int, widths map[string]int) {
	for i := 1; i <= width; {
		name, _ := excelize.ColumnNumberToName(i)
		pixels := widths[name]
		count := 1
		for i+count <= width {
			next, _ := excelize.ColumnNumberToName(i + count)
			if widths[next] != pixels {
				break
			}
			count++
		}
		size := 3.0
		if pixels > 0 {
			size = float64(pixels) * 2.54 / 96
		}
		id := w.style("table-column", fmt.Sprintf(`<style:table-column-properties style:column-width="%.3fcm"/>`, size))
		fmt.Fprintf(&w.body, `<table:table-column table:style-name="%s" table:number-columns-repeated="%d"/>`, id, count)
		i += count
	}
}

func odfValue(s string, literal bool, format CellFormat) string {
	if !literal {
		if n, pct, ok := xlsxdoc.Number(s); ok && !math.IsInf(n, 0) && !math.IsNaN(n) {
			value := strconv.FormatFloat(n, 'g', -1, 64)
			if format.Number == "date" && n > 0 && n < 2958466 {
				if date, e := excelize.ExcelDateToTime(n, false); e == nil {
					return ` office:value-type="date" office:date-value="` + date.Format(time.DateOnly) + `"`
				}
			}
			if format.Number == "currency" {
				return ` office:value-type="currency" office:currency="EUR" office:value="` + value + `"`
			}
			if pct || format.Number == "percent" {
				return ` office:value-type="percentage" office:value="` + value + `"`
			}
			return ` office:value-type="float" office:value="` + value + `"`
		}
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "true", "cert":
			return ` office:value-type="boolean" office:boolean-value="true"`
		case "false", "fals":
			return ` office:value-type="boolean" office:boolean-value="false"`
		}
	}
	return ` office:value-type="string"`
}

func (r *odfReader) cellStyle(n *ooxml.Node) CellFormat {
	var out CellFormat
	key := n.Get("table:style-name")
	if st := r.styles[key]; st != nil {
		txt := r.inlineStyle(ooxml.Inline{}, key)
		out.Bold, out.Italic, out.Underline = txt.Bold, txt.Italic, txt.Underline
		if txt.Color != "" {
			out.Color = "#" + txt.Color
		}
		if props := st.Child("style:table-cell-properties"); props != nil {
			out.Fill = xlsxColor(props.Get("fo:background-color"))
			if b := props.Get("fo:border"); b != "" && b != "none" {
				out.Border = true
			}
		}
		if p := st.Child("style:paragraph-properties"); p != nil {
			switch p.Get("fo:text-align") {
			case "center":
				out.Align = "center"
			case "right", "end":
				out.Align = "right"
			case "left", "start":
				out.Align = "left"
			}
		}
		if num := r.styles[st.Get("style:data-style-name")]; num != nil {
			switch num.Name {
			case "number:percentage-style":
				out.Number = "percent"
			case "number:date-style":
				out.Number = "date"
			case "number:currency-style":
				out.Number = "currency"
			case "number:number-style":
				if digits := num.First("number:number"); digits != nil {
					switch digits.Get("number:decimal-places") {
					case "0":
						out.Number = "integer"
					case "2":
						out.Number = "decimal"
					}
				}
			}
		}
	}
	switch n.Get("office:value-type") {
	case "percentage":
		out.Number = "percent"
	case "currency":
		if n.Get("office:currency") == "EUR" {
			out.Number = "currency"
		}
	case "date":
		out.Number = "date"
	}
	return out
}

// Column widths in ODS are physical lengths. Map them back to the same
// 96-dpi grid used by sheetColumns and skip document-wide defaults.
func (r *odfReader) sheetWidths(table *ooxml.Node) map[string]int {
	widths := map[string]int{}
	start := 1
	for _, col := range table.Elems("table:table-column") {
		count, e := odfCount(col, "table:number-columns-repeated", 16384)
		if e != nil || start+count > 16385 {
			break
		}
		end := start + count
		style := r.styles[col.Get("table:style-name")]
		if props := style.Child("style:table-column-properties"); props != nil && count <= 1024 {
			mm := odfMillimetres(props.Get("style:column-width"))
			if mm > 0 && math.Abs(mm-30) > 0.001 {
				px := max(52, min(480, int(math.Round(mm*96/25.4))))
				for i := start; i < end; i++ {
					key, _ := excelize.ColumnNumberToName(i)
					widths[key] = px
				}
			}
		}
		start = end
	}
	return widths
}
