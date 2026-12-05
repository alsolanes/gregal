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

// Les dues captures de la comparació d'auriculars: la resposta es tallava a
// «…una» i la continuació començava amb una tanca (```). Amb aquella tanca al
// mig, aquí el bloc es tancava a «una» (el mig JSON reparat i reescrit, amb les
// claus ordenades), la resta del JSON quedava com a text i la tanca de debò
// n'obria un de nou amb la prosa que venia després. Sense la tanca (com ho
// enganxa ara continuaTallat) és una sola targeta amb títol i veredicte.
func TestComparacioTalladaAmbTancaALaContinuacio(t *testing.T) {
	fakeCardImages(t, nil)
	s := &Server{}
	tros1 := "```gregal-compare\n{\"items\":[{\"name\":\"A\",\"image_query\":\"A\",\"facts\":{\"Categoria\":\"Tancats\",\"Pes\":\"Una "
	tros2 := "mica més de pes per disseny segellat\"}},{\"name\":\"B\",\"image_query\":\"B\",\"facts\":{\"Pes\":\"Lleuger\"}}],\"title\":\"Millors auriculars\",\"verdict\":\"El B.\"}\n```\n\nLa regla d'or: els oberts sonen millor."
	trencat := s.windCardImages(tros1 + "```\n" + tros2)
	if !strings.Contains(trencat, "\nmica més") || strings.Count(trencat, "```") != 3 {
		t.Fatalf("no reprodueix el cas de la captura:\n%s", trencat)
	}
	bo := s.windCardImages(tros1 + tros2)
	if strings.Count(bo, "```") != 2 || !strings.Contains(bo, `"title":"Millors auriculars"`) || !strings.Contains(bo, `"verdict":"El B."`) || !strings.HasSuffix(bo, "```\n\nLa regla d'or: els oberts sonen millor.") {
		t.Fatalf("la targeta sencera no surt bé:\n%s", bo)
	}
}
