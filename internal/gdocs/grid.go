package gdocs

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// A structural edit can touch formulas on other sheets, so its concurrency
// guard is the workbook version. Undo is another guarded edit and only
// contains the cells, widths, formats and chart definitions that changed.
type GridEdit struct {
	Base    int                   `json:"base_version"`
	Shift   *GridShift            `json:"shift,omitempty"`
	Patches map[string]SheetPatch `json:"patches,omitempty"`
}

type GridShift struct {
	Block string `json:"block"`
	Axis  string `json:"axis"`  // row or column
	Index int    `json:"index"` // one-based
	Count int    `json:"count"` // insert before Index if positive, delete from Index if negative
}

const MaxGridRequest = 24 << 20

func (q GridShift) limit() int {
	if q.Axis == "row" {
		return 1048576
	}
	return 16384
}

func (q GridShift) valid() bool {
	if (q.Axis != "row" && q.Axis != "column") || q.Count == 0 || q.Index < 1 || q.Index > q.limit() {
		return false
	}
	n := q.limit() - q.Index + 1
	return q.Count >= -n && q.Count <= n
}

func (q GridShift) span(a, b int) (int, int, bool) {
	if b < a {
		u, v, ok := q.span(b, a)
		return v, u, ok
	}
	if q.Count > 0 {
		if a >= q.Index {
			a += q.Count
		}
		if b >= q.Index {
			b += q.Count
		}
		if b > q.limit() {
			return 0, 0, false
		}
		return a, b, true
	}
	// A partial deletion shrinks a range. Only a complete deletion is #REF!.
	if a >= q.Index {
		a = max(q.Index, a+q.Count)
	}
	if b >= q.Index {
		b = max(q.Index-1, b+q.Count)
	}
	return a, b, b >= a
}

func (q GridShift) area(c0, r0, c1, r1 int) (int, int, int, int, bool) {
	var ok bool
	if q.Axis == "row" {
		r0, r1, ok = q.span(r0, r1)
	} else {
		c0, c1, ok = q.span(c0, c1)
	}
	return c0, r0, c1, r1, ok
}

func (q GridShift) cell(old string) (string, error) {
	col, row, e := excelize.CellNameToCoordinates(old)
	if e != nil {
		return "", e
	}
	c, r, _, _, ok := q.area(col, row, col, row)
	if !ok {
		if q.Count > 0 {
			return "", fmt.Errorf("insertion would push %s off the sheet", old)
		}
		return "", nil
	}
	if c == col && r == row {
		return old, nil
	}
	return excelize.CoordinatesToCellName(c, r)
}

func shiftKeys[T any](q GridShift, old map[string]T) (map[string]T, error) {
	if len(old) == 0 {
		return nil, nil
	}
	next := make(map[string]T, len(old))
	for key, value := range old {
		k, e := q.cell(key)
		if e != nil {
			return nil, e
		}
		if k != "" {
			next[k] = value
		}
	}
	return next, nil
}

func (q GridShift) layout(b *Block) error {
	var e error
	if b.Cells, e = shiftKeys(q, b.Cells); e != nil {
		return e
	}
	if b.Formats, e = shiftKeys(q, b.Formats); e != nil {
		return e
	}
	if q.Axis == "column" && len(b.Widths) > 0 {
		next := make(map[string]int, len(b.Widths))
		for col, w := range b.Widths {
			n, e := excelize.ColumnNameToNumber(col)
			if e != nil {
				return e
			}
			c, _, ok := q.span(n, n)
			if !ok {
				if q.Count > 0 {
					return errors.New("insertion would lose column widths")
				}
				continue
			}
			k, _ := excelize.ColumnNumberToName(c)
			next[k] = w
		}
		b.Widths = next
	}
	var charts []SheetChart
	for _, v := range b.Charts {
		c, r, x, y, e := v.area()
		if e != nil {
			return e
		}
		c, r, x, y, ok := q.area(c, r, x, y)
		if !ok || x == c || r == y {
			if q.Count > 0 {
				return errors.New("insertion would lose a chart range")
			}
			continue
		}
		start, _ := excelize.CoordinatesToCellName(c, r)
		end, _ := excelize.CoordinatesToCellName(x, y)
		v.Range = start + ":" + end
		if _, _, _, _, e = v.area(); e != nil {
			return e
		}
		charts = append(charts, v)
	}
	b.Charts = charts
	return nil
}

