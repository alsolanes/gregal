package web

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gregal/internal/redaction"
	"gregal/internal/skills"
	"gregal/internal/transcript"
)

// Cues are private metadata. The map only shortlists possible names. Before
// showing any procedure to a model, openProcedure checks the actual revision.
func (d procedureState) activeCues(now int64) map[string]string {
	var out map[string]string
	for _, mark := range d.Marks {
		if mark.Cue == "" || mark.CueFor == "" || !mark.usable(now) {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[mark.CueFor] = mark.Cue
	}
	return out
}

func (s *Server) setSkillCue(q shelfRequest, b *windShelf, now time.Time) error {
	n, err := findShelf(b.Notes, q.ID)
	if err != nil || n.Card == nil || q.Previous != n.Cue {
		return errShelfConflict
	}
	text := strings.TrimSpace(q.Text)
	name := ""
	if text != "" {
		if !n.usable(now.Unix()) || !canTrySkill(*n.Card, nil) {
			return errShelfConflict
		}
		if err := s.validateSkillCue(b, n.ID, text); err != nil {
			return err
		}
		name = n.Card.Nom
	}
	if n.Cue == text {
		return nil
	}
	n.Cue, n.CueFor = text, name
	b.Marks[n.ID] = n.shelfMark
	b.record(q.Action, n.ID, now)
	return s.storeShelf(q.Wind, b)
}

func (s *Server) validateSkillCue(b *windShelf, id, text string) error {
	key := skills.CueKey(text)
	if key == "" || strings.ContainsAny(text, "\r\n\x00") || utf8.RuneCountInString(text) > 96 {
		return errors.New(s.tr("Escriu una frase d’almenys dues paraules i de fins a 96 caràcters.", "Use a phrase of at least two words and up to 96 characters."))
	}
	if transcript.Redact(text, s.redactOptions(true)) != text || redaction.ForConfig(s.cfg).ContainsCredential(text) {
		return errPrivateSkill
	}
	for other, m := range b.Marks {
		if other != id && m.Cue != "" && skills.CueKey(m.Cue) == key {
			return errors.New(s.tr("Una altra skill d’aquest vent ja té aquesta frase. Tria’n una de diferent.", "Another skill of this wind already uses that phrase. Choose a different one."))
		}
	}
	return nil
}
