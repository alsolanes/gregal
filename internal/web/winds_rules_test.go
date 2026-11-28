package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Regles en llenguatge natural: es desen netes, entren al context i el
// revisor cita la regla que toca.

func TestWindRulesSaveCleanAndLoad(t *testing.T) {
	s := goalTestServer(t)
	rec := httptest.NewRecorder()
	body := `{"alone":["  Reservar taula   si costa menys de 50 €  ","reservar taula si costa menys de 50 €",""],"ask":["Enviar correus"],"never":["Esborrar res de Documents"]}`
	s.handleWindRules(rec, httptest.NewRequest(http.MethodPost, "/api/winds/regles", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("POST = %d %s", rec.Code, rec.Body)
	}
	got := loadWindRules(s.remindOwner())
	if len(got.Alone) != 1 || got.Alone[0] != "Reservar taula si costa menys de 50 €" {
		t.Fatalf("alone = %q", got.Alone)
	}
	if len(got.Ask) != 1 || len(got.Never) != 1 {
		t.Fatalf("rules = %+v", got)
	}
	brief := s.windRulesBrief()
	for _, want := range []string{"Never do:", "- Esborrar res de Documents", "Always ask the person first before", "You may do these on your own"} {
		if !strings.Contains(brief, want) {
			t.Fatalf("brief sense %q:\n%s", want, brief)
		}
	}
	rec = httptest.NewRecorder()
	s.handleWindRules(rec, httptest.NewRequest(http.MethodGet, "/api/winds/regles", nil))
	if !strings.Contains(rec.Body.String(), "Enviar correus") {
		t.Fatalf("GET = %s", rec.Body)
	}
	_, _ = saveWindRules(s.remindOwner(), windRules{})
	if s.windRulesBrief() != "" {
		t.Fatal("sense regles no hi ha d'haver res al context")
	}
}

func TestWindRuleHardGate(t *testing.T) {
	if !windRuleHardGate("publish", `{"name":"x"}`, "") {
		t.Fatal("publicar per primer cop és sempre una porta dura")
	}
	if windRuleHardGate("write", `{"path":"a.txt"}`, "") {
		t.Fatal("escriure no és una porta dura")
	}
}
