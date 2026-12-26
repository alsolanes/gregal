package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/companion"
)

func TestSameNamedWindAppearance(t *testing.T) {
	s := localTestServer(t)
	save := func(path, body string) companion.Wind {
		t.Helper()
		rec := httptest.NewRecorder()
		s.handleWinds(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		var out struct{ Wind companion.Wind }
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatal(rec.Body.String())
		}
		return out.Wind
	}
	first := save("/api/winds?create=1", `{"name":"Gregal","color":"#27292F","style":"pso","role":"cuina"}`)
	second := save("/api/winds?create=1", `{"name":"Gregal","color":"#20BE92","style":"psn","role":"música"}`)
	if first.ID != "gregal" || second.ID != "gregal-2" {
		t.Fatal(first.ID, second.ID)
	}
	save("/api/winds", `{"id":"gregal-2","name":"Gregal","color":"#EB4EB4","style":"psw","role":"música"}`)
	a, _ := s.winds.ByID(first.ID)
	b, _ := s.winds.ByID(second.ID)
	if a.Color != "#27292F" || a.Style != "pso" || b.Color != "#EB4EB4" || b.Style != "psw" {
		t.Fatal(a, b)
	}
	if _, err := s.winds.SaveNew(first, second.ID); err == nil {
		t.Fatal("creation overwrote another wind")
	}
}
