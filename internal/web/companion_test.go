package web

import (
	"encoding/json"

	"os"
	"path/filepath"
	"strings"
	"testing"
)

func companionTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	s := goalTestServer(t)
	home := t.TempDir()
	t.Setenv("GREGAL_MEMORY", filepath.Join(home, ".config", "gregal", "memory.md"))
	return s, home
}

func TestCompanionAcceptWritesUserMemory(t *testing.T) {
	s, home := companionTestServer(t)

	fact := "Fa servir una e-bike per anar a la feina cada dia"
	// Simulem que el model ha proposat aquest fet (queueCompanionSuggestion
	// en un run real); aquí el parem directament al buidor compartit.
	companionSuggests.Store(s, companionSuggestion{State: "ready", Facts: []string{fact}})

	rec := postJSON(t, s.handleCompanionMemory, `{"action":"accept","fact":"`+fact+`"}`)
	if rec.Code != 200 {
		t.Fatalf("accept: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK    bool     `json:"ok"`
		Total int      `json:"total"`
		Notes []string `json:"notes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.OK || resp.Total != 1 || len(resp.Notes) != 1 || !strings.Contains(resp.Notes[0], "e-bike") {
		t.Fatalf("accept hauria de desar 1 nota: %+v", resp)
	}
	// La memòria és la d'usuari real de config (GREGAL_MEMORY al test home).
	raw, err := os.ReadFile(filepath.Join(home, ".config", "gregal", "memory.md"))
	if err != nil || !strings.Contains(string(raw), "e-bike") {
		t.Fatalf("la nota no ha arribat al fitxer: %v %q", err, string(raw))
	}
	// La proposta queda consumida (no es pot acceptar dues vegades).
	rec2 := postJSON(t, s.handleCompanionMemory, `{"action":"accept","fact":"`+fact+`"}`)
	if rec2.Code != 404 {
		t.Fatalf("re-accept hauria de ser 404: %d", rec2.Code)
	}
}

func TestCompanionAcceptRejectsUnproposedFact(t *testing.T) {
	s, _ := companionTestServer(t)
	rec := postJSON(t, s.handleCompanionMemory, `{"action":"accept","fact":"mai proposat"}`)
	if rec.Code != 404 {
		t.Fatalf("accept d'una proposta inexistent: %d", rec.Code)
	}
}
