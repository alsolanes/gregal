package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

func TestWindVocabularyLanguage(t *testing.T) {
	q := "Com es diu balda, la dels llibres, en anglès? Dona’m un exemple."
	if windDraftTurn(companion.Wind{ID: gregalWindID}, q, nil) || requestedLanguage(q) != "" {
		t.Fatal("translation should keep the normal conversation")
	}
	if got := turnLanguage("ca", "en", "I en plural?", []llm.Message{{Role: "user", Content: q}}); got != "Catalan" {
		t.Fatal(got)
	}
	if got := requestedLanguage(q + " Respon en castellà."); got != "Spanish" {
		t.Fatal(got)
	}
}

func TestWindEvidenceChecksSourceAndFigures(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "Quan juga el Girona?"}, {Role: "assistant"}, {Role: "tool", Name: "web_search", Content: "1. Calendari\n   https://a.test/m\n   02.01.2027 | 15:15 | Local VS Visitant"}, {Role: "assistant"}, {Role: "tool", Name: "web_fetch", Content: "ERROR: unavailable"}}
	l := lookupFor(h)
	if l == nil || l.blocked {
		t.Fatal("missing web evidence")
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
	if !strings.Contains(l.unverified(ctx, nil, "missing"), "verificar") {
		t.Error("wrong language")
	}
}

func TestVocabularyFollowUpScope(t *testing.T) {
	w := companion.Wind{ID: gregalWindID}
	h := []llm.Message{
		{Role: "user", Content: "Un altre tema"},
		{Role: "assistant", Content: "No es pot reutilitzar"},
		{Role: "user", Content: "Com es diu taula en castellà?"},
		{Role: "assistant", Content: "mesa"},
	}
	h = append(h, llm.Message{Role: "user", Content: "En anglès."}, llm.Message{Role: "assistant", Content: "table"})
	for _, q := range []string{"I en anglès?", "I en plural? Només el terme.", "Em refereixo a una sola peça. I en anglès?"} {
		if windDraftTurn(w, q, h) {
			t.Error(q)
		}
		out := windTurnMessagesCtx("system", "", h, q, time.Now())
		if len(out) < len(h)+1 || !strings.HasPrefix(out[len(out)-1].Content, q) {
			t.Fatal(out)
		}
	}
	if lang := turnLanguage("ca", "ca", "Canvi de tema", h); lang != "Catalan" {
		t.Error(lang)
	}
	for _, q := range []string{"En anglès, envia el missatge", "En plural, busca exemples", "Què vol dir això?", "Em refereixo a un document. I en anglès?"} {
		if windDraftTurn(w, q, h) {
			t.Error(q)
		}
	}
	h[len(h)-1].Kind = windPendingKind
	if windDraftTurn(w, "I en plural?", h) {
		t.Error("pending turn was skipped")
	}
}

func TestWindCountedReplyKeepsLanguage(t *testing.T) {
	for _, q := range []string{"Adapta-ho en dues línies.", "Explica-ho en 3 passos.", "En dos pasos", "In one sentence"} {
		m := llm.Message{Role: "user", Content: q + windTurnTag(time.Unix(1, 0), q)}
		setTurnLanguage(context.WithValue(context.Background(), replyLanguageKey{}, "Catalan"), &m, q)
		if !strings.HasPrefix(m.Content, q+"\n\n[time now:") || strings.Contains(m.Content, "Output constraint") || !strings.HasSuffix(m.Content, "reply in Catalan]") {
			t.Error(m.Content)
		}
	}
}

func TestDraftKeepsUserConstraintsVerbatim(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "/draft Escriu un avís. To proper."}, {Role: "assistant", Kind: windDraftKind, Content: "Ens veiem dimarts!"}}
	for _, q := range []string{"Més curt, només el text per copiar.", "Més curt, 25 paraules.", "El títol és «To proper».", "Ara en anglès."} {
		out := windDraftMessages(q, h, "", "Catalan")
		if len(out) != 4 || out[1].Content != "Escriu un avís. To proper." || out[3].Content != q || !out[3].ExactOutput {
			t.Fatal(out)
		}
	}
}

