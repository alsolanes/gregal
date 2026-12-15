package gdocs

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// A cycle, including a reference deleted by the user, must not become
// zero when passed to SUM. Only index actual formulas. Dense ranges
// otherwise create a quadratic number of edges even for sparse workbooks.
var (
	refRe         = regexp.MustCompile(`(?i)(?:('(?:[^']|'')+'|[\p{L}_][\p{L}\d_.]*)!)?\$?([A-Z]{1,3})\$?(\d+)(?::\$?([A-Z]{1,3})\$?(\d+))?(\(?)`)
	textRe        = regexp.MustCompile(`"(?:[^"]|"")*"`)
	remoteFormula = regexp.MustCompile(`(?i)(?:^|[^A-Z0-9_])(?:WEBSERVICE|RTD|DDE|CALL|REGISTER\.ID|EXEC|IMPORTDATA|IMPORTHTML|IMPORTXML|IMPORTFEED|IMAGE)\s*\(`)
)

type cela struct {
	sheet  string
	col, r int
}

type formulaIndex struct{ byRow, byCol []cela }
type scanState uint8

const (
	pending scanState = iota
	visiting
	complete
	broken
	exhausted
)

func (i *formulaIndex) prepare() {
	sort.Slice(i.byRow, func(a, b int) bool {
		x, y := i.byRow[a], i.byRow[b]
		return x.r < y.r || x.r == y.r && x.col < y.col
	})
	i.byCol = append([]cela{}, i.byRow...)
	sort.Slice(i.byCol, func(a, b int) bool {
		x, y := i.byCol[a], i.byCol[b]
		return x.col < y.col || x.col == y.col && x.r < y.r
	})
}
func (i *formulaIndex) narrow(c0, r0, c1, r1 int) []cela {
	n := len(i.byRow)
	rows := i.byRow[sort.Search(n, func(j int) bool { return i.byRow[j].r >= r0 }):sort.Search(n, func(j int) bool { return i.byRow[j].r > r1 })]
	cols := i.byCol[sort.Search(n, func(j int) bool { return i.byCol[j].col >= c0 }):sort.Search(n, func(j int) bool { return i.byCol[j].col > c1 })]
	if len(cols) < len(rows) {
		return cols
	}
	return rows
}

func formulaErrors(d *Doc) map[cela]string {
	index := map[string]*formulaIndex{}
	expressions := map[cela]string{}
	var order []*formulaIndex
	for _, b := range d.Blocks {
		sheet := strings.ToLower(b.Name)
		i := &formulaIndex{}
		index[sheet] = i
		for key, expr := range b.Cells {
			if !strings.HasPrefix(strings.TrimSpace(expr), "=") {
				continue
			}
			col, row, e := excelize.CellNameToCoordinates(key)
			if e != nil {
				continue
			}
			k := cela{sheet, col, row}
			expressions[k] = expr
			i.byRow = append(i.byRow, k)
		}
		i.prepare()
		order = append(order, i)
	}
	const maxDepth = 512
	probes := 4_000_000
	seen := make(map[cela]scanState, len(expressions))
	depth := make(map[cela]int, len(expressions))
	var visit func(cela, int) scanState
	visit = func(k cela, level int) (out scanState) {
		switch state := seen[k]; state {
		case visiting:
			return broken
		case pending:
		default:
			return state
		}
		if level > maxDepth || probes < 1 {
			return exhausted
		}
		expr := expressions[k]
		seen[k] = visiting
		defer func() { seen[k] = out }()
		if strings.Contains(expr, `"`) {
			expr = textRe.ReplaceAllString(expr, " ")
		}
		if strings.Contains(strings.ToUpper(expr), "#REF!") {
			return broken
		}
		if unsafeFormula(expr) {
			return exhausted
		}
		child := func(c cela) scanState {
			state := visit(c, level+1)
			if state != complete {
				return state
			}
			depth[k] = max(depth[k], depth[c]+1)
			if depth[k] > maxDepth {
				return exhausted
			}
			return complete
		}
		for _, m := range refRe.FindAllStringSubmatchIndex(expr, -1) {
			if m[0] > 0 {
				_, n := utf8.DecodeLastRuneInString(expr[:m[0]])
				if wordAt(expr[m[0]-n : m[0]]) {
					continue
				}
			}
			if m[13] > m[12] || m[1] < len(expr) && wordAt(expr[m[1]:]) {
				continue
			}
			scope := k.sheet
			if m[2] >= 0 {
				scope = strings.ToLower(strings.ReplaceAll(strings.Trim(expr[m[2]:m[3]], "'"), "''", "'"))
			}
			i := index[scope]
			if i == nil || len(i.byRow) == 0 {
				continue
			}
			c, r, e := excelize.CellNameToCoordinates(expr[m[4]:m[5]] + expr[m[6]:m[7]])
			if e != nil {
				continue
			}
			if m[8] < 0 {
				key := cela{scope, c, r}
				if _, ok := expressions[key]; ok {
					probes--
					if result := child(key); result != complete {
						return result
					}
				}
				continue
			}
			x, y, e := excelize.CellNameToCoordinates(expr[m[8]:m[9]] + expr[m[10]:m[11]])
			if e != nil {
				continue
			}
			left, right, top, bottom := min(c, x), max(c, x), min(r, y), max(r, y)
			if scope == k.sheet && k.r >= top && k.r <= bottom && k.col >= left && k.col <= right {
				return broken
			}
			for _, key := range i.narrow(left, top, right, bottom) {
				probes--
				if probes < 0 {
					return exhausted
				}
				if key.col < left || key.col > right || key.r < top || key.r > bottom {
					continue
				}
				if result := child(key); result != complete {
					return result
				}
			}
		}
		return complete
	}
	errors := map[cela]string{}
	for _, i := range order {
		for _, cell := range i.byRow {
			switch visit(cell, 0) {
			case broken:
				errors[cell] = "#REF!"
			case exhausted:
				errors[cell] = "#CALC!"
			}
		}
	}
	return errors
}

// No external or application calls in a shared workbook. Quoted labels
// are stripped by the caller so an ordinary string remains literal.
func unsafeFormula(expr string) bool {
	return strings.Contains(expr, "|") || remoteFormula.MatchString(expr)
}
