package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/jobs"
)

func remindTestServer(t *testing.T) *Server {
	t.Helper()
	s, _ := companionTestServer(t)
	s.winds = companion.NewWindStore(t.TempDir())
	if _, err := s.winds.Save(companion.Wind{Name: "Xaloc", Color: "#EFA68F"}); err != nil {
		t.Fatal(err)
	}
	js, err := jobs.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.jobs = js
	return s
}

// Dos comptes amb un vent del mateix nom no es veuen els avisos, i l'app rep
// el moment exacte per programar la passada.
func TestRemindActionsAreScopedToTheAccount(t *testing.T) {
	t0 := time.Now()
	at := t0.Add(2 * time.Minute).Truncate(time.Second)
	recordRemindEvent("marta", "remind-xaloc-comu-1", false, "xaloc-comu", at, "Apaga el foc")
	if len(remindActionsSince("aleix", "xaloc-comu", t0)) != 0 {
		t.Fatal("un altre compte veu l'avís")
	}
	got := remindActionsSince("marta", "xaloc-comu", t0)
	if len(got) != 1 {
		t.Fatalf("accions = %v", got)
	}
	if iso, err := time.Parse(time.RFC3339, got[0]["at_iso"]); err != nil || !iso.Equal(at) {
		t.Fatalf("at_iso = %q (%v), want %v", got[0]["at_iso"], err, at)
	}
}

// TestSaveWindReminderRebutja: vent inexistent, data passada, text buit o
// massa llarg no desen res.
func TestSaveWindReminderRebutja(t *testing.T) {
	s := remindTestServer(t)
	futur := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	passat := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	cases := []struct {
		name string
		wind string
		at   string
		text string
	}{
		{"vent inexistent", "llevant", futur, "Hola"},
		{"data passada", "xaloc", passat, "Hola"},
		{"data il·legible", "xaloc", "demà a les nou", "Hola"},
		{"text buit", "xaloc", futur, "   "},
		{"text massa llarg", "xaloc", futur, strings.Repeat("a", 501)},
	}
	for _, c := range cases {
		if _, err := saveWindReminder(s, c.wind, c.at, c.text); err == nil {
			t.Fatalf("%s: hauria de fallar", c.name)
		}
	}
	if list, _ := s.jobs.List(); len(list) != 0 {
		t.Fatalf("%d jobs desats, en vull 0", len(list))
	}
}

// TestExecuteRemindPostsAndDisables: quan toca, el text entra al xat del vent
// com si l'hagués dit ell, la sortida (notificació) el porta i el job
// s'apaga: d'una sola execució, mai es repeteix.
func TestExecuteRemindPostsAndDisables(t *testing.T) {
	s := remindTestServer(t)
	at := time.Now().Add(-time.Minute).UTC()
	j, err := s.jobs.Save(jobs.Job{
		ID: "remind-xaloc-1", Name: "Recordatori Xaloc", Kind: "remind",
		Prompt: "Passa la ITV", Enabled: true, Notify: true, NextAt: &at,
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.executeWindRemind(context.Background(), j)
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "ok" {
		t.Fatalf("status = %q (%s)", run.Status, run.Error)
	}
	if run.Output != "Xaloc: Passa la ITV" {
		t.Fatalf("output = %q", run.Output)
	}
	found := false
	for _, m := range windHistory(s, "xaloc").messages {
		if m.Role == "assistant" && m.Content == "Passa la ITV" {
			found = true
		}
	}
	if !found {
		t.Fatal("el text no ha entrat al xat del vent")
	}
	list, _ := s.jobs.List()
	if len(list) != 1 || list[0].Enabled {
		t.Fatal("el recordatori s'hauria d'haver apagat després de disparar")
	}
}

// TestRemindEditCancelReschedulePauseResume: el vent pot treure,
// ajornar, pausar i reactivar els recordatoris de l'usuari.
func TestRemindEditCancelReschedulePauseResume(t *testing.T) {
	s := remindTestServer(t)
	at := time.Now().Add(3 * time.Hour).Format(time.RFC3339)
	j, err := saveWindReminder(s, "xaloc", at, "Rega les plantes")
	if err != nil {
		t.Fatal(err)
	}
	// reschedule: nova hora vàlida
	msg, err := s.remindEdit(j.ID, "reschedule", "+2h")
	if err != nil {
		t.Fatalf("reschedule: %v", err)
	}
	if !strings.Contains(msg, "Reprogramat") {
		t.Fatalf("msg = %q", msg)
	}
	items, _ := s.remindListItems("")
	if len(items) != 1 || items[0]["estat"] != "actiu" {
		t.Fatalf("després de reschedule: %v", items)
	}
	// pause: desactivat sense esborrar
	if _, err := s.remindEdit(j.ID, "pause", ""); err != nil {
		t.Fatalf("pause: %v", err)
	}
	items, _ = s.remindListItems("")
	if len(items) != 1 || items[0]["estat"] != "pausat" {
		t.Fatalf("després de pause: %v", items)
	}
	// resume: torna a estar actiu
	if _, err := s.remindEdit(j.ID, "resume", ""); err != nil {
		t.Fatalf("resume: %v", err)
	}
	items, _ = s.remindListItems("")
	if len(items) != 1 || items[0]["estat"] != "actiu" {
		t.Fatalf("després de resume: %v", items)
	}
	// cancel: esborrat, la llista queda buida
	if _, err := s.remindEdit(j.ID, "cancel", ""); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	items, _ = s.remindListItems("")
	if len(items) != 0 {
		t.Fatalf("després de cancel: %v", items)
	}
	// id inexistent: error clar, no panic
	if _, err := s.remindEdit("remind-xaloc-inexistent", "cancel", ""); err == nil {
		t.Fatal("id inexistent havia de fallar")
	}
	// reschedule amb hora passada: rebutjat
	j2, err := saveWindReminder(s, "xaloc", at, "Tanca les finestres")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.remindEdit(j2.ID, "reschedule", "2020-01-01T00:00:00Z"); err == nil {
		t.Fatal("hora passada havia de fallar")
	}
}

// TestRemindEditIsScopedToTheAccount: un recordatori d'un altre compte
// no és editable (windRoutineVisibleID fa el mateix filtre que el panell).
func TestRemindEditIsScopedToTheAccount(t *testing.T) {
	s := remindTestServer(t)
	at := time.Now().Add(2 * time.Hour).Format(time.RFC3339)
	j, err := saveWindReminder(s, "xaloc", at, "Vigila el foc")
	if err != nil {
		t.Fatal(err)
	}
	other := remindTestServer(t)
	if _, err := other.remindEdit(j.ID, "cancel", ""); err == nil {
		t.Fatal("un altre servidor no pot esborrar el recordatori")
	}
}
