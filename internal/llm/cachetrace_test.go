package llm

import "testing"

func TestCacheTraceNamesTheToolsThatChanged(t *testing.T) {
	tb := []byte(`[{"type":"function","function":{"name":"read"}},{"type":"function","function":{"name":"browser"}}]`)
	names := toolNames(tb)
	if len(names) != 2 || names[1] != "browser" {
		t.Fatalf("names = %v", names)
	}
	if got := namesDiff([]string{"read", "app"}, names); got != "+browser -app" {
		t.Fatalf("diff = %q", got)
	}
	if got := namesDiff(names, names); got != "same names, new schema or order" {
		t.Fatalf("diff = %q", got)
	}
}
