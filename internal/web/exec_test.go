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

func TestExecAndToolsStayInStartingSession(t *testing.T) {
	owner, other := &Server{id: "process-owner"}, &Server{id: "different-session"}
	p, err := agent.Procs().Start(owner.id, t.TempDir(), "echo fixture-output")
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Procs().Forget(p.ID)
	if !p.Wait(5 * time.Second) {
		t.Fatal("fixture did not finish")
	}
	for _, s := range []*Server{other, {}} {
		list := httptest.NewRecorder()
		s.handleExec(list, httptest.NewRequest("GET", "/api/exec", nil))
		if strings.Contains(list.Body.String(), "fixture-output") {
			t.Fatal("listed another session's process")
		}
		for _, action := range []string{"stream", "output", "kill"} {
			w := httptest.NewRecorder()
			switch action {
			case "stream":
				s.handleExecStream(w, httptest.NewRequest("GET", "/api/exec/stream?id="+p.ID, nil))
			case "output":
				s.handleExecOutput(w, httptest.NewRequest("GET", "/api/exec/output?id="+p.ID, nil))
			case "kill":
				s.handleExecKill(w, httptest.NewRequest("POST", "/api/exec/kill", strings.NewReader(`{"id":"`+p.ID+`"}`)))
			}
			if w.Code != 404 || strings.Contains(w.Body.String(), "fixture-output") {
				t.Fatalf("unexpected %s response: %d", action, w.Code)
			}
		}
	}
	for _, tool := range []string{"bash_output", "bash_kill"} {
		args := `{"id":"` + p.ID + `"}`
		if _, _, err := agent.ExecSess(other.id, tool, args); err == nil {
			t.Fatalf("%s allowed in a different session", tool)
		}
		if _, _, err := agent.ExecSess(owner.id, tool, args); err != nil {
			t.Fatalf("%s denied in owner session: %v", tool, err)
		}
	}
}
