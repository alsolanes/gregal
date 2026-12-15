package web

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Give the model exact conversion metrics when the current request actually
// involves analysing one complete, additive table. No network, extra model
// call or change to the stored tool output. Skip ambiguous layouts.
type windMetrics struct {
	rows map[string]windNumbers
	unit string
}

type windNumbers struct{ visits, actions, cents int64 }

func (n windNumbers) rate() string { return windRatio(n.actions*10000, n.visits) }
func (n windNumbers) cost() string { return windRatio(n.cents, n.actions) }

// Round half up to hundredths without accumulating floating point errors.
func windRatio(n, d int64) string {
	if d == 0 {
		return "N/A"
	}
	v := (n + d/2) / d
	return fmt.Sprintf("%d.%02d", v/100, v%100)
}

var metricAmount = regexp.MustCompile("^([0-9]{1,11})(?:[.,]([0-9]{1,2}))?$")

func metricNumber(s, unit string, money bool) (int64, bool) {
	s = strings.TrimSpace(s)
	if money {
		s = strings.TrimSpace(strings.TrimSuffix(s, unit))
	}
	m := metricAmount.FindStringSubmatch(s)
	if m == nil || (!money && m[2] != "") {
		return 0, false
	}
	n, _ := strconv.ParseInt(m[1], 10, 64)
	if money {
		fraction, _ := strconv.ParseInt((m[2] + "00")[:2], 10, 64)
		n = n*100 + fraction
	}
	return n, true
}

func metricCells(line string) []string {
	s := strings.TrimSpace(line)
	if len(s) < 3 || s[0] != '|' || s[len(s)-1] != '|' || strings.Contains(s, "\\|") {
		return nil
	}
	cells := strings.Split(s[1:len(s)-1], "|")
	for i, c := range cells {
		cells[i] = strings.Trim(strings.TrimSpace(c), "*")
	}
	return cells
}

func windMetricTable(raw string) (*windMetrics, string) {
	if len(raw) > 96*1024 || len(raw) < 16 {
		return nil, ""
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "<table") {
		if strings.Count(lower, "<table") != 1 || !strings.Contains(lower, "</table>") ||
			strings.Contains(lower, "rowspan") || strings.Contains(lower, "colspan") {
			return nil, ""
		}
		raw = tools.ReadableHTML(raw, nil).Markdown
	}
	var table [][]string
	ended := false
	for _, line := range strings.Split(raw, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			ended = len(table) > 0
			continue
		}
		cells := metricCells(line)
		if ended || len(cells) != 4 || len(table) >= 26 {
			return nil, ""
		}
		table = append(table, cells)
	}
	if len(table) < 3 {
		return nil, ""
	}
	cols := map[string]int{}
	unit := ""
	for i, heading := range table[0] {
		if strings.Trim(table[1][i], "-: ") != "" || !strings.Contains(table[1][i], "-") {
			return nil, ""
		}
		name := strings.ToLower(heading)
		switch name {
		case "origen", "canal", "channel", "source", "font", "campanya", "campaña", "campaign":
			cols["group"] = i
		case "visites", "visits", "visitas", "sessions", "sesiones", "clicks", "clics":
			cols["visits"] = i
		case "reserves", "reservas", "reservations", "bookings", "conversions", "conversiones", "orders", "comandes", "pedidos":
			cols["actions"] = i
		default:
			measure := strings.TrimRight(name, " ()€$£")
			switch measure {
			case "despesa", "gasto", "cost", "spend", "coste", "inversió", "inversión":
				unit = strings.Trim(strings.TrimPrefix(name, measure), " ()")
				if unit != "€" && unit != "$" && unit != "£" {
					return nil, ""
				}
				cols["spend"] = i
			}
		}
	}
	if len(cols) != 4 {
		return nil, ""
	}
	sheet := &windMetrics{rows: map[string]windNumbers{}, unit: unit}
	var total windNumbers
	var evidence strings.Builder
	// Nothing copied from a cell into this block except parsed numbers.
	evidence.WriteString("\n[Local arithmetic for the visible rows in source order. Rate = actions / visits. Cost per action = spend / actions. Keep just one unit per cell. N/A means undefined. Do not invent a target or budget.]\n")
	add := func(label string, n windNumbers) {
		fmt.Fprintf(&evidence, "%s: visits=%d actions=%d spend(%s)=%d.%02d rate(%%)=%s cost/action(%s)=%s\n",
			label, n.visits, n.actions, unit, n.cents/100, n.cents%100, n.rate(), unit, n.cost())
	}
	for i, cells := range table[2:] {
		key := strings.ToLower(cells[cols["group"]])
		_, duplicate := sheet.rows[key]
		if key == "" || duplicate || strings.Contains(key, "total") || key == "suma" || key == "all" || key == "global" {
			return nil, ""
		}
		v, ok1 := metricNumber(cells[cols["visits"]], "", false)
		a, ok2 := metricNumber(cells[cols["actions"]], "", false)
		c, ok3 := metricNumber(cells[cols["spend"]], unit, true)
		if !ok1 || !ok2 || !ok3 {
			return nil, ""
		}
		n := windNumbers{v, a, c}
		sheet.rows[key] = n
		total.visits += v
		total.actions += a
		total.cents += c
		add(strconv.Itoa(i+1), n)
	}
	sheet.rows["total"] = total
	add("Sum of these rows", total)
	return sheet, evidence.String()
}

