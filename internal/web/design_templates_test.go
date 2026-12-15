package web

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func templateRequest(s *Server, method, query, revision, doc string) *httptest.ResponseRecorder {
	if doc != "" {
		doc = `{"document":` + doc + `}`
	}
	r := httptest.NewRequest(method, "/api/design/templates?"+query, strings.NewReader(doc))
	r.Header.Set("Content-Type", "application/json")
	if revision != "" {
		r.Header.Set("If-Match", `"`+revision+`"`)
	}
	rec := httptest.NewRecorder()
	s.handleDesignTemplates(rec, r)
	return rec
}

func TestTemplateLibrary(t *testing.T) {
	s := goalTestServer(t)
	s.user = &User{Name: "anna"}
	var m designMeta
	for i := range 19 {
		d := strings.Replace(sampleDesign, "Una nit de jazz", fmt.Sprintf("Cartell %d", i), 1)
		w := templateRequest(s, "POST", "", "", d)
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &m) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	checkTemplateList(t, s)
	checkTemplateCopy(t, s, m)
}

func checkTemplateList(t *testing.T, s *Server) {
	t.Helper()
	for q, count := range map[string]int{"": 18, "offset=18": 1, "q=CARtELL+18": 1, "q=zero": 0} {
		w := templateRequest(s, "GET", q, "", "")
		var result struct {
			Templates []designMeta
			Total     int
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Total != 19 || len(result.Templates) != count || strings.Contains(w.Body.String(), "layers") {
			t.Fatalf("wrong page %q: %d / %d", q, len(result.Templates), result.Total)
		}
	}
	if w := templateRequest(s, "GET", "offset=-1", "", ""); w.Code != 400 {
		t.Error("negative offset")
	}
}
func checkTemplateCopy(t *testing.T, s *Server, m designMeta) {
	t.Helper()
	query := "id=" + m.ID
	if w := templateRequest(s, "POST", query, m.Revision, sampleDesign); w.Code != 405 {
		t.Error("overwrote a template")
	}
	if w := templateRequest(s, "GET", query, "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "Cartell 18") {
		t.Error("missing template")
	}
	if w := designRequest(s, "GET", m.ID, "", ""); w.Code != 404 {
		t.Error("template visible as an ordinary project")
	}
	s.user = &User{Name: "altra"}
	if w := templateRequest(s, "GET", query, "", ""); w.Code != 404 {
		t.Error("template visible to a different profile")
	}
	s.user = &User{Name: "anna"}
	if w := templateRequest(s, "DELETE", query, "", ""); w.Code != 412 {
		t.Error("deleted without revision")
	}
	if w := templateRequest(s, "DELETE", query, m.Revision, ""); w.Code != 204 {
		t.Error("delete failed")
	}
	if w := templateRequest(s, "GET", query, "", ""); w.Code != 404 {
		t.Error("template remained after deletion")
	}
}
