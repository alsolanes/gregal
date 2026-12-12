package gdocs

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gregal/internal/ooxml"
)

// A document-local palette travels with the existing theme reference, including
// copies and SSE updates. Never register a model's choices as server-wide themes.
type Palette struct {
	Label   string `json:"label"`
	Style   string `json:"style"`
	Dark    string `json:"dark"`
	Primary string `json:"primary"`
	Accent  string `json:"accent"`
	Accent2 string `json:"accent2"`
	Light   string `json:"light"`
	Text    string `json:"text"`
	Muted   string `json:"muted"`
}

func paletteTheme(name string) (ooxml.Theme, bool) {
	if !strings.HasPrefix(name, "palette1-") || len(name) > 360 {
		return ooxml.Theme{}, false
	}
	fields := strings.Split(name, "-")
	if len(fields) != 4 || !ooxml.BuiltinTheme(fields[1]) || len(fields[2]) != 42 {
		return ooxml.Theme{}, false
	}
	if _, err := hex.DecodeString(fields[2]); err != nil {
		return ooxml.Theme{}, false
	}
	label, err := hex.DecodeString(fields[3])
	if err != nil || !utf8.Valid(label) || len(label) == 0 || strings.IndexFunc(string(label), unicode.IsControl) >= 0 {
		return ooxml.Theme{}, false
	}
	t := ooxml.GetTheme(fields[1])
	t.Name, t.Label, t.Rules = name, string(label), true
	for i, dst := range []*string{&t.Dark, &t.Primary, &t.Accent, &t.Accent2, &t.Light, &t.Text, &t.Muted} {
		*dst = strings.ToUpper(fields[2][6*i : 6*i+6])
	}
	return t, true
}

func (s *Store) ApplyPalette(id string, p Palette) (Doc, error) {
	return s.change(id, func(d *Doc, v int, at time.Time) error {
		if d.Kind != KindDeck {
			return fmt.Errorf("a presentation is required")
		}
		base := ThemeOf(d.Theme)
		style := strings.ToLower(strings.TrimSpace(p.Style))
		if style == "" {
			style = base.Name
			if _, ok := paletteTheme(style); ok {
				style = strings.Split(style, "-")[1]
			}
			if !ooxml.BuiltinTheme(style) {
				style = "gregal"
			}
		}
		if !ooxml.BuiltinTheme(style) {
			return fmt.Errorf("unknown typography style")
		}
		label := strings.TrimSpace(p.Label)
		if label == "" {
			label = base.Label
		}
		if label == "" {
			label = "Gregal Studio"
		}
		if utf8.RuneCountInString(label) > 32 {
			return fmt.Errorf("use a shorter theme name")
		}
		colors := ""
		for i, val := range []string{p.Dark, p.Primary, p.Accent, p.Accent2, p.Light, p.Text, p.Muted} {
			if val == "" {
				val = []string{base.Dark, base.Primary, base.Accent, base.Accent2, base.Light, base.Text, base.Muted}[i]
			}
			val = strings.TrimPrefix(strings.TrimSpace(val), "#")
			if len(val) != 6 {
				return fmt.Errorf("use six-digit RGB colors")
			}
			colors += strings.ToLower(val)
		}
		name := "palette1-" + style + "-" + colors + "-" + hex.EncodeToString([]byte(label))
		t, ok := paletteTheme(name)
		if !ok {
			return fmt.Errorf("invalid theme name or color")
		}
		d.Theme = name
		recolourMotifs(d, t, v, at)
		return nil
	})
}

func recolourMotifs(d *Doc, t ooxml.Theme, v int, at time.Time) {
	// Recolour Gregal's decorative elements, preserving geometry, user shapes and photos.
	for i := range d.Blocks {
		b := &d.Blocks[i]
		if b.Slide == nil {
			continue
		}
		sl := *b.Slide
		sl.Shapes = append(sl.Shapes[:0:0], sl.Shapes...)
		touched := false
		for j := range sl.Shapes {
			sh := &sl.Shapes[j]
			if sh.Motif == "" {
				continue
			}
			touched = true
			if sh.Line != "" && sh.Line != "none" {
				sh.Line = "#" + t.Primary
			}
			if sh.Fill == "" || sh.Fill == "none" {
				continue
			}
			switch {
			case sh.W >= .99 && sh.H >= .99:
				sh.Fill = "#" + t.Dark
			case sh.H > .3:
				sh.Fill = "#" + t.Primary
			case j%2 == 0:
				sh.Fill = "#" + t.Accent
			default:
				sh.Fill = "#" + t.Accent2
			}
		}
		if touched {
			b.Slide, b.Version, b.Updated, b.Author = &sl, v, at, AuthorAgent
		}
	}
}
