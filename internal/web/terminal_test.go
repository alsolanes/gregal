package web

import (
	"context"

	"net/http"
	"net/http/httptest"
	"regexp"

	"strings"
	"testing"
	"time"
)

func terminalPost(s *Server, h func(*Server, http.ResponseWriter, *http.Request), path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	h(s, w, r)
	return w
}

var terminalTags = regexp.MustCompile(`<[^>]+>`)

func openTestTerminal(t *testing.T, s *Server, body string) {
	t.Helper()
	if w := terminalPost(s, (*Server).handleTerminal, "/api/terminal", body); w.Code != 200 {
		t.Fatalf("obrir: %d %s", w.Code, w.Body.String())
	}
	t.Cleanup(func() { closeShellTerm(s.id) })
}

// Obrir-lo dues vegades torna el mateix shell (amagar el panell no el
// mata), i tancar la sessió sí que se l'endú.
func TestTerminalUnPerSessioIMorAmbElla(t *testing.T) {
	h := hubTestServer(t).Hub()
	s := h.Session("consola")
	openTestTerminal(t, s, `{"cols":80,"rows":24}`)
	first := s.shellTerm()
	openTestTerminal(t, s, `{"cols":80,"rows":24}`)
	if first == nil || s.shellTerm() != first {
		t.Fatal("reobrir el panell ha d'ensenyar el mateix shell")
	}
	if !h.Close("consola") {
		t.Fatal("no s'ha tancat la sessió")
	}
	select {
	case <-first.done:
	case <-time.After(5 * time.Second):
		t.Fatal("el shell hauria d'haver mort amb la sessió")
	}
	if s.shellTerm() != nil {
		t.Fatal("la sessió tancada encara té terminal")
	}
}

// Amb comptes, el shell no queda tancat a les arrels de l'usuari: només
// l'administrador el pot obrir o escriure-hi.
func TestTerminalNomesAdmin(t *testing.T) {
	s, _ := fileTestServer(t)
	for _, c := range []struct {
		path string
		h    func(*Server, http.ResponseWriter, *http.Request)
	}{
		{"/api/terminal", (*Server).handleTerminal},
		{"/api/terminal/input", (*Server).handleTerminalInput},
		{"/api/terminal/stream", (*Server).handleTerminalStream},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", c.path, strings.NewReader(`{"cols":80,"rows":24,"data":"x"}`))
		r.Header.Set("Content-Type", "application/json")
		r = r.WithContext(context.WithValue(r.Context(), ctxKeyUser{}, &User{Name: "anna"}))
		c.h(s, w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s: %d, volia 403", c.path, w.Code)
		}
	}
	if s.shellTerm() != nil {
		t.Fatal("un no-admin ha engegat un shell")
	}
}

// Sense comptes no hi ha token que aturi una altra web: un POST «simple»
// (text/plain, sense preflight) no ha de poder escriure al shell.
func TestTerminalVolJSON(t *testing.T) {
	s, _ := fileTestServer(t)
	w := httptest.NewRecorder()
	s.handleTerminal(w, httptest.NewRequest("POST", "/api/terminal", strings.NewReader(`{"cols":80,"rows":24}`)))
	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("%d, volia 415", w.Code)
	}
	if s.shellTerm() != nil {
		t.Fatal("s'ha engegat sense JSON")
	}
}
