package companion

import "gregal/internal/idioma"

// DetectLang endevina l'idioma d'un missatge de l'usuari: "ca", "es", "en"
// o "" si no n'hi ha prou per dir-ho (vegeu idioma.Detect).
func DetectLang(text string) string { return idioma.Detect(text) }

var langNames = map[string]string{"ca": "Catalan", "es": "Spanish", "en": "English"}

// DetectLangName és el nom en anglès de l'idioma del missatge («Catalan»), o
// "" si no es pot saber (massa curt, o una llengua que no es distingeix).
func DetectLangName(msg string) string {
	return langNames[DetectLang(msg)]
}

// ReplyLanguageBrief fixa l'idioma de la resposta segons l'últim missatge de
// l'usuari. Sense això, en una conversa llarga en català un missatge en
// anglès rebia la resposta en català (el model segueix l'historial, no l'últim
// missatge). Va al final de la consigna: és l'última cosa que llegeix.
func ReplyLanguageBrief(msg string) string {
	lang := DetectLang(msg)
	if lang == "" {
		return ""
	}
	name := langNames[lang]
	return "\n\nLANGUAGE: the user's last message is in " + name + ". Write your whole reply in " + name + " — every member's lines in a group and the quick-reply options too — even if earlier messages were in another language. Titles of books, songs or places keep their original language."
}
