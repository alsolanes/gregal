package gdocs

import (
	"fmt"
	"strings"
)

// ODS stores Calc view state separately from data and print settings.
// https://wiki.oasis-open.org/office/Spreadsheet_View_Data
func (w *odfWriter) worksheetViews(sheets []Block) {
	var rows strings.Builder
	for _, s := range sheets {
		if !s.Frozen {
			continue
		}
		fmt.Fprintf(&rows, `<config:config-item-map-entry config:name="%s">`, xmlSafe(s.Name))
		for _, v := range [][3]string{
			{"VerticalSplitMode", "short", "2"}, {"VerticalSplitPosition", "int", "1"},
			{"PositionBottom", "int", "1"}, {"ActiveSplitRange", "short", "2"},
		} {
			fmt.Fprintf(&rows, `<config:config-item config:name="%s" config:type="%s">%s</config:config-item>`, v[0], v[1], v[2])
		}
		rows.WriteString("</config:config-item-map-entry>")
	}
	if rows.Len() == 0 {
		return
	}
	data := odfXML + `<office:document-settings xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
 xmlns:config="urn:oasis:names:tc:opendocument:xmlns:config:1.0" xmlns:ooo="http://openoffice.org/2004/office" office:version="1.3">
 <office:settings><config:config-item-set config:name="ooo:view-settings">
 <config:config-item-map-indexed config:name="Views"><config:config-item-map-entry>
 <config:config-item config:name="ViewId" config:type="string">view1</config:config-item>
 <config:config-item-map-named config:name="Tables">` + rows.String() + `</config:config-item-map-named>
 </config:config-item-map-entry></config:config-item-map-indexed>
 </config:config-item-set></office:settings></office:document-settings>`
	w.files = append(w.files, odfAsset{name: "settings.xml", mime: "text/xml", data: []byte(data)})
}

// Ignore missing, oversized or nonstandard view preferences. They are never
// required for parsing a workbook or deciding what formulas to evaluate.
func (r *odfReader) restoreWorksheetViews(sheets []Block) {
	file := r.parts["settings.xml"]
	if file == nil || file.UncompressedSize64 > 2<<20 {
		return
	}
	root, err := r.tree("settings.xml")
	if err != nil {
		return
	}
	byName := make(map[string]int, len(sheets))
	for i, s := range sheets {
		byName[s.Name] = i
	}
	for _, tables := range root.Find("config:config-item-map-named") {
		if tables.Get("config:name") != "Tables" {
			continue
		}
		for _, entry := range tables.Elems("config:config-item-map-entry") {
			i, ok := byName[entry.Get("config:name")]
			if !ok {
				continue
			}
			var fixed, first bool
			for _, item := range entry.Elems("config:config-item") {
				switch item.Get("config:name") {
				case "VerticalSplitMode":
					fixed = strings.TrimSpace(item.InnerText()) == "2"
				case "VerticalSplitPosition":
					first = strings.TrimSpace(item.InnerText()) == "1"
				}
			}
			sheets[i].Frozen = fixed && first
		}
		return
	}
}
