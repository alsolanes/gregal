package tools

import (
	"testing"
)

func TestParseQuestionObjectOptions(t *testing.T) {
	input := `{"query": "Vols procedir?", "options": [{"label": "Sí", "description": "Continua"}, {"label": "No"}]}`
	q, opts, err := ParseQuestion(input)
	if err != nil {
		t.Fatalf("ParseQuestion error: %v", err)
	}
	if q != "Vols procedir?" {
		t.Fatalf("query: volia 'Vols procedir?', obtingut %q", q)
	}
	if len(opts) != 2 || opts[0].Label != "Sí" || opts[0].Description != "Continua" || opts[1].Label != "No" {
		t.Fatalf("options: %+v", opts)
	}
}

func TestParseQuestionValidation(t *testing.T) {
	if _, _, err := ParseQuestion(`{"options": ["A"]}`); err == nil {
		t.Fatal("esperava error amb query buida")
	}
	if _, _, err := ParseQuestion(`{"query": "Hola", "options": []}`); err == nil {
		t.Fatal("esperava error amb options buit")
	}
	if _, _, err := ParseQuestion(`{"query": "Hola", "options": ["1", "2", "3", "4", "5"]}`); err == nil {
		t.Fatal("esperava error amb més de 4 opcions")
	}
}
