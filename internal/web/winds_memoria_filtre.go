package web

import (
	"strings"
	"unicode"
)

// Els xats reals van acabar amb la memòria plena de notes que no eren de
// la persona: «Pregunta pel temps a Barcelona», «Ahir va rebre una
// explicació…», i fets trets de la resposta del vent (tres correus
// inventats van quedar desats com a «Forma part de l'AFA»). L'extractor ja
// no veu la resposta, i el que torna passa per aquests dos filtres.

// memoryRequestStarts són maneres de descriure la conversa, no la persona.
var memoryRequestStarts = []string{
	"pregunta ", "ha preguntat", "va preguntar", "demana ", "ha demanat", "va demanar", "vol saber",
	"ahir ", "avui ", "va rebre", "ha rebut", "es refereix", "dubta ", "corregeix ",
	"asks ", "asked ", "wants to know", "received ", "requested ", "refers to", "yesterday ", "today ",
	"pregunta por", "ha preguntado", "pide ", "quiere saber", "ayer ", "hoy ",
}

// memoryWords torna les paraules de quatre lletres o més, plegades.
func memoryWords(text string) []string {
	return strings.FieldsFunc(foldText(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// durableUserFact diu si una nota es pot desar: no descriu la conversa i
// la major part del que afirma surt de les paraules de la persona.
func durableUserFact(fact, said string) bool {
	folded := foldText(strings.TrimSpace(fact))
	if folded == "" {
		return false
	}
	for _, start := range memoryRequestStarts {
		if strings.HasPrefix(folded, start) {
			return false
		}
	}
	heard := map[string]bool{}
	for _, w := range memoryWords(said) {
		if len(w) >= 4 {
			heard[stem(w)] = true
		}
	}
	total, found := 0, 0
	for _, w := range memoryWords(fact) {
		if len(w) < 5 {
			continue
		}
		total++
		if heard[stem(w)] {
			found++
		}
	}
	// Una nota sense cap paraula de pes no es pot comprovar: fora.
	return total > 0 && found*2 >= total
}

// stem talla la paraula perquè «compra», «comprat» i «compres» comptin igual.
func stem(word string) string {
	r := []rune(word)
	if len(r) > 5 {
		r = r[:5]
	}
	return string(r)
}

// recentNotes torna les últimes n notes: les antigues ja no es repeteixen,
// les recents sí que cal ensenyar-les perquè no es tornin a aprendre.
func recentNotes(notes []string, n int) []string {
	if len(notes) > n {
		return notes[len(notes)-n:]
	}
	return notes
}
