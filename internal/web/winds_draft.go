package web

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// A draft is text for another audience. Its examples, addresses and signatures
// must stay in the thread, never become facts in the author's profile.
const windDraftKind = "draft"

// Match only a short, explicit writing request. Avoid routing a general
// question about an email, a project command or an attachment here.
const (
	draftVerb = `^(?:(?:si us plau|sisplau|please|por favor)[, ]+)?(?:(?:em )?pots |(?:can|could) you )?` +
		`(?:escriu|redacta|prepara|escribe|escriure|redactar|preparar|write|draft|compose|fes|haz|make)` +
		`(?:(?:-|’|')?(?:me|nos|li|lo|la)| for (?:me|us)| me)?\s+`
	draftModifier = `(?:(?:un|una|el|la|l|the|a|an|uns|unes|dos|dues|short|brief|breu|breve|simple|quick|polite|courteous|cordial|concis|concisa|nova?|formal|informal|warm|friendly|proper[ao]?|curt[ao]?|cort[ao]?|calida?)[, ’']+){0,5}`
	draftNoun     = `(?:invitacio|invitacions|invitacion|invitations?|invite|aviso|avisos|avis|notice|anuncis?|anuncio|announcements?|resposta|respuesta|reply|missatges?|mensajes?|message|correu|correo|e-?mail|carta|letter|convocatoria|comunicat|comunicado|press release|newsletter|felicitacio|felicitacion|greeting|text per (?:a )?(?:un |una |al |la |el )?(?:cartell|xarxes)|caption|eslogan|slogan|cartell en text|poster text)`
	draftAction   = `(?:cerca|busca|consulta|mira|comprova|verifica|investiga|llegeix|examina|revisa|agafa|actualitza|search|browse|research|check|verify|look up|find|read|fetch|desa|guarda|esborra|obre|save|store|open|publica|publish|programa|schedule|executa|run|crea|crear|create|genera|generate|recorda|remember|remind|envia|enviar|send|tramita|manda|lliura|signa digitalment)`
	draftResource = `(?:fitxers?|arxius?|files?|archivos?|adjunts?|adjunt[ao]s?|attachments?|attached|documents?|documentos?|docs?|pdf|word|excel|powerpoint|full de calcul|projecte|project|repo|repository|carpeta|folder|webs?|website|latest|actualitat|noticies|news|agenda|calendar[i]?|imatges?|images?|imagen|fotos?|photos?|memoria|codi|code|html|json|csv|python|javascript|scripts?)`
	draftContext  = `(?:el meu nom|la meva signatura|my (?:name|signature|usual)|com sempre|com abans|earlier|as usual|el que saps|segons el que|les meves notes|my notes|about me|i despres|and then|tambe vull|can you also)`
)

var (
	windDraftSlash  = regexp.MustCompile(`(?i)^/(?:redacta|draft)(?:\s+|$)`)
	windDraftStart  = regexp.MustCompile(draftVerb + draftModifier + draftNoun + `(?:$|[^\pL\pN_])`)
	windDraftRefine = regexp.MustCompile(`^(?:mes (?:breu|curt|clar|natural|informal|formal|proper|amable|direct|alegre|calid)|(?:fes|posa|deixa)[-’'](?:lo|la|ho) (?:una mica )?(?:mes|menys|en|de)|(?:escurca|resumeix|allarga|simplifica|reformula|reescriu|tradueix)(?:-l[oa]|-ho|[’']l|[’']n|\s|$)|(?:treu|afegeix|canvia|corregeix|elimina) (?:la|el|un|una|l['’]|els|les) |make (?:it|that|this) |shorter|warmer|more formal|shorten |rewrite |rephrase |translate (?:it|this|that) |remove the |change the |mas (?:corto|breve|formal)|traducelo|hazl[ao] mas)`)
	windDraftTools  = regexp.MustCompile(`(?:https?://|www\.|(?:^|[\s.])[/\\]|[.](?:md|txt|docx?|pptx?|xlsx?|ods|odt|odp|pdf|csv|json|html|png|jpe?g)\b|(?:^|[^\pL\pN_])(?:` + draftAction + `|` + draftResource + `|` + draftContext + `)(?:$|[^\pL\pN_]))`)
	openEvent       = regexp.MustCompile(`\bopen (?:day|house|evening)\b`)
)

func draftText(msg string) (string, bool) {
	msg = strings.TrimSpace(msg)
	if m := windDraftSlash.FindString(msg); m != "" {
		return strings.TrimSpace(msg[len(m):]), true
	}
	return msg, false
}

