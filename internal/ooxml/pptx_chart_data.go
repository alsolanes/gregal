package ooxml

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	relWorkbook = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/package"
	ctWorkbook  = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// PowerPoint uses the cached values for display, but its Edit Data action
// needs an embedded workbook. A is the category, B onward are series. Write
// labels as literals even when a user or model supplies a leading '='.
func chartWorkbook(c ChartSpec) ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	last := colName(len(c.Series) + 1)
	if err := file.SetColWidth("Sheet1", "A", last, 22); err != nil {
		return nil, err
	}
	for i, cat := range c.Categories {
		if err := file.SetCellStr("Sheet1", "A"+strconv.Itoa(i+2), cat); err != nil {
			return nil, err
		}
	}
	for i, series := range c.Series {
		col := colName(i + 2)
		if err := file.SetCellStr("Sheet1", col+"1", series.Name); err != nil {
			return nil, err
		}
		for row, v := range series.Values {
			if math.IsInf(v, 0) || math.IsNaN(v) {
				return nil, fmt.Errorf("valor de gràfic invàlid a %s%d", col, row+2)
			}
			if err := file.SetCellFloat("Sheet1", col+strconv.Itoa(row+2), v, -1, 64); err != nil {
				return nil, err
			}
		}
	}
	raw, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return raw.Bytes(), nil
}

func (pk *Package) putChartBook(raw []byte) string {
	name := pk.NextPartName("ppt/embeddings", "ChartData", ".xlsx")
	pk.Put(name, raw)
	pk.SetOverride(name, ctWorkbook)
	return name
}

// A duplicate can keep styles and colors, but must have independent data.
// Preserve all relationship IDs so no edits to the chart XML are needed.
func (pk *Package) copyChartRels(src, dest string) {
	doc, err := pk.XML(RelsName(src))
	if err != nil {
		return
	}
	copy := doc.Clone()
	for _, rel := range copy.Root().Elems("Relationship") {
		if rel.Get("TargetMode") == "External" {
			continue
		}
		target := RelTarget(src, rel.Get("Target"))
		if rel.Get("Type") == relWorkbook && pk.ContentType(target) == ctWorkbook {
			if raw, ok := pk.Raw(target); ok {
				target = pk.putChartBook(append([]byte(nil), raw...))
			}
		}
		rel.Set("Target", RelPath(dest, target))
	}
	pk.PutXML(RelsName(dest), copy)
}

func (pk *Package) hasOtherRefs(target, skip string) bool {
	for _, name := range pk.Names() {
		if !strings.HasSuffix(name, ".rels") || name == RelsName(skip) {
			continue
		}
		src := relsSource(name)
		for _, rel := range pk.Rels(src) {
			if rel.Mode != "External" && RelTarget(src, rel.Target) == target {
				return true
			}
		}
	}
	return false
}

// An imported file may reuse one workbook in several slides.
func (pk *Package) dropChart(slide, part string) {
	if pk.hasOtherRefs(part, slide) {
		return
	}
	for _, book := range pk.ByType(part, relWorkbook) {
		if !strings.HasPrefix(book, "ppt/embeddings/") || pk.ContentType(book) != ctWorkbook || pk.hasOtherRefs(book, part) {
			continue
		}
		pk.Delete(book)
		pk.RemoveOverride(book)
	}
	pk.Delete(part)
	pk.Delete(RelsName(part))
	pk.RemoveOverride(part)
}
