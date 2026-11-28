package companion

import (
	"strings"
	"testing"
)

func TestExtractPersonalFiltersAndCaps(t *testing.T) {
	// El model proposa 3 fets: un bo, un secret (prohibit), un duplicat.
	raw := `{"facts": [
		"Fa anys que treballa amb models locals al Strix Halo",
		"La seva clau API és sk-abc123",
		"Fa anys que treballa amb models locals al Strix Halo",
		"Prefereix respostes curtes i directes"
	]}`
	facts := ParseExtract(raw, nil)
	if len(facts) != 2 {
		t.Fatalf("esperava 2 fets vàlids, got %d: %v", len(facts), facts)
	}
	for _, f := range facts {
		if strings.Contains(strings.ToLower(f), "sk-") {
			t.Errorf("un secret ha passat el filtre: %s", f)
		}
	}
}

func TestExtractPersonalDedupesAgainstExisting(t *testing.T) {
	raw := `{"facts": ["Prefereix respostes curtes i directes", "Té dos fills petits"]}`
	existing := []string{"- 2026-10-19: prefereix respostes curtes i directes"}
	facts := ParseExtract(raw, existing)
	if len(facts) != 1 {
		t.Fatalf("esperava 1 fet nou (dedupe), got %d: %v", len(facts), facts)
	}
	if !strings.Contains(facts[0], "fills") {
		t.Errorf("el fet retingut hauria de ser el nou, got %s", facts[0])
	}
}
