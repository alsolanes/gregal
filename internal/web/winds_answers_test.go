package web

import (
	"context"
	"strings"
	"testing"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

func TestWindVocabularyLanguage(t *testing.T) {
	q := "Com es diu balda, la dels llibres, en anglès? Dona’m un exemple."
	if !windDraftTurn(companion.Wind{ID: gregalWindID}, q, nil) || requestedLanguage(q) != "" {
		t.Fatal("expected a standalone translation without language switch")
	}
	if got := turnLanguage("ca", "en", "I en plural?", []llm.Message{{Role: "user", Content: q}}); got != "Catalan" {
		t.Fatal(got)
	}
	if got := requestedLanguage(q + " Respon en castellà."); got != "Spanish" {
		t.Fatal(got)
	}
	messages := termMessages(q, "Catalan", "")
	if len(messages) != 2 || messages[1].Content != q || !strings.Contains(messages[0].Content, "Catalan") {
		t.Fatal(messages)
	}
	for _, other := range []string{"Com es diu això en anglès?", "Com es diu gat en anglès? Envia la resposta.", "How do you say that in Spanish?"} {
		if windTermQuestion(other) {
			t.Error(other)
		}
	}
}

func TestWindFixtureLookup(t *testing.T) {
	for _, q := range []string{"No cal, mira quan juga el Girona", "¿Cuándo juega el Girona?", "When does Girona FC play?"} {
		l := lookupFor([]llm.Message{{Role: "user", Content: q}})
		if l == nil || !l.fixture || l.done() {
			t.Error(q)
		}
	}
	for _, q := range []string{"No busquis quan juga el Girona", "Quan juga el meu fill?", "When is our next game?", "Cuándo juega mi equipo?", "Tradueix quan juga el Girona"} {
		if windPublicFact(q) {
			t.Error(q)
		}
	}
	h := []llm.Message{{Role: "user", Content: "Quan juga el Girona?"}, {Role: "assistant"}, {Role: "tool", Name: "web_search", Content: "1. Calendari\n   https://a.test/m\n   02.01.2027 | 15:15 | Local VS Visitant"}, {Role: "assistant"}, {Role: "tool", Name: "web_fetch", Content: "ERROR: unavailable"}}
	l := lookupFor(h)
	if l == nil || !l.done() {
		t.Fatal("search budget")
	}
	if issue := l.issue("2 de gener de 2027, 15:15 [font](https://a.test/m)"); issue != "" {
		t.Error(issue)
	}
	for _, answer := range []string{"15:45 https://a.test/m", "15:15 https://other.test/m", "8 de gener https://a.test/m"} {
		if l.issue(answer) == "" {
			t.Error(answer)
		}
	}
	ctx := context.WithValue(context.Background(), replyLanguageKey{}, "Spanish")
	if !strings.Contains(l.unverified(ctx, nil, "missing"), "horario") {
		t.Error("wrong language")
	}
}