// Match strings as indivisible tokens. Named ranges and LOG10(...) must
// never be interpreted as addresses. $ controls copy/fill, not insertion.
var structuralRef = regexp.MustCompile(`(?i)"(?:[^"]|"")*"|(?:(('(?:[^']|'')+'|[\p{L}\d_.]+)!))?(\$?[A-Z]{1,3}\$?\d{1,7}|\$?[A-Z]{1,3}|\$?\d{1,7})(?::(\$?[A-Z]{1,3}\$?\d{1,7}|\$?[A-Z]{1,3}|\$?\d{1,7}))?`)

func wordAt(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '!' || r == '$' || r == '[' || r == ']'
}

func (q GridShift) ref(a, b string) (string, bool) {
	left := strings.ReplaceAll(a, "$", "")
	right := strings.ReplaceAll(b, "$", "")
	if b != "" {
		// Respect whole-column or whole-row references, e.g. A:A.
		var first, last int
		var render func(int) string
		if u, e := excelize.ColumnNameToNumber(left); e == nil {
			if q.Axis != "column" {
				return "", false
			}
			v, e := excelize.ColumnNameToNumber(right)
			if e != nil {
				return "", false
			}
			first, last = u, v
			render = func(n int) string { s, _ := excelize.ColumnNumberToName(n); return s }
		} else if u, e := strconv.Atoi(left); e == nil {
			if q.Axis != "row" {
				return "", false
			}
			v, e := strconv.Atoi(right)
			if e != nil {
				return "", false
			}
			first, last = u, v
			render = strconv.Itoa
		}
		if render != nil {
			if min(first, last) < 1 || max(first, last) > q.limit() {
				return "", false
			}
			u, v, ok := q.span(first, last)
			if !ok {
				return "#REF!", true
			}
			if first == u && last == v {
				return "", false
			}
			return strings.TrimSuffix(a, left) + render(u) + ":" + strings.TrimSuffix(b, right) + render(v), true
		}
	}
	c, r, err := excelize.CellNameToCoordinates(left)
	if err != nil {
		return "", false
	}
	x, y := c, r
	if b != "" {
		x, y, err = excelize.CellNameToCoordinates(right)
		if err != nil {
			return "", false
		}
	}
	c0, r0, c1, r1, ok := q.area(c, r, x, y)
	if !ok {
		return "#REF!", true
	}
	if c0 == c && r0 == r && c1 == x && r1 == y {
		return "", false
	}
	render := func(key string, col, row int) string {
		letter, _ := excelize.ColumnNumberToName(col)
		if strings.Contains(key[1:], "$") {
			letter += "$"
		}
		if key[0] == '$' {
			letter = "$" + letter
		}
		return letter + strconv.Itoa(row)
	}
	out := render(a, c0, r0)
	if b != "" {
		out += ":" + render(b, c1, r1)
	}
	return out, true
}

func (q GridShift) formula(s, scope, target string) string {
	if !strings.HasPrefix(strings.TrimSpace(s), "=") {
		return s
	}
	var out strings.Builder
	end := 0
	for _, ix := range structuralRef.FindAllStringSubmatchIndex(s, -1) {
		lo, hi := ix[0], ix[1]
		if s[lo] == '"' || hi < len(s) && (s[hi] == '(' || wordAt(s[hi:])) {
			continue
		}
		if lo > 0 {
			_, n := utf8.DecodeLastRuneInString(s[:lo])
			if wordAt(s[lo-n : lo]) {
				continue
			}
		}
		name := scope
		if ix[4] >= 0 {
			name = s[ix[4]:ix[5]]
			if name[0] == '\'' {
				name = strings.ReplaceAll(name[1:len(name)-1], "''", "'")
			}
		}
		if !strings.EqualFold(name, target) {
			continue
		}
		a, b := s[ix[6]:ix[7]], ""
		if ix[8] >= 0 {
			b = s[ix[8]:ix[9]]
		}
		repl, changed := q.ref(a, b)
		if !changed {
			continue
		}
		out.WriteString(s[end:lo])
		if repl != "#REF!" && ix[2] >= 0 {
			out.WriteString(s[ix[2]:ix[3]])
		}
		out.WriteString(repl)
		end = hi
	}
	if end == 0 {
		return s
	}
	out.WriteString(s[end:])
	return out.String()
}