func windMetricEvidence(history []llm.Message) ([]llm.Message, *windMetrics) {
	lastUser := len(history) - 1
	for lastUser >= 0 && history[lastUser].Role != "user" {
		lastUser--
	}
	if lastUser < 0 || !strings.Contains(history[lastUser].Content, windAnalysisTag) {
		return history, nil
	}
	tool := -1
	for i := lastUser + 1; i < len(history); i++ {
		if history[i].Role != "tool" {
			continue
		}
		if tool >= 0 || len(history[i].Images) > 0 {
			return history, nil
		}
		tool = i
	}
	if tool < 0 {
		return history, nil
	}
	sheet, evidence := windMetricTable(history[tool].Content)
	if sheet == nil {
		return history, nil
	}
	out := append([]llm.Message(nil), history...)
	out[tool].Content += evidence
	return out, sheet
}

// A self-correction such as "3.00 % → **3.00 €**" only keeps the corrected
// amount when the source row and cost column independently prove it. Do not
// reinterpret ranges, changes between periods or mismatching calculations.
var costCorrection = regexp.MustCompile("^[*]*([0-9]+[.,][0-9]{2}) *%[*]* *(?:→|->) *([*]*([0-9]+[.,][0-9]{2}) *([€$£])[*]*)$")

func (s *windMetrics) cleanLine(line string, costColumn int) string {
	if !strings.Contains(line, "%") || (!strings.Contains(line, "→") && !strings.Contains(line, "->")) {
		return line
	}
	cells := metricCells(line)
	if costColumn <= 0 || costColumn >= len(cells) {
		return line
	}
	row, ok := s.rows[strings.ToLower(cells[0])]
	if !ok || row.actions == 0 {
		return line
	}
	parts := strings.Split(line, "|")
	i := costColumn + 1
	m := costCorrection.FindStringSubmatch(strings.TrimSpace(parts[i]))
	if m == nil || m[4] != s.unit || strings.Replace(m[1], ",", ".", 1) != row.cost() || strings.Replace(m[3], ",", ".", 1) != row.cost() {
		return line
	}
	parts[i] = " " + m[2] + " "
	return strings.Join(parts, "|")
}

// Only hold the current Markdown row or a possible code fence. Ordinary
// prose keeps streaming, even when the answer has no line breaks.
type windMetricStream struct {
	sheet   *windMetrics
	send    func(string)
	pending string
	column  int
	fence   string
	bypass  bool
}

func (s *windMetricStream) write(chunk string) {
	for len(chunk) > 0 {
		part, rest, complete := strings.Cut(chunk, "\n")
		s.pending += part
		start := strings.TrimLeft(s.pending, " \t")
		if len(s.pending) >= 2048 || (start != "" && start[0] != '|' && start[0] != '`' && start[0] != '~') {
			s.column = 0
			s.bypass = true
		}
		if !complete && !s.bypass {
			return
		}
		s.flush(complete)
		chunk = rest
	}
}

func (s *windMetricStream) flush(newline bool) {
	line := s.pending
	s.pending = ""
	if !s.bypass {
		start := strings.TrimSpace(line)
		if s.fence != "" && strings.HasPrefix(start, s.fence) && strings.Trim(start, s.fence) == "" {
			s.fence = ""
		} else if s.fence == "" && (strings.HasPrefix(start, "```") || strings.HasPrefix(start, "~~~")) {
			s.fence = start[:len(start)-len(strings.TrimLeft(start, start[:1]))]
		}
		if cells := metricCells(line); s.fence != "" || len(cells) < 2 {
			s.column = 0
		} else if s.column == 0 {
			for i, cell := range cells {
				c := strings.ToLower(cell)
				if strings.HasPrefix(c, "cost per ") || strings.HasPrefix(c, "cost/") || strings.HasPrefix(c, "coste por ") {
					s.column = i
				}
			}
		} else {
			line = s.sheet.cleanLine(line, s.column)
		}
	}
	if newline {
		line += "\n"
		s.bypass = false
	}
	if line != "" {
		s.send(line)
	}
}
