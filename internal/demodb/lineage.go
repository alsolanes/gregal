package demodb

import (
	"fmt"
	"sort"
	"strings"
)

// Llinatge: d'on surt cada resultat. El calcula el servidor a partir de
// la consulta que ha executat de veritat (taules, columnes, unions i
// filtres), no a partir del que diu el model, i viatja dins del resultat
// com a camp "lineage". Qualsevol eina MCP que torni aquest mateix camp
// es pot dibuixar igual al client (vegeu docs/api-contract.md).

// LineageVersion és la versió del format del camp "lineage".
const LineageVersion = 1

// Systems és el sistema d'origen fictici de cada taula de la demo, perquè
// el llinatge arribi fins a «on viu» la dada i no només al nom de taula.
var Systems = map[string]string{
	"regions":         "CRM",
	"customers":       "CRM",
	"products":        "Product master",
	"orders":          "ERP sales",
	"marketing_spend": "Marketing platform",
	"support_tickets": "Helpdesk",
}

// Lineage és el camp "lineage" d'un resultat.
type Lineage struct {
	Version     int             `json:"version"`
	Metric      *MetricLineage  `json:"metric,omitempty"`
	Sources     []LineageSource `json:"sources"`
	Joins       []LineageJoin   `json:"joins,omitempty"`
	Filters     []LineageFilter `json:"filters,omitempty"`
	GroupBy     []string        `json:"group_by,omitempty"`
	Outputs     []LineageOutput `json:"outputs"`
	RowsScanned int             `json:"rows_scanned"`
	RowsMatched int             `json:"rows_matched"`
}

// LineageSource és una taula que la consulta ha llegit.
type LineageSource struct {
	Table   string   `json:"table"`
	System  string   `json:"system,omitempty"`
	Columns []string `json:"columns"`
}

// LineageJoin és una unió feta per arribar a una columna d'una altra taula.
type LineageJoin struct {
	From string `json:"from"`
	To   string `json:"to"`
	On   string `json:"on"`
}

// LineageFilter és una condició aplicada. By diu qui l'ha posada:
// "metric" (forma part de la definició certificada, no es pot treure) o
// "query" (l'ha demanat qui consulta).
type LineageFilter struct {
	Expr string `json:"expr"`
	By   string `json:"by"`
}

// LineageOutput és una columna del resultat i l'expressió d'on surt.
type LineageOutput struct {
	Name string `json:"name"`
	Expr string `json:"expr"`
}

// MetricLineage resumeix la mètrica que ha governat la consulta.
type MetricLineage struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Definition string        `json:"definition"`
	Owner      string        `json:"owner"`
	Status     string        `json:"status"`
	Conflicts  []MetricBrief `json:"conflicts,omitempty"`
}

// MetricBrief és una altra definició del mateix concepte.
type MetricBrief struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Owner      string `json:"owner"`
	Status     string `json:"status"`
	Definition string `json:"definition"`
}

// tracer recull el que toca una consulta mentre es planifica.
type tracer struct {
	cols  map[string]map[string]bool // taula → columnes
	order []string                   // taules per ordre d'aparició
	joins []LineageJoin
}

func newTracer() *tracer { return &tracer{cols: map[string]map[string]bool{}} }

func (t *tracer) table(name string) {
	if _, ok := t.cols[name]; !ok {
		t.cols[name] = map[string]bool{}
		t.order = append(t.order, name)
	}
}

func (t *tracer) col(table, col string) {
	t.table(table)
	t.cols[table][col] = true
}

func (t *tracer) join(from, to, on string) {
	for _, j := range t.joins {
		if j.From == from && j.To == to {
			return
		}
	}
	t.joins = append(t.joins, LineageJoin{From: from, To: to, On: on})
	// La clau forana també és una columna llegida.
	if _, c, ok := strings.Cut(on, "."); ok {
		t.col(from, c)
	}
}

func (t *tracer) sources() []LineageSource {
	out := make([]LineageSource, 0, len(t.order))
	for _, n := range t.order {
		cols := make([]string, 0, len(t.cols[n]))
		for c := range t.cols[n] {
			cols = append(cols, c)
		}
		sort.Strings(cols)
		out = append(out, LineageSource{Table: n, System: Systems[n], Columns: cols})
	}
	return out
}

// filterExpr escriu un filtre llegible: «orders.status = completed».
func filterExpr(base string, f Filter) string {
	col := firstNonEmpty(f.Col, f.Column)
	if !strings.Contains(col, ".") && !strings.Contains(col, "(") {
		col = base + "." + col
	}
	op := strings.TrimSpace(f.Op)
	switch v := f.Value.(type) {
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = fmt.Sprint(x)
		}
		if strings.EqualFold(op, "between") && len(parts) == 2 {
			return fmt.Sprintf("%s between %s and %s", col, parts[0], parts[1])
		}
		return fmt.Sprintf("%s %s (%s)", col, op, strings.Join(parts, ", "))
	case nil:
		return fmt.Sprintf("%s %s null", col, op)
	}
	return fmt.Sprintf("%s %s %v", col, op, f.Value)
}

// lineage munta el llinatge d'una consulta ja executada. Tots els filtres
// hi surten com a "query"; RunMetric marca després els de la definició.
func (t *tracer) lineage(base *Table, filters []Filter, groups []*scalar, items []item, matched int) *Lineage {
	lin := &Lineage{Version: LineageVersion, Sources: t.sources(), Joins: t.joins, RowsScanned: len(base.Rows), RowsMatched: matched}
	for _, f := range filters {
		lin.Filters = append(lin.Filters, LineageFilter{Expr: filterExpr(base.Name, f), By: "query"})
	}
	for _, g := range groups {
		lin.GroupBy = append(lin.GroupBy, g.canon())
	}
	for _, it := range items {
		lin.Outputs = append(lin.Outputs, LineageOutput{Name: it.name, Expr: it.canon})
	}
	return lin
}
