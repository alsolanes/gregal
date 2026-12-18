package web

import "testing"

// Una pregunta sobre si una cosa es pot fer es contesta; no engega un
// encàrrec en segon pla. Demanar-ho amb educació continua sent demanar-ho.
func TestFeasibilityQuestionIsNotWork(t *testing.T) {
	before := map[string]bool{}
	for _, m := range []string{
		"Pots fer una web del Barça amb un joc?",
		"Em pots escriure un script en python per renombrar fitxers?",
		"Fes una web sobre el Barça, pot ser en three.js?",
		"Vull una web del castell de Calaf",
	} {
		before[m] = tempestaWantsWork(m)
	}
	for _, m := range []string{
		"Vull fer que el meu editor desi sol. És possible?",
		"Necessito un informe en pdf, es pot fer des del mòbil?",
		"I want a landing page, is that possible here?",
	} {
		if tempestaWantsWork(m) {
			t.Errorf("%q és una pregunta, no un encàrrec", m)
		}
	}
	if !tempestaWantsWork("Fes una web sobre el Barça, pot ser en three.js?") || !tempestaWantsWork("Vull una web del castell de Calaf") {
		t.Errorf("els encàrrecs clars han de continuar sent encàrrecs: %v", before)
	}
	// La forma educada es decideix com abans d'aquesta regla: com la mateixa
	// frase sense l'interrogant.
	for polite, plain := range map[string]string{
		"Pots fer una web del Barça amb un joc?":                      "Pots fer una web del Barça amb un joc",
		"Em pots escriure un script en python per renombrar fitxers?": "Em pots escriure un script en python per renombrar fitxers",
	} {
		if tempestaWantsWork(polite) != tempestaWantsWork(plain) {
			t.Errorf("%q no s'ha de tractar diferent per l'interrogant", polite)
		}
	}
}
