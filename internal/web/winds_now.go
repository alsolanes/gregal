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
const windLanguageRule = "\n\nLANGUAGE: when the tag at the end of the user's latest message says «reply in X», write your whole reply in X — every member's lines in a group and the quick-reply options too — even if earlier messages were in another language. Titles of books, songs or places keep their original language."

const windAnalysisTag = " · analysis: use only observed or calculated numbers."

type publicPhotoKey struct{}

var photoOnly = regexp.MustCompile(`(?i)^(?:busca|cerca|mostra['’]?m?|vull|show me|find|search for|mu[ée]strame) (?:una?|a) (?:foto(?:grafia)?|imatge|imagen|photo|picture|image)\b`)
var photoOther = regexp.MustCompile(`(?i)(?:[/\\@]|\b(?:crea|genera|dibuixa|edita|retoca|desa|guarda|arxiu|carpeta|local|meu|meva|adjunt|personal|privat|envia|baixa|publica|afegeix|inserta|send|save|edit|my|download|attach|upload|make|create|generate|mi|mis|descarga)\b)`)

func publicPhotoOnly(msg string) bool {
	return len(msg) <= 340 && photoOnly.MatchString(strings.TrimSpace(msg)) && !photoOther.MatchString(msg)
}

// windTurnTag és l'etiqueta que va al final de cada missatge de l'usuari:
// data i hora d'enviament i, si se sap, l'idioma de la resposta. Es refà
// igual a cada torn a partir del Ts i del text desats (windChatTurns), així
// el que es va enviar torna idèntic i el proveïdor en reaprofita la memòria cau.
func windTurnTag(t time.Time, msg string) string {
	tag := windClockTag(t)
	if windAnalysisRequest.MatchString(msg) && windDataRequest.MatchString(msg) {
		// Keep the reminder next to the request and deterministic across
		// turns. The model must separate calculations from advice.
		tag = strings.TrimSuffix(tag, "]") + windAnalysisTag + " Verify units and totals. No rows means no data, not zero. Preserve the exact output schema. In a grouped export include only the requested groups, never an extra total row unless requested. If recommending a change, propose one test and what to measure, without inventing spending or duration. No arbitrary percentages. Keep the requested format and finish.]"
	}
	if len(msg) <= 400 && quantityQuestion.MatchString(msg) && !windDataRequest.MatchString(msg) {
		tag = strings.TrimSuffix(tag, "]") + " · For simple calculations use the latest corrected quantities, carry over unchanged inputs, and check units. Use one complete expression per total with a single equals sign. Keep intermediate amounts separate. Give just the result and calculation unless asked for detail. For choices, print the totals before naming the cheaper option and give the net difference. Omit break-even estimates unless asked. If an input is missing, give the formula and ask for the input without inventing examples. Stop after the calculation. If asked for a shopping list based on quantities, output one line per missing item with its exact shortfall. Subtract supplies first. Omit alternatives, estimated pack sizes, extras and cards unless requested.]"
	}
	if publicPhotoOnly(msg) {
		tag = strings.TrimSuffix(tag, "]") + " · In a photo attribution request, Catalan «amb la font» means cite the source, not a fountain. For a real photograph request call web_images first using the precise subject, before saying a search is unavailable. Use web_search and web_fetch if needed. Avoid browser scripting or local downloads. Use only exact public image and source URLs from the results. Prefer original publishers, respect all qualifiers. For one photo include just one image and a short attribution linking the source, without thumbnails, guessed URLs, extra options or offers.]"
	}
	if strings.Contains(strings.ToLower(msg), "en equip") || strings.Contains(strings.ToLower(msg), "assistents") {
		tag = strings.TrimSuffix(tag, "]") + " · If the user names people and assigns their roles, keep only the stated responsibilities and names, without adding tasks, volunteers or deadlines. Do not start a team chat unless explicitly requested. For a planning exercise without live prices requested, use clearly labeled estimates within budget. Do not visit stores or run browser scripts.]"
	}
	if strings.Contains(strings.ToLower(msg), "només el csv") || strings.Contains(strings.ToLower(msg), "digues només") {
		tag = strings.TrimSuffix(tag, "]") + " · Output only the requested value, without Markdown, explanations or discussion of ignored instructions. For CSV start directly with the header.]"
	}
	if fileChangeRequest.MatchString(msg) {
		tag = strings.TrimSuffix(tag, "]") + " · When asked to retrieve only a value from a backup, read the backup and output the bare value with no explanation. When explicitly asked to modify a file and verify, apply the requested change before checking. Preserve the named exceptions. Respect read-only, conditional and negative instructions. Only create requested files, never extra pages or linked targets. Inspect the file, use edit or write, then run the requested test directly in a separate call from the project root using its relative path. For a new Python test put test_name.py next to the module, import its local name and run python path/test_name.py. Avoid compound shell commands. For standalone data files use a parser or validate the actual contents. Do not publish or request browser scripting for a source-only check.]"
	}
	if shoppingRequest.MatchString(msg) {
		tag = strings.TrimSuffix(tag, "]") + " · Shopping list: subtract supplies silently. Output only missing items and quantities, one short line per item. No calculation or introductory sentence. No pack suggestions or extra commentary unless requested.]"
	}
	if format := countedReply.FindString(msg); format != "" {
		tag = strings.TrimSuffix(tag, "]") + " · Output constraint: " + format + ". Give exactly the requested count in plain text, one item per line. No introduction, closing, cards, buttons or offers. For a timed plan allocate only the remaining time to unfinished tasks. Do not assume a specific layout, possessions or personal details.]"
	}
	if lang := companion.DetectLangName(msg); lang != "" {
		tag = strings.TrimSuffix(tag, "]") + " · reply in " + lang + "]"
	}
	return tag
}

