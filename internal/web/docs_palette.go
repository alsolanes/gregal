package web

import (
	"encoding/json"
	"fmt"

	"gregal/internal/gdocs"
	"gregal/internal/llm"
)

func docThemeSpec() llm.ToolSpec {
	props := map[string]any{
		"label": map[string]any{"type": "string", "maxLength": 32},
		"style": map[string]any{"type": "string", "enum": []string{"gregal", "modern", "elegant", "minimal", "academic", "editorial", "graphite", "nature"}},
	}
	for key, desc := range map[string]string{"dark": "cover background and titles", "primary": "dominant color", "accent": "highlights on white", "accent2": "highlights on dark backgrounds", "light": "pale panels", "text": "body on white", "muted": "secondary text on white"} {
		props[key] = map[string]any{"type": "string", "pattern": "^#?[0-9A-Fa-f]{6}$", "description": desc}
	}
	return llm.ToolSpec{Name: "doc_theme", Description: "Apply a bespoke theme to every slide of the open presentation. Style selects font pairing. Omitted colors are preserved. Use six-digit hex colors. Does not edit text or images.", Parameters: map[string]any{"type": "object", "properties": props, "additionalProperties": false, "minProperties": 1}}
}

func describePalette(name string) string {
	t := gdocs.ThemeOf(name)
	return fmt.Sprintf("%s / %s, dark #%s, primary #%s, accent #%s, accent2 #%s, light #%s, text #%s, muted #%s", t.HeadingFont, t.BodyFont, t.Dark, t.Primary, t.Accent, t.Accent2, t.Light, t.Text, t.Muted)
}

func docTheme(st *gdocs.Store, id, args string) (string, error) {
	d, e := applyDocPalette(st, id, args)
	if e != nil {
		return "", e
	}
	return describePalette(d.Theme), nil
}

func applyDocPalette(st *gdocs.Store, id, args string) (gdocs.Doc, error) {
	var p gdocs.Palette
	if err := json.Unmarshal([]byte(args), &p); err != nil || p == (gdocs.Palette{}) {
		return gdocs.Doc{}, fmt.Errorf("provide theme fields")
	}
	return st.ApplyPalette(id, p)
}
