package session

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func TestSubjectFromFindsTheTaskAfterAnEmptyStart(t *testing.T) {
	messages := []llm.Message{
		{Role: "user", Content: "Torna-hi\n\n[project map]\nprivate.txt"},
		{Role: "assistant", Content: "Pots aclarir el tema?"},
		{Role: "user", Content: "això", Images: []string{"hidden"}},
		{Role: "assistant", Content: "D'acord."},
		{Role: "assistant", Kind: "auto", Content: "**Un altre projecte**"},
		{Role: "user", Content: "Vull un joc final basat en aquesta descripció\n\n[@document]\nprivate text"},
		{Role: "tool", Content: "# Títol fals"},
		{Role: "assistant", Content: "Proves correctes.\n\n**El jardí dels núvols**\n[Obre](/wp/jardi/)"},
	}
	if got := SubjectFrom(messages); got != "El jardí dels núvols" {
		t.Fatalf("subject = %q", got)
	}
	if got := SubjectFrom(messages[:1]); got != "Torna-hi" {
		t.Errorf("first paint = %q", got)
	}
	dir := t.TempDir()
	for _, s := range []Session{{Name: "old", Title: "Torna-hi", Convo: messages}, {Name: "fixed", Title: "Un nom propi", Convo: messages}} {
		if _, err := SaveSession(dir, s); err != nil {
			t.Fatal(err)
		}
	}
	list, err := List(dir)
	if err != nil || len(list) != 2 {
		t.Fatal(err, list)
	}
	for _, item := range list {
		if item.Title != map[string]string{"old": "El jardí dels núvols", "fixed": "Un nom propi"}[item.Name] {
			t.Error(item)
		}
	}
}

func TestSubjectFromAnswerWithoutNameAndPrivateLinks(t *testing.T) {
	for _, c := range []struct{ q, want string }{
		{"Em pots fer una web de pastissos?", "Web de pastissos"},
		{"Please create a tide calendar", "Tide calendar"},
		{"Quin temps farà a la serra de l’Albera?", "Temps a la serra de l’Albera"},
		{"How do I build a small house with a garden and a greenhouse?", "Small house with a garden"},
		{"Com puc fer una presentació de l’informe anual de vendes de Girona?", "Presentació de l’informe anual de vendes"},
		{"Vull veure les fotos del viatge a Menorca", "Veure les fotos del viatge a Menorca"},
	} {
		got := SubjectFrom([]llm.Message{{Role: "user", Content: c.q}, {Role: "assistant", Content: "Fet."}})
		if got != c.want {
			t.Errorf("%q => %q want %q", c.q, got, c.want)
		}
	}
	raw := "![foto](gregal-image:secret) @/tmp/secret.jpg [document](/f/secret/doc.zip) /apps/secret/ https://name:secret@example.net/wp/site/?t=secret\n\n[project map]\nsecret"
	if got := TopicText(raw); strings.Contains(got, "secret") || !strings.Contains(got, "document") {
		t.Fatal(got)
	}
}

func TestSubjectFromFindsProjectWithoutPhotoMetadata(t *testing.T) {
	msgs := []llm.Message{
		{Role: "user", Kind: "auto", Content: "private context"},
		{Role: "user", Content: "Torna-hi"}, {Role: "assistant", Content: "Què vols reprendre?"},
		{Role: "user", Content: "àixo"}, {Role: "assistant", Content: "## Test results"},
		{Role: "user", Content: "Vull que facis la versió final"}, {Role: "assistant", Content: "Fet, tens **Jardí v1 — versió final** a la web."},
	}
	if got := SubjectFrom(msgs); got != "Jardí v1" {
		t.Fatal(got)
	}
	if got := SubjectFrom(msgs[:1]); got != "" {
		t.Fatal(got)
	}
	for _, url := range []string{"/f/private/file", "https://example.test/wp/private/", "[Obre](/apps/private/)"} {
		if got := SubjectFrom([]llm.Message{{Role: "user", Content: "Obre " + url}}); strings.Contains(got, "private") {
			t.Fatal(got)
		}
	}
}