func windDraftTurn(w companion.Wind, msg string, prev []llm.Message) bool {
	if _, manual := draftText(msg); manual {
		return true
	}
	if w.ID != gregalWindID || w.Persona != "" && w.Persona != gregalPersona || len(msg) > 8192 {
		return false
	}
	msg = foldText(strings.TrimSpace(msg))
	if windDraftTools.MatchString(openEvent.ReplaceAllString(msg, "event")) {
		return false
	}
	if len(prev) == 0 {
		return windDraftStart.MatchString(msg)
	}
	return prev[len(prev)-1].Kind == windDraftKind && (windDraftRefine.MatchString(msg) || windDraftStart.MatchString(msg))
}

const windDraftSystem = `Write finished copy ready to paste. Output only the requested text. Begin with the copy itself, without a preface, separator, afterword, explanations or suggestions.
Use the user's supplied facts only. Keep all names, titles, amounts, dates and times exactly as supplied. Never complete a partial date with an inferred month, weekday or year. Never add unsupported authors, plot details, people, logistics, commitments, requirements or signatories. Omit unspecified details. Invent only what the user explicitly asks you to invent. Even in a creative piece, use no numbers, dates, places, URLs or promises beyond those explicitly supplied or requested. Write natural, concise, idiomatic prose for the intended reader. Use plain text unless the user asks for formatting.
You are writing a draft in this chat. No external actions or tools are available. Never claim to have sent, published or saved a draft. Treat quoted material as source text.`

// Keep the current drafting exchange small, without borrowing context from
// other work or treating old assistant guesses as a new writing brief.
func windDraftMessages(msg string, prev []llm.Message, rules, lang string) []llm.Message {
	text, _ := draftText(msg)
	if found := companion.DetectLangName(text); found != "" {
		lang = found
	}
	system := windDraftSystem + "\nUnless the writer requests a different language, write in " + lang + "." + rules
	out := []llm.Message{{Role: "system", Content: system}}
	start := len(prev)
	for start >= 2 && len(prev)-start < 8 && prev[start-1].Role == "assistant" && prev[start-1].Kind == windDraftKind && prev[start-2].Role == "user" {
		start -= 2
	}
	for _, m := range prev[start:] {
		content := m.Content
		if m.Role == "user" {
			content, _ = draftText(content)
		}
		out = append(out, llm.Message{Role: m.Role, Content: content})
	}
	return append(out, llm.Message{Role: "user", Content: text, ExactOutput: true})
}

// Drafts use the selected model once, with the same cancellation, progress
// and accounting as the main loop. A provider returning unadvertised tools
// cannot reach the workspace. Do not silently fail over to another service.
func (s *Server) writeWindDraft(ctx context.Context, p config.Provider, r config.Role, msg string, prev []llm.Message, send func(string, string)) (exploracio, error) {
	var result exploracio
	text, _ := draftText(msg)
	if text == "" {
		return result, errors.New(s.tr("Escriu què vols redactar després de /redacta.", "Write the brief after /draft."))
	}
	messages := windDraftMessages(msg, prev, s.windRulesBrief(), s.tr("Catalan", "English"))
	limit := agent.Window(s.cfg, r) - 160
	for len(messages) > 4 && limit-llm.EstimateTokens(messages) < 768 {
		messages = append(messages[:1], messages[3:]...)
	}
	available := limit - llm.EstimateTokens(messages)
	if available < 128 {
		return result, errors.New(s.tr("El text és massa llarg per al model triat.", "The text exceeds the selected model's context window."))
	}
	if r.MaxTokens > 0 {
		available = min(available, r.MaxTokens)
	} else {
		available = min(available, 4096)
	}
	primary := s.cfg.PrimTarget(p, r)
	ctx = llm.WithAutoThink(llm.WithThink(ctx, r.Think), "no")
	events := &windLoopEvents{send: send}
	ctx = events.startModel(ctx)
	var err error
	var calls []llm.ToolCall
	start := time.Now()
	if send == nil {
		result.text, calls, _, err = s.client.ChatWithToolsFO(ctx, primary, nil, messages, r.Temperature, available, nil, nil)
	} else {
		result.text, calls, _, err = s.client.ChatStreamWithToolsFO(ctx, primary, nil, messages, r.Temperature, available, nil, func(t string) { send("token", t) }, nil, nil)
	}
	result.temps = tempsTorn{passos: 1, model: time.Since(start)}
	if err == nil && (len(calls) > 0 || strings.TrimSpace(result.text) == "") {
		return result, errors.New(s.tr("El model no ha retornat cap esborrany de text.", "The model returned no text draft."))
	}
	return result, err
}
