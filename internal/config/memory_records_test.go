package config

import (
	"strings"
	"testing"
)

// El format vell (data: text, text lliure, línies sense data) es llegeix
// sencer: el text lliure queda com a preàmbul i cada línia és un record.
func TestParseMemoryLegacy(t *testing.T) {
	d := ParseMemory(legacyMemory)
	if len(d.Preamble) != 1 || len(d.Records) != 3 {
		t.Fatalf("doc=%+v", d)
	}
	if r := d.Records[0]; r.Created != "2026-01-05" || r.Reviewed != "2026-01-05" || r.Type != TipusAltre || r.ID == "" {
		t.Fatalf("record=%+v", r)
	}
	if d.Records[1].Created != "" || d.Records[1].Text != "sense data" {
		t.Fatalf("undated=%+v", d.Records[1])
	}
	if p := d.PromptText(); !strings.HasPrefix(p, "Escric en català.") || !strings.Contains(p, "[Other]") {
		t.Fatalf("prompt=%s", p)
	}
}

// El comentari del format v2 es llegeix i no surt a la línia visible.
func TestParseMemoryV2Comment(t *testing.T) {
	v2 := ParseMemory("- 2026-01-01: deploy <!-- id=ab12 tipus=ordre revisat=2026-02-01 obsolet -->")
	r := v2.Records[0]
	if r.ID != "ab12" || r.Type != TipusOrdre || r.Reviewed != "2026-02-01" || !r.Stale || r.Line() != "- 2026-01-01: deploy" {
		t.Fatalf("v2=%+v", r)
	}
}

// Un fitxer vell (data: text, text lliure i una línia sense data).
const legacyMemory = "Escric en català.\n- 2026-01-05: m'agrada el verd\n- sense data\n\n- 2026-02-01: treballo a Barcelona\n"

func TestNormalizeMemoryType(t *testing.T) {
	for in, want := range map[string]string{
		"Command": TipusOrdre, "ordres": TipusOrdre, "preferència": TipusPreferencia, "Preferences": TipusPreferencia,
		"gotcha": TipusParany, "decisió": TipusDecisio, "convention": TipusConvencio, "": TipusAltre, "xyz": TipusAltre, "context": TipusContext,
	} {
		if got := NormalizeMemoryType(in); got != want {
			t.Errorf("%q → %q, want %q", in, got, want)
		}
	}
}
