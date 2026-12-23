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
	if !windDraftTurn(companion.Wind{ID: gregalWindID}, q, nil) || requestedLanguage(q) != "" {
		t.Fatal("expected a standalone translation without language switch")
	}
	if got := turnLanguage("ca", "en", "I en plural?", []llm.Message{{Role: "user", Content: q}}); got != "Catalan" {
		t.Fatal(got)
	}
	if got := requestedLanguage(q + " Respon en castellà."); got != "Spanish" {
		t.Fatal(got)
	}
	messages := termMessages(q, "Catalan", "", nil)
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

func TestVocabularyFollowUpScope(t *testing.T) {
	w := companion.Wind{ID: gregalWindID}
	h := []llm.Message{
		{Role: "user", Content: "Un altre tema"},
		{Role: "assistant", Content: "No es pot reutilitzar"},
		{Role: "user", Content: "Com es diu taula en castellà?"},
		{Role: "assistant", Content: "mesa"},
	}
	for _, q := range []string{"I en anglès?", "Em refereixo a una sola peça, no al moble. I en anglès?", "En anglès."} {
		if vocabularyStart(q, h) != 2 || !windDraftTurn(w, q, h) {
			t.Error(q)
		}
	}
	h = append(h, llm.Message{Role: "user", Content: "En anglès."}, llm.Message{Role: "assistant", Content: "table"})
	if vocabularyStart("I en plural? Només el terme.", h) != 2 {
		t.Fatal("lost term")
	}
	if lang := turnLanguage("ca", "ca", "Canvi de tema", h); lang != "Catalan" {
		t.Error(lang)
	}
	for _, q := range []string{"En anglès, envia el missatge", "En plural, busca exemples", "Què vol dir això?", "Em refereixo a un document. I en anglès?"} {
		if windDraftTurn(w, q, h) {
			t.Error(q)
		}
	}
	out := windDraftMessages("I en plural?", h, "", "Catalan")
	if len(out) != 6 || out[1].Content != h[2].Content || out[4].Content != "table" || !out[5].ExactOutput {
		t.Fatal(out)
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
		if !strings.Contains(m.Content, "Output constraint") || !strings.HasSuffix(m.Content, "reply in Catalan]") {
			t.Error(m.Content)
		}
	}
	if countedReply.MatchString("Recull la roba en 8 minuts.") {
		t.Fatal("duration is not an output limit")
	}
}

func TestShortDraftUsesPreviousLength(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "Escriu un avís."}, {Role: "assistant", Kind: windDraftKind, Content: "Famílies, la sortida és divendres a les nou."}}
	for _, q := range []string{"Més curt, només el text per copiar.", "Més curt, 25 paraules.", "Ara en anglès."} {
		out := windDraftMessages(q, h, "", "Catalan")
		if strings.Contains(out[len(out)-1].Content, "at most 6 words") != strings.Contains(q, "copiar") {
			t.Fatal(out)
		}
	}
}

func TestDraftToneIsNotCopy(t *testing.T) {
	brief := "Escriu un avís per a les famílies. Sortida a les 9. To proper."
	got := windDraftMessages(brief, nil, "", "Catalan")
	if !strings.HasPrefix(got[1].Content, "Escriu un avís per a les famílies. Sortida a les 9.\n\n[Writing style") || !strings.Contains(got[1].Content, "proper") {
		t.Fatal(got)
	}
	for _, literal := range []string{"El títol és «To proper».", "Escriu un avís. El to formal és important."} {
		if draftBrief(literal) != literal {
			t.Fatal(literal)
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

func TestPublicPhotoAndOfficialLookups(t *testing.T) {
	if !publicPhotoOnly("Mostra’m una foto de Montserrat") {
		t.Fatal("public photo")
	}
	for _, q := range []string{"Busca una foto del meu gos", "Crea una imatge del mar", "Busca una foto i desa-la"} {
		if publicPhotoOnly(q) {
			t.Error(q)
		}
	}
	if !windPublicFact("Consulta el web oficial del museu i indica l’entrada") {
		t.Fatal("official site")
	}
	for _, q := range []string{"Consulta el web oficial i compra entrades", "Consulta el web oficial amb el meu compte"} {
		if windPublicFact(q) {
			t.Error(q)
		}
	}
	l := windLookup{official: true, rounds: 2}
	if l.done() {
		t.Error("missing followup")
	}
	l.rounds++
	if !l.done() {
		t.Error("unbounded lookup")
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
	if !strings.Contains(messages[0].Content, "extra weekday") {
		t.Fatal("missing constraint")
	}
}

func TestWindSubjectDraft(t *testing.T) {
	if !windDraftStart.MatchString("redacta un assumpte de correu") {
		t.Fatal("subject")
	}
}

func TestWindNamedSource(t *testing.T) {
	l := lookupFor([]llm.Message{{Role: "user", Content: "Mira al web de l’Idescat quants habitants tenia el municipi el 2024."}, {Role: "assistant"}, {Role: "tool", Name: "web_search", Content: "1. Població 2024\n   https://example.org/\n   100 habitants"}})
	if l == nil || !l.idescat || !strings.Contains(l.issue("100 https://example.org/"), "site:idescat.cat") {
		t.Fatal("missing source constraint")
	}
}
