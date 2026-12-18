package ooxml

import (
	"bytes"
	"testing"
)

// allXML ajunta tots els parts XML d'un paquet ja empaquetat.
func allXML(t *testing.T, data []byte) []byte {
	t.Helper()
	pk, err := OpenBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	for _, n := range pk.Names() {
		raw, _ := pk.Raw(n)
		out = append(out, raw...)
	}
	return out
}

func TestExportedFileCarriesTheLanguageOfItsText(t *testing.T) {
	const en = "# Quarterly report\n\nThis is the summary of what we have done and what the team will do about it."
	const ca = "# Informe trimestral\n\nAixò és el resum del que hem fet i del que farem ara amb els clients."
	for _, c := range []struct{ name, md, want, not string }{
		{"anglès", en, `"en-US"`, `"ca-ES"`},
		{"català", ca, `"ca-ES"`, `w:val="en-US"`},
		{"massa curt per saber-ho", "# 2026", `"ca-ES"`, `w:val="en-US"`},
	} {
		d := NewDocx(DocxOptions{Title: "T"})
		d.AppendMarkdown(c.md)
		data, err := d.Pkg.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		xml := allXML(t, data)
		if !bytes.Contains(xml, []byte(c.want)) || bytes.Contains(xml, []byte(c.not)) {
			t.Errorf("docx %s: vull %s i no %s", c.name, c.want, c.not)
		}
	}

	p := NewPptx(GetTheme(""), "Report")
	spec := DeckFromMarkdown("Report", "# The plan for this year\n\n- What we have and what we will do\n- Where the team should be")
	if _, err := p.BuildSlides(spec); err != nil {
		t.Fatal(err)
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if xml := allXML(t, data); bytes.Contains(xml, []byte(`"ca-ES"`)) || !bytes.Contains(xml, []byte(`"en-US"`)) {
		t.Error("pptx en anglès: encara porta l'etiqueta catalana")
	}
}
