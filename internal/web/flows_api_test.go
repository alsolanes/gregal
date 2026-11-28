package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/flow"
)

func servidorAmbFluxos(t *testing.T) (*Server, string) {
	t.Helper()
	proj := t.TempDir()
	s := &Server{cfg: &config.Config{}, cwd: proj, mode: "code"}
	return s, proj
}

func grafDeProva() *flow.Flow {
	return &flow.Flow{
		Name: "revisió",
		Desc: "llegeix i comenta",
		Nodes: []flow.Node{
			{ID: "llegeix", Kind: flow.KindTool, Title: "Llegeix", Tool: "read", Args: `{"path":"calc.go"}`},
			{ID: "comenta", Kind: flow.KindAgent, Title: "Comenta", Task: "Comenta {{llegeix}}"},
		},
		Edges: []flow.Edge{{From: "llegeix", To: "comenta"}},
	}
}

func TestAPIFluxosDesaLlistaCarregaEsborra(t *testing.T) {
	s, proj := servidorAmbFluxos(t)

	cos, _ := json.Marshal(map[string]any{"flow": grafDeProva()})
	w := httptest.NewRecorder()
	s.handleFlowSave(w, httptest.NewRequest("POST", "/api/flows/save", strings.NewReader(string(cos))))
	if w.Code != 200 {
		t.Fatalf("desar: %d %s", w.Code, w.Body)
	}
	// Ha d'anar al projecte de la sessió, no enlloc més.
	if _, err := os.Stat(filepath.Join(proj, ".gregal", "flows", "revisi.json")); err != nil {
		t.Fatalf("no s'ha escrit al projecte: %v", err)
	}

	w = httptest.NewRecorder()
	s.handleFlows(w, httptest.NewRequest("GET", "/api/flows", nil))
	var llistat struct {
		Flows []flow.Resum `json:"flows"`
	}
	json.Unmarshal(w.Body.Bytes(), &llistat)
	if len(llistat.Flows) != 1 || llistat.Flows[0].Passos != 2 {
		t.Fatalf("llistat=%+v", llistat.Flows)
	}

	w = httptest.NewRecorder()
	s.handleFlowLoad(w, httptest.NewRequest("GET", "/api/flows/load?name=revisió", nil))
	var carregat struct {
		Flow *flow.Flow `json:"flow"`
	}
	json.Unmarshal(w.Body.Bytes(), &carregat)
	if carregat.Flow == nil || len(carregat.Flow.Edges) != 1 {
		t.Fatalf("carregat=%+v", carregat.Flow)
	}

	w = httptest.NewRecorder()
	s.handleFlowDelete(w, httptest.NewRequest("POST", "/api/flows/delete", strings.NewReader(`{"name":"revisió"}`)))
	if w.Code != 200 {
		t.Fatalf("esborrar: %d", w.Code)
	}
	w = httptest.NewRecorder()
	s.handleFlowLoad(w, httptest.NewRequest("GET", "/api/flows/load?name=revisió", nil))
	if w.Code != 404 {
		t.Fatalf("després d'esborrar volia 404, tinc %d", w.Code)
	}
}

// Si l'agent està ocupat, un graf no hi entra pel mig: comparteixen disc.
func TestAPIExecutarAmbAgentOcupatTorna409(t *testing.T) {
	s, _ := servidorAmbFluxos(t)
	if _, err := flow.Desa(s.cwd, grafDeProva()); err != nil {
		t.Fatal(err)
	}
	s.agentBusy = true
	w := httptest.NewRecorder()
	s.handleFlowRun(w, httptest.NewRequest("GET", "/api/flows/run?name=revisió", nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("volia 409, tinc %d", w.Code)
	}
}
