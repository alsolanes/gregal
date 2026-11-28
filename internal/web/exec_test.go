package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/procs"
)

// Engegar, llegir i aturar un procés per l'API.
func TestExecCicle(t *testing.T) {
	s, _ := fileTestServer(t)
	w := httptest.NewRecorder()
	s.handleExec(w, httptest.NewRequest("POST", "/api/exec", strings.NewReader(`{"cmd":"echo hola-api"}`)))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	id, _ := out["id"].(string)
	if id == "" {
		t.Fatalf("sense id: %v", out)
	}
	p := agent.Procs().Get(id)
	if p == nil || !p.Wait(5*time.Second) {
		t.Fatal("el procés no ha acabat")
	}

	w2 := httptest.NewRecorder()
	s.handleExecOutput(w2, httptest.NewRequest("GET", "/api/exec/output?id="+id, nil))
	var res struct {
		Lines []procs.Line `json:"lines"`
		Done  bool         `json:"done"`
	}
	json.Unmarshal(w2.Body.Bytes(), &res)
	if !res.Done || len(res.Lines) != 1 || res.Lines[0].Text != "hola-api" {
		t.Fatalf("%+v", res)
	}

	w3 := httptest.NewRecorder()
	s.handleExec(w3, httptest.NewRequest("GET", "/api/exec", nil))
	if !strings.Contains(w3.Body.String(), id) {
		t.Fatalf("la llista no té el procés: %s", w3.Body.String())
	}
}

// El terminal no és una porta del darrere: el que l'agent té denegat,
// tampoc s'engega des d'aquí.
func TestExecRespectaPolitica(t *testing.T) {
	s, _ := fileTestServer(t)
	w := httptest.NewRecorder()
	s.handleExec(w, httptest.NewRequest("POST", "/api/exec", strings.NewReader(`{"cmd":"sudo rm -rf /"}`)))
	if w.Code != 403 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
