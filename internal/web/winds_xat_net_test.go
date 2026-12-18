package web

import (
	"strings"
	"testing"
)

func TestCleanSilence(t *testing.T) {
	cases := []struct {
		in, want string
		silent   bool
	}{
		{"(res)", "", true},
		{"(no res)", "", true},
		{"**(No res)**.", "", true},
		{"No hi ha cap novetat: només canvia el comptador.\n(res)", "No hi ha cap novetat: només canvia el comptador.", false},
		{"Ha sortit el model nou. (res)", "Ha sortit el model nou.", false},
		{"Ha sortit el model nou.\n\n`(no res)`", "Ha sortit el model nou.", false},
		{"El partit comença a les 20:45.", "El partit comença a les 20:45.", false},
		{"No queda res per fer (res pendent).", "No queda res per fer (res pendent).", false},
	}
	for _, c := range cases {
		got, silent := cleanSilence(c.in)
		if got != c.want || silent != c.silent {
			t.Errorf("cleanSilence(%q) = %q, %v; volia %q, %v", c.in, got, silent, c.want, c.silent)
		}
	}
}

func TestNarracionsKeepOnlyTheLastAnnouncement(t *testing.T) {
	var tt tornText
	tt.token("Ho busco.")
	tt.fita()
	tt.token("Miro els números reals abans de dir-te res.")
	tt.fita()
	tt.token("Sí, és possible, i els números li donen la raó.")
	got := tt.narracions("Sí, és possible, i els números li donen la raó.")
	if len(got) != 1 || got[0] != "Miro els números reals abans de dir-te res." {
		t.Fatalf("narracions = %q", got)
	}
}

func TestNarracionsKeepRealContent(t *testing.T) {
	var tt tornText
	long := "He trobat tres fonts:\n- la primera\n- la segona"
	tt.token(long)
	tt.fita()
	tt.token("Ara comprovo la tercera.")
	tt.fita()
	got := tt.narracions("Resposta final.")
	if len(got) != 2 || got[0] != long {
		t.Fatalf("el contingut de debò s'ha de conservar: %q", got)
	}
}

// A la rotllana la narració es desa amb la resposta: els anuncis no hi van.
func TestAmbNarracionsDropsAnnouncements(t *testing.T) {
	got := ambNarracions([]string{"Ho busco.", "Ho miro si existeix i què se'n sap."}, "**Del model nou no en surt res.**")
	if got != "**Del model nou no en surt res.**" {
		t.Fatalf("ambNarracions = %q", got)
	}
	table := "| A | B |\n|---|---|\n| 1 | 2 |"
	if got := ambNarracions([]string{table}, "Resum."); !strings.HasPrefix(got, table) {
		t.Fatalf("una taula dita abans s'ha de conservar: %q", got)
	}
}

func TestCapitalized(t *testing.T) {
	if got := capitalized("  el joc està fet, però no es pot obrir."); got != "El joc està fet, però no es pot obrir." {
		t.Fatalf("capitalized = %q", got)
	}
	if got := capitalized("àrea feta"); got != "Àrea feta" {
		t.Fatalf("capitalized = %q", got)
	}
	if capitalized("") != "" {
		t.Fatal("buit")
	}
}
