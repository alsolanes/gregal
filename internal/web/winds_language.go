package web

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

type replyLanguageKey struct{}

// A language mentioned after a comma can qualify the text being translated.
// Require an instruction verb there, while allowing a standalone direction.
const languageVerb = `(?:respon(?:-me)?|respond|contesta(?:'m|’m)?|parla(?:'m|’m)?|escriu|responde|háblame|reply|answer|speak|write)(?:\s+(?:sempre|només|always|only|me|to me|siempre))?\s+`

var languageRequest = regexp.MustCompile(`(?i)(?:(?:^|[.!?]\s*|\b(?:si us plau|a partir d[’']ara|ara|from now on|please|per favor|por favor)\s+)(?:` + languageVerb + `)?|,\s*` + languageVerb + `)(?:en|in)\s+(català|catalan|catalán|anglès|inglés|english|castellà|castellano|español|spanish)(?:$|[^\pL])`)

func requestedLanguage(text string) string {
	match := languageRequest.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return ""
	}
	switch strings.ToLower(match[1]) {
	case "català", "catalan", "catalán":
		return "Catalan"
	case "english", "anglès", "inglés":
		return "English"
	default:
		return "Spanish"
	}
}

func turnLanguage(preference, fallback, msg string, history []llm.Message) string {
	if l := requestedLanguage(msg); l != "" {
		return l
	}
	recent := ""
	for i := len(history) - 1; i >= 0; i-- {
		m := history[i]
		if m.Role != "user" || m.SpeakerID != "" {
			continue
		}
		// A standalone translation direction applies to that turn only.
		if draftTranslation.MatchString(foldText(strings.TrimSpace(m.Content))) {
			continue
		}
		if l := requestedLanguage(m.Content); l != "" {
			return l
		}
		if preference == "" && recent == "" {
			recent = companion.DetectLangName(m.Content)
		}
	}
	switch preference {
	case "ca":
		return "Catalan"
	case "en":
		return "English"
	}
	if l := companion.DetectLangName(msg); l != "" {
		return l
	}
	if recent != "" {
		return recent
	}
	if fallback == "ca" {
		return "Catalan"
	}
	return "English"
}

func (s *Server) withReplyLanguage(ctx context.Context, r *http.Request, history []llm.Message, msg string) context.Context {
	s.mu.Lock()
	fallback := s.cfg.Lang()
	s.mu.Unlock()
	return context.WithValue(ctx, replyLanguageKey{}, turnLanguage(r.Header.Get("X-Gregal-Language"), fallback, msg, history))
}

// Keep the clock and the explicit reply tag together even on short turns.
func setTurnLanguage(ctx context.Context, last *llm.Message, msg string) {
	lang, _ := ctx.Value(replyLanguageKey{}).(string)
	if lang == "" || last.Role != "user" || !strings.HasSuffix(last.Content, "]") {
		return
	}
	suffix := "]"
	if detected := companion.DetectLangName(msg); detected != "" {
		suffix = " · reply in " + detected + "]"
	}
	if prefix, ok := strings.CutSuffix(last.Content, suffix); ok {
		last.Content = prefix + " · reply in " + lang + "]"
	}
}

func replyRule(ctx context.Context) string {
	lang, _ := ctx.Value(replyLanguageKey{}).(string)
	if lang == "" {
		return ""
	}
	return "\n\nReply in " + lang + ". Keep all user-facing text in this language, including after tools and search results. Preserve proper names, quotations and requested translations. In language explanations, label foreign terms clearly. Keep each example sentence entirely in its intended language."
}

// Keep tool-call/result pairs intact and leave the persisted transcript untouched.
func applyReplyLanguage(ctx context.Context, msgs []llm.Message) []llm.Message {
	rule := replyRule(ctx)
	if rule == "" || len(msgs) == 0 {
		return msgs
	}
	// Compact direct chat already has the stable language instruction and
	// the resolved tag. Keep the system prefix independent of the language.
	if _, light := ctx.Value(windChatMenuKey{}).(windChatMenu); light && strings.Contains(msgs[0].Content, windLanguageRule) {
		lang, _ := ctx.Value(replyLanguageKey{}).(string)
		for i := len(msgs) - 1; i > 0; i-- {
			if msgs[i].Role == "user" {
				if strings.Contains(msgs[i].Content, " · reply in "+lang+"]") {
					return msgs
				}
				break
			}
		}
	}
	out := append([]llm.Message(nil), msgs...)
	if out[0].Role == "system" {
		if !strings.Contains(out[0].Content, rule) {
			out[0].Content += rule
		}
	} else {
		out = append([]llm.Message{{Role: "system", Content: strings.TrimSpace(rule)}}, out...)
	}
	return out
}
