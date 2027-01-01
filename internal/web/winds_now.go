package web

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"gregal/internal/companion"
)

// windNowBrief és la regla del sistema sobre la data: fixa, sense cap data.
// Ni l'hora ni la data no hi van: el system va abans de tot l'historial, i un
// canvi al mig (un minut, o «morning» que passa a «afternoon») feia tornar a
// processar tot el que ve després a cada missatge — amb un model local,
// minuts; amb un proveïdor al núvol, l'historial sencer sense memòria cau. La
// data i l'hora exactes van al final del missatge de l'usuari (windClockTag).
// Sense data el model se l'inventa: un torn del Ventet va respondre «Demà és
// dijous, 12 de febrer de 2026» quan era dijous, 12 de novembre de 2026.
func windNowBrief() string {
	return "\n\nNOW: today's date and the exact time are in brackets at the end of the user's latest message ([time now: …]). Any date, weekday, month or relative day (today, tomorrow, yesterday, this weekend) you mention must come from there — never guess or compute it from memory."
}

// windZone és la zona horària en què l'assistent parla de l'hora: la de
// l'etiqueta [time now] i, per tant, la de les hores que el model torna a
// escriure (un recordatori «a les 09:00»). Tot el que llegeix o escriu una
// hora per al model ha de passar per aquí; si no, en un servidor en UTC el
// model veu una hora i el recordatori sona en una altra.
func windZone() *time.Location {
	if loc, err := time.LoadLocation("Europe/Madrid"); err == nil {
		return loc
	}
	return time.Local
}

func madridTime(t time.Time) time.Time {
	return t.In(windZone())
}

// windClockTag és la data i l'hora exactes, enganxades al final del missatge
// de l'usuari (la part que ja canvia a cada torn) i no al prompt del sistema.
func windClockTag(t time.Time) string {
	return "\n\n[time now: " + madridTime(t).Format("Monday, 2 January 2006, 15:04 MST") + "]"
}

// windLanguageRule és la regla fixa de l'idioma; quin és, ho diu l'etiqueta
// del missatge (windTurnTag). Abans era un bloc del system que depenia del
// missatge: un «ok» (massa curt per detectar-ne l'idioma) el treia, el
// següent missatge el tornava a posar i el prefix es trencava.
const windLanguageRule = "\n\nLANGUAGE: when the tag at the end of the user's latest message says «reply in X», use X for conversation, preserving any language the user requests for the deliverable — every member's lines in a group and the quick-reply options too — even if earlier messages were in another language. Titles of books, songs or places keep their original language. An explicit language or translation request takes priority. For a short ambiguous follow-up continue in the conversation language. Never echo the tag."

// windTurnTag és l'etiqueta que va al final de cada missatge de l'usuari:
// data i hora d'enviament i, si se sap, l'idioma de la resposta. Es refà
// igual a cada torn a partir del Ts i del text desats (windChatTurns), així
// el que es va enviar torna idèntic i el proveïdor en reaprofita la memòria cau.
func windTurnTag(t time.Time, msg string) string {
	tag := windClockTag(t)
	if lang := companion.DetectLangName(msg); lang != "" {
		tag = strings.TrimSuffix(tag, "]") + " · reply in " + lang + "]"
	}
	return tag
}

var windAnalysisRequest = regexp.MustCompile(`(?i)(^|[^\pL])(?:analitz\pL*|an[aàá]lisi[s]?|analy[sz]\pL*|analiza\pL*|calcul\pL*|compar(?:a\pL*|es?|ed|ing|isons?)|recoman\pL*|recommend\pL*)(?:$|[^\pL])`)

// windNowExactBrief és la línia completa, amb hora, per a les crides soltes
// (sense historial ni memòria cau a reaprofitar).
func windNowExactBrief() string {
	t := madridTime(time.Now())
	return fmt.Sprintf("\n\nNOW: %s, %s (%s). Any date, weekday, month or relative day (today, tomorrow, yesterday, this weekend) you mention must come from this line — never guess or compute it from memory.",
		t.Format("Monday, 2 January 2006"), t.Format("15:04"), t.Format("MST"))
}
