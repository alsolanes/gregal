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

var languageRequest = regexp.MustCompile(`(?i)(?:^|[.!?,]\s*|\b(?:si us plau|a partir d[’']ara|ara|from now on|please|per favor|por favor)\s+)(?:(?:respon(?:-me)?|respond|contesta(?:'m|’m)?|parla(?:'m|’m)?|escriu|responde|háblame|reply|answer|speak|write)(?:\s+(?:sempre|només|always|only|me|to me|siempre))?\s+)?(?:en|in)\s+(català|catalan|catalán|anglès|inglés|english|castellà|castellano|español|spanish)(?:$|[^\pL])`)

func requestedLanguage(text string) string {
	if target := termQuestion.FindString(strings.TrimSpace(text)); target != "" {
		text = strings.TrimPrefix(strings.TrimSpace(text), target)
	}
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
		// Translating a draft or a single term does not change how we
		// address the writer on the next unrelated turn.
		if i+1 < len(history) && history[i+1].Role == "assistant" &&
			(history[i+1].Kind == windDraftKind && draftTranslation.MatchString(foldText(strings.TrimSpace(m.Content))) ||
				termFollow.MatchString(foldText(strings.TrimSpace(m.Content))) && vocabularyStart(m.Content, history[:i]) >= 0) {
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