func changedEntries[T comparable](old, now map[string]T) map[string]T {
	var undo map[string]T
	for k, v := range old {
		value, ok := now[k]
		if ok && value == v {
			continue
		}
		if undo == nil {
			undo = map[string]T{}
		}
		undo[k] = v
	}
	for k := range now {
		if _, ok := old[k]; ok {
			continue
		}
		if undo == nil {
			undo = map[string]T{}
		}
		var zero T
		undo[k] = zero
	}
	return undo
}

func gridInverse(before, after Block) (SheetPatch, bool) {
	p := SheetPatch{
		Cells:   changedEntries(before.Cells, after.Cells),
		Formats: changedEntries(before.Formats, after.Formats),
		Widths:  changedEntries(before.Widths, after.Widths),
	}
	if !slices.Equal(before.Charts, after.Charts) {
		list := append([]SheetChart{}, before.Charts...)
		p.Charts = &list
	}
	return p, p.Charts != nil || len(p.Cells)+len(p.Formats)+len(p.Widths) > 0
}

func (q GridShift) apply(d *Doc, version int, at time.Time) error {
	if !q.valid() {
		return invalid{errors.New("invalid row or column edit")}
	}
	idx := find(d, q.Block)
	if idx < 0 {
		return ErrBlockNotFound
	}
	if e := q.layout(&d.Blocks[idx]); e != nil {
		return invalid{e}
	}
	for i := range d.Blocks {
		sh := &d.Blocks[i]
		var edits map[string]string
		for k, expr := range sh.Cells {
			value := q.formula(expr, sh.Name, d.Blocks[idx].Name)
			if value == expr {
				continue
			}
			if err := checkFormula(value); err != nil {
				return invalid{err}
			}
			if edits == nil {
				edits = map[string]string{}
			}
			edits[k] = value
		}
		if i != idx && len(edits) == 0 {
			continue
		}
		if i != idx {
			dup := make(map[string]string, len(sh.Cells))
			for k, v := range sh.Cells {
				dup[k] = v
			}
			sh.Cells = dup
		}
		for k, v := range edits {
			sh.Cells[k] = v
		}
		sh.Author, sh.Updated, sh.Version = AuthorUser, at, version
	}
	return nil
}

// EditGrid applies one insertion/deletion or a set of previously returned
// inverse patches. Every patch is validated as a normal user edit.
func (s *Store) EditGrid(id string, q GridEdit) (Doc, map[string]SheetPatch, error) {
	undo := map[string]SheetPatch{}
	doc, e := s.change(id, func(d *Doc, version int, at time.Time) error {
		if e := sameKind(d, KindSheet); e != nil {
			return e
		}
		if q.Base != d.Version {
			return ErrNewerVersion
		}
		if (q.Shift == nil) == (len(q.Patches) == 0) {
			return invalid{errors.New("send a shift or a set of worksheet patches")}
		}
		old := slices.Clone(d.Blocks)
		if q.Shift != nil {
			if e := q.Shift.apply(d, version, at); e != nil {
				return e
			}
		} else {
			for key, p := range q.Patches {
				if p.Name != "" || p.Frozen != nil || len(p.Cells) > 2*maxSheetCells || len(p.Formats) > 2*maxSheetCells {
					return invalid{errors.New("invalid worksheet patch")}
				}
				if e := applySheetPatch(d, key, p, AuthorUser, q.Base, version, at); e != nil {
					return e
				}
			}
		}
		for i, sh := range d.Blocks {
			if sh.Version != version {
				continue
			}
			if p, ok := gridInverse(old[i], sh); ok {
				undo[sh.ID] = p
			}
		}
		// Avoid delivering an undo command larger than the server accepts.
		data, e := json.Marshal(undo)
		if e != nil {
			return e
		}
		if len(data) > MaxGridRequest-1024 {
			return invalid{errors.New("grid edit too large to undo")}
		}
		return nil
	})
	if e != nil {
		return Doc{}, nil, e
	}
	return doc, undo, nil
}