func TestDraftCorrectionsStayInDraft(t *testing.T) {
	w := companion.Wind{ID: gregalWindID}
	h := []llm.Message{{Role: "user", Content: "Escriu un avís per dimarts."}, {Role: "assistant", Kind: windDraftKind, Content: "Ens veiem dimarts!"}}
	for _, q := range []string{"Rectifico, dimecres.", "Ara en castellà.", "Més breu"} {
		if !windDraftTurn(w, q, h) || windDraftTurn(w, q, nil) {
			t.Error(q)
		}
	}
	for _, q := range []string{"Rectifico, envia el missatge.", "M’he equivocat, quin dia és?", "Ara en castellà, consulta la web."} {
		if windDraftTurn(w, q, h) {
			t.Error(q)
		}
	}
	h = append(h, llm.Message{Role: "user", Content: "Ara en castellà."}, llm.Message{Role: "assistant", Kind: windDraftKind, Content: "Nos vemos el martes."})
	if lang := turnLanguage("ca", "ca", "I ara?", h); lang != "Catalan" {
		t.Error(lang)
	}
	if lang := turnLanguage("ca", "ca", "Respon sempre en anglès", h); lang != "English" {
		t.Error(lang)
	}
}

func TestCommonsPreviewPreservesCredit(t *testing.T) {
	const credit = "Crèdit [Autor](https://commons.wikimedia.org/wiki/File:Pic%20one.jpg)"
	const img = "https://upload.wikimedia.org/wikipedia/commons/thumb/a/ab/Pic_one.jpg/640px-Pic_one.jpg"
	if photoIdentity(img) != photoIdentity("https://commons.wikimedia.org/wiki/File:Pic%20one.jpg") {
		t.Fatal("identity")
	}
	out := embedImageLinks("![Pic](" + img + ")\n" + credit)
	if strings.Count(out, "![") != 1 || !strings.Contains(out, credit) {
		t.Error(out)
	}
}

func TestWindDraftUnspecifiedDates(t *testing.T) {
	messages := windDraftMessages("Escriu un avís per dissabte. Sense inventar detalls.", nil, "", "Catalan")
	if !strings.Contains(messages[0].Content, "Do not invent") {
		t.Fatal("missing constraint")
	}
}

func TestWindSubjectDraft(t *testing.T) {
	if !windDraftStart.MatchString("redacta un assumpte de correu") {
		t.Fatal("subject")
	}
}

func TestWindTranslationVersusStandingPreference(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "Respon sempre en català"}, {Role: "assistant", Content: "D’acord"}, {Role: "user", Content: "In English."}, {Role: "assistant", Content: "Hello"}}
	if lang := turnLanguage("en", "en", "OK", h); lang != "Catalan" {
		t.Fatal(lang)
	}
	if lang := requestedLanguage("Hola, respon sempre en anglès."); lang != "English" {
		t.Fatal(lang)
	}
	if lang := requestedLanguage("Una frase curta, en anglès."); lang != "" {
		t.Fatal(lang)
	}
}

func TestWindDraftIsolation(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "private context"}, {Role: "assistant", Content: "old reply"}, {Role: "user", Content: "/draft My letter"}, {Role: "assistant", Kind: windDraftKind, Content: "Hello"}}
	draft := windDraftMessages("Shorten", h, "", "English")
	if len(draft) != 4 || draft[1].Content != "My letter" || draft[2].Content != "Hello" || draft[3].Content != "Shorten" || !draft[3].ExactOutput {
		t.Fatal(draft)
	}
	if h[2].Content != "/draft My letter" {
		t.Fatal("rewrote history")
	}
}

func TestWindLookupRetryPreservesTranscript(t *testing.T) {
	h := make([]llm.Message, 2, 3)
	h[0] = llm.Message{Role: "user", Content: "Question"}
	h[1] = llm.Message{Role: "tool", Name: "web_fetch", Content: "Excerpt", ExactOutput: true}
	l := lookupFor(h)
	if l == nil {
		t.Fatal("missing lookup")
	}
	l.retry = "Cite your source"
	out, _ := l.prepare(h, nil)
	if len(out) != 3 || !out[2].ExactOutput || !strings.Contains(out[2].Content, l.retry) || h[:3][2].Content != "" {
		t.Fatal(out)
	}
}

func TestWindLookupPreservesPermittedTools(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "Compare then ask me"}, {Role: "tool", Name: "web_search", Content: "Result"}}
	l := lookupFor(h)
	if l == nil {
		t.Fatal("missing lookup")
	}
	specs := []llm.ToolSpec{{Name: "question"}, {Name: "web_images"}}
	var calls []llm.ToolCall
	for _, name := range []string{"question", "web_images", "unavailable"} {
		var c llm.ToolCall
		c.Function.Name = name
		calls = append(calls, c)
	}
	got := l.distinct(calls, specs)
	if len(got) != 2 || got[0].Function.Name != "question" || got[1].Function.Name != "web_images" {
		t.Fatal(got)
	}
}
