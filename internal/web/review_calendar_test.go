package web

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestCalendarReferenceForDifferentYears(t *testing.T) {
	results := []string{"Divendres, 1 de gener del 2027", "Diumenge, 14 de febrer del 2027", "Dilluns, 14 de febrer del 2028"}
	c := &codeReview{goal: "Crea una web amb un calendari", logs: results, visual: true, edits: 1, limit: 2}
	note := c.inspect(t.Context(), func(_ context.Context, h []llm.Message) (string, error) {
		for _, s := range []string{"2027-01-01 = Friday", "2027-02-14 = Sunday (diumenge", "2028-02-14 = Monday (dilluns"} {
			if !strings.Contains(h[1].Content, s) {
				t.Error("wrong calendar context", s)
			}
		}
		return `{"evidence":"El dia 14/02/2028 és diumenge","fix":"Canviar el càlcul del calendari."}`, nil
	})
	if !strings.Contains(note, "2028-02-14 = Monday (dilluns") || !strings.Contains(note, "Disregard a conflicting suggestion") {
		t.Fatal(note)
	}
}

func TestCalendarReferenceIgnoresAmbiguityAndInvalidDays(t *testing.T) {
	for _, s := range []string{"Friday 05/06/2028", "Sunday 31 de febrer del 2027", "Wednesday, February 29, 2027", "Lunes 2027-02-29", "dimarts 13/14/2028", "2028-02-14", "Monday 1988-33-01"} {
		if dates := calendarFacts(s); len(dates) != 0 {
			t.Errorf("%q %v", s, dates)
		}
	}
	for _, s := range []string{"Sunday 29 de febrer del 2032", "Diumenge 2032-02-29", "Sunday February 29, 2032", "Domingo 29 de febrero de 2032", "Sunday 02/29/2032"} {
		days := calendarFacts(s)
		if len(days) != 1 || !strings.Contains(days[0], "2032-02-29 = Sunday") {
			t.Error(s, days)
		}
	}
	days := calendarFacts("Dilluns 1 d’abril del 2024. 2024-04-01. 1 d'abril de 2024.")
	if len(days) != 1 || !strings.HasPrefix(days[0], "2024-04-01 = Monday") {
		t.Fatal(days)
	}
}
