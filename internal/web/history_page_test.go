package web

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"gregal/internal/llm"
)

func TestHistoryPages(t *testing.T) {
	history := make([]llm.Message, 93)
	for i := range history {
		history[i].ID = fmt.Sprint(i)
	}
	for _, test := range []struct {
		query               string
		start, size, status int
	}{
		{"", 0, 93, 200}, {"limit=40", 53, 40, 200}, {"limit=40&before=53&anchor=53", 13, 40, 200},
		{"limit=40&before=13&anchor=13", 0, 13, 200}, {"limit=40&before=13&anchor=x", 0, 0, 409},
		{"limit=40&before=-1", 0, 0, 409}, {"limit=201", 0, 0, 400},
	} {
		w := httptest.NewRecorder()
		rows, start, ok := historyPage(w, httptest.NewRequest("GET", "/?"+test.query, nil), history)
		if start != test.start || len(rows) != test.size || w.Code != test.status || ok != (test.status == 200) {
			t.Fatalf("%s: %d %d %d", test.query, start, len(rows), w.Code)
		}
		for i, m := range rows {
			if m.ID != fmt.Sprint(start+i) {
				t.Fatal("order")
			}
		}
	}
}
