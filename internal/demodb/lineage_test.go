package demodb

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestQueryLineage(t *testing.T) {
	res := run(t, `{"table":"orders","select":["regions.name as region","sum(revenue) as revenue"],"filters":[{"col":"status","op":"=","value":"completed"}],"group_by":["regions.name"]}`)
	lin := res.Lineage
	if lin == nil || lin.Version != LineageVersion || lin.Metric != nil {
		t.Fatalf("lineage: %+v", lin)
	}
	checkSources(t, lin)
	checkShape(t, lin)
	// El llinatge va primer al JSON: un client que talli la sortida el conserva.
	b, _ := json.Marshal(res)
	if !strings.HasPrefix(string(b), `{"lineage":`) {
		t.Errorf("lineage is not first: %.60s", b)
	}
}

// checkSources comprova les fonts i els enllaços de la consulta de TestQueryLineage.
func checkSources(t *testing.T, lin *Lineage) {
	t.Helper()
	got := map[string]string{}
	for _, s := range lin.Sources {
		got[s.Table] = strings.Join(s.Columns, ",")
	}
	want := map[string]string{"orders": "customer_id,revenue,status", "customers": "region_id", "regions": "name"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("source %s: got %q, want %q (all %v)", k, got[k], v, got)
		}
	}
	if len(lin.Sources) != 3 || lin.Sources[0].Table != "orders" || lin.Sources[0].System != "ERP sales" {
		t.Errorf("sources: %+v", lin.Sources)
	}
	if len(lin.Joins) != 2 || lin.Joins[0] != (LineageJoin{From: "orders", To: "customers", On: "orders.customer_id"}) ||
		lin.Joins[1] != (LineageJoin{From: "customers", To: "regions", On: "customers.region_id"}) {
		t.Errorf("joins: %+v", lin.Joins)
	}
}

// checkShape comprova filtres, sortides i files de la consulta de TestQueryLineage.
func checkShape(t *testing.T, lin *Lineage) {
	t.Helper()
	if len(lin.Filters) != 1 || lin.Filters[0] != (LineageFilter{Expr: "orders.status = completed", By: "query"}) {
		t.Errorf("filters: %+v", lin.Filters)
	}
	if len(lin.Outputs) != 2 || lin.Outputs[1] != (LineageOutput{Name: "revenue", Expr: "sum(orders.revenue)"}) {
		t.Errorf("outputs: %+v", lin.Outputs)
	}
	if lin.RowsScanned != len(testDB.Table("orders").Rows) || lin.RowsMatched <= 0 || lin.RowsMatched >= lin.RowsScanned {
		t.Errorf("rows: scanned %d matched %d", lin.RowsScanned, lin.RowsMatched)
	}
}
