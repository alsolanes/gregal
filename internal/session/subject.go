package session

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"gregal/internal/llm"
)

// A quick, local label for the first paint, for older saves, and when the
// title model is offline. Never use tool output, hidden notes or attachments.
var (
	topicOpener  = regexp.MustCompile(`(?i)^(?:hola|bon dia|bona (?:tarda|nit)|hello|hi|hey|thanks|gràcies|ok|sí|si|yes|fet|fes|fes-ho|endavant|torna[- ]hi|continua|reprèn|prova-ho|try again|continue|go ahead|again|[aà]ix[oò]|this|that|esto|sigue|adelante|gracias|vale)$`)
	topicRequest = regexp.MustCompile(`(?i)^(?:(?:hola|bon dia|hello|hi|hey)[,!. ]+)?(?:(?:em )?(?:pots|podries|podeu)|vull(?: que)?|necessito|si us plau|com puc|com podem|can you|could you|how can i|how do i|please|i need|i want|quiero|puedes|necesito)\s+`)
	topicNoun    = regexp.MustCompile(`(?i)^(?:quin|quins|quina|quines)\s+(\S+)\s+(?:fa|fan|farà|faran|hi ha|hi haurà|té|tenen|necessito)\s+`)
	topicTail    = regexp.MustCompile(`(?i)^(?:a|al|als|amb|dels?|de|en|el|la|els|les|i|o|per|que|un|una|an|and|for|in|of|the|to|with|con|para|y)$`)
	topicVerb    = regexp.MustCompile(`(?i)^(?:fer|fes|crea|crear|prepara|escriu|busca|dissenya|voldria|make|create|build|write|prepare|design|haz|hacer|escribe)(?:-me)?\s+(?:(?:un|una|uns|unes|el|la|els|les|a|an|the|me)\s+)?`)
	topicProject = regexp.MustCompile(`\*\*([\pL\pN][\pL\pN._·'’ -]{0,42}? [vV][0-9]+(?:\.[0-9]+)*)(?: [—–-] [^*\n]{1,60})?\*\*`)
	topicLinks   = regexp.MustCompile(`!?\[([^\]\n]{0,100})\]\([^\n)]*\)|(?:^|\s)/(?:p|apps|f|share|wp|w)/\S+`)
)

// TopicText is the visible part of a turn, suitable for a label or a short
// naming prompt. Keep link labels but not query parameters or bearer paths.
func TopicText(text string) string {
	text, _, _ = strings.Cut(StripPhotos(text), "\n\n[")
	text, _, _ = strings.Cut(text, "```")
	text = topicLinks.ReplaceAllString(text, "$1")
	return strings.TrimSpace(CompactTitleLinks(text))
}

func TopicOpener(text string) bool {
	return topicOpener.MatchString(strings.Trim(strings.TrimSpace(text), "¡¿,.!?…:; "))
}

func topicHeading(text string) string {
	for _, raw := range strings.SplitN(TopicText(text), "\n", 12) {
		raw = strings.TrimSpace(raw)
		if m := topicProject.FindStringSubmatch(raw); m != nil {
			return m[1]
		}
		bold := strings.HasPrefix(raw, "**") && strings.HasSuffix(raw, "**")
		if !strings.HasPrefix(raw, "#") && !bold {
			continue
		}
		title := strings.Trim(raw, "#* \t")
		if strings.EqualFold(title, "Resultats de la prova") || strings.EqualFold(title, "Test results") {
			continue
		}
		if n := len(strings.Fields(title)); n < 2 || n > 7 || utf8.RuneCountInString(title) > 60 || strings.ContainsAny(title, "\n<>/\\`*?!:") {
			continue
		}
		return strings.TrimRight(title, ".")
	}
	return ""
}

func provisionalTitle(question string) string {
	base := topicNoun.ReplaceAllString(question, "$1 ")
	title := strings.TrimSpace(topicVerb.ReplaceAllString(topicRequest.ReplaceAllString(base, ""), ""))
	if title == "" {
		title = question
	}
	words := strings.Fields(title)
	if len(words) > 7 {
		words = words[:7]
		for len(words) > 1 && topicTail.MatchString(words[len(words)-1]) {
			words = words[:len(words)-1]
		}
	}
	title = strings.Trim(strings.Join(words, " "), " #*.,?!:;…")
	if title == "" {
		return ""
	}
	if title != question {
		r, size := utf8.DecodeRuneInString(title)
		title = string(unicode.ToUpper(r)) + title[size:]
	}
	return labelFromText(title)
}

func labelFromText(text string) string {
	return TitleFrom([]llm.Message{{Role: "user", Content: text}})
}

func topicQuestion(text string, m llm.Message) bool {
	return text != "" && !TopicOpener(text) && (len(m.Images) == 0 || len(strings.Fields(text)) > 1)
}

func subjectForReply(question string, m llm.Message) string {
	if question == "" || len(m.ToolCalls) != 0 || strings.TrimSpace(m.Content) == "" {
		return ""
	}
	if heading := topicHeading(m.Content); heading != "" {
		return heading
	}
	return provisionalTitle(question)
}

// SubjectFrom keeps the original title until there is an answer. Skip a
// context-free start such as "try again" when the real task arrives later.
func SubjectFrom(convo []llm.Message) string {
	var first, question string
	for _, m := range convo {
		if m.Kind != "" {
			continue
		}
		switch m.Role {
		case "user":
			if question != "" {
				continue
			}
			text, _, _ := strings.Cut(TopicText(m.Content), "\n")
			if first == "" && text != "" {
				first = labelFromText(text)
				if strings.HasPrefix(first, "Encàrrec de ") || strings.HasPrefix(first, "Task from ") {
					return first
				}
			}
			if topicQuestion(text, m) {
				question = text
			}
		case "assistant":
			if title := subjectForReply(question, m); title != "" {
				return title
			}
		}
	}
	return first
}
