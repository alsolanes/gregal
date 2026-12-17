package agent

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var reVerbFormat = regexp.MustCompile(`%[a-z]`)

// Les dues taules de textos del motor han de tenir les mateixes claus i els
// mateixos verbs de format en el mateix ordre: si no, un avís surt amb la
// clau crua o amb «%!d(string=…)» en una de les dues llengües.
func TestTotsElsEventsTenenText(t *testing.T) {
	for clau, ca := range textosMotor {
		en, ok := textosMotorEn[clau]
		if !ok {
			t.Errorf("%s: sense text en anglès", clau)
			continue
		}
		if a, b := strings.Join(reVerbFormat.FindAllString(ca, -1), ""), strings.Join(reVerbFormat.FindAllString(en, -1), ""); a != b {
			t.Errorf("%s: verbs de format diferents (ca %q, en %q)", clau, a, b)
		}
	}
	for clau := range textosMotorEn {
		if _, ok := textosMotor[clau]; !ok {
			t.Errorf("%s: sense text en català", clau)
		}
	}
	// Cada clau que el motor emet ha de ser a la taula.
	reClau := regexp.MustCompile(`(?:notaClau|avisClau)\("([a-zA-Z.]+)"`)
	fitxers, _ := os.ReadDir(".")
	for _, f := range fitxers {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reClau.FindAllStringSubmatch(string(src), -1) {
			if _, ok := textosMotor[m[1]]; !ok && m[1] != "app.repetida" {
				t.Errorf("%s: el motor emet %s i no té text", f.Name(), m[1])
			}
		}
	}
}

// Un avís amb arguments surt sencer en les dues llengües, sense restes de
// format; abans «compact.fallida» acabava en «%!(EXTRA string=…)».
func TestMissatgeEnLesDuesLlengues(t *testing.T) {
	e := notaClau("compact.fallida", "context massa llarg")
	for _, lang := range []string{"ca", "en"} {
		got := e.MissatgeEn(lang)
		if strings.Contains(got, "%!") || !strings.Contains(got, "context massa llarg") {
			t.Errorf("%s: %q", lang, got)
		}
	}
	r := avisClau("app.reintentModel", "agent: el model no respon")
	if ca, en := r.MissatgeEn("ca"), r.MissatgeEn("en"); !strings.Contains(ca, "ho torno a demanar") || !strings.Contains(en, "asking again") {
		t.Errorf("reintent: ca %q, en %q", ca, en)
	}
	if got := (Event{Text: "text lliure"}).MissatgeEn("en"); got != "text lliure" {
		t.Errorf("un event sense clau ha de sortir tal com és: %q", got)
	}
}
