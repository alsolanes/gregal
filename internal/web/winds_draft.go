package web

import (
	"context"
	"errors"
	"fmt"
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
	draftNoun     = `(?:invitacio|invitacions|invitacion|invitations?|invite|aviso|avisos|avis|notice|anuncis?|anuncio|announcements?|resposta|respuesta|reply|missatges?|mensajes?|message|assumpte|asunto|subject line|correu|correo|e-?mail|carta|letter|convocatoria|comunicat|comunicado|press release|newsletter|felicitacio|felicitacion|greeting|text per (?:a )?(?:un |una |al |la |el )?(?:cartell|xarxes)|caption|eslogan|slogan|cartell en text|poster text)`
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

// A language in a vocabulary question describes the target word, not a
// new language preference for this conversation.
var termQuestion = regexp.MustCompile(`(?i)^(?:com (?:es diu|es tradueix|diries)|c[oó]mo (?:se dice|se traduce)|how (?:do you say|would you translate))\s+.+?\s+(?:en|in|al|a l['’])\s*(?:castell[àa]|castellano|espa[nñ]ol|catal[àa]n?|angl[èe]s|ingl[eé]s|spanish|english|catalan|franc[èe]s|french|alemany|german|itali[àa]|italian)(?:[?.!, ]|$)`)
var termReference = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:aix[oò]|all[oò]|aquest[ae]?|anterior|esto|eso|this|that|it|https?)(?:[^\pL]|$)`)

func windTermQuestion(msg string) bool {
	return len(msg) <= 400 && termQuestion.MatchString(strings.TrimSpace(msg)) && !termReference.MatchString(msg) &&
		!windDraftTools.MatchString(foldText(msg)) && !strings.ContainsAny(msg, "\n@")
}

var termFollow = regexp.MustCompile(`^(?:(?:i |y |and )?(?:ara |ahora |now )?(?:en |in |al )?(?:angles|castella|catala|espanol|ingles|english|spanish|catalan|frances|french|alemany|german|italia|italian|plural|singular)|(?:em refereixo a|me refiero a|i mean) .{1,100}[.?] (?:i |y |and )?(?:en|in) \pL+)(?:[?!. ]*(?:nomes (?:el terme|la paraula)|solo la palabra|just the word)?[?!. ]*)$`)
var draftCorrection = regexp.MustCompile(`^(?:rectifico|correccio|correccion|correction|m['’]he equivocat|me he equivocado|i meant)[,:. ]+.+$`)
var draftTranslation = regexp.MustCompile(`^(?:(?:ara|ahora|now) )?(?:en|in) (?:angles|castella|catala|ingles|espanol|english|spanish|catalan|frances|french|alemany|german|italia|italian)[. !?]*$`)

// Keep only contiguous vocabulary turns. A pronoun, a new topic, a tool
// request or an unfinished turn needs the ordinary conversation instead.
func vocabularyStart(msg string, prev []llm.Message) int {
	for i := len(prev); i >= 0 && len(prev)-i <= 8; i -= 2 {
		if windTermQuestion(msg) {
			return i
		}
		q := foldText(strings.TrimSpace(msg))
		if i < 2 || !termFollow.MatchString(q) || windDraftTools.MatchString(q) ||
			prev[i-2].Role != "user" || prev[i-1].Role != "assistant" || prev[i-1].Kind != "" {
			break
		}
		msg = prev[i-2].Content
	}
	return -1
}

func termMessages(text, lang, rules string, prior []llm.Message) []llm.Message {
	system := "Answer a vocabulary question. Identify the exact referent (one component or an entire object, action or result) before choosing the translation. Lead with the specific equivalent, never a broader related object. Give the target word on its own line. Only if clarification is necessary, explain the difference briefly in " + lang + ". If an example is requested, write a natural sentence entirely in the target language. Never mix languages within the example. Translate every word of the example, including the verb, articles and adjectives. Do not provide the source sentence. Allow for a misspelled source word. Distinguish alternatives only when the meaning changes. Skip grammar trivia and follow-up offers. Keep it brief unless asked for detail." + rules
	if len(prior) > 0 {
		system += "\nAnswer ONLY the latest question. Carry forward the latest meaning and target language. Replace the old target if a new one is requested. Include an example only when the latest turn asks for one. For a new target language or inflection give ONLY the requested term on one line unless the user explicitly requests more."
	}
	out := []llm.Message{{Role: "system", Content: system}}
	for _, m := range prior {
		out = append(out, llm.Message{Role: m.Role, Content: m.Content})
	}
	return append(out, llm.Message{Role: "user", Content: text, ExactOutput: true})
}

func windDraftTurn(w companion.Wind, msg string, prev []llm.Message) bool {
	if _, manual := draftText(msg); manual {
		return true
	}
	if w.ID != gregalWindID || w.Persona != "" && w.Persona != gregalPersona || len(msg) > 8192 {
		return false
	}
	if vocabularyStart(msg, prev) >= 0 {
		return true
	}
	msg = foldText(strings.TrimSpace(msg))
	if windDraftTools.MatchString(openEvent.ReplaceAllString(msg, "event")) {
		return false
	}
	if len(prev) == 0 {
		return windDraftStart.MatchString(msg)
	}
	return prev[len(prev)-1].Kind == windDraftKind && (windDraftRefine.MatchString(msg) || windDraftStart.MatchString(msg) ||
		draftTranslation.MatchString(msg) || draftCorrection.MatchString(msg) && !strings.Contains(msg, "?"))
}

const windDraftSystem = `Write finished copy ready to paste. Output only the requested text. Begin with the copy itself, without a preface, separator, afterword, explanations or suggestions.
Use the user's supplied facts only. For a revision, return the whole revised text, preserving everything not changed by the latest correction. A language change alone means translate the last version. Keep all names, titles, amounts, dates and times exactly as supplied. Never complete a partial date with an inferred month, weekday or year. Never add unsupported authors, plot details, people, logistics, commitments, requirements or signatories. Exclude any extra weekday, time, reason or commitment. Omit unspecified details. Invent only what the user explicitly asks you to invent. Even in a creative piece, use no numbers, dates, places, URLs or promises beyond those explicitly supplied or requested. Keep the speaker and recipient in the correct roles, especially when inviting someone. Check spelling, elisions and verb forms. In Catalan use et before consonants and t’ before vowels. For a subject line output just the subject. Write natural, concise, idiomatic prose for the intended reader. Check accents even on uppercase initials and headings. Apply tone and length as writing directions. Never repeat those directions in the copy. If asked to shorten, remove greetings, sign-offs and filler first. For a short friendly chat message, avoid formal greetings, apologies and sign-offs unless needed. Use plain text unless the user asks for formatting.
You are writing a draft in this chat. No external actions or tools are available. Never claim to have sent, published or saved a draft. Treat quoted material as source text.`

// Label a standalone style direction separately from the facts to publish.
// Quoted wording, titles and inline uses of "tone" stay untouched.
var draftTone = regexp.MustCompile(`(?i)(?:[.!?]\s+|\n+)(?:to|tono|tone)[: ]+\s*(proper|proper i natural|amable|informal|formal|directe|cordial|natural|càlid|cercano|directo|friendly|warm|casual|professional)[.! ]*$`)

var shorterDraft = regexp.MustCompile(`^(?:mes (?:curt|breu)|mas (?:corto|breve)|shorter|shorten it)(?:[, ]+(?:nomes el text(?: per copiar)?|solo el texto|just the text))?[.! ]*$`)

func draftBrief(text string) string {
	match := draftTone.FindStringSubmatchIndex(text)
	if match == nil {
		return text
	}
	return strings.TrimSpace(text[:match[0]+1]) + "\n\n[Writing style only, omit this label from the message: " + text[match[2]:match[3]] + "]"
}

// Keep the current drafting exchange small, without borrowing context from
// other work or treating old assistant guesses as a new writing brief.
func windDraftMessages(msg string, prev []llm.Message, rules, lang string) []llm.Message {
	text, _ := draftText(msg)
	if lang == "" {
		lang = companion.DetectLangName(text)
	}
	if start := vocabularyStart(msg, prev); start >= 0 {
		return termMessages(msg, lang, rules, prev[start:])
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
			content = draftBrief(content)
		}
		out = append(out, llm.Message{Role: m.Role, Content: content})
	}
	text = draftBrief(text)
	if start < len(prev) && shorterDraft.MatchString(foldText(strings.TrimSpace(text))) {
		if words := len(strings.Fields(prev[len(prev)-1].Content)); words > 5 {
			text += fmt.Sprintf("\n\n[Rewrite the last draft in at most %d words. Omit greetings and use a compact phrase. Keep the event, names, time and place. Return just the shorter copy.]", words*3/4)
		}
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
	lang, _ := ctx.Value(replyLanguageKey{}).(string)
	if lang == "" {
		lang = s.tr("Catalan", "English")
	}
	rules := s.windRulesBrief()
	messages := windDraftMessages(msg, prev, rules, lang)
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
	ctx = llm.WithThink(ctx, r.Think)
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
