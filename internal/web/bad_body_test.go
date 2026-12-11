package web

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Un missatge massa llarg diu que ho és i fins on arriba, no «invalid request».
func TestDecodeSmallTooBigSaysSo(t *testing.T) {
	var v struct {
		Message string `json:"message"`
	}
	big := `{"message":"` + strings.Repeat("x", 300<<10) + `"}`
	w := httptest.NewRecorder()
	if decodeSmall(w, httptest.NewRequest("POST", "/", strings.NewReader(big)), &v) {
		t.Fatal("a 300 KB body was accepted")
	}
	if w.Code != 413 || !strings.Contains(w.Body.String(), "256 KB") {
		t.Fatalf("too big: %d %q", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	if decodeSmall(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"other":1}`)), &v) || w.Code != 400 {
		t.Fatalf("an unknown field is still a 400: %d", w.Code)
	}
}
