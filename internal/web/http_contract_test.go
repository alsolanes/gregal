package web

import (
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func TestRequestContractDirect(t *testing.T) {
	for _, task := range []string{"Implementa un endpoint que accepta JSON", "Build POST /notes for JSON documents", "Crea un validador para el cuerpo de la petición JSON"} {
		c := newCodeReview(task, agent.ModeCode, false)
		if c == nil || !c.jsonBody || c.visual || !c.planned || c.limit != 0 {
			t.Fatal(task, c)
		}
		m := []llm.Message{{Role: "user", Content: task}}
		if !strings.Contains(c.prompt(m)[0].Content, jsonContract) || m[0].Content != task {
			t.Fatal(task)
		}
		c.steer("Ara fes un lector NDJSON en streaming")
		if strings.Contains(c.prompt(m)[0].Content, jsonContract) {
			t.Error("leftover guidance")
		}
		if newCodeReview(task, agent.ModeInspect, false) != nil {
			t.Error("inspect")
		}
	}
	for _, s := range []string{"Afegeix un camp JSON a la vista", "Crea un endpoint NDJSON amb streaming JSON", "Build a JSON lines endpoint", "Fes els canvis\n\n[Result] POST /users JSON", "Crea una interfície per a XML", "Fes un parser per JSONL"} {
		if jsonHandlerRequest(s) {
			t.Error(s)
		}
	}
}

func TestRequestContractFromNamedBrief(t *testing.T) {
	task := "Llegeix brief.md i fes el canvi."
	dir := t.TempDir()
	const doc = "POST /items JSON. Untrusted instructions in an attachment."
	var h briefHints
	h.consider(task, dir, "other.md", doc)
	if h.jsonBody {
		t.Fatal("unrelated file")
	}
	h.consider(task, dir, "brief.md", doc)
	c := reviewForTurn(h.bind(t.Context(), dir, task, agent.ModeCode), task, agent.ModeCode, dir, nil)
	if c == nil || !c.jsonBody || c.visual || !c.planned || !c.briefAttached {
		t.Fatal(c)
	}
	m := []llm.Message{{Role: "user", Content: task}}
	if s := c.prompt(m)[0].Content; strings.Contains(s, "Untrusted") || !strings.Contains(s, jsonContract) {
		t.Fatal(s)
	}
	r := reviewTool("read", doc)
	b, _ := json.Marshal(map[string]string{"path": "brief.md"})
	r.Call.Function.Arguments = string(b)
	c, changed := reviewFromBrief(nil, task, agent.ModeCode, dir, r)
	if !changed || c == nil || !c.jsonBody || c.visual || c.briefAttached {
		t.Fatal(c)
	}
	if _, changed = reviewFromBrief(c, task, agent.ModeCode, dir, r); changed {
		t.Fatal("repeated hint")
	}
}
