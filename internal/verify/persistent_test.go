package verify

import (
	"strings"
	"testing"
)

func TestPersistentReviewRepairNamesCriterionWithoutEchoingText(t *testing.T) {
	const raw = `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"<title>Prova</title>","detail":"Títol comprovat"},{"id":2,"status":"MET","quote":"NEVER_ECHO","detail":"Mida comprovada"}],"next":""}`
	_, err := ParsePersistentReview(raw, 2, "<title>Prova</title>")
	if err == nil || !strings.Contains(err.Error(), "criterion 2") || strings.Contains(err.Error(), "NEVER_ECHO") {
		t.Fatal(err)
	}
}

func TestPersistentReviewRequiresCompleteGroundedDecision(t *testing.T) {
	yes := `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"s'han venut 12","detail":"s'indica la quantitat"}],"next":""}`
	proof := "A les deu s'han\n  venut 12 peces."
	if v, e := ParsePersistentReview("\x60\x60\x60json\n"+yes+"\n\x60\x60\x60", 1, proof); e != nil || v.Verdict != PersistentMet {
		t.Fatalf("%+v %v", v, e)
	}
	for _, pair := range [][2]string{
		{"12", "14"}, {"s'han venut 12", "12"}, {`,"next":""`, ""}, {`"next":""`, `"next":null`},
		{`"id":1`, `"id":2`}, {`"id":1`, `"ID":1`}, {`"status":"MET"`, `"status":"OPEN"`},
		{`"id":1`, `"id":2,"id":1`}, {`"verdict"`, `"verdict":"BLOCKED","verdict"`},
		{`"verdict":"MET"`, `"verdict":"CONTINUE"`},
		{`"next":""`, `"next":"","complete":true`},
	} {
		raw := strings.Replace(yes, pair[0], pair[1], 1)
		if _, e := ParsePersistentReview(raw, 1, proof); e == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	// Met, with something still worth improving.
	if v, e := ParsePersistentReview(strings.Replace(yes, `"next":""`, `"next":"Digues qui les va comprar"`, 1), 1, proof); e != nil || v.Verdict != PersistentMet || v.Next == "" {
		t.Errorf("%+v %v", v, e)
	}
	for _, raw := range []string{"MET", yes + " " + yes, yes + " extra", "I think " + yes, "", yes[:len(yes)-1]} {
		if _, e := ParsePersistentReview(raw, 1, proof); e == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	if _, e := ParsePersistentReview(yes, 2, proof); e == nil {
		t.Fatal("missing requirement")
	}
}
