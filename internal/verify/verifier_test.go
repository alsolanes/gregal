package verify

import (
	"testing"
)

// El prompt actual demana la línia en anglès; la catalana d'abans continua
// valent (revisors antics, logs reprocessats).
func TestParseVerdictAngles(t *testing.T) {
	if v := ParseVerdict("VERDICT: APPROVED\nLooks good."); !v.Approved {
		t.Fatal("VERDICT: APPROVED ha de ser aprovat")
	}
	if v := ParseVerdict("VERDICT: NEEDS REVISION\n- bug on line 3"); v.Approved {
		t.Fatal("VERDICT: NEEDS REVISION ha de demanar revisió")
	}
}

func TestParseStrictWithoutVerdict(t *testing.T) {
	v := ParseVerdict("Em sembla bé en general.")
	if v.Approved {
		t.Fatal("sense veredicte explícit no s'aprova")
	}
}

func TestDidRealWork(t *testing.T) {
	if DidRealWork(3, 3, "") {
		t.Fatal("sense escriptures ni diff = sense feina real")
	}
	if DidRealWork(3, 3, "  \n ") {
		t.Fatal("diff en blanc = sense feina real")
	}
	if !DidRealWork(3, 4, "") {
		t.Fatal("journal crescut = feina real")
	}
	if !DidRealWork(3, 3, "M fitxer.go") {
		t.Fatal("diff no buit = feina real")
	}
}
