package cli

import (
	"regexp"

	"testing"
)

func TestClauDelServidorEsDesaIEsReaprofita(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	k1, err := claveServidor()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[2-9a-hjkmnp-z]{5}(-[2-9a-hjkmnp-z]{5}){3}$`).MatchString(k1) {
		t.Fatalf("format de la clau: %q", k1)
	}
	k2, _ := claveServidor()
	if k1 != k2 {
		t.Fatal("la clau ha de ser la mateixa entre arrencades")
	}
}
