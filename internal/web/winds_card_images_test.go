package web

import (
	"context"
	"strings"
	"testing"
)

func fakeCardImages(t *testing.T, found map[string]string) *[]string {
	t.Helper()
	var asked []string
	old := cardImageSearch
	cardImageSearch = func(_ context.Context, q string, _ int) (string, error) {
		asked = append(asked, q)
		if u, ok := found[q]; ok {
			return "1. " + q + "\n   image: " + u + "\n   page: https://commons.wikimedia.org/x\n", nil
		}
		return "No images found.", nil
	}
	t.Cleanup(func() { cardImageSearch = old })
	return &asked
}

// El model tanca la llista d'items abans d'hora («}],"pick":true},{…»): la
// targeta es repara i cada cosa troba la seva foto; les xifres també es reparen.
func TestBrokenCardJSONIsRepaired(t *testing.T) {
	fakeCardImages(t, map[string]string{"Cheetah": "https://upload.wikimedia.org/c.jpg", "Leopard": "https://upload.wikimedia.org/l.jpg"})
	s := &Server{}
	in := "```gregal-compare\n{\"title\":\"Guepard vs. lleopard\",\"items\":[{\"name\":\"Guepard\",\"image_query\":\"Cheetah\",\"facts\":{\"Pes\":\"40-60 kg\"}],\"pick\":true},{\"name\":\"Lleopard\",\"image_query\":\"Leopard\",\"facts\":{\"Pes\":\"30-90 kg\",}}],\"verdict\":\"Dos felins.\"}\n```"
	out := s.windCardImages(in)
	if !strings.Contains(out, "c.jpg") || !strings.Contains(out, "l.jpg") || !strings.Contains(out, `"verdict":"Dos felins."`) {
		t.Fatalf("not repaired:\n%s", out)
	}
	facts := s.windCardImages("```gregal-facts\n{\"facts\":[{\"value\":\"30 m\",\"label\":\"llarg\"},{\"value\":\"150 t\",\"label\":\"pes\"}\n```")
	if !strings.Contains(facts, `{"facts":[{"label":"llarg","value":"30 m"},{"label":"pes","value":"150 t"}]}`) {
		t.Fatalf("facts not closed:\n%s", facts)
	}
	for in, want := range map[string]string{
		`{"a":[1,2}`:          `{"a":[1,2]}`,
		`{"a":"x}]y","b":1,}`: `{"a":"x}]y","b":1}`,
		`{"a":{"b":"c\"]"}`:   `{"a":{"b":"c\"]"}}`,
	} {
		if got := balanceJSON(in); got != want {
			t.Errorf("balanceJSON(%s) = %s, want %s", in, got, want)
		}
	}
}
