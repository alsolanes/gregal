package web

import (
	"gregal/internal/agent"
	"gregal/internal/llm"
	"regexp"
	"strings"
	"time"
)

var windNewsQuestion = regexp.MustCompile(`(?i)(^|[^\pL])(?:[úu]ltimes not[ií]cies|latest news|[úu]ltimas noticias|novetats (sobre|del|dels|de)|novedades (sobre|de))([^\pL]|$)`)

// Explicit periods and personal follow-ups need the normal conversation
// context, not a public lookup restricted to two days.
var windNewsContext = regexp.MustCompile(`(?i)(^|[^\pL])(?:\d{4}|setman(?:a|es)|mesos|mes|anys?|weeks?|months?|years?|semanas?|meses|años?|ahir|yesterday|ayer|projecte|project|proyecto|correu|mail|email|xat|chat|tasca|task|repo|agenda|calendar|calendari|feina|compte|account|nostres|meus|meves|mis|our)([^\pL]|$)`)

func windCurrentNews(msg string) bool {
	return windNewsQuestion.MatchString(msg) && !windNewsContext.MatchString(msg)
}

var windSkipLookup = regexp.MustCompile(`(?i)(^|[^\pL])(no|sense|sin|without|offline|don't|do not|nom[eé]s|only|privat\pL*|meu|meva|nostr\pL*|my|tradueix|traduce|translate|resumeix|reescriu|inventa|imagina|simula|exemple|csv|excel|fitxer|document|taula|dades adjuntes)([^\pL]|$)`)

const windNewsCheck = "For latest news use web_search or web_fetch. Report one verified change from today or yesterday with the event date as YYYY-MM-DD and one [source](exact URL) with a publication day in the result metadata."

func windNewsTurn(h []llm.Message) ([]llm.Message, bool) {
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role != "user" {
			continue
		}
		msg := h[i].Content
		if strings.HasPrefix(msg, windContextOpen) {
			_, msg, _ = strings.Cut(msg, windContextClose)
		}
		msg, _, _ = strings.Cut(msg, "\n\n[time now:")
		return h[i+1:], len(msg) <= 320 && !strings.ContainsAny(msg, "@\n") && !windSkipLookup.MatchString(msg) && windCurrentNews(msg) && !windAnalysisRequest.MatchString(msg)
	}
	return nil, false
}

func currentNewsVerified(h []llm.Message, text string, now time.Time) bool {
	dates := agent.DatedWebCitations(h, text)
	if len(dates) != 1 || !recentNewsDay(windEventDay(text), now) {
		return false
	}
	for _, day := range dates {
		if !recentNewsDay(day, now) {
			return false
		}
	}
	return true
}