var (
	fileChangeRequest   = regexp.MustCompile(`(?i)\.(?:css|html|js|py|json|csv|tsv|md|txt)\b`)
	shoppingRequest     = regexp.MustCompile(`(?i)\b(?:llista de (?:la )?compra|lista de (?:la )?compra|shopping list)\b`)
	countedReply        = regexp.MustCompile(`(?i)\b(?:en|in|amb|nom[ée]s|solo|only)\s+(?:[1-9]\d?|un|una|dos|dues|tres|quatre|cuatro|cinc|cinco|one|two|three|four|five)\s+(?:l[ií]ni(?:es|as)|l[ií]neas?|lines?|frases?|sentences?|passos|pasos|steps?|punts|puntos|bullet points?)\b`)
	quantityQuestion    = regexp.MustCompile(`(?i)(?:\d\s*(?:[€$£]|(?:kg|g|ml|l|euros?|mesos|months|meses|persones|personas|people)(?:$|[^\pL]))|(?:recalcula|quants? grams|per persona|por persona|per person|al mes|per month))`)
	windAnalysisRequest = regexp.MustCompile(`(?i)(^|[^\pL])(?:analitz\pL*|an[aàá]lisi[s]?|analy[sz]\pL*|analiza\pL*|calcul\pL*|compar(?:a\pL*|es?|ed|ing|isons?)|recoman\pL*|recommend\pL*)(?:$|[^\pL])`)
	windDataRequest     = regexp.MustCompile(`(?i)(^|[^\pL])(?:dades|datos|data|dataset|taula|tabla|table|csv|m[eèé]triques|metrics?|taxa|tasa|rate|conversi[oó]\pL*|costs?|percentatges?|porcentajes?|percentages?)(?:$|[^\pL])`)
)

// windNowExactBrief és la línia completa, amb hora, per a les crides soltes
// (sense historial ni memòria cau a reaprofitar).
func windNowExactBrief() string {
	t := madridTime(time.Now())
	return fmt.Sprintf("\n\nNOW: %s, %s (%s). Any date, weekday, month or relative day (today, tomorrow, yesterday, this weekend) you mention must come from this line — never guess or compute it from memory.",
		t.Format("Monday, 2 January 2006"), t.Format("15:04"), t.Format("MST"))
}
