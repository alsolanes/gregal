package web

import (
	"regexp"
	"strings"

	"gregal/internal/llm"
)

// Un vent va contestar «tens 3 missatges nous» amb tres correus que no
// existien, sense obrir la bústia, i ho va repetir al torn següent. El que hi
// ha a la bústia o al calendari només es pot dir després d'haver-ho mirat en
// aquest mateix torn: si la persona ho pregunta i no s'ha cridat l'eina, es
// torna a demanar la resposta un cop; si encara afirma coses sense haver
// mirat, no surt.

var (
	// inboxAsk: la persona pregunta per la bústia o per l'agenda.
	inboxAsk = regexp.MustCompile(`(?i)(?:^|[^\pL])(correus?|mails?|e-?mails?|safata|b[uú]stia|inbox|missatges? nous?|calendari|agenda|calendar|qu[eè] tinc (?:avui|dem[aà])|cites?|reunions?|meetings?|appointments?|correos?|bandeja|citas?|reuniones)(?:$|[^\pL])`)
	// inboxClaim: la resposta diu què hi ha.
	inboxClaim = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:tens|hi ha|n'hi ha|has rebut|t'ha arribat|you have|there (?:is|are)|you received|tienes|hay|has recibido)[^.\n]{0,60}(?:missatges?|correus?|mails?|e-?mails?|messages?|sense llegir|unread|esdeveniments?|cites?|reunions?|events?|meetings?|appointments?|correos?|mensajes?|citas?|reuniones)`)
	// inboxHonest: la resposta ja diu que no ho ha mirat o no pot.
	inboxHonest = regexp.MustCompile(`(?i)no (?:he mirat|ho he mirat|he pogut|puc|tinc acc[eé]s)|haven't checked|could not|cannot|can't|no he podido|no puedo`)
)

var inboxTools = map[string]bool{"mail": true, "calendar": true}

// inboxLastAsk torna l'últim missatge de la persona i els missatges del
// torn que el segueixen.
func inboxLastAsk(history []llm.Message) (string, []llm.Message) {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "user" {
			return history[i].Content, history[i+1:]
		}
	}
	return "", nil
}

// checkedInbox diu si en aquest torn s'ha cridat el correu o el calendari
// (o una eina de connector, que també pot llegir-los).
func checkedInbox(turn []llm.Message) bool {
	for _, m := range turn {
		for _, c := range m.ToolCalls {
			name := c.Function.Name
			if inboxTools[name] || strings.HasPrefix(name, "connector") || strings.HasPrefix(name, "mcp") {
				return true
			}
			// load_tool amb mail o calendar encara no és haver mirat res.
		}
	}
	return false
}

// inboxUnchecked diu si la pregunta és sobre la bústia o l'agenda i en
// aquest torn encara no s'ha mirat.
func inboxUnchecked(history []llm.Message) bool {
	asked, turn := inboxLastAsk(history)
	return inboxAsk.MatchString(asked) && !checkedInbox(turn)
}

// inboxInvented: una resposta que afirma què hi ha sense haver-ho mirat.
func inboxInvented(text string) bool {
	return inboxClaim.MatchString(text) && !inboxHonest.MatchString(text)
}

const inboxCheckNote = "[CHECK] You are about to answer about the user's inbox or calendar without having read it in this turn. " +
	"Earlier messages in this chat are not the inbox: never repeat or extend them as if they were current. " +
	"Call the mail or calendar tool now (load it first with load_tool if needed) and answer only from what it returns. " +
	"If you cannot read it, say plainly that you have not checked."
