package web

import (
	"strings"
	"testing"

	"gregal/internal/config"
)

func c2Server(t *testing.T) *Server {
	t.Helper()
	s := goalTestServer(t)
	s.cfg.Router = config.RouterCfg{Mode: "auto", StrongRole: "fort", EscalateAfter: 2}
	s.cfg.Roles["fort"] = config.Role{Provider: "p", Model: "m", ContextWindow: 32768}
	s.cfg.Budget = config.BudgetCfg{SessionUSD: 1}
	return s
}

func collectEmits() (func(string, any), *[]string) {
	var got []string
	return func(ev string, _ any) { got = append(got, ev) }, &got
}

// Dues CAL REVISAR seguides escalen a fort; APROVAT trenca la ratxa.
func TestTrackVerdictEscala(t *testing.T) {
	s := c2Server(t)
	emit, got := collectEmits()
	s.trackVerdict(emit, "CAL REVISAR: brut", "code")
	if s.role != "code" || len(*got) != 0 {
		t.Fatalf("amb 1 no s'escala (rol=%q ev=%v)", s.role, *got)
	}
	s.trackVerdict(emit, "CAL REVISAR: encara brut", "code")
	if s.role != "fort" {
		t.Fatalf("amb 2 cal escalar (rol=%q)", s.role)
	}
	if len(*got) != 1 || (*got)[0] != "escalate" {
		t.Fatalf("cal event escalate: %v", *got)
	}
}

// strict: CAL REVISAR tanca la porta; l'aprovació l'obre.
func TestGateStrict(t *testing.T) {
	s := c2Server(t)
	s.cfg.Verify.Mode = "strict"
	emit, got := collectEmits()
	s.trackVerdict(emit, "CAL REVISAR: brut", "code")
	if !s.gated {
		t.Fatal("strict ha de tancar la porta")
	}
	if len(*got) != 1 || (*got)[0] != "gated" {
		t.Fatalf("cal event gated: %v", *got)
	}
	// L'aprovació obre.
	rec := postJSON(t, s.handleVerifyApprove, `{"approve":true}`)
	if rec.Code != 200 {
		t.Fatalf("approve=%d", rec.Code)
	}
	if s.gated {
		t.Fatal("la porta ha de quedar oberta")
	}
	// Sense bloqueig, avisa honestament (en l'idioma del config: per
	// defecte, anglès).
	rec = postJSON(t, s.handleVerifyApprove, `{"approve":true}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "no block") {
		t.Fatalf("sense gate: %d %q", rec.Code, rec.Body.String())
	}
}
