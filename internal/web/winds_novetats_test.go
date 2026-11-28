package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func getNovetats(t *testing.T, s *Server, desDe int64) []windNovetat {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/winds/novetats?des_de="+strconv.FormatInt(desDe, 10), nil)
	rec := httptest.NewRecorder()
	s.handleWindNovetats(rec, req)
	if rec.Code != 200 {
		t.Fatalf("novetats rebutjades: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Novetats []windNovetat `json:"novetats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("json: %v", err)
	}
	if out.Novetats == nil {
		t.Fatal("novetats:null, calia []")
	}
	return out.Novetats
}
