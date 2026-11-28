package demodb

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"strings"
	"testing"
	"time"

	"gregal/internal/mcp"
)

var testDB = Generate()

func run(t *testing.T, js string) *Result {
	t.Helper()
	q, err := ParseQuery([]byte(js))
	if err != nil {
		t.Fatal(err)
	}
	res, err := testDB.Run(q)
	if err != nil {
		t.Fatalf("%s: %v", js, err)
	}
	return res
}

func TestQueryValidation(t *testing.T) {
	bad := map[string]string{
		`{"table":"nope"}`:                      "unknown table",
		`{}`:                                    "table is required",
		`{"table":"orders","select":["bogus"]}`: "unknown column",
		`{"table":"orders","select":["sum(channel)"]}`:                                          "numeric",
		`{"table":"orders","select":["channel","count(*)"]}`:                                    "must be in group_by",
		`{"table":"orders","select":["month(channel)"]}`:                                        "date column",
		`{"table":"products","select":["regions.name"]}`:                                        "cannot join",
		`{"table":"orders","filters":[{"col":"revenue","op":"~","value":1}]}`:                   "unknown filter op",
		`{"table":"orders","filters":[{"col":"revenue","op":">","value":"abc"}]}`:               "expects a number",
		`{"table":"orders","filters":[{"col":"order_date","op":">","value":"x"}]}`:              "YYYY-MM-DD",
		`{"table":"orders","filters":[{"col":"revenue","op":"between","value":[1]}]}`:           "low, high",
		`{"table":"orders","limit":0}`:                                                          "limit",
		`{"table":"orders","select":["channel"],"order_by":["revenue"],"group_by":["channel"]}`: "output column",
		`{"table":"orders","select":["drop(table)"]}`:                                           "unknown function",
	}
	for js, want := range bad {
		q, err := ParseQuery([]byte(js))
		if err == nil {
			_, err = testDB.Run(q)
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want error containing %q", js, err, want)
		}
	}
	if _, err := ParseQuery([]byte(`{"table":"orders","sql":"select 1"}`)); err == nil {
		t.Error("unknown field accepted")
	}
	// Formes tolerants: group_by com a string i order_by com a objecte.
	res := run(t, `{"table":"orders","select":["channel","count(*) as n"],"group_by":"channel","order_by":[{"column":"n","direction":"desc"}]}`)
	if res.RowCount != 3 || res.Rows[0][0] != "Web" {
		t.Errorf("tolerant forms: %v", res.Rows)
	}
}

// TestMCPRoundTrip parla el protocol amb el servidor en procés.
func TestMCPRoundTrip(t *testing.T) {
	cr, cw := io.Pipe() // client → servidor
	sr, sw := io.Pipe() // servidor → client
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- mcp.Serve(ctx, cr, sw, ServeOptions(testDB, "test", nil)) }()
	dec := bufio.NewScanner(sr)
	dec.Buffer(make([]byte, 1<<20), 8<<20)
	id := 0
	call := func(method string, params any) map[string]any {
		t.Helper()
		id++
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
		if _, err := cw.Write(append(b, '\n')); err != nil {
			t.Fatal(err)
		}
		if !dec.Scan() {
			t.Fatalf("%s: no reply", method)
		}
		var resp map[string]any
		if err := json.Unmarshal(dec.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp["error"] != nil {
			t.Fatalf("%s: %v", method, resp["error"])
		}
		return resp["result"].(map[string]any)
	}
	init := call("initialize", map[string]any{"protocolVersion": "2025-06-18"})
	caps := init["capabilities"].(map[string]any)
	if caps["resources"] == nil || caps["prompts"] == nil || caps["tools"] == nil {
		t.Fatalf("capabilities: %v", caps)
	}
	tools := call("tools/list", map[string]any{})["tools"].([]any)
	if len(tools) != 3 {
		t.Fatalf("tools: %v", tools)
	}
	res := call("tools/call", map[string]any{"name": "query", "arguments": map[string]any{
		"table": "orders", "select": []string{"regions.name as region", "sum(revenue) as revenue"}, "group_by": []string{"regions.name"}, "order_by": []string{"revenue desc"},
	}})
	if res["isError"] == true {
		t.Fatalf("query failed: %v", res)
	}
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	var out Result
	if err := json.Unmarshal([]byte(text), &out); err != nil || out.RowCount != 8 || out.Columns[0] != "region" {
		t.Fatalf("result %s (%v)", text, err)
	}
	bad := call("tools/call", map[string]any{"name": "query", "arguments": map[string]any{"table": "x"}})
	if bad["isError"] != true {
		t.Errorf("bad query not an error: %v", bad)
	}
	desc := call("tools/call", map[string]any{"name": "describe_table", "arguments": map[string]any{"table": "customers"}})
	if !strings.Contains(fmt.Sprint(desc), "segment") {
		t.Errorf("describe: %v", desc)
	}
	rs := call("resources/read", map[string]any{"uri": SchemaURI})
	if !strings.Contains(fmt.Sprint(rs), "support_tickets") {
		t.Errorf("schema resource: %v", rs)
	}
	ps := call("prompts/list", map[string]any{})["prompts"].([]any)
	if len(ps) != 2 {
		t.Errorf("prompts: %v", ps)
	}
	pg := call("prompts/get", map[string]any{"name": "sales_dashboard"})
	if !strings.Contains(fmt.Sprint(pg), "gregal-plot") {
		t.Errorf("prompt: %v", pg)
	}
	cw.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}
