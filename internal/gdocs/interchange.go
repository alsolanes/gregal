package gdocs

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
)

var portableTypes = map[string]struct{ kind, mime string }{
	"odt": {KindDoc, "application/vnd.oasis.opendocument.text"},
	"ods": {KindSheet, "application/vnd.oasis.opendocument.spreadsheet"},
	"odp": {KindDeck, "application/vnd.oasis.opendocument.presentation"},
	"md":  {KindDoc, "text/markdown; charset=utf-8"},
	"txt": {KindDoc, "text/plain; charset=utf-8"},
	"csv": {KindSheet, "text/csv; charset=utf-8"},
	"tsv": {KindSheet, "text/tab-separated-values; charset=utf-8"},
}

func (s *Store) importPortable(id, format, title, author string, data []byte, image ooxml.ImageFunc) (Doc, error) {
	typ := portableTypes[format]
	var items []Block
	var md string
	var paper *ooxml.PageSetup
	var err error
	switch format {
	case "odt", "ods", "odp":
		items, md, err = readOpenDocument(format, data, image, &paper)
	default:
		data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
		if len(data) > 8<<20 || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return Doc{}, invalid{errors.New("use UTF-8 text up to 8 MiB")}
		}
		if typ.kind == KindDoc {
			md = strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\r", "\n")
			if format == "txt" {
				md = ooxml.LiteralMarkdown(md)
			}
		} else {
			items, err = parseDelimited(data, format)
		}
	}
	if err != nil {
		return Doc{}, invalid{err}
	}
	if len(md) > 8<<20 || strings.Count(md, "\n\n") > 20000 {
		return Doc{}, invalid{errors.New("document too large")}
	}
	return s.createWithID(id, title, typ.kind, "", paper, func(at time.Time) []Block {
		if typ.kind == KindDoc {
			return blocks(md, author, 1, at)
		}
		for i := range items {
			b := &items[i]
			b.ID, b.Version, b.Since, b.Author, b.Updated = newID(8), 1, 1, author, at
		}
		return items
	})
}

// Plain files have no formula type. Preserve leading zeros and formula-like
// input as text. Use native spreadsheets for formulas and editable formats.
func literalCell(s string) string {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "=") || strings.HasPrefix(t, "'") || len(t) > 1 && t[0] == '0' && t[1] >= '0' && t[1] <= '9' {
		return "'" + s
	}
	return s
}

func parseDelimited(data []byte, format string) ([]Block, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.ReuseRecord = true
	if format == "tsv" {
		r.Comma = '\t'
	} else {
		line, _, _ := bytes.Cut(data, []byte("\n"))
		// Count delimiters outside quoted fields, including European CSV.
		counts := map[byte]int{}
		quoted := false
		for _, c := range line {
			if c == '"' {
				quoted = !quoted
			}
			if !quoted {
				counts[c]++
			}
		}
		if counts[';'] > counts[','] {
			r.Comma = ';'
		}
	}
	b := Block{Name: "Sheet1", Cells: map[string]string{}}
	for row := 1; ; row++ {
		line, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(line) > 16384 || row > 1048576 {
			return nil, errors.New("table dimensions out of range")
		}
		for i, v := range line {
			if strings.TrimSpace(v) == "" {
				continue
			}
			if len(b.Cells) >= maxSheetCells || len(v) > maxValue {
				return nil, errors.New("too many cells or cell value too long")
			}
			coord, err := excelize.CoordinatesToCellName(i+1, row)
			if err != nil {
				return nil, err
			}
			b.Cells[coord] = literalCell(v)
		}
	}
	return []Block{b}, nil
}

func plainText(md string) string {
	var out []string
	for _, block := range ooxml.ParseMarkdown(md) {
		text := ooxml.InlinesText(block.Inlines)
		switch block.Kind {
		case ooxml.BCode:
			text = block.Text
		case ooxml.BBullet:
			text = "• " + text
		case ooxml.BImage:
			text = block.Alt
		case ooxml.BTable:
			var rows []string
			for _, r := range block.Rows {
				var cells []string
				for _, c := range r {
					cells = append(cells, ooxml.InlinesText(c))
				}
				rows = append(rows, strings.Join(cells, "\t"))
			}
			text = strings.Join(rows, "\n")
		}
		out = append(out, text)
	}
	return strings.Join(out, "\n\n")
}

func delimitedSheet(b Block, format string) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if format == "tsv" {
		w.Comma = '\t'
	}
	var rows, cols int
	for coord := range b.Cells {
		c, r, err := excelize.CellNameToCoordinates(coord)
		if err != nil {
			return nil, err
		}
		rows = max(rows, r)
		cols = max(cols, c)
	}
	if int64(rows)*int64(cols) > 2000000 {
		return nil, errors.New("the data is too sparse to export as a delimited table")
	}
	line := make([]string, cols)
	for r := 1; r <= rows; r++ {
		for c := 1; c <= cols; c++ {
			coord, _ := excelize.CoordinatesToCellName(c, r)
			val, ok := b.Values[coord]
			if !ok {
				val = b.Cells[coord]
			}
			t := strings.TrimSpace(val)
			if t != "" && strings.ContainsRune("=+-@", rune(t[0])) {
				if _, err := strconv.ParseFloat(t, 64); err != nil {
					val = "'" + val
				}
			}
			line[c-1] = val
		}
		if err := w.Write(line); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// Portable exports are derived from a snapshot. Conversion never mutates
// the editable document and only reads images stored in that document.
func (s *Store) ExportPortable(d Doc, format, sheet string) ([]byte, string, error) {
	typ, ok := portableTypes[format]
	if !ok || typ.kind != d.Kind {
		return nil, "", invalid{fmt.Errorf("cannot export %s as %s", d.Kind, format)}
	}
	var b []byte
	var err error
	switch format {
	case "txt":
		b = []byte(plainText(d.Markdown()))
	case "md":
		b = []byte(d.Markdown())
	case "csv", "tsv":
		i := 0
		if sheet != "" {
			i = find(&d, sheet)
		}
		if i < 0 || i >= len(d.Blocks) {
			return nil, "", invalid{errors.New("choose a worksheet")}
		}
		b, err = delimitedSheet(d.Blocks[i], format)
	default:
		b, err = writeOpenDocument(d, typ.mime, func(path string) (string, error) { return s.ImagePath(d.ID, path) })
	}
	if err != nil {
		return nil, "", invalid{err}
	}
	return b, typ.mime, nil
}
