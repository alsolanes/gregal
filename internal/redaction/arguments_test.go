package redaction

import "testing"

func TestValidObjectAndCredentialDetection(t *testing.T) {
	r := NewRedactor(RedactOptions{Secrets: []string{"test-secret-value"}})
	for _, v := range []string{`{}`, `{"one":{"k":2},"two":[{"k":true},null,"a"]}`, `{"n":9007199254740993}`} {
		if !ValidObject(v) || !r.SafeArguments(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{``, `{}{}`, `null`, `[]`, `{"a":1,"A":2}`, `{"k":{},"k":[]}`, `{"a":[{"b":1,"b":2}]}`, `{"k":`} {
		if ValidObject(v) || r.SafeArguments(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{`{"header":[{"Api-Key":"abc"}]}`, `{"command":"test\u002dsecret-value"}`, `{"auth":{"password":"x"}}`} {
		if !ValidObject(v) || r.SafeArguments(v) {
			t.Fatal("credential detection failed")
		}
	}
}
