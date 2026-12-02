package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func drassanaCall(t *testing.T, s *Server, method, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleDrassana(rec, httptest.NewRequest(method, "/api/drassana", strings.NewReader(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestDrassanaAPI(t *testing.T) {
	s := backlogServer(t) // dades i projecte temporals
	t.Cleanup(drassanaStopAll)

	code, out := drassanaCall(t, s, http.MethodGet, "")
	if code != 200 || out["state"] != nil || out["forge"] == "" {
		t.Fatalf("GET sense recorregut: %d %+v", code, out)
	}

	plan := `# Plan: Prova\n## P1 — Una cosa\nwhy: w\ncriteria:\n- c\n`
	code, out = drassanaCall(t, s, http.MethodPost, `{"action":"validate","plan":"`+plan+`"}`)
	if code != 200 || out["ok"] != true {
		t.Fatalf("validate: %d %+v", code, out)
	}
	p := out["plan"].(map[string]any)
	if p["base"] != "drassana" || p["from"] != "main" {
		t.Fatalf("pla: %+v", p)
	}
	code, out = drassanaCall(t, s, http.MethodPost, `{"action":"validate","plan":"# Plan: x\n## P1 — a\nwhy: w\n"}`)
	if code != 400 || !strings.Contains(out["error"].(string), "criterion") {
		t.Fatalf("un pla dolent: %d %+v", code, out)
	}
	code, out = drassanaCall(t, s, http.MethodPost, `{"action":"answer","piece":"P1"}`)
	if code != 400 {
		t.Fatalf("respondre sense recorregut: %d %+v", code, out)
	}
	code, _ = drassanaCall(t, s, http.MethodPost, `{"action":"fly"}`)
	if code != 400 {
		t.Fatalf("acció desconeguda: %d", code)
	}
	code, _ = drassanaCall(t, s, http.MethodPost, `{"action":"attack"}`)
	if code != 400 {
		t.Fatalf("attack sense issue: %d", code)
	}
}
